// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"errors"
	"testing"
)

func TestCapacityReservationStorageReleaseAndCatalogue(t *testing.T) {
	ctx := context.Background()
	db := testDB(t)
	check := func(total, reserved, occupied, free int) {
		t.Helper()
		got, err := StorageCapacity(ctx, db)
		want := Capacity{Total: total, Reserved: reserved, Occupied: occupied, Free: free}
		if err != nil || got != want {
			t.Fatalf("got %+v want %+v: %v", got, want, err)
		}
	}
	check(640, 0, 0, 640)
	input := reservationInput()
	if _, err := CreateReservation(ctx, db, input); err != nil {
		t.Fatal(err)
	}
	check(640, 1, 0, 639)
	storage := storageExample()
	storage.Name = input.Name
	storage.Plate = input.Plate
	id, err := CreateStorage(ctx, db, storage)
	if err != nil {
		t.Fatal(err)
	}
	check(640, 0, 1, 639)
	if err = ReleaseStorage(ctx, db, storage.Area, storage.Number, id, ""); err != nil {
		t.Fatal(err)
	}
	check(640, 0, 0, 640)
	// Shrinking a catalogue keeps disabled historical places but excludes them from capacity.
	if err = SaveStorageArea(ctx, db, StorageArea{Code: "OR", First: 1, Last: 50, Revision: 1}); err != nil {
		t.Fatal(err)
	}
	check(630, 0, 0, 630)
	if err = SaveStorageArea(ctx, db, StorageArea{Code: "TEST", First: 1, Last: 3}); err != nil {
		t.Fatal(err)
	}
	check(633, 0, 0, 633)
	if _, err = db.Exec("UPDATE storage_places SET enabled=0"); err != nil {
		t.Fatal(err)
	}
	check(0, 0, 0, 0)
}

func TestCapacityPlacesGroupingAndReservation(t *testing.T) {
	ctx := context.Background()
	db := testDB(t)
	contains := func(values []string, want string) bool {
		for _, value := range values {
			if value == want {
				return true
			}
		}
		return false
	}
	free, err := CapacityPlaces(ctx, db, "free")
	if err != nil {
		t.Fatal(err)
	}
	if free.Kind != "free" || free.Total != 640 || len(free.Groups) != 6 {
		t.Fatalf("free: %+v", free)
	}
	for i, want := range []struct {
		area        string
		first, last int
		count       int
	}{{"C1", 1, 200, 200}, {"C2", 201, 400, 200}, {"C3", 1, 60, 60}, {"C4", 1, 60, 60}, {"OL", 1, 60, 60}, {"OR", 1, 60, 60}} {
		group := free.Groups[i]
		if group.Area != want.area || group.FirstNumber != want.first || group.LastNumber != want.last || group.Count != want.count {
			t.Fatalf("group %d: %+v", i, group)
		}
	}
	if free.Groups[0].Places[0] != "C1.1" || free.Groups[0].Places[len(free.Groups[0].Places)-1] != "C1.200" {
		t.Fatalf("free order: %v", free.Groups[0].Places)
	}
	if free.Groups[1].Places[0] != "C2.201" {
		t.Fatalf("area order: %v", free.Groups[1].Places[:1])
	}
	reserved, err := CapacityPlaces(ctx, db, "reserved")
	if err != nil || reserved.Kind != "reserved" || reserved.Total != 0 || len(reserved.Groups) != 0 {
		t.Fatalf("reserved empty: %+v %v", reserved, err)
	}
	if _, err = CapacityPlaces(ctx, db, "invalid"); !errors.Is(err, ErrCapacityKind) {
		t.Fatal("invalid kind accepted", err)
	}
	input := reservationInput()
	if _, err = CreateReservation(ctx, db, input); err != nil {
		t.Fatal(err)
	}
	reserved, err = CapacityPlaces(ctx, db, "reserved")
	if err != nil {
		t.Fatal(err)
	}
	if reserved.Total != 1 || len(reserved.Groups) != 1 {
		t.Fatalf("reserved: %+v", reserved)
	}
	group := reserved.Groups[0]
	if group.Area != "C1" || group.FirstNumber != 1 || group.LastNumber != 200 || group.Count != 1 || len(group.Items) != 1 {
		t.Fatalf("reserved group: %+v", group)
	}
	item := group.Items[0]
	if item.Place != "C1.2" || item.ClaimID <= 0 || item.Name != input.Name || item.Plate != input.Plate || item.Car != "VW Golf" || item.ReservedAt == "" {
		t.Fatalf("reserved item: %+v", item)
	}
	free, err = CapacityPlaces(ctx, db, "free")
	if err != nil {
		t.Fatal(err)
	}
	if free.Total != 639 || free.Groups[0].Count != 199 || contains(free.Groups[0].Places, "C1.2") {
		t.Fatalf("free after reservation: %+v", free.Groups[0])
	}
	if _, err = db.Exec("UPDATE storage_places SET enabled=0 WHERE id='C1.3'"); err != nil {
		t.Fatal(err)
	}
	free, err = CapacityPlaces(ctx, db, "free")
	if err != nil {
		t.Fatal(err)
	}
	if free.Total != 638 || free.Groups[0].Count != 198 || contains(free.Groups[0].Places, "C1.3") {
		t.Fatalf("disabled place listed: %+v", free.Groups[0])
	}
	storage := storageExample()
	storage.Number = 5
	storage.Name = "Belegung Fiktiv"
	storage.Plate = "MZ-BL 123"
	occupancyID, err := CreateStorage(ctx, db, storage)
	if err != nil {
		t.Fatal(err)
	}
	occupied, err := CapacityPlaces(ctx, db, "occupied")
	if err != nil || occupied.Kind != "occupied" || occupied.Total != 1 || len(occupied.Groups) != 1 {
		t.Fatalf("occupied: %+v %v", occupied, err)
	}
	occupiedItem := occupied.Groups[0].Items[0]
	if occupiedItem.Place != "C1.5" || occupiedItem.ClaimID != occupancyID || occupiedItem.Name != storage.Name ||
		occupiedItem.Plate != storage.Plate || occupiedItem.Car != "VW Golf" || occupiedItem.TireType != "Winter" {
		t.Fatalf("occupied item: %+v", occupiedItem)
	}
	free, err = CapacityPlaces(ctx, db, "free")
	if err != nil {
		t.Fatal(err)
	}
	if free.Total != 637 || contains(free.Groups[0].Places, "C1.5") {
		t.Fatalf("free after occupancy: %+v", free.Groups[0])
	}
	capacity, err := StorageCapacity(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	freeSum, reservedSum := 0, 0
	for _, g := range free.Groups {
		freeSum += g.Count
	}
	for _, g := range reserved.Groups {
		reservedSum += g.Count
	}
	if free.Total != freeSum || capacity.Free != freeSum || reserved.Total != reservedSum || capacity.Reserved != reservedSum {
		t.Fatalf("capacity mismatch: free=%d/%d reserved=%d/%d capacity=%+v", free.Total, freeSum, reserved.Total, reservedSum, capacity)
	}
}
