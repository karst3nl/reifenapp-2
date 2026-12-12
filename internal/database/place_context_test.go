// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"errors"
	"testing"
)

func TestPlaceContextStates(t *testing.T) {
	ctx := context.Background()
	db := testDB(t)
	free, err := GetPlaceContext(ctx, db, "OL", 12)
	if err != nil || free.Place != "OL.12" || free.Status != "free" || free.ClaimID != 0 || free.Message == "" {
		t.Fatalf("free: %+v %v", free, err)
	}
	input := reservationInput()
	input.Area, input.Number = "OL", 13
	claimID, err := CreateReservation(ctx, db, input)
	if err != nil {
		t.Fatal(err)
	}
	reserved, err := GetPlaceContext(ctx, db, "OL", 13)
	if err != nil || reserved.Status != "reserved" || reserved.ClaimID != claimID {
		t.Fatalf("reserved: %+v %v", reserved, err)
	}
	if reserved.Name != input.Name || reserved.Plate != input.Plate || reserved.Car != "VW Golf" ||
		reserved.Brand != "VW" || reserved.Model != "Golf" || reserved.ReservedAt == "" {
		t.Fatalf("reserved fields: %+v", reserved)
	}
	storage := storageExample()
	storage.Area, storage.Number = "OL", 14
	storage.Name = "Kontext Fiktiv"
	storage.Plate = "MZ-KX 123"
	occupancyID, err := CreateStorage(ctx, db, storage)
	if err != nil {
		t.Fatal(err)
	}
	occupied, err := GetPlaceContext(ctx, db, "OL", 14)
	if err != nil || occupied.Status != "occupied" || occupied.ClaimID != occupancyID {
		t.Fatalf("occupied: %+v %v", occupied, err)
	}
	if occupied.Name != storage.Name || occupied.Plate != storage.Plate || occupied.Car != "VW Golf" ||
		occupied.Brand != "VW" || occupied.Model != "Golf" || occupied.TireType != "Winter" {
		t.Fatalf("occupied fields: %+v", occupied)
	}
	if _, err = GetPlaceContext(ctx, db, "OL", 99); !errors.Is(err, ErrInvalidPlace) {
		t.Fatal("unknown place accepted", err)
	}
	if _, err = GetPlaceContext(ctx, db, "", 1); !errors.Is(err, ErrInvalidPlace) {
		t.Fatal("empty area accepted", err)
	}
	if _, err = db.Exec("UPDATE storage_places SET enabled=0 WHERE id='OL.15'"); err != nil {
		t.Fatal(err)
	}
	if _, err = GetPlaceContext(ctx, db, "OL", 15); !errors.Is(err, ErrInvalidPlace) {
		t.Fatal("disabled place accepted", err)
	}
}
