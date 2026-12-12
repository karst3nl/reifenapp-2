// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"time"
)

func seasonClaim(t *testing.T, db *sql.DB, number int, kind, operation, stamp, source, status string) int64 {
	t.Helper()
	return seasonClaimPlate(t, db, number, kind, operation, stamp, source, status, fmt.Sprint("MZ-ST ", number))
}
func seasonClaimPlate(t *testing.T, db *sql.DB, number int, kind, operation, stamp, source, status, plate string) int64 {
	t.Helper()
	insert := func(query string, args ...any) int64 {
		r, err := db.Exec(query, args...)
		if err != nil {
			t.Fatal(err)
		}
		id, err := r.LastInsertId()
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	customer := insert("INSERT INTO customers(name) VALUES('Saisontest (fiktiv)')")
	vehicle := insert("INSERT INTO vehicles(customer_id,plate,car) VALUES(?,?,'Fiktives Fahrzeug')", customer, plate)
	tire := insert("INSERT INTO tire_sets(vehicle_id) VALUES(?)", vehicle)
	claimKind := "occupancy"
	if operation == "reservation" {
		claimKind = "reservation"
	}
	place := fmt.Sprintf("C1.%d", number)
	claim := insert("INSERT INTO storage_claims(place_id,tire_set_id,kind,status,updated_at) VALUES(?,?,?,?,?)", place, tire, claimKind, status, stamp)
	values := map[string]string{"tire_type": kind}
	if kind == "missing" {
		values = map[string]string{}
	}
	payload, _ := json.Marshal(values)
	insert("INSERT INTO history_events(claim_id,operation,occurred_at,place,name,plate,car,payload,source) VALUES(?,?,?,?,?,?,?,?,?)", claim, operation, stamp, place, "Saisontest (fiktiv)", plate, "Fiktives Fahrzeug", string(payload), source)
	return claim
}
func seasonCSVEvent(t *testing.T, db *sql.DB, claim int64, operation, place, name, plate, stamp, key string) {
	t.Helper()
	var claimRef any
	if claim > 0 {
		claimRef = claim
	}
	if _, err := db.Exec("INSERT INTO history_events(claim_id,operation,occurred_at,place,name,plate,car,payload,source,import_key) VALUES(?,?,?,?,?,?,'Fiktives Fahrzeug','{\"tire_type\":\"Sommer\"}','csv',?)", claimRef, operation, stamp, place, name, plate, key); err != nil {
		t.Fatal(err)
	}
}
func TestWinterSeasonProgressClassifiesCurrentStock(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	now, _ := time.Parse(time.RFC3339, "2026-11-20T12:00:00Z")
	done := seasonClaim(t, db, 1, "Sommer", "wheel_change", "2026-09-30T22:00:00Z", "recorded", "active")
	seasonClaim(t, db, 2, "Winter", "storage", "2026-04-01T12:00:00Z", "recorded", "active")
	seasonClaim(t, db, 3, "Sommer", "wheel_change", "2026-09-30T21:59:59Z", "recorded", "active")
	seasonClaim(t, db, 4, "Sommer", "storage", "2026-11-01T12:00:00Z", "recorded", "active")
	seasonClaim(t, db, 5, "Ganzjahr", "wheel_change", "2026-11-01T12:00:00Z", "recorded", "active")
	seasonClaim(t, db, 6, "Sommer", "wheel_change", "2026-11-21T12:00:00Z", "recorded", "active")
	seasonClaim(t, db, 7, "Sommer", "wheel_change", "2026-11-01T12:00:00Z", "legacy", "active")
	unknown := seasonClaim(t, db, 8, "missing", "storage", "2026-11-01T12:00:00Z", "legacy", "active")
	if _, err := db.Exec("INSERT INTO storage_details(claim_id,tire_type,rim_type,front_size,rear_size,front_depth,rear_depth,accessories,mechanic,notes) VALUES(?,'Winter','Stahl','{}','{}','6.0','6.0','{}','','')", unknown); err != nil {
		t.Fatal(err)
	}
	seasonClaim(t, db, 9, "Sommer", "wheel_change", "2026-11-01T12:00:00Z", "recorded", "released")
	seasonClaim(t, db, 10, "Winter", "reservation", "2026-11-01T12:00:00Z", "recorded", "active")
	seasonClaim(t, db, 11, "Winter", "wheel_change", "2026-11-01T12:00:00Z", "recorded", "active")
	seasonClaim(t, db, 12, "Sommer", "wheel_change", "2026-11-01T12:00:00Z", "recorded", "active")
	progress, err := CurrentSeasonProgress(ctx, db, now)
	if err != nil || progress.Completed != 2 || progress.Open != 2 || progress.Total != 4 || progress.Unknown != 5 || progress.AllSeason != 1 || progress.Active != 10 {
		t.Fatalf("%+v %v", progress, err)
	}
	if progress.Season.Label != "Winter 2026/27" {
		t.Fatal(progress.Season)
	}
	// Completion uses immutable history, not subsequently edited mutable details.
	var count int
	if err = db.QueryRow("SELECT count(*) FROM history_events").Scan(&count); err != nil || count != 12 {
		t.Fatal("read changed history", count, err)
	}
	if _, err = db.Exec("UPDATE storage_claims SET status='released' WHERE id=?", done); err != nil {
		t.Fatal(err)
	}
	progress, err = CurrentSeasonProgress(ctx, db, now)
	if err != nil || progress.Completed != 1 || progress.Total != 3 || progress.Active != 9 {
		t.Fatal(progress, err)
	}
}
func TestSummerSeasonProgressAndEmptyStock(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	now, _ := time.Parse(time.RFC3339, "2026-05-01T12:00:00Z")
	empty, err := CurrentSeasonProgress(ctx, db, now)
	if err != nil || empty.Total != 0 || empty.Active != 0 {
		t.Fatal(empty, err)
	}
	seasonClaim(t, db, 1, "Winter", "wheel_change", "2026-03-31T22:00:00Z", "recorded", "active")
	seasonClaim(t, db, 2, "Sommer", "storage", "2026-02-01T12:00:00Z", "recorded", "active")
	seasonClaim(t, db, 3, "Winter", "wheel_change", "2026-03-31T21:59:59Z", "recorded", "active")
	seasonClaim(t, db, 4, "Winter", "wheel_change", "bad-date", "recorded", "active")
	progress, err := CurrentSeasonProgress(ctx, db, now)
	if err != nil || progress.Completed != 1 || progress.Open != 1 || progress.Total != 2 || progress.Unknown != 2 || progress.Season.Kind != "summer" {
		t.Fatal(progress, err)
	}
}

func TestSeasonCSVDedupCountsOnce(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	now, _ := time.Parse(time.RFC3339, "2026-11-20T12:00:00Z")
	// Recorded wheel change which a repeated CSV export also contains.
	seasonClaimPlate(t, db, 3, "Sommer", "wheel_change", "2026-10-05T10:00:00Z", "recorded", "active", "MZ-RE 9")
	seasonCSVEvent(t, db, 0, "wheel_change", "C1.1", "Kunde Eins (fiktiv)", "MZ-AB 1", "2026-10-05T10:00:00Z", "csv-1")
	// Same vehicle, place and Berlin calendar day -> duplicate export row.
	seasonCSVEvent(t, db, 0, "wheel_change", "C1.1", "Kunde Eins (fiktiv)", "mz ab 1", "2026-10-05T18:00:00Z", "csv-2")
	// Next day is a separate wheel change.
	seasonCSVEvent(t, db, 0, "wheel_change", "C1.1", "Kunde Eins (fiktiv)", "MZ-AB 1", "2026-10-06T10:00:00Z", "csv-3")
	seasonCSVEvent(t, db, 0, "wheel_change", "C1.1", "Kunde Eins (fiktiv)", "MZ-AB 1", "2026-09-30T21:59:00Z", "csv-4")
	seasonCSVEvent(t, db, 0, "wheel_change", "C1.1", "Kunde Eins (fiktiv)", "MZ-AB 1", "2026-11-21T10:00:00Z", "csv-5")
	seasonCSVEvent(t, db, 0, "wheel_change", "C1.1", "Kunde Eins (fiktiv)", "MZ-AB 1", "bad-date", "csv-6")
	// Missing plate falls back to the normalised customer name.
	seasonCSVEvent(t, db, 0, "wheel_change", "C1.2", "Erika  Beispiel (fiktiv)", "", "2026-10-05T09:00:00Z", "csv-7")
	seasonCSVEvent(t, db, 0, "wheel_change", "C1.2", " erika beispiel (fiktiv) ", "", "2026-10-05T20:00:00Z", "csv-8")
	// Existing recorded wheel change with the same key suppresses the CSV row.
	seasonCSVEvent(t, db, 0, "wheel_change", "C1.3", "Saisontest (fiktiv)", "MZ-RE 9", "2026-10-05T15:00:00Z", "csv-9")
	// A CSV wheel change already moved out of stock still counts.
	released := seasonClaimPlate(t, db, 4, "Sommer", "storage", "2026-10-01T10:00:00Z", "recorded", "released", "MZ-XX 4")
	seasonCSVEvent(t, db, released, "wheel_change", "C1.4", "Saisontest (fiktiv)", "MZ-XX 4", "2026-10-07T10:00:00Z", "csv-10")
	progress, err := CurrentSeasonProgress(ctx, db, now)
	if err != nil {
		t.Fatal(err)
	}
	if progress.CSVCompleted != 4 || progress.Completed != 5 || progress.Open != 0 || progress.Total != 5 || progress.Unknown != 0 || progress.Active != 1 {
		t.Fatalf("%+v", progress)
	}
	if progress.Season.Label != "Winter 2026/27" {
		t.Fatal(progress.Season)
	}
}

func TestDeletedCSVStockNoLongerCountsInSeason(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	now, _ := time.Parse(time.RFC3339, "2026-11-20T12:00:00Z")
	claim := seasonClaimPlate(t, db, 1, "Sommer", "storage", "2026-11-01T10:00:00Z", "recorded", "active", "MZ-DEL 1")
	seasonCSVEvent(t, db, claim, "wheel_change", "C1.1", "Saisontest (fiktiv)", "MZ-DEL 1", "2026-11-02T10:00:00Z", "csv-delete-1")
	progress, err := CurrentSeasonProgress(ctx, db, now)
	if err != nil || progress.CSVCompleted != 1 || progress.Completed != 1 {
		t.Fatalf("before deletion: %+v %v", progress, err)
	}
	record, err := GetStockRecord(ctx, db, claim)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = DeleteStockRecord(ctx, db, claim, record.Revision, "Fiktive Korrektur"); err != nil {
		t.Fatal(err)
	}
	progress, err = CurrentSeasonProgress(ctx, db, now)
	if err != nil || progress.CSVCompleted != 0 || progress.Completed != 0 || progress.Unknown != 0 || progress.Active != 0 {
		t.Fatalf("after deletion: %+v %v", progress, err)
	}
}

func TestRestoredCSVStockCountsAgainInSeason(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	now, _ := time.Parse(time.RFC3339, "2026-11-20T12:00:00Z")
	claim := seasonClaimPlate(t, db, 1, "Sommer", "storage", "2026-11-01T10:00:00Z", "recorded", "active", "MZ-RES 1")
	seasonCSVEvent(t, db, claim, "wheel_change", "C1.1", "Saisontest (fiktiv)", "MZ-RES 1", "2026-11-02T10:00:00Z", "csv-restore-1")
	record, err := GetStockRecord(ctx, db, claim)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = DeleteStockRecord(ctx, db, claim, record.Revision, "Fiktive Korrektur"); err != nil {
		t.Fatal(err)
	}
	var deletionID int64
	if err = db.QueryRow("SELECT id FROM admin_stock_deletions WHERE claim_id=?", claim).Scan(&deletionID); err != nil {
		t.Fatal(err)
	}
	progress, err := CurrentSeasonProgress(ctx, db, now)
	if err != nil || progress.CSVCompleted != 0 || progress.Completed != 0 {
		t.Fatalf("after deletion: %+v %v", progress, err)
	}
	if _, err = RestoreStockDeletion(ctx, db, deletionID); err != nil {
		t.Fatal(err)
	}
	progress, err = CurrentSeasonProgress(ctx, db, now)
	if err != nil || progress.CSVCompleted != 1 || progress.Completed != 1 || progress.Unknown != 0 || progress.Active != 1 {
		t.Fatalf("after restore: %+v %v", progress, err)
	}
}

func TestSeasonUnknownCountedCSVStockAndReasons(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	now, _ := time.Parse(time.RFC3339, "2026-11-20T12:00:00Z")
	// Counted CSV wheel change for the active claim: not unknown.
	counted := seasonClaimPlate(t, db, 1, "Sommer", "storage", "2026-11-01T10:00:00Z", "recorded", "active", "MZ-A 1")
	seasonCSVEvent(t, db, counted, "wheel_change", "C1.1", "Saisontest (fiktiv)", "MZ-A 1", "2026-11-02T10:00:00Z", "csv-a")
	// Recorded storage only.
	seasonClaim(t, db, 2, "Sommer", "storage", "2026-11-01T10:00:00Z", "recorded", "active")
	// Missing tire type.
	seasonClaim(t, db, 3, "missing", "storage", "2026-11-01T10:00:00Z", "legacy", "active")
	// Legacy stock without a wheel change.
	seasonClaim(t, db, 4, "Sommer", "storage", "2026-11-01T10:00:00Z", "legacy", "active")
	// Imported CSV stock without a wheel change in the app.
	csvStock := seasonClaim(t, db, 5, "Sommer", "storage", "2026-11-01T10:00:00Z", "recorded", "active")
	seasonCSVEvent(t, db, csvStock, "storage", "C1.5", "Saisontest (fiktiv)", "MZ-ST 5", "2026-11-03T10:00:00Z", "csv-e")
	// Recorded wheel change outside the season and in the future.
	seasonClaim(t, db, 6, "Sommer", "wheel_change", "2026-09-30T21:00:00Z", "recorded", "active")
	seasonClaim(t, db, 7, "Sommer", "wheel_change", "2026-11-21T10:00:00Z", "recorded", "active")
	seasonClaim(t, db, 8, "Winter", "wheel_change", "2026-11-01T10:00:00Z", "recorded", "active")
	seasonClaim(t, db, 9, "Ganzjahr", "storage", "2026-11-01T10:00:00Z", "recorded", "active")
	progress, err := CurrentSeasonProgress(ctx, db, now)
	if err != nil {
		t.Fatal(err)
	}
	if progress.CSVCompleted != 1 || progress.Completed != 1 || progress.Open != 1 || progress.Total != 2 || progress.Unknown != 6 || progress.AllSeason != 1 || progress.Active != 9 {
		t.Fatalf("%+v", progress)
	}
	report, err := SeasonUnknownPage(ctx, db, now, "")
	if err != nil {
		t.Fatal(err)
	}
	if report.Count != 6 || len(report.Items) != 6 || report.HasMore || report.NextCursor != "" {
		t.Fatalf("%+v", report)
	}
	want := map[int64]string{
		2: SeasonUnknownNoWheelChange,
		3: SeasonUnknownTireTypeMissing,
		4: SeasonUnknownLegacyStock,
		5: SeasonUnknownCSVStock,
		6: SeasonUnknownNoWheelChange,
		7: SeasonUnknownNoWheelChange,
	}
	for _, item := range report.Items {
		if want[item.ClaimID] != item.Reason {
			t.Fatalf("claim %d: %+v", item.ClaimID, item)
		}
		if item.ClaimID == counted {
			t.Fatalf("counted CSV claim reported unknown: %+v", item)
		}
	}
	if _, err = SeasonUnknownPage(ctx, db, now, "bad-cursor"); !errors.Is(err, ErrInvalidResultCursor) {
		t.Fatal(err)
	}
}
