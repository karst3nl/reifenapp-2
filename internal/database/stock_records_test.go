// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
)

func allAccessoryAnswers() map[string]bool {
	return map[string]bool{"hubcaps": true, "bolts": true, "lock": true}
}

func TestListStockRecordsNaturalPlaceOrder(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	for _, number := range []int{10, 2, 1} {
		input := storageExample()
		input.Area, input.Number = "OL", number
		input.Name = fmt.Sprintf("Natursortierung %d", number)
		input.Plate = fmt.Sprintf("MZ-NS %d", number)
		if _, err := CreateStorage(ctx, db, input); err != nil {
			t.Fatal(err)
		}
	}
	records, err := ListStockRecords(ctx, db)
	if err != nil || len(records) != 3 {
		t.Fatalf("records: %+v %v", records, err)
	}
	want := []string{"OL.1", "OL.2", "OL.10"}
	for i, record := range records {
		if record.Place != want[i] {
			t.Fatalf("order %d: got %q want %q (%+v)", i, record.Place, want[i], records)
		}
	}
}

func TestUpdateStockRecordValidatesAndAudits(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	claimID, err := CreateStorage(ctx, db, storageExample())
	if err != nil {
		t.Fatal(err)
	}
	before, err := GetStockRecord(ctx, db, claimID)
	if err != nil || before.Revision != 1 || before.Kind != "occupancy" {
		t.Fatalf("before: %+v %v", before, err)
	}
	var historyBefore int
	if err = db.QueryRow("SELECT count(*) FROM history_events").Scan(&historyBefore); err != nil {
		t.Fatal(err)
	}
	input := before.Input
	input.Name = "Admin Korrektur"
	input.FrontDepth = "5.5"
	input.Notes = "Korrigierter Hinweis"
	updated, err := UpdateStockRecord(ctx, db, claimID, before.Revision, input, allAccessoryAnswers())
	if err != nil || updated.Revision != 2 || updated.Input.Name != input.Name {
		t.Fatalf("update: %+v %v", updated, err)
	}
	var name, depth string
	if err = db.QueryRow(`SELECT c.name,d.front_depth FROM storage_claims s
	 JOIN tire_sets t ON t.id=s.tire_set_id JOIN vehicles v ON v.id=t.vehicle_id JOIN customers c ON c.id=v.customer_id
	 JOIN storage_details d ON d.claim_id=s.id WHERE s.id=?`, claimID).Scan(&name, &depth); err != nil {
		t.Fatal(err)
	}
	if name != input.Name || depth != "5.5" {
		t.Fatalf("stored values: %q %q", name, depth)
	}
	corrections, err := ListStockCorrections(ctx, db)
	if err != nil || len(corrections) != 1 || !strings.Contains(corrections[0].Summary, "Kunde") || !strings.Contains(corrections[0].Summary, "Profiltiefen") {
		t.Fatalf("corrections: %+v %v", corrections, err)
	}
	var beforeJSON, afterJSON string
	if err = db.QueryRow("SELECT before_json,after_json FROM admin_stock_corrections").Scan(&beforeJSON, &afterJSON); err != nil {
		t.Fatal(err)
	}
	var auditBefore, auditAfter StockRecord
	if json.Unmarshal([]byte(beforeJSON), &auditBefore) != nil || json.Unmarshal([]byte(afterJSON), &auditAfter) != nil || auditBefore.Input.Name == auditAfter.Input.Name {
		t.Fatal("audit snapshots are incomplete")
	}
	if _, err = UpdateStockRecord(ctx, db, claimID, before.Revision, input, allAccessoryAnswers()); !errors.Is(err, ErrStockRecordChanged) {
		t.Fatalf("stale revision accepted: %v", err)
	}
	if _, err = UpdateStockRecord(ctx, db, claimID, updated.Revision, updated.Input, allAccessoryAnswers()); !errors.Is(err, ErrStockRecordUnchanged) {
		t.Fatalf("unchanged update accepted: %v", err)
	}
	var historyAfter int
	if err = db.QueryRow("SELECT count(*) FROM history_events").Scan(&historyAfter); err != nil || historyAfter != historyBefore {
		t.Fatalf("history changed: %d -> %d", historyBefore, historyAfter)
	}
}

