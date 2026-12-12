// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"

	"github.com/karst3nl/reifenapp-2/migrations"
)

func TestRelocateStorageToFreePlace(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	employee, err := SaveEmployee(ctx, db, 0, "Umlagerer Fiktiv", "", true, 0)
	if err != nil {
		t.Fatal(err)
	}
	claimID, err := CreateStorage(ctx, db, storageExample())
	if err != nil {
		t.Fatal(err)
	}

	result, err := RelocateStorage(ctx, db, claimID, "C1.2", "C1", 3, employee.ID)
	if err != nil {
		t.Fatal(err)
	}
	if result.FromPlace != "C1.2" || result.ToPlace != "C1.3" || result.DoubleBooked || result.TargetStatus != "free" {
		t.Fatalf("result: %+v", result)
	}
	assertStockPlace(t, db, claimID, "C1.3")
	var active int
	if err = db.QueryRow("SELECT count(*) FROM storage_claims WHERE place_id='C1.2' AND status='active'").Scan(&active); err != nil || active != 0 {
		t.Fatalf("old place active=%d err=%v", active, err)
	}
	var eventPlace, fromPlace, toPlace string
	var eventEmployee int64
	if err = db.QueryRow(`SELECT place,employee_id,json_extract(payload,'$.relocation.from_place'),json_extract(payload,'$.relocation.to_place')
		FROM history_events WHERE claim_id=? AND operation='relocation'`, claimID).Scan(&eventPlace, &eventEmployee, &fromPlace, &toPlace); err != nil {
		t.Fatal(err)
	}
	if eventPlace != "C1.3" || eventEmployee != employee.ID || fromPlace != "C1.2" || toPlace != "C1.3" {
		t.Fatalf("relocation event place=%q employee=%d from=%q to=%q", eventPlace, eventEmployee, fromPlace, toPlace)
	}
}

