// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/karst3nl/reifenapp-2/internal/models"
)

// employeeActivityEvent inserts a minimal recorded history event with an
// explicit timestamp so period filtering can be tested deterministically.
func employeeActivityEvent(t *testing.T, db *sql.DB, number int, employeeID int64, operation, stamp, source string) int64 {
	t.Helper()
	insert := func(query string, args ...any) int64 {
		t.Helper()
		result, err := db.Exec(query, args...)
		if err != nil {
			t.Fatal(err)
		}
		id, err := result.LastInsertId()
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	customer := insert("INSERT INTO customers(name) VALUES('Mitarbeiterstatistik (fiktiv)')")
	plate := fmt.Sprintf("MZ-MS %d", number)
	vehicle := insert("INSERT INTO vehicles(customer_id,plate,car) VALUES(?,?,'Fiktives Testauto')", customer, plate)
	tire := insert("INSERT INTO tire_sets(vehicle_id) VALUES(?)", vehicle)
	kind := "occupancy"
	if operation == "reservation" {
		kind = "reservation"
	}
	place := fmt.Sprintf("C4.%d", number)
	claim := insert("INSERT INTO storage_claims(place_id,tire_set_id,kind,status,updated_at) VALUES(?,?,?,'active',?)", place, tire, kind, stamp)
	var employee any
	if employeeID > 0 {
		employee = employeeID
	}
	event := insert(`INSERT INTO history_events(claim_id,operation,occurred_at,place,name,plate,car,payload,source,employee_id)
 VALUES(?,?,?,?,?,?,?,?,?,?)`, claim, operation, stamp, place, "Fiktiver Kunde", plate, "Fiktives Testauto", "{}", source, employee)
	if err := setHistoryEventTime(context.Background(), db, event, stamp); err != nil {
		t.Fatal(err)
	}
	return claim
}

func employeeCSVEvent(t *testing.T, db *sql.DB, key string, employeeID int64, operation, stamp string) {
	t.Helper()
	result, err := db.Exec(`INSERT INTO history_events(claim_id,operation,occurred_at,place,name,plate,car,payload,source,import_key,employee_id)
 VALUES(NULL,?,?,'C4.60','Fiktiver CSV-Kunde','MZ-CSV 1','Fiktives Testauto','{}','csv',?,?)`, operation, stamp, key, employeeID)
	if err != nil {
		t.Fatal(err)
	}
	event, err := result.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	if err = setHistoryEventTime(context.Background(), db, event, stamp); err != nil {
		t.Fatal(err)
	}
}

func employeeCorrection(t *testing.T, db *sql.DB, claimID, employeeID int64, stamp string) {
	t.Helper()
	ctx := context.Background()
	if err := EnsureAdminAccount(ctx, db); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO admin_stock_corrections(claim_id,admin_account_id,corrected_at,summary,before_json,after_json,employee_id)
 VALUES(?,1,?,'Fiktive Korrektur','{}','{}',?)`, claimID, stamp, employeeID); err != nil {
		t.Fatal(err)
	}
}

func employeeActivityByID(report EmployeeActivityReport) map[int64]EmployeeActivity {
	byID := map[int64]EmployeeActivity{}
	for _, item := range report.Items {
		byID[item.EmployeeID] = item
	}
	return byID
}

func TestEmployeeLifecycleAndValidation(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "employees.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()

	anna, err := SaveEmployee(ctx, db, 0, "  Anna   Beispiel  ", "", true, 0)
	if err != nil {
		t.Fatal(err)
	}
	if anna.Name != "Anna Beispiel" || !anna.Active || anna.Revision != 1 {
		t.Fatalf("unexpected employee: %#v", anna)
	}
	if _, err = SaveEmployee(ctx, db, 0, "anna beispiel", "", true, 0); !errors.Is(err, ErrEmployeeName) {
		t.Fatalf("duplicate name accepted: %v", err)
	}
	if _, err = SaveEmployee(ctx, db, 0, "   ", "", true, 0); !errors.Is(err, ErrEmployeeInput) {
		t.Fatalf("empty name accepted: %v", err)
	}

	active, err := ListEmployees(ctx, db, false)
	if err != nil || len(active) != 1 || active[0].ID != anna.ID {
		t.Fatalf("active list: %#v %v", active, err)
	}
	if err = RequireEmployee(ctx, db, anna.ID); err != nil {
		t.Fatal(err)
	}
	if err = RequireEmployee(ctx, db, 9999); !errors.Is(err, ErrEmployeeChoice) {
		t.Fatalf("missing employee accepted: %v", err)
	}

	renamed, err := SaveEmployee(ctx, db, anna.ID, "Anna Muster", "", true, anna.Revision)
	if err != nil {
		t.Fatal(err)
	}
	if renamed.Revision != 2 || renamed.Name != "Anna Muster" {
		t.Fatalf("unexpected rename: %#v", renamed)
	}
	if _, err = SaveEmployee(ctx, db, anna.ID, "Anna Muster", "", true, anna.Revision); !errors.Is(err, ErrEmployeeChanged) {
		t.Fatalf("stale revision accepted: %v", err)
	}

	if _, err = SaveEmployee(ctx, db, renamed.ID, renamed.Name, "", false, renamed.Revision); !errors.Is(err, ErrEmployeeLast) {
		t.Fatalf("last active employee deactivated: %v", err)
	}
	bert, err := SaveEmployee(ctx, db, 0, "Bert Beispiel", "", true, 0)
	if err != nil {
		t.Fatal(err)
	}
	deactivated, err := SaveEmployee(ctx, db, renamed.ID, renamed.Name, "", false, renamed.Revision)
	if err != nil || deactivated.Active {
		t.Fatalf("deactivate: %#v %v", deactivated, err)
	}
	if err = RequireEmployee(ctx, db, deactivated.ID); !errors.Is(err, ErrEmployeeChoice) {
		t.Fatalf("inactive employee accepted: %v", err)
	}
	all, err := ListEmployees(ctx, db, true)
	if err != nil || len(all) != 2 {
		t.Fatalf("all list: %#v %v", all, err)
	}
	active, err = ListEmployees(ctx, db, false)
	if err != nil || len(active) != 1 || active[0].ID != bert.ID {
		t.Fatalf("active after deactivate: %#v %v", active, err)
	}
}

func TestEmployeeColorLifecycle(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()

	anna, err := SaveEmployee(ctx, db, 0, "Anna Farbe", "  #A1b2C3 ", true, 0)
	if err != nil {
		t.Fatal(err)
	}
	if anna.Color != "#a1b2c3" {
		t.Fatalf("color not normalized: %#v", anna)
	}
	bert, err := SaveEmployee(ctx, db, 0, "Bert Ohne Farbe", "", true, 0)
	if err != nil {
		t.Fatal(err)
	}
	if bert.Color != "" {
		t.Fatalf("empty color not preserved: %#v", bert)
	}
	for _, invalid := range []string{"#abc", "red", "#12345g", "#1234567", "123456"} {
		if _, err = SaveEmployee(ctx, db, 0, "Carla Ungültig", invalid, true, 0); !errors.Is(err, ErrEmployeeColor) {
			t.Fatalf("invalid color %q accepted: %v", invalid, err)
		}
	}

	updated, err := SaveEmployee(ctx, db, anna.ID, anna.Name, "#00FF00", true, anna.Revision)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Color != "#00ff00" || updated.Revision != 2 {
		t.Fatalf("unexpected color update: %#v", updated)
	}
	all, err := ListEmployees(ctx, db, true)
	if err != nil {
		t.Fatal(err)
	}
	byID := map[int64]Employee{}
	for _, item := range all {
		byID[item.ID] = item
	}
	if byID[anna.ID].Color != "#00ff00" || byID[bert.ID].Color != "" {
		t.Fatalf("list colors: %#v", all)
	}

	cleared, err := SaveEmployee(ctx, db, anna.ID, anna.Name, "", true, updated.Revision)
	if err != nil {
		t.Fatal(err)
	}
	if cleared.Color != "" {
		t.Fatalf("color not cleared: %#v", cleared)
	}
}

func TestEmployeeActivityStats(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "employee-stats.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()

	anna, err := SaveEmployee(ctx, db, 0, "Anna Statistik", "#A1B2C3", true, 0)
	if err != nil {
		t.Fatal(err)
	}
	bert, err := SaveEmployee(ctx, db, 0, "Bert Statistik", "", true, 0)
	if err != nil {
		t.Fatal(err)
	}

	annaInput := storageExample()
	annaInput.Name = "Fiktiv Anna Kunde"
	annaInput.EmployeeID = anna.ID
	annaClaim, err := CreateStorage(ctx, db, annaInput)
	if err != nil {
		t.Fatal(err)
	}
	bertInput := storageExample()
	bertInput.Number = 3
	bertInput.EmployeeID = bert.ID
	if _, err = CreateStorage(ctx, db, bertInput); err != nil {
		t.Fatal(err)
	}
	unassigned := storageExample()
	unassigned.Number = 4
	if _, err = CreateStorage(ctx, db, unassigned); err != nil {
		t.Fatal(err)
	}
	if err = ReleaseStorage(ctx, db, annaInput.Area, annaInput.Number, annaClaim, "", anna.ID); err != nil {
		t.Fatal(err)
	}

	report, err := EmployeeActivityStats(ctx, db, time.Time{}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	byID := employeeActivityByID(report)
	if got := byID[anna.ID]; got.Storage != 1 || got.Release != 1 || got.RecordedTotal != 2 || got.Total != 2 || got.Name != "Anna Statistik" || got.Color != "#a1b2c3" {
		t.Fatalf("anna stats: %#v", got)
	}
	if got := byID[bert.ID]; got.Storage != 1 || got.RecordedTotal != 1 || got.Total != 1 || got.Color != "" {
		t.Fatalf("bert stats: %#v", got)
	}
	if got := byID[0]; got.Storage != 1 || got.RecordedTotal != 1 || got.Total != 1 || got.Name != "Nicht zugeordnet" || got.Color != "" {
		t.Fatalf("unassigned stats: %#v", got)
	}
	if report.Scope != "all" || report.Season != nil || report.Unassigned != 1 || report.Total != 3 {
		t.Fatalf("report summary: %#v", report)
	}

	results, err := Search(ctx, db, annaInput.Name)
	if err != nil || len(results) != 2 {
		t.Fatalf("unexpected search results: %#v %v", results, err)
	}
	for _, result := range results {
		if result.Employee != "Anna Statistik" {
			t.Fatalf("employee not joined in search: %#v", result)
		}
	}
}

func TestEmployeeActivityStatsAllTimeExcludesCorrections(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	anna, err := SaveEmployee(ctx, db, 0, "Anna Allzeit", "", true, 0)
	if err != nil {
		t.Fatal(err)
	}
	bert, err := SaveEmployee(ctx, db, 0, "Bert Allzeit", "", true, 0)
	if err != nil {
		t.Fatal(err)
	}
	stamp := "2026-11-01T12:00:00Z"
	claimed := employeeActivityEvent(t, db, 1, anna.ID, "storage", stamp, "recorded")
	employeeActivityEvent(t, db, 2, anna.ID, "wheel_change", stamp, "recorded")
	employeeActivityEvent(t, db, 3, anna.ID, "reservation", stamp, "recorded")
	employeeActivityEvent(t, db, 4, anna.ID, "release", stamp, "recorded")
	employeeActivityEvent(t, db, 5, anna.ID, "relocation", stamp, "recorded")
	employeeActivityEvent(t, db, 6, bert.ID, "storage", stamp, "recorded")
	employeeCorrection(t, db, claimed, anna.ID, stamp)

	report, err := EmployeeActivityStats(ctx, db, time.Time{}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	byID := employeeActivityByID(report)
	got := byID[anna.ID]
	if got.Storage != 1 || got.WheelChange != 1 || got.Reservation != 1 || got.Release != 1 || got.Relocation != 1 {
		t.Fatalf("operation counts: %#v", got)
	}
	if got.Correction != 1 || got.RecordedTotal != 5 || got.Total != 5 {
		t.Fatalf("corrections must stay separate: %#v", got)
	}
	if got := byID[bert.ID]; got.RecordedTotal != 1 || got.Total != 1 {
		t.Fatalf("bert stats: %#v", got)
	}
	if report.Total != 6 || report.Scope != "all" || report.Season != nil {
		t.Fatalf("report summary: %#v", report)
	}
}

func TestEmployeeActivityStatsSeasonFilter(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	anna, err := SaveEmployee(ctx, db, 0, "Anna Saison", "", true, 0)
	if err != nil {
		t.Fatal(err)
	}
	now, _ := time.Parse(time.RFC3339, "2026-11-20T12:00:00Z")
	season := models.CurrentSeason(now)
	employeeActivityEvent(t, db, 1, anna.ID, "storage", "2026-11-01T12:00:00Z", "recorded")
	employeeActivityEvent(t, db, 2, anna.ID, "wheel_change", "2026-09-15T12:00:00Z", "recorded")
	employeeActivityEvent(t, db, 3, anna.ID, "reservation", season.Start.UTC().Format(time.RFC3339Nano), "recorded")

	report, err := EmployeeActivityStats(ctx, db, season.Start, now.Add(time.Nanosecond))
	if err != nil {
		t.Fatal(err)
	}
	got := employeeActivityByID(report)[anna.ID]
	if got.Storage != 1 || got.Reservation != 1 || got.WheelChange != 0 || got.RecordedTotal != 2 || got.Total != 2 {
		t.Fatalf("season counts: %#v", got)
	}
	if report.Scope != "season" || report.Total != 2 {
		t.Fatalf("season summary: %#v", report)
	}

	all, err := EmployeeActivityStats(ctx, db, time.Time{}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if got := employeeActivityByID(all)[anna.ID]; got.Total != 3 {
		t.Fatalf("all-time counts: %#v", got)
	}
}

func TestEmployeeActivityStatsInactiveEmployeeWithPeriodEvents(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	if _, err := SaveEmployee(ctx, db, 0, "Anna Aktiv", "", true, 0); err != nil {
		t.Fatal(err)
	}
	bert, err := SaveEmployee(ctx, db, 0, "Bert Inaktiv", "", true, 0)
	if err != nil {
		t.Fatal(err)
	}
	carla, err := SaveEmployee(ctx, db, 0, "Carla Ohne Vorgang", "", true, 0)
	if err != nil {
		t.Fatal(err)
	}
	if bert, err = SaveEmployee(ctx, db, bert.ID, bert.Name, "", false, bert.Revision); err != nil {
		t.Fatal(err)
	}
	if _, err = SaveEmployee(ctx, db, carla.ID, carla.Name, "", false, carla.Revision); err != nil {
		t.Fatal(err)
	}
	now, _ := time.Parse(time.RFC3339, "2026-11-20T12:00:00Z")
	season := models.CurrentSeason(now)
	employeeActivityEvent(t, db, 1, bert.ID, "storage", "2026-11-01T12:00:00Z", "recorded")

	report, err := EmployeeActivityStats(ctx, db, season.Start, now.Add(time.Nanosecond))
	if err != nil {
		t.Fatal(err)
	}
	byID := employeeActivityByID(report)
	got, ok := byID[bert.ID]
	if !ok || got.Active || got.Storage != 1 || got.Total != 1 || got.Name != "Bert Inaktiv" {
		t.Fatalf("inactive employee: %#v present=%v", got, ok)
	}
	if _, ok = byID[carla.ID]; ok {
		t.Fatal("inactive employee without period events must not appear")
	}
}

func TestEmployeeActivityStatsIgnoresCSVLegacyAndCorrections(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	anna, err := SaveEmployee(ctx, db, 0, "Anna Bestand", "", true, 0)
	if err != nil {
		t.Fatal(err)
	}
	stamp := "2026-11-01T12:00:00Z"
	claim := employeeActivityEvent(t, db, 1, anna.ID, "storage", stamp, "recorded")
	employeeActivityEvent(t, db, 2, anna.ID, "wheel_change", stamp, "legacy")
	employeeCSVEvent(t, db, "fiktiv-csv-1", anna.ID, "storage", stamp)
	employeeCorrection(t, db, claim, anna.ID, stamp)

	report, err := EmployeeActivityStats(ctx, db, time.Time{}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	got := employeeActivityByID(report)[anna.ID]
	if got.Storage != 1 || got.WheelChange != 0 || got.Total != 1 || got.Correction != 1 {
		t.Fatalf("counted non-recorded operations: %#v", got)
	}
	if report.Total != 1 {
		t.Fatalf("report total: %#v", report)
	}
}

func TestEmployeeActivityStatsUnassignedSeparate(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	anna, err := SaveEmployee(ctx, db, 0, "Anna Zugeordnet", "", true, 0)
	if err != nil {
		t.Fatal(err)
	}
	stamp := "2026-11-01T12:00:00Z"
	employeeActivityEvent(t, db, 1, anna.ID, "storage", stamp, "recorded")
	employeeActivityEvent(t, db, 2, 0, "wheel_change", stamp, "recorded")

	report, err := EmployeeActivityStats(ctx, db, time.Time{}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	byID := employeeActivityByID(report)
	if report.Unassigned != 1 || report.Total != 1 {
		t.Fatalf("unassigned summary: %#v", report)
	}
	if got := byID[0]; got.WheelChange != 1 || got.Total != 1 || got.Name != "Nicht zugeordnet" {
		t.Fatalf("unassigned row: %#v", got)
	}
	if got := byID[anna.ID]; got.Storage != 1 || got.RecordedTotal != 1 || got.Total != 1 {
		t.Fatalf("assigned row: %#v", got)
	}
}

func TestEmployeeAdjustmentAllTimeAndSeason(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()

	anna, err := SaveEmployee(ctx, db, 0, "Anna Korrektur", "", true, 0, 5)
	if err != nil {
		t.Fatal(err)
	}
	if anna.Adjustment != 5 {
		t.Fatalf("created adjustment: %#v", anna)
	}
	for _, invalid := range []int{-9007199254740992, 9007199254740992} {
		if _, err = SaveEmployee(ctx, db, 0, "Ungültig Korrektur", "", true, 0, invalid); !errors.Is(err, ErrEmployeeAdjustment) {
			t.Fatalf("adjustment %d accepted: %v", invalid, err)
		}
	}
	anna, err = SaveEmployee(ctx, db, anna.ID, anna.Name, "", true, anna.Revision, -3)
	if err != nil {
		t.Fatal(err)
	}
	if anna.Adjustment != -3 {
		t.Fatalf("updated adjustment: %#v", anna)
	}
	anna, err = SaveEmployee(ctx, db, anna.ID, anna.Name, "", true, anna.Revision, 5)
	if err != nil {
		t.Fatal(err)
	}
	all, err := ListEmployees(ctx, db, true)
	if err != nil || len(all) != 1 || all[0].Adjustment != 5 {
		t.Fatalf("adjustment missing in list: %#v %v", all, err)
	}
	for index, boundary := range []int{-9007199254740991, 9007199254740991} {
		created, createErr := SaveEmployee(ctx, db, 0, fmt.Sprintf("Grenzwert %d", index), "", true, 0, boundary)
		if createErr != nil || created.Adjustment != boundary {
			t.Fatalf("safe integer boundary %d rejected: %#v %v", boundary, created, createErr)
		}
	}

	now, _ := time.Parse(time.RFC3339, "2026-11-20T12:00:00Z")
	season := models.CurrentSeason(now)
	employeeActivityEvent(t, db, 1, anna.ID, "storage", "2026-11-01T12:00:00Z", "recorded")
	employeeActivityEvent(t, db, 2, anna.ID, "storage", "2026-10-15T12:00:00Z", "recorded")
	employeeActivityEvent(t, db, 3, anna.ID, "wheel_change", "2026-09-15T12:00:00Z", "recorded")

	allTime, err := EmployeeActivityStats(ctx, db, time.Time{}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	got := employeeActivityByID(allTime)[anna.ID]
	if got.Storage != 2 || got.WheelChange != 1 || got.Adjustment != 5 || got.RecordedTotal != 3 || got.Total != 8 {
		t.Fatalf("all-time adjustment: %#v", got)
	}
	if allTime.Total != 8 {
		t.Fatalf("all-time report total: %#v", allTime)
	}

	seasonReport, err := EmployeeActivityStats(ctx, db, season.Start, now.Add(time.Nanosecond))
	if err != nil {
		t.Fatal(err)
	}
	seasonItem := employeeActivityByID(seasonReport)[anna.ID]
	if seasonItem.Storage != 2 || seasonItem.Adjustment != 0 || seasonItem.RecordedTotal != 2 || seasonItem.Total != 2 {
		t.Fatalf("season must ignore adjustment: %#v", seasonItem)
	}
	if seasonReport.Total != 2 {
		t.Fatalf("season report total: %#v", seasonReport)
	}
}
