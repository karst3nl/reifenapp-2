// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
)

func TestUpdateStockRecordMovesToFreeActivePlace(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	employee, err := SaveEmployee(ctx, db, 0, "Beweger Fiktiv", "", true, 0)
	if err != nil {
		t.Fatal(err)
	}
	claimID, err := CreateStorage(ctx, db, storageExample())
	if err != nil {
		t.Fatal(err)
	}
	before, err := GetStockRecord(ctx, db, claimID)
	if err != nil {
		t.Fatal(err)
	}
	var originalID int64
	var originalPlace, originalPayload string
	if err = db.QueryRow("SELECT id,place,payload FROM history_events WHERE claim_id=? AND operation='storage'", claimID).
		Scan(&originalID, &originalPlace, &originalPayload); err != nil {
		t.Fatal(err)
	}

	input := before.Input
	input.Area = "C1"
	input.Number = 3
	input.EmployeeID = employee.ID
	updated, err := UpdateStockRecord(ctx, db, claimID, before.Revision, input, allAccessoryAnswers())
	if err != nil {
		t.Fatal(err)
	}
	if updated.Place != "C1.3" || updated.Input.Area != "C1" || updated.Input.Number != 3 || updated.Revision != 2 {
		t.Fatalf("updated record: %+v", updated)
	}
	var activeClaims int
	if err = db.QueryRow("SELECT count(*) FROM storage_claims WHERE place_id='C1.2' AND status='active'").Scan(&activeClaims); err != nil || activeClaims != 0 {
		t.Fatalf("old place still active: %d %v", activeClaims, err)
	}
	if err = db.QueryRow("SELECT count(*) FROM storage_claims WHERE place_id='C1.3' AND status='active'").Scan(&activeClaims); err != nil || activeClaims != 1 {
		t.Fatalf("target place not active: %d %v", activeClaims, err)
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

	var unchangedID int64
	var unchangedPlace, unchangedPayload string
	if err = db.QueryRow("SELECT id,place,payload FROM history_events WHERE claim_id=? AND operation='storage'", claimID).
		Scan(&unchangedID, &unchangedPlace, &unchangedPayload); err != nil {
		t.Fatal(err)
	}
	if unchangedID != originalID || unchangedPlace != originalPlace || unchangedPayload != originalPayload {
		t.Fatal("original history event was modified")
	}

	var summary, beforeArea, afterArea, afterPlace string
	var beforeNumber, afterNumber int
	if err = db.QueryRow(`SELECT summary,json_extract(before_json,'$.input.area'),json_extract(before_json,'$.input.number'),
		json_extract(after_json,'$.input.area'),json_extract(after_json,'$.input.number'),json_extract(after_json,'$.place')
		FROM admin_stock_corrections WHERE claim_id=?`, claimID).Scan(&summary, &beforeArea, &beforeNumber, &afterArea, &afterNumber, &afterPlace); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(summary, "Lagerplatz") || beforeArea != "C1" || beforeNumber != 2 || afterArea != "C1" || afterNumber != 3 || afterPlace != "C1.3" {
		t.Fatalf("correction summary=%q before=%s.%d after=%s.%d place=%s", summary, beforeArea, beforeNumber, afterArea, afterNumber, afterPlace)
	}

	page, err := SearchPage(ctx, db, "C1.3", "")
	if err != nil {
		t.Fatal(err)
	}
	var foundActive bool
	for _, item := range page.Items {
		if item.Operation == "relocation" && item.Active && item.Place == "C1.3" {
			foundActive = true
		}
	}
	if !foundActive {
		t.Fatalf("search does not find record at new place: %+v", page.Items)
	}
	oldPage, err := SearchPage(ctx, db, "C1.2", "")
	if err != nil {
		t.Fatal(err)
	}
	var foundOld bool
	for _, item := range oldPage.Items {
		if item.Operation == "storage" && !item.Active && item.Place == "C1.2" {
			foundOld = true
		}
	}
	if !foundOld {
		t.Fatalf("search lost the original history entry: %+v", oldPage.Items)
	}
}

func TestUpdateStockRecordRejectsOccupiedTargetWithoutSwap(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	firstID, err := CreateStorage(ctx, db, storageExample())
	if err != nil {
		t.Fatal(err)
	}
	second := storageExample()
	second.Number = 3
	second.Plate = "MZ-NE 988"
	secondID, err := CreateStorage(ctx, db, second)
	if err != nil {
		t.Fatal(err)
	}
	before, err := GetStockRecord(ctx, db, firstID)
	if err != nil {
		t.Fatal(err)
	}
	input := before.Input
	input.Number = 3
	if _, err = UpdateStockRecord(ctx, db, firstID, before.Revision, input, allAccessoryAnswers()); !errors.Is(err, ErrStockPlaceUnavailable) {
		t.Fatalf("occupied target accepted: %v", err)
	}
	assertStockPlace(t, db, firstID, "C1.2")
	assertStockPlace(t, db, secondID, "C1.3")
	assertNoRelocation(t, db, firstID)
}

func TestUpdateStockRecordRejectsReservedTarget(t *testing.T) {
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
	before, err := GetStockRecord(ctx, db, claimID)
	if err != nil {
		t.Fatal(err)
	}
	input := before.Input
	input.Number = 4
	if _, err = UpdateStockRecord(ctx, db, claimID, before.Revision, input, allAccessoryAnswers()); !errors.Is(err, ErrStockPlaceUnavailable) {
		t.Fatalf("reserved target accepted: %v", err)
	}
	assertStockPlace(t, db, claimID, "C1.2")
	var reservedPlace string
	if err = db.QueryRow("SELECT place_id FROM storage_claims WHERE kind='reservation' AND status='active'").Scan(&reservedPlace); err != nil || reservedPlace != "C1.4" {
		t.Fatalf("reservation moved: %q %v", reservedPlace, err)
	}
	assertNoRelocation(t, db, claimID)
}

func TestUpdateStockRecordRejectsDisabledAndUnknownPlace(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	claimID, err := CreateStorage(ctx, db, storageExample())
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec("UPDATE storage_places SET enabled=0 WHERE id='C1.5'"); err != nil {
		t.Fatal(err)
	}
	before, err := GetStockRecord(ctx, db, claimID)
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		area   string
		number int
	}{{"C1", 5}, {"C9", 1}} {
		input := before.Input
		input.Area = test.area
		input.Number = test.number
		var validation *StockValidationError
		if _, err = UpdateStockRecord(ctx, db, claimID, before.Revision, input, allAccessoryAnswers()); !errors.As(err, &validation) {
			t.Fatalf("place %s.%d accepted: %v", test.area, test.number, err)
		}
		if validation.Fields["area"] == "" || validation.Fields["number"] == "" {
			t.Fatalf("missing field errors for %s.%d: %+v", test.area, test.number, validation.Fields)
		}
	}
	assertStockPlace(t, db, claimID, "C1.2")
	assertNoRelocation(t, db, claimID)
}