func TestRelocateStorageCreatesDoubleBooking(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	employee, err := SaveEmployee(ctx, db, 0, "Doppel Fiktiv", "", true, 0)
	if err != nil {
		t.Fatal(err)
	}
	firstID, err := CreateStorage(ctx, db, storageExample())
	if err != nil {
		t.Fatal(err)
	}
	second := storageExample()
	second.Number = 3
	second.Plate = "MZ-DB 123"
	secondID, err := CreateStorage(ctx, db, second)
	if err != nil {
		t.Fatal(err)
	}

	result, err := RelocateStorage(ctx, db, firstID, "C1.2", "C1", 3, employee.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !result.DoubleBooked || result.TargetStatus != "occupied" || result.ToPlace != "C1.3" {
		t.Fatalf("double booking result: %+v", result)
	}
	var active int
	if err = db.QueryRow("SELECT count(*) FROM storage_claims WHERE place_id='C1.3' AND status='active'").Scan(&active); err != nil || active != 2 {
		t.Fatalf("active claims at target=%d err=%v", active, err)
	}
	assertStockPlace(t, db, firstID, "C1.3")
	assertStockPlace(t, db, secondID, "C1.3")

	capacity, err := StorageCapacity(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if capacity.Total != 640 || capacity.Occupied != 2 || capacity.Reserved != 0 || capacity.Free != 639 {
		t.Fatalf("capacity after double booking: %+v", capacity)
	}
	target, err := RelocationTargetContext(ctx, db, "C1", 3)
	if err != nil {
		t.Fatal(err)
	}
	if target.Status != "occupied" || len(target.Claims) != 2 || target.Message == "" {
		t.Fatalf("target context: %+v", target)
	}
	if checked, err := CheckPlace(ctx, db, "C1", 3, "Fiktiv Neueinlagerung", "MZ-NE 987"); err != nil || checked.Status != "occupied" || checked.Allowed || checked.claimID != 0 {
		t.Fatalf("check place accepted double booking: %+v %v", checked, err)
	}
	if _, err = WheelChangeContext(ctx, db, "C1", 3); !errors.Is(err, ErrWheelContextMultiple) {
		t.Fatalf("wheel change context accepted double booking: %v", err)
	}

	// Releasing one of the two records frees only that claim and leaves the
	// other occupant in place for the administrator to inspect.
	if err = ReleaseStorage(ctx, db, "C1", 3, secondID, ""); err != nil {
		t.Fatal(err)
	}
	if err = db.QueryRow("SELECT count(*) FROM storage_claims WHERE place_id='C1.3' AND status='active'").Scan(&active); err != nil || active != 1 {
		t.Fatalf("active claims after release=%d err=%v", active, err)
	}
	assertStockPlace(t, db, firstID, "C1.3")
}

func TestAdminDeleteResolvesDoubleBooking(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	firstID, err := CreateStorage(ctx, db, storageExample())
	if err != nil {
		t.Fatal(err)
	}
	second := storageExample()
	second.Number = 3
	second.Plate = "MZ-DB 124"
	secondID, err := CreateStorage(ctx, db, second)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = RelocateStorage(ctx, db, firstID, "C1.2", "C1", 3, 0); err != nil {
		t.Fatal(err)
	}
	record, err := GetStockRecord(ctx, db, firstID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = DeleteStockRecord(ctx, db, firstID, record.Revision, "Doppelbelegung aufgelöst"); err != nil {
		t.Fatal(err)
	}
	var active int
	if err = db.QueryRow("SELECT count(*) FROM storage_claims WHERE place_id='C1.3' AND status='active'").Scan(&active); err != nil || active != 1 {
		t.Fatalf("active claims after admin deletion=%d err=%v", active, err)
	}
	assertStockPlace(t, db, secondID, "C1.3")
	if _, err = GetPlaceContext(ctx, db, "C1", 3); err != nil {
		t.Fatal(err)
	}
}

func TestRelocateStorageIntoReservedPlace(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	claimID, err := CreateStorage(ctx, db, storageExample())
	if err != nil {
		t.Fatal(err)
	}
	reservation := reservationInput()
	reservation.Number = 4
	if _, err = CreateReservation(ctx, db, reservation); err != nil {
		t.Fatal(err)
	}
	result, err := RelocateStorage(ctx, db, claimID, "C1.2", "C1", 4, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !result.DoubleBooked || result.ToPlace != "C1.4" {
		t.Fatalf("reserved target result: %+v", result)
	}
	var active int
	if err = db.QueryRow("SELECT count(*) FROM storage_claims WHERE place_id='C1.4' AND status='active'").Scan(&active); err != nil || active != 2 {
		t.Fatalf("active claims at reserved target=%d err=%v", active, err)
	}
}

func TestRelocateStorageRejectsInvalidStaleAndDisabledTargets(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	claimID, err := CreateStorage(ctx, db, storageExample())
	if err != nil {
		t.Fatal(err)
	}
	if _, err = RelocateStorage(ctx, db, claimID, "C1.2", "C1", 2, 0); !errors.Is(err, ErrRelocationInput) {
		t.Fatalf("same target accepted: %v", err)
	}
	if _, err = RelocateStorage(ctx, db, claimID, "C1.3", "C1", 4, 0); !errors.Is(err, ErrRelocationChanged) {
		t.Fatalf("stale source accepted: %v", err)
	}
	if _, err = db.Exec("UPDATE storage_places SET enabled=0 WHERE id='C1.5'"); err != nil {
		t.Fatal(err)
	}
	if _, err = RelocateStorage(ctx, db, claimID, "C1.2", "C1", 5, 0); !errors.Is(err, ErrRelocationTarget) {
		t.Fatalf("disabled target accepted: %v", err)
	}
	if _, err = RelocateStorage(ctx, db, claimID, "C1.2", "C9", 1, 0); !errors.Is(err, ErrRelocationTarget) {
		t.Fatalf("unknown target accepted: %v", err)
	}
	assertStockPlace(t, db, claimID, "C1.2")
}

func TestHistoricalRelocationStaysReadable(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	claimID, err := CreateStorage(ctx, db, storageExample())
	if err != nil {
		t.Fatal(err)
	}
	// Legacy relocations exist only as immutable history rows after the admin
	// workflow was removed. They must remain visible in search and history.
	if _, err = db.Exec(`INSERT INTO history_events(claim_id,operation,occurred_at,place,name,plate,car,payload,source)
		VALUES(?,'relocation','2026-01-01T00:00:00Z','C1.3','Fiktiv Neueinlagerung','MZ-NE 987','VW Golf',
		'{"relocation":{"from_place":"C1.2","to_place":"C1.3"}}','recorded')`, claimID); err != nil {
		t.Fatal(err)
	}

	history, err := BrowseHistory(ctx, db, HistoryFilter{Operation: "relocation", Page: 1, PageSize: 20})
	if err != nil || history.Total != 1 || history.Operations["relocation"] != 1 {
		t.Fatalf("history=%+v err=%v", history, err)
	}
	page, err := SearchPage(ctx, db, "C1.3", "")
	if err != nil || len(page.Items) != 1 {
		t.Fatalf("search=%+v err=%v", page, err)
	}
	item := page.Items[0]
	if item.Operation != "relocation" || item.Place != "C1.3" || item.Details.Relocation == nil ||
		item.Details.Relocation.FromPlace != "C1.2" || item.Details.Relocation.ToPlace != "C1.3" {
		t.Fatalf("relocation event=%+v", item)
	}

	var place string
	if err = db.QueryRow("SELECT place_id FROM storage_claims WHERE id=?", claimID).Scan(&place); err != nil || place != "C1.2" {
		t.Fatalf("historical event changed live stock: %q %v", place, err)
	}
}

func TestRelocationMigrationPreservesCSVArchive(t *testing.T) {
	path := filepath.Join(t.TempDir(), "schema15.sqlite")
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec("CREATE TABLE schema_migrations(version INTEGER PRIMARY KEY)"); err != nil {
		t.Fatal(err)
	}
	files := []string{"001_initial.sql", "002_storage_details.sql", "003_storage_operation.sql", "004_storage_releases.sql", "005_history_events.sql", "006_pdf_layouts.sql", "007_admin_account.sql", "008_storage_areas.sql", "009_csv_history.sql", "010_inactivity.sql", "011_label_printing.sql", "012_accessory_options.sql", "013_vehicle_brands.sql", "014_history_order_index.sql", "015_software_update_settings.sql"}
	for i, name := range files {
		script, readErr := migrations.Files.ReadFile(name)
		if readErr != nil {
			t.Fatal(readErr)
		}
		if _, err = db.Exec(string(script)); err != nil {
			t.Fatalf("migration %s: %v", name, err)
		}
		if _, err = db.Exec("INSERT INTO schema_migrations VALUES(?)", i+1); err != nil {
			t.Fatal(err)
		}
	}
	if _, err = db.Exec(`INSERT INTO csv_import_batches
		(id,file_sha256,filename,imported_at,encoding,delimiter,headers,row_count,imported_count,duplicate_count,warning_count,raw_csv)
		VALUES(1,'fictional-hash','fiktiv.csv','2026-01-01T00:00:00Z','UTF-8',',','[]',1,1,0,0,'line')`); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(`INSERT INTO history_events(claim_id,operation,occurred_at,place,name,plate,car,payload,source,import_key)
		VALUES(NULL,'imported','2026-01-01T00:00:00Z','C1.1','Fiktiv','MZ-FT 123','Testwagen','{}','csv','fictional-key')`); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(`INSERT INTO csv_import_rows(batch_id,event_id,line_number,original_values,warnings)
		VALUES(1,1,1,'{}','[]')`); err != nil {
		t.Fatal(err)
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}

	db, err = OpenWithMigration(path, true)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var preserved int
	if err = db.QueryRow(`SELECT count(*) FROM csv_import_rows r
		JOIN history_events h ON h.id=r.event_id
		WHERE h.operation='imported' AND h.import_key='fictional-key'`).Scan(&preserved); err != nil || preserved != 1 {
		t.Fatalf("preserved CSV rows=%d err=%v", preserved, err)
	}
	rows, err := db.Query("PRAGMA foreign_key_check")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	if rows.Next() {
		t.Fatal("foreign-key violation after relocation migration")
	}
}
