// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/karst3nl/reifenapp-2/internal/models"
)

func TestEmployeeSoftDeleteRestoreAndUnassignedStats(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	anna, err := SaveEmployee(ctx, db, 0, "Anna Gelöscht", "", true, 0)
	if err != nil {
		t.Fatal(err)
	}
	bert, err := SaveEmployee(ctx, db, 0, "Bert Aktiv", "", true, 0)
	if err != nil {
		t.Fatal(err)
	}
	stamp := "2026-11-01T12:00:00Z"
	employeeActivityEvent(t, db, 1, anna.ID, "storage", stamp, "recorded")
	employeeActivityEvent(t, db, 2, bert.ID, "wheel_change", stamp, "recorded")

	deleted, err := DeleteEmployee(ctx, db, anna.ID, anna.Revision)
	if err != nil || deleted.DeletedAt == "" || deleted.Active || deleted.Revision != 2 {
		t.Fatalf("soft delete: %#v %v", deleted, err)
	}
	if err = RequireEmployee(ctx, db, anna.ID); !errors.Is(err, ErrEmployeeChoice) {
		t.Fatalf("deleted employee selectable: %v", err)
	}
	active, err := ListEmployees(ctx, db, false)
	if err != nil || len(active) != 1 || active[0].ID != bert.ID {
		t.Fatalf("default list contains deleted: %#v %v", active, err)
	}
	all, err := ListEmployeesWithDeleted(ctx, db, true, true)
	if err != nil || len(all) != 2 {
		t.Fatalf("admin deleted list: %#v %v", all, err)
	}
	if _, err = DeleteEmployee(ctx, db, bert.ID, bert.Revision); !errors.Is(err, ErrEmployeeLast) {
		t.Fatalf("last active employee deleted: %v", err)
	}

	report, err := EmployeeActivityStats(ctx, db, time.Time{}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	byID := employeeActivityByID(report)
	if _, ok := byID[anna.ID]; ok {
		t.Fatalf("deleted employee still named in all-time stats: %#v", report)
	}
	if got := byID[bert.ID]; got.WheelChange != 1 {
		t.Fatalf("active employee stats: %#v", got)
	}
	if got := byID[0]; got.Storage != 1 || got.Total != 1 || report.Unassigned != 1 {
		t.Fatalf("deleted employee not unassigned: %#v report=%#v", got, report)
	}

	now, _ := time.Parse(time.RFC3339, "2026-11-20T12:00:00Z")
	season := models.CurrentSeason(now)
	seasonReport, err := EmployeeActivityStats(ctx, db, season.Start, now.Add(time.Nanosecond), season.Key)
	if err != nil {
		t.Fatal(err)
	}
	seasonByID := employeeActivityByID(seasonReport)
	if _, ok := seasonByID[anna.ID]; ok {
		t.Fatalf("deleted employee still named in season stats: %#v", seasonReport)
	}
	if got := seasonByID[0]; got.Storage != 1 || seasonReport.Unassigned != 1 {
		t.Fatalf("deleted employee not unassigned in season: %#v report=%#v", got, seasonReport)
	}

	if _, err = RestoreEmployee(ctx, db, anna.ID, anna.Revision); !errors.Is(err, ErrEmployeeChanged) {
		t.Fatalf("stale restore accepted: %v", err)
	}
	restored, err := RestoreEmployee(ctx, db, anna.ID, deleted.Revision)
	if err != nil || restored.DeletedAt != "" || restored.Active || restored.Revision != 3 {
		t.Fatalf("restore: %#v %v", restored, err)
	}
	if err = RequireEmployee(ctx, db, anna.ID); !errors.Is(err, ErrEmployeeChoice) {
		t.Fatalf("restored employee became active automatically: %v", err)
	}
	restored, err = SaveEmployee(ctx, db, anna.ID, anna.Name, "", true, restored.Revision)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = DeleteEmployee(ctx, db, bert.ID, bert.Revision); err != nil {
		t.Fatalf("delete after restoring another active employee: %v", err)
	}
	var history int
	if err = db.QueryRow("SELECT count(*) FROM history_events").Scan(&history); err != nil || history != 2 {
		t.Fatalf("history changed: %d %v", history, err)
	}
}

func TestEmployeeSeasonAdjustmentTotals(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	anna, err := SaveEmployee(ctx, db, 0, "Anna Saisonkorrektur", "", true, 0, 5)
	if err != nil {
		t.Fatal(err)
	}
	bert, err := SaveEmployee(ctx, db, 0, "Bert Saisonkorrektur", "", true, 0)
	if err != nil {
		t.Fatal(err)
	}
	employeeActivityEvent(t, db, 1, anna.ID, "storage", "2026-11-01T12:00:00Z", "recorded")
	employeeActivityEvent(t, db, 2, anna.ID, "wheel_change", "2026-09-15T12:00:00Z", "recorded")
	employeeActivityEvent(t, db, 3, bert.ID, "storage", "2026-11-02T12:00:00Z", "recorded")

	now, _ := time.Parse(time.RFC3339, "2026-11-20T12:00:00Z")
	season := models.CurrentSeason(now)
	if err = UpsertEmployeeSeasonAdjustment(ctx, db, anna.ID, season.Key, 3); err != nil {
		t.Fatal(err)
	}
	adjustments, err := LoadEmployeeSeasonAdjustments(ctx, db, season.Key)
	if err != nil || adjustments[anna.ID] != 3 {
		t.Fatalf("load adjustments: %#v %v", adjustments, err)
	}
	if err = UpsertEmployeeSeasonAdjustment(ctx, db, anna.ID, season.Key, 9007199254740992); !errors.Is(err, ErrEmployeeAdjustment) {
		t.Fatalf("unsafe adjustment accepted: %v", err)
	}
	if err = UpsertEmployeeSeasonAdjustment(ctx, db, anna.ID, "", 1); !errors.Is(err, ErrEmployeeSeason) {
		t.Fatalf("empty season key accepted: %v", err)
	}

	allTime, err := EmployeeActivityStats(ctx, db, time.Time{}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	allAnna := employeeActivityByID(allTime)[anna.ID]
	if allAnna.RecordedTotal != 2 || allAnna.Adjustment != 5 || allAnna.SeasonAdjustment != 0 || allAnna.Total != 7 {
		t.Fatalf("all-time must keep all-time adjustment only: %#v", allAnna)
	}
	if allTime.Total != 8 {
		t.Fatalf("all-time report total: %#v", allTime)
	}

	seasonReport, err := EmployeeActivityStats(ctx, db, season.Start, now.Add(time.Nanosecond), season.Key)
	if err != nil {
		t.Fatal(err)
	}
	seasonAnna := employeeActivityByID(seasonReport)[anna.ID]
	if seasonAnna.RecordedTotal != 1 || seasonAnna.Adjustment != 0 || seasonAnna.SeasonAdjustment != 3 || seasonAnna.Total != 4 {
		t.Fatalf("season adjustment total: %#v", seasonAnna)
	}
	seasonBert := employeeActivityByID(seasonReport)[bert.ID]
	if seasonBert.RecordedTotal != 1 || seasonBert.SeasonAdjustment != 0 || seasonBert.Total != 1 {
		t.Fatalf("unadjusted season employee: %#v", seasonBert)
	}
	if seasonReport.Total != 5 {
		t.Fatalf("season report total: %#v", seasonReport)
	}

	withoutKey, err := EmployeeActivityStats(ctx, db, season.Start, now.Add(time.Nanosecond))
	if err != nil {
		t.Fatal(err)
	}
	if got := employeeActivityByID(withoutKey)[anna.ID]; got.SeasonAdjustment != 0 || got.Total != 1 {
		t.Fatalf("adjustment applied without season key: %#v", got)
	}
}
