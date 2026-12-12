// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/karst3nl/reifenapp-2/internal/models"
)

func TestReservationNotesAreStoredAndSnapshot(t *testing.T) {
	ctx := context.Background()
	db := testDB(t)
	input := reservationInput()
	input.Notes = "  Kunde ruft vor der Abholung an.  "
	claimID, err := CreateReservation(ctx, db, input)
	if err != nil {
		t.Fatal(err)
	}
	var notes string
	if err = db.QueryRow("SELECT notes FROM storage_claims WHERE id=?", claimID).Scan(&notes); err != nil {
		t.Fatal(err)
	}
	if notes != "Kunde ruft vor der Abholung an." {
		t.Fatalf("stored reservation notes: %q", notes)
	}
	rows, err := Search(ctx, db, input.Place())
	if err != nil || len(rows) != 1 {
		t.Fatalf("search: %+v %v", rows, err)
	}
	if rows[0].Details.Notes != notes || rows[0].Details.ReleaseNotes != "" {
		t.Fatalf("reservation snapshot notes: %+v", rows[0].Details)
	}
}

func TestReleaseNotesAreStoredNextToImmutableStorageNotes(t *testing.T) {
	ctx := context.Background()
	db := testDB(t)
	input := storageExample()
	input.Notes = "Einlagerungshinweis bleibt erhalten."
	claimID, err := CreateStorage(ctx, db, input)
	if err != nil {
		t.Fatal(err)
	}
	if err = ReleaseStorage(ctx, db, input.Area, input.Number, claimID, "  Auslagerung nur an den Kunden.  "); err != nil {
		t.Fatal(err)
	}
	var releaseNotes string
	if err = db.QueryRow("SELECT notes FROM storage_releases WHERE claim_id=?", claimID).Scan(&releaseNotes); err != nil {
		t.Fatal(err)
	}
	if releaseNotes != "Auslagerung nur an den Kunden." {
		t.Fatalf("stored release notes: %q", releaseNotes)
	}
	rows, err := Search(ctx, db, input.Place())
	if err != nil || len(rows) != 2 {
		t.Fatalf("search: %+v %v", rows, err)
	}
	found := false
	for _, row := range rows {
		if row.Operation != "release" {
			continue
		}
		found = true
		if row.Details.Notes != input.Notes || row.Details.ReleaseNotes != releaseNotes {
			t.Fatalf("release snapshot lost notes: %+v", row.Details)
		}
	}
	if !found {
		t.Fatal("release event missing")
	}
	receipt, err := Receipt(ctx, db, claimID, "release")
	if err != nil {
		t.Fatal(err)
	}
	var snapshot models.SearchDetails
	if err = json.Unmarshal(receipt.Payload, &snapshot); err != nil {
		t.Fatal(err)
	}
	if snapshot.Notes != input.Notes || snapshot.ReleaseNotes != releaseNotes {
		t.Fatalf("receipt snapshot notes: %+v", snapshot)
	}
}

func TestRimlessStoragePersistsAndWheelContextReadsIt(t *testing.T) {
	ctx := context.Background()
	db := testDB(t)
	input := storageExample()
	input.Number = 4
	input.Name = "Fiktive lose Reifen"
	input.Plate = "MZ-LR 123"
	input.TireType = "Sommer"
	input.WithoutRims = true
	input.RimType = ""
	input.Hubcaps = models.Accessory{Present: true, Location: "Kofferraum"}
	input.Bolts = models.Accessory{Present: true, Location: "Kiste"}
	input.Lock = models.Accessory{Present: true, Location: "Schrank"}
	claimID, err := CreateStorage(ctx, db, input)
	if err != nil {
		t.Fatal(err)
	}
	var withoutRims int
	var accessories string
	if err = db.QueryRow("SELECT without_rims,accessories FROM storage_details WHERE claim_id=?", claimID).Scan(&withoutRims, &accessories); err != nil {
		t.Fatal(err)
	}
	if withoutRims != 1 {
		t.Fatalf("without_rims = %d", withoutRims)
	}
	var saved map[string]models.Accessory
	if err = json.Unmarshal([]byte(accessories), &saved); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"hubcaps", "bolts", "lock"} {
		if accessory := saved[key]; accessory.Present || accessory.Location != "" {
			t.Fatalf("%s kept accessories for loose tires: %+v", key, accessory)
		}
	}
	contextValue, err := WheelChangeContext(ctx, db, input.Area, input.Number)
	if err != nil || !contextValue.WithoutRims || contextValue.RimType != "" {
		t.Fatalf("wheel context: %+v %v", contextValue, err)
	}
	rows, err := Search(ctx, db, input.Place())
	if err != nil || len(rows) != 1 || !rows[0].Details.WithoutRims {
		t.Fatalf("search details: %+v %v", rows, err)
	}
}

func TestStockRecordUpdateAllowsRimlessWithoutAccessoryAnswers(t *testing.T) {
	ctx := context.Background()
	db := testDB(t)
	claimID, err := CreateStorage(ctx, db, storageExample())
	if err != nil {
		t.Fatal(err)
	}
	before, err := GetStockRecord(ctx, db, claimID)
	if err != nil {
		t.Fatal(err)
	}
	input := before.Input
	input.WithoutRims = true
	input.RimType = ""
	input.Hubcaps = models.Accessory{Present: true, Location: "Kofferraum"}
	input.Bolts = models.Accessory{Present: true, Location: "Kiste"}
	input.Lock = models.Accessory{Present: true, Location: "Schrank"}
	updated, err := UpdateStockRecord(ctx, db, claimID, before.Revision, input, map[string]bool{})
	if err != nil {
		t.Fatal(err)
	}
	if !updated.Input.WithoutRims || updated.Input.RimType != "" {
		t.Fatalf("updated record: %+v", updated.Input)
	}
	if updated.Input.Hubcaps.Present || updated.Input.Bolts.Present || updated.Input.Lock.Present {
		t.Fatalf("accessories survived rimless update: %+v", updated.Input)
	}
	var withoutRims int
	var accessories string
	if err = db.QueryRow("SELECT without_rims,accessories FROM storage_details WHERE claim_id=?", claimID).Scan(&withoutRims, &accessories); err != nil {
		t.Fatal(err)
	}
	if withoutRims != 1 {
		t.Fatalf("without_rims = %d", withoutRims)
	}
	var saved map[string]models.Accessory
	if err = json.Unmarshal([]byte(accessories), &saved); err != nil {
		t.Fatal(err)
	}
	if saved["hubcaps"].Present || saved["bolts"].Present || saved["lock"].Present {
		t.Fatalf("stored accessories: %+v", saved)
	}
}