func TestUpdateStockRecordNormalizesLegacyDepth(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	claimID, err := CreateStorage(ctx, db, storageExample())
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec("UPDATE storage_details SET front_depth='7',rear_depth='5' WHERE claim_id=?", claimID); err != nil {
		t.Fatal(err)
	}
	before, err := GetStockRecord(ctx, db, claimID)
	if err != nil || before.Input.FrontDepth != "7" || before.Input.RearDepth != "5" {
		t.Fatalf("legacy depth setup: %+v %v", before.Input, err)
	}
	input := before.Input
	input.Name = "Korrektur mit Altbestands-Profil"
	updated, err := UpdateStockRecord(ctx, db, claimID, before.Revision, input, allAccessoryAnswers())
	if err != nil {
		t.Fatal(err)
	}
	if updated.Input.FrontDepth != "7.0" || updated.Input.RearDepth != "5.0" {
		t.Fatalf("depth not normalized: %+v", updated.Input)
	}
	var front, rear string
	if err = db.QueryRow("SELECT front_depth,rear_depth FROM storage_details WHERE claim_id=?", claimID).Scan(&front, &rear); err != nil || front != "7.0" || rear != "5.0" {
		t.Fatalf("stored depth: %q %q %v", front, rear, err)
	}
}

func TestUpdateStockRecordKeepsUnchangedLegacyValues(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	claimID, err := CreateStorage(ctx, db, storageExample())
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(`UPDATE vehicles SET plate='SLS-HB229' WHERE id=(SELECT t.vehicle_id FROM storage_claims s JOIN tire_sets t ON t.id=s.tire_set_id WHERE s.id=?)`, claimID); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec("UPDATE storage_details SET rim_type='lose Reifen' WHERE claim_id=?", claimID); err != nil {
		t.Fatal(err)
	}
	before, err := GetStockRecord(ctx, db, claimID)
	if err != nil {
		t.Fatal(err)
	}
	input := before.Input
	input.Name = "Altbestand korrigiert"
	updated, err := UpdateStockRecord(ctx, db, claimID, before.Revision, input, allAccessoryAnswers())
	if err != nil {
		t.Fatalf("unchanged legacy values rejected: %v", err)
	}
	if updated.Input.Name != input.Name || updated.Input.Plate != "SLS-HB229" || updated.Input.RimType != "lose Reifen" {
		t.Fatalf("legacy values lost: %+v", updated.Input)
	}
	invalid := updated.Input
	invalid.Name = "Ungültiges Kennzeichen"
	invalid.Plate = "ungültig"
	var validation *StockValidationError
	if _, err = UpdateStockRecord(ctx, db, claimID, updated.Revision, invalid, allAccessoryAnswers()); !errors.As(err, &validation) || validation.Fields["plate"] == "" {
		t.Fatalf("changed invalid plate accepted: %v", err)
	}
}

func TestUpdateStockRecordValidationAndReservation(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	claimID, err := CreateReservation(ctx, db, reservationInput())
	if err != nil {
		t.Fatal(err)
	}
	record, err := GetStockRecord(ctx, db, claimID)
	if err != nil || record.Kind != "reservation" {
		t.Fatalf("reservation: %+v %v", record, err)
	}
	input := record.Input
	input.Name = "Reservierung korrigiert"
	input.Plate = "MZ-RK 123"
	updated, err := UpdateStockRecord(ctx, db, claimID, record.Revision, input, nil)
	if err != nil || updated.Input.Name != input.Name || updated.Revision != 2 {
		t.Fatalf("reservation update: %+v %v", updated, err)
	}
	input.Plate = "ungültig"
	var validation *StockValidationError
	if _, err = UpdateStockRecord(ctx, db, claimID, updated.Revision, input, nil); !errors.As(err, &validation) || validation.Fields["plate"] == "" {
		t.Fatalf("invalid reservation accepted: %v", err)
	}
}

func TestUpdateStockRecordRecreatesMissingDetails(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	claimID, err := CreateStorage(ctx, db, storageExample())
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec("DELETE FROM storage_details WHERE claim_id=?", claimID); err != nil {
		t.Fatal(err)
	}
	record, err := GetStockRecord(ctx, db, claimID)
	if err != nil {
		t.Fatal(err)
	}
	input := storageExample()
	input.Notes = "Vervollständigt"
	if _, err = UpdateStockRecord(ctx, db, claimID, record.Revision, input, allAccessoryAnswers()); err != nil {
		t.Fatal(err)
	}
	var notes string
	if err = db.QueryRow("SELECT notes FROM storage_details WHERE claim_id=?", claimID).Scan(&notes); err != nil || notes != input.Notes {
		t.Fatalf("details not recreated: %q %v", notes, err)
	}
}
