// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestDeleteStockRecordOccupancyFreesPlaceAndKeepsHistory(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	claimID, err := CreateStorage(ctx, db, storageExample())
	if err != nil {
		t.Fatal(err)
	}
	record, err := GetStockRecord(ctx, db, claimID)
	if err != nil {
		t.Fatal(err)
	}
	var historyBefore, detailsBefore int
	if err = db.QueryRow("SELECT count(*) FROM history_events").Scan(&historyBefore); err != nil {
		t.Fatal(err)
	}
	if err = db.QueryRow("SELECT count(*) FROM storage_details WHERE claim_id=?", claimID).Scan(&detailsBefore); err != nil {
		t.Fatal(err)
	}
	deleted, err := DeleteStockRecord(ctx, db, claimID, record.Revision, "Fiktiv: Fahrzeug abgeholt")
	if err != nil {
		t.Fatal(err)
	}
	if deleted.ClaimID != claimID || deleted.Place != record.Place || deleted.Input.Name != record.Input.Name {
		t.Fatalf("deleted snapshot: %+v", deleted)
	}
	var status string
	if err = db.QueryRow("SELECT status FROM storage_claims WHERE id=?", claimID).Scan(&status); err != nil || status != "released" {
		t.Fatalf("status: %q %v", status, err)
	}
	if _, err = GetStockRecord(ctx, db, claimID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("deleted record still active: %v", err)
	}
	var historyAfter, detailsAfter int
	if err = db.QueryRow("SELECT count(*) FROM history_events").Scan(&historyAfter); err != nil || historyAfter != historyBefore {
		t.Fatalf("history changed: %d -> %d %v", historyBefore, historyAfter, err)
	}
	if err = db.QueryRow("SELECT count(*) FROM storage_details WHERE claim_id=?", claimID).Scan(&detailsAfter); err != nil || detailsAfter != detailsBefore {
		t.Fatalf("details changed: %d -> %d %v", detailsBefore, detailsAfter, err)
	}
	// The same place can be claimed again because the place was freed.
	if _, err = CreateStorage(ctx, db, storageExample()); err != nil {
		t.Fatalf("place not free after deletion: %v", err)
	}
	var reason, snapshot string
	if err = db.QueryRow("SELECT reason,snapshot_json FROM admin_stock_deletions WHERE claim_id=?", claimID).Scan(&reason, &snapshot); err != nil {
		t.Fatal(err)
	}
	if reason != "Fiktiv: Fahrzeug abgeholt" {
		t.Fatalf("reason: %q", reason)
	}
	var audited StockRecord
	if err = json.Unmarshal([]byte(snapshot), &audited); err != nil {
		t.Fatal(err)
	}
	if audited.ClaimID != claimID || audited.Input.Name != record.Input.Name || audited.Input.Plate != record.Input.Plate ||
		audited.Input.FrontDepth != record.Input.FrontDepth || audited.Input.Notes != record.Input.Notes {
		t.Fatalf("incomplete audit snapshot: %+v", audited)
	}
	deletions, err := ListStockDeletions(ctx, db)
	if err != nil || len(deletions) != 1 {
		t.Fatalf("deletions: %+v %v", deletions, err)
	}
	if deletions[0].Place != record.Place || deletions[0].Name != record.Input.Name ||
		deletions[0].Plate != record.Input.Plate || deletions[0].Reason != reason || deletions[0].Deleted == "" {
		t.Fatalf("deletion list entry: %+v", deletions[0])
	}
}

func TestDeleteStockRecordReservationIsCancelled(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	claimID, err := CreateReservation(ctx, db, reservationInput())
	if err != nil {
		t.Fatal(err)
	}
	record, err := GetStockRecord(ctx, db, claimID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = DeleteStockRecord(ctx, db, claimID, record.Revision, ""); err != nil {
		t.Fatal(err)
	}
	var status string
	if err = db.QueryRow("SELECT status FROM storage_claims WHERE id=?", claimID).Scan(&status); err != nil || status != "cancelled" {
		t.Fatalf("status: %q %v", status, err)
	}
	if records, err := ListStockRecords(ctx, db); err != nil || len(records) != 0 {
		t.Fatalf("active stock after reservation deletion: %+v %v", records, err)
	}
	// The place is free again for a new reservation.
	if _, err = CreateReservation(ctx, db, reservationInput()); err != nil {
		t.Fatalf("place not free after reservation deletion: %v", err)
	}
}

func TestDeleteStockRecordRejectsStaleAndMissingClaims(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	claimID, err := CreateStorage(ctx, db, storageExample())
	if err != nil {
		t.Fatal(err)
	}
	record, err := GetStockRecord(ctx, db, claimID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = DeleteStockRecord(ctx, db, claimID, record.Revision+1, ""); !errors.Is(err, ErrStockRecordChanged) {
		t.Fatalf("stale revision accepted: %v", err)
	}
	if _, err = DeleteStockRecord(ctx, db, claimID, record.Revision, ""); err != nil {
		t.Fatal(err)
	}
	if _, err = DeleteStockRecord(ctx, db, claimID, record.Revision, ""); !errors.Is(err, ErrStockRecordNotFound) {
		t.Fatalf("already deleted record: %v", err)
	}
	if _, err = DeleteStockRecord(ctx, db, claimID+1000, 1, ""); !errors.Is(err, ErrStockRecordNotFound) {
		t.Fatalf("unknown record: %v", err)
	}
	var count int
	if err = db.QueryRow("SELECT count(*) FROM admin_stock_deletions").Scan(&count); err != nil || count != 1 {
		t.Fatalf("audit entries: %d %v", count, err)
	}
}

func TestDeleteStockRecordValidatesReasonLength(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	claimID, err := CreateStorage(ctx, db, storageExample())
	if err != nil {
		t.Fatal(err)
	}
	record, err := GetStockRecord(ctx, db, claimID)
	if err != nil {
		t.Fatal(err)
	}
	var validation *StockValidationError
	if _, err = DeleteStockRecord(ctx, db, claimID, record.Revision, strings.Repeat("x", 501)); !errors.As(err, &validation) || validation.Fields["reason"] == "" {
		t.Fatalf("oversized reason accepted: %v", err)
	}
	if _, err = GetStockRecord(ctx, db, claimID); err != nil {
		t.Fatalf("record must stay active after validation error: %v", err)
	}
	var count int
	if err = db.QueryRow("SELECT count(*) FROM admin_stock_deletions").Scan(&count); err != nil || count != 0 {
		t.Fatalf("audit entries after validation error: %d %v", count, err)
	}
}
