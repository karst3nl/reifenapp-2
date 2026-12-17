// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

func TestInventoryRoundSnapshotsAllPlaceStatesAndDoesNotChangeStock(t *testing.T) {
	ctx := context.Background()
	db, err := Open(filepath.Join(t.TempDir(), "inventory.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	if err = SaveStorageArea(ctx, db, StorageArea{Code: "INV", First: 1, Last: 3}); err != nil {
		t.Fatal(err)
	}
	employee, err := SaveEmployee(ctx, db, 0, "Inventur Test", "", true, 0)
	if err != nil {
		t.Fatal(err)
	}
	stored := storageExample()
	stored.Area, stored.Number = "INV", 1
	if _, err = CreateStorage(ctx, db, stored); err != nil {
		t.Fatal(err)
	}
	if _, err = db.ExecContext(ctx, `INSERT INTO storage_claims(place_id,kind,status,updated_at)
 VALUES('INV.2','reservation','active','2026-12-16T10:00:00Z')`); err != nil {
		t.Fatal(err)
	}

	round, err := CreateInventoryRound(ctx, db, "INV", employee.ID)
	if err != nil {
		t.Fatal(err)
	}
	if round.ID <= 0 || round.Status != "in_progress" || round.Area != "INV" || round.Total != 3 || round.Checked != 0 {
		t.Fatalf("round: %+v", round)
	}
	wantKinds := []string{"occupied", "reserved", "free"}
	for i, item := range round.Items {
		if item.Place != []string{"INV.1", "INV.2", "INV.3"}[i] || item.ExpectedKind != wantKinds[i] {
			t.Fatalf("item %d: %+v", i, item)
		}
	}
	if len(round.Items[0].Expected) != 1 || round.Items[0].Expected[0].Name != stored.Name ||
		round.Items[1].Expected[0].Kind != "reservation" {
		t.Fatalf("snapshot records: %+v / %+v", round.Items[0].Expected, round.Items[1].Expected)
	}

	if _, err = UpdateInventoryItem(ctx, db, round.ID, round.Items[0].ID, InventoryItemUpdate{Result: "missing", Notes: "Nicht am Platz"}); err != nil {
		t.Fatal(err)
	}
	if _, err = UpdateInventoryItem(ctx, db, round.ID, round.Items[1].ID, InventoryItemUpdate{Result: "missing"}); !errors.Is(err, ErrInventoryInput) {
		t.Fatalf("missing result for reservation accepted: %v", err)
	}
	if _, err = UpdateInventoryItem(ctx, db, round.ID, round.Items[2].ID, InventoryItemUpdate{Result: "unexpected", Notes: "Satz ohne Eintrag"}); err != nil {
		t.Fatal(err)
	}
	if _, err = CompleteInventoryRound(ctx, db, round.ID); !errors.Is(err, ErrInventoryIncomplete) {
		t.Fatalf("incomplete round completed: %v", err)
	}
	if _, err = UpdateInventoryItem(ctx, db, round.ID, round.Items[1].ID, InventoryItemUpdate{Result: "matches"}); err != nil {
		t.Fatal(err)
	}

	completed, err := CompleteInventoryRound(ctx, db, round.ID)
	if err != nil {
		t.Fatal(err)
	}
	if completed.Status != "completed" || completed.Checked != 3 || completed.Discrepancies != 2 || completed.CompletedAt == "" {
		t.Fatalf("completed round: %+v", completed)
	}
	if _, err = UpdateInventoryItem(ctx, db, round.ID, round.Items[0].ID, InventoryItemUpdate{Result: "matches"}); !errors.Is(err, ErrInventoryClosed) {
		t.Fatalf("completed round was editable: %v", err)
	}

	var activeOccupancy, activeReservation int
	if err = db.QueryRowContext(ctx, `SELECT count(*) FROM storage_claims WHERE place_id='INV.1' AND kind='occupancy' AND status='active'`).Scan(&activeOccupancy); err != nil {
		t.Fatal(err)
	}
	if err = db.QueryRowContext(ctx, `SELECT count(*) FROM storage_claims WHERE place_id='INV.2' AND kind='reservation' AND status='active'`).Scan(&activeReservation); err != nil {
		t.Fatal(err)
	}
	if activeOccupancy != 1 || activeReservation != 1 {
		t.Fatalf("inventory changed source stock: occupancy=%d reservation=%d", activeOccupancy, activeReservation)
	}
	if _, err = db.ExecContext(ctx, `UPDATE storage_claims SET revision=revision+1 WHERE place_id='INV.1'`); err != nil {
		t.Fatal(err)
	}
	afterLaterChange, err := GetInventoryRound(ctx, db, round.ID)
	if err != nil || afterLaterChange.Conflicts != 0 {
		t.Fatalf("change after completion altered the archived conflict state: %+v, %v", afterLaterChange, err)
	}
	list, err := ListInventoryRounds(ctx, db)
	if err != nil || len(list) != 1 || list[0].Discrepancies != 2 {
		t.Fatalf("round list: %+v, %v", list, err)
	}
}

func TestCreateInventoryRoundValidatesAreaEmployeeAndNotes(t *testing.T) {
	ctx := context.Background()
	db, err := Open(filepath.Join(t.TempDir(), "inventory-validation.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	employee, err := SaveEmployee(ctx, db, 0, "Inventur Prüfer", "", true, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = CreateInventoryRound(ctx, db, "UNKNOWN", employee.ID); !errors.Is(err, ErrInventoryInvalidArea) {
		t.Fatalf("unknown area accepted: %v", err)
	}
	if _, err = CreateInventoryRound(ctx, db, "", 999999); !errors.Is(err, ErrEmployeeChoice) {
		t.Fatalf("unknown employee accepted: %v", err)
	}
	if _, ok := cleanInventoryNote("ungültig\x00"); ok {
		t.Fatal("control character in inventory note accepted")
	}
	if _, ok := cleanInventoryNote(strings.Repeat("x", 2001)); ok {
		t.Fatal("overlong inventory note accepted")
	}
}

func TestInventoryMigrationFromSchema36(t *testing.T) {
	path := filepath.Join(t.TempDir(), "inventory-schema36.sqlite")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(`DROP TABLE inventory_round_items; DROP TABLE inventory_rounds; DROP TABLE tire_run_scores;
 DELETE FROM schema_migrations WHERE version>=37`); err != nil {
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
	var version int
	if err = db.QueryRow("SELECT MAX(version) FROM schema_migrations").Scan(&version); err != nil || version != currentSchema {
		t.Fatalf("schema version=%d, %v", version, err)
	}
	for _, table := range []string{"inventory_rounds", "inventory_round_items"} {
		var count int
		if err = db.QueryRow("SELECT count(*) FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&count); err != nil || count != 1 {
			t.Fatalf("migration did not create %s: count=%d, err=%v", table, count, err)
		}
	}
}

func TestInventoryRoundFlagsChangedClaimsAgainstSnapshot(t *testing.T) {
	ctx := context.Background()
	db, err := Open(filepath.Join(t.TempDir(), "inventory-conflict.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err = SaveStorageArea(ctx, db, StorageArea{Code: "INV", First: 1, Last: 1}); err != nil {
		t.Fatal(err)
	}
	employee, err := SaveEmployee(ctx, db, 0, "Inventur Prüfer", "", true, 0)
	if err != nil {
		t.Fatal(err)
	}
	stored := storageExample()
	stored.Area, stored.Number = "INV", 1
	claimID, err := CreateStorage(ctx, db, stored)
	if err != nil {
		t.Fatal(err)
	}
	round, err := CreateInventoryRound(ctx, db, "INV", employee.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.ExecContext(ctx, "UPDATE storage_claims SET revision=revision+1 WHERE id=?", claimID); err != nil {
		t.Fatal(err)
	}
	loaded, err := GetInventoryRound(ctx, db, round.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Conflicts != 1 || !loaded.Items[0].Conflict {
		t.Fatalf("changed claim not flagged: %+v", loaded)
	}
	if loaded.Items[0].Expected[0].Revision != 1 {
		t.Fatalf("snapshot revision changed with live claim: %d", loaded.Items[0].Expected[0].Revision)
	}
	if _, err = UpdateInventoryItem(ctx, db, round.ID, loaded.Items[0].ID, InventoryItemUpdate{Result: "matches"}); err != nil {
		t.Fatal(err)
	}
	if _, err = db.ExecContext(ctx, "UPDATE storage_claims SET revision=1 WHERE id=?", claimID); err != nil {
		t.Fatal(err)
	}
	completed, err := CompleteInventoryRound(ctx, db, round.ID)
	if err != nil || completed.Conflicts != 1 {
		t.Fatalf("detected conflict was not retained at completion: %+v, %v", completed, err)
	}
	if _, err = db.ExecContext(ctx, "UPDATE storage_claims SET revision=revision+1 WHERE id=?", claimID); err != nil {
		t.Fatal(err)
	}
	afterCompletion, err := GetInventoryRound(ctx, db, round.ID)
	if err != nil || afterCompletion.Conflicts != 1 {
		t.Fatalf("completed conflict state changed: %+v, %v", afterCompletion, err)
	}
}
