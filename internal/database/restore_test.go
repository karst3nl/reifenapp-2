// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"errors"
	"testing"
)

func TestRestoreStockDeletionOccupancy(t *testing.T) {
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
	if _, err = DeleteStockRecord(ctx, db, claimID, record.Revision, "Fiktiv: versehentlich gelöscht"); err != nil {
		t.Fatal(err)
	}
	var deletionID int64
	var snapshotBefore string
	if err = db.QueryRow("SELECT id,snapshot_json FROM admin_stock_deletions WHERE claim_id=?", claimID).Scan(&deletionID, &snapshotBefore); err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreStockDeletion(ctx, db, deletionID)
	if err != nil {
		t.Fatal(err)
	}
	if restored.ClaimID != claimID || restored.Place != record.Place || restored.Input.Name != record.Input.Name ||
		restored.Input.Plate != record.Input.Plate || restored.Input.FrontDepth != record.Input.FrontDepth {
		t.Fatalf("restored record: %+v", restored)
	}
	var status string
	var revision int
	if err = db.QueryRow("SELECT status,revision FROM storage_claims WHERE id=?", claimID).Scan(&status, &revision); err != nil {
		t.Fatal(err)
	}
	if status != "active" || revision != record.Revision+1 {
		t.Fatalf("claim after restore: status=%q revision=%d", status, revision)
	}
	active, err := ListStockRecords(ctx, db)
	if err != nil || len(active) != 1 || active[0].ClaimID != claimID {
		t.Fatalf("active stock after restore: %+v %v", active, err)
	}
	var restoredAt string
	var restoredBy int64
	if err = db.QueryRow("SELECT COALESCE(restored_at,''),COALESCE(restored_by_admin_account_id,0) FROM admin_stock_deletions WHERE id=?", deletionID).
		Scan(&restoredAt, &restoredBy); err != nil {
		t.Fatal(err)
	}
	if restoredAt == "" || restoredBy != 1 {
		t.Fatalf("audit marker: %q %d", restoredAt, restoredBy)
	}
	var historyAfter, detailsAfter int
	if err = db.QueryRow("SELECT count(*) FROM history_events").Scan(&historyAfter); err != nil || historyAfter != historyBefore {
		t.Fatalf("history changed: %d -> %d %v", historyBefore, historyAfter, err)
	}
	if err = db.QueryRow("SELECT count(*) FROM storage_details WHERE claim_id=?", claimID).Scan(&detailsAfter); err != nil || detailsAfter != detailsBefore {
		t.Fatalf("details changed: %d -> %d %v", detailsBefore, detailsAfter, err)
	}
	var snapshotAfter string
	if err = db.QueryRow("SELECT snapshot_json FROM admin_stock_deletions WHERE id=?", deletionID).Scan(&snapshotAfter); err != nil {
		t.Fatal(err)
	}
	if snapshotAfter != snapshotBefore {
		t.Fatal("audit snapshot changed")
	}
	// The restored claim occupies its place again.
	if _, err = CreateStorage(ctx, db, storageExample()); err == nil {
		t.Fatal("place was not occupied after restore")
	}
	deletions, err := ListStockDeletions(ctx, db)
	if err != nil || len(deletions) != 1 {
		t.Fatalf("deletions: %+v %v", deletions, err)
	}
	if deletions[0].Restorable || deletions[0].Restored == "" {
		t.Fatalf("deletion list entry after restore: %+v", deletions[0])
	}
}

func TestRestoreStockDeletionReservation(t *testing.T) {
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
	var deletionID int64
	if err = db.QueryRow("SELECT id FROM admin_stock_deletions WHERE claim_id=?", claimID).Scan(&deletionID); err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreStockDeletion(ctx, db, deletionID)
	if err != nil {
		t.Fatal(err)
	}
	if restored.ClaimID != claimID || restored.Kind != "reservation" {
		t.Fatalf("restored reservation: %+v", restored)
	}
	var status, kind string
	if err = db.QueryRow("SELECT status,kind FROM storage_claims WHERE id=?", claimID).Scan(&status, &kind); err != nil {
		t.Fatal(err)
	}
	if status != "active" || kind != "reservation" {
		t.Fatalf("reservation claim: status=%q kind=%q", status, kind)
	}
	active, err := ListStockRecords(ctx, db)
	if err != nil || len(active) != 1 || active[0].ClaimID != claimID {
		t.Fatalf("active stock after reservation restore: %+v %v", active, err)
	}
}

func TestRestoreStockDeletionRejectsOccupiedPlace(t *testing.T) {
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
	if _, err = DeleteStockRecord(ctx, db, claimID, record.Revision, ""); err != nil {
		t.Fatal(err)
	}
	var deletionID int64
	if err = db.QueryRow("SELECT id FROM admin_stock_deletions WHERE claim_id=?", claimID).Scan(&deletionID); err != nil {
		t.Fatal(err)
	}
	// A new reservation takes the freed place before the deletion is restored.
	if _, err = CreateReservation(ctx, db, reservationInput()); err != nil {
		t.Fatal(err)
	}
	if _, err = RestoreStockDeletion(ctx, db, deletionID); !errors.Is(err, ErrStockRestorePlaceOccupied) {
		t.Fatalf("occupied place accepted: %v", err)
	}
	var restoredAt string
	if err = db.QueryRow("SELECT COALESCE(restored_at,'') FROM admin_stock_deletions WHERE id=?", deletionID).Scan(&restoredAt); err != nil {
		t.Fatal(err)
	}
	if restoredAt != "" {
		t.Fatalf("restored marker set despite conflict: %q", restoredAt)
	}
	var status string
	if err = db.QueryRow("SELECT status FROM storage_claims WHERE id=?", claimID).Scan(&status); err != nil || status != "released" {
		t.Fatalf("claim status after conflict: %q %v", status, err)
	}
}

func TestRestoreStockDeletionRejectsAlreadyRestored(t *testing.T) {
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
	if _, err = DeleteStockRecord(ctx, db, claimID, record.Revision, ""); err != nil {
		t.Fatal(err)
	}
	var deletionID int64
	if err = db.QueryRow("SELECT id FROM admin_stock_deletions WHERE claim_id=?", claimID).Scan(&deletionID); err != nil {
		t.Fatal(err)
	}
	if _, err = RestoreStockDeletion(ctx, db, deletionID); err != nil {
		t.Fatal(err)
	}
	if _, err = RestoreStockDeletion(ctx, db, deletionID); !errors.Is(err, ErrStockDeletionRestored) {
		t.Fatalf("second restore accepted: %v", err)
	}
	if _, err = RestoreStockDeletion(ctx, db, deletionID+1000); !errors.Is(err, ErrStockRecordNotFound) {
		t.Fatalf("unknown deletion: %v", err)
	}
}