func TestUpdateStockRecordRejectsStaleRevisionWhenMoving(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	claimID, err := CreateStorage(ctx, db, storageExample())
	if err != nil {
		t.Fatal(err)
	}
	before, err := GetStockRecord(ctx, db, claimID)
	if err != nil {
		t.Fatal(err)
	}
	input := before.Input
	input.Number = 3
	updated, err := UpdateStockRecord(ctx, db, claimID, before.Revision, input, allAccessoryAnswers())
	if err != nil {
		t.Fatal(err)
	}
	input.Number = 5
	if _, err = UpdateStockRecord(ctx, db, claimID, before.Revision, input, allAccessoryAnswers()); !errors.Is(err, ErrStockRecordChanged) {
		t.Fatalf("stale revision accepted: %v", err)
	}
	assertStockPlace(t, db, claimID, "C1.3")
	if updated.Revision != 2 {
		t.Fatalf("unexpected revision: %d", updated.Revision)
	}
	var relocations int
	if err = db.QueryRow("SELECT count(*) FROM history_events WHERE claim_id=? AND operation='relocation'", claimID).Scan(&relocations); err != nil || relocations != 1 {
		t.Fatalf("relocation count=%d err=%v", relocations, err)
	}
}

func TestUpdateStockRecordMovesReservation(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	employee, err := SaveEmployee(ctx, db, 0, "Reservierung Fiktiv", "", true, 0)
	if err != nil {
		t.Fatal(err)
	}
	claimID, err := CreateReservation(ctx, db, reservationInput())
	if err != nil {
		t.Fatal(err)
	}
	before, err := GetStockRecord(ctx, db, claimID)
	if err != nil {
		t.Fatal(err)
	}
	var originalPayload string
	if err = db.QueryRow("SELECT payload FROM history_events WHERE claim_id=? AND operation='reservation'", claimID).Scan(&originalPayload); err != nil {
		t.Fatal(err)
	}
	input := before.Input
	input.Number = 6
	input.EmployeeID = employee.ID
	updated, err := UpdateStockRecord(ctx, db, claimID, before.Revision, input, nil)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Place != "C1.6" || updated.Kind != "reservation" || updated.Revision != 2 {
		t.Fatalf("reservation update: %+v", updated)
	}
	assertStockPlace(t, db, claimID, "C1.6")
	var place, fromPlace, toPlace string
	var eventEmployee int64
	if err = db.QueryRow(`SELECT place,employee_id,json_extract(payload,'$.relocation.from_place'),json_extract(payload,'$.relocation.to_place')
		FROM history_events WHERE claim_id=? AND operation='relocation'`, claimID).Scan(&place, &eventEmployee, &fromPlace, &toPlace); err != nil {
		t.Fatal(err)
	}
	if place != "C1.6" || eventEmployee != employee.ID || fromPlace != "C1.2" || toPlace != "C1.6" {
		t.Fatalf("reservation relocation place=%q employee=%d from=%q to=%q", place, eventEmployee, fromPlace, toPlace)
	}
	var preservedPayload string
	if err = db.QueryRow("SELECT payload FROM history_events WHERE claim_id=? AND operation='reservation'", claimID).Scan(&preservedPayload); err != nil || preservedPayload != originalPayload {
		t.Fatalf("reservation history changed: %q %v", preservedPayload, err)
	}
	var summary string
	if err = db.QueryRow("SELECT summary FROM admin_stock_corrections WHERE claim_id=?", claimID).Scan(&summary); err != nil || !strings.Contains(summary, "Lagerplatz") {
		t.Fatalf("correction summary=%q err=%v", summary, err)
	}
}

func assertStockPlace(t *testing.T, db *sql.DB, claimID int64, want string) {
	t.Helper()
	var place string
	if err := db.QueryRow("SELECT place_id FROM storage_claims WHERE id=?", claimID).Scan(&place); err != nil {
		t.Fatal(err)
	}
	if place != want {
		t.Fatalf("claim %d place=%q want %q", claimID, place, want)
	}
}

func assertNoRelocation(t *testing.T, db *sql.DB, claimID int64) {
	t.Helper()
	var count int
	if err := db.QueryRow("SELECT count(*) FROM history_events WHERE claim_id=? AND operation='relocation'", claimID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("unexpected relocation history entries: %d", count)
	}
}
