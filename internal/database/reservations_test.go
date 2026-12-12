// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/karst3nl/reifenapp-2/internal/models"
)

func reservationInput() models.ReservationInput {
	return models.ReservationInput{Area: "C1", Number: 2, Name: "Reservierung Fiktiv", Plate: "MZ-RF 123", Brand: "VW", Model: "Golf"}
}
func TestReservationLifecycle(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.sqlite")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	input := reservationInput()
	id, err := CreateReservation(context.Background(), db, input)
	if err != nil {
		t.Fatal(err)
	}
	db.Close()
	db, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var kind, status string
	if err = db.QueryRow("SELECT kind,status FROM storage_claims WHERE id=?", id).Scan(&kind, &status); err != nil {
		t.Fatal(err)
	}
	if kind != "reservation" || status != "active" {
		t.Fatal(kind, status)
	}
	var details int
	if err = db.QueryRow("SELECT count(*) FROM storage_details WHERE claim_id=?", id).Scan(&details); err != nil || details != 0 {
		t.Fatal("unexpected reservation details", details, err)
	}
	for _, q := range []string{input.Name, input.Plate} {
		rows, err := Search(context.Background(), db, q)
		if err != nil || len(rows) != 1 || rows[0].Kind != "reservation" {
			t.Fatalf("%v %v", rows, err)
		}
	}
	if _, err = CreateReservation(context.Background(), db, input); !errors.Is(err, ErrPlaceUnavailable) {
		t.Fatal("duplicate", err)
	}
	storage := storageExample()
	storage.Name = input.Name
	storage.Plate = input.Plate
	if _, err = CreateStorage(context.Background(), db, storage); err != nil {
		t.Fatal(err)
	}
	db.QueryRow("SELECT status FROM storage_claims WHERE id=?", id).Scan(&status)
	if status != "converted" {
		t.Fatal(status)
	}
	rows, err := Search(context.Background(), db, input.Name)
	if err != nil || len(rows) != 2 || rows[0].Kind != "occupancy" || rows[1].Kind != "reservation" || rows[1].Active {
		t.Fatalf("%v %v", rows, err)
	}
	var n int
	db.QueryRow("SELECT count(*) FROM customers").Scan(&n)
	if n != 1 {
		t.Fatal("duplicate customer")
	}
	if _, err = CreateReservation(context.Background(), db, input); !errors.Is(err, ErrPlaceUnavailable) {
		t.Fatal("occupied", err)
	}
}
func TestReservationRollbackAndValidation(t *testing.T) {
	db := testDB(t)
	input := reservationInput()
	input.Name = ""
	if _, err := CreateReservation(context.Background(), db, input); !errors.Is(err, ErrInvalidStorage) {
		t.Fatal(err)
	}
	input = reservationInput()
	input.Area = "C2"
	input.Number = 2
	if _, err := CreateReservation(context.Background(), db, input); !errors.Is(err, ErrInvalidPlace) {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TRIGGER reject_reservation BEFORE INSERT ON storage_claims BEGIN SELECT RAISE(ABORT,'test failure'); END`); err != nil {
		t.Fatal(err)
	}
	if _, err := CreateReservation(context.Background(), db, reservationInput()); err == nil {
		t.Fatal("expected failure")
	}
	for _, table := range []string{"customers", "vehicles", "tire_sets", "storage_claims", "storage_details"} {
		var n int
		if err := db.QueryRow("SELECT count(*) FROM " + table).Scan(&n); err != nil || n != 0 {
			t.Fatalf("%s %d %v", table, n, err)
		}
	}
}
func TestCancelReservation(t *testing.T) {
	ctx := context.Background()
	db := testDB(t)
	employee, err := SaveEmployee(ctx, db, 0, "Storno Fiktiv", "", true, 0)
	if err != nil {
		t.Fatal(err)
	}
	input := reservationInput()
	input.EmployeeID = employee.ID
	claimID, err := CreateReservation(ctx, db, input)
	if err != nil {
		t.Fatal(err)
	}
	var historyBefore, auditCount int
	if err = db.QueryRow("SELECT count(*) FROM history_events").Scan(&historyBefore); err != nil {
		t.Fatal(err)
	}
	statsBefore, err := EmployeeActivityStats(ctx, db, time.Time{}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	var revisionBefore int
	if err = db.QueryRow("SELECT revision FROM storage_claims WHERE id=?", claimID).Scan(&revisionBefore); err != nil {
		t.Fatal(err)
	}
	cancellation, err := CancelReservation(ctx, db, input.Area, input.Number, claimID, employee.ID, "Kunde hat abgesagt")
	if err != nil || cancellation.Place != input.Place() || cancellation.CancelledAt == "" || cancellation.Message == "" {
		t.Fatalf("cancel: %+v %v", cancellation, err)
	}
	var status, updatedAt, reason string
	var revision int
	var auditEmployee int64
	if err = db.QueryRow("SELECT status,revision,updated_at FROM storage_claims WHERE id=?", claimID).Scan(&status, &revision, &updatedAt); err != nil {
		t.Fatal(err)
	}
	if status != "cancelled" || revision != revisionBefore+1 || updatedAt == "" {
		t.Fatalf("claim after cancel: %q revision=%d updated=%q", status, revision, updatedAt)
	}
	var auditAt string
	if err = db.QueryRow("SELECT employee_id,cancelled_at,reason FROM reservation_cancellations WHERE claim_id=?", claimID).
		Scan(&auditEmployee, &auditAt, &reason); err != nil {
		t.Fatal(err)
	}
	if auditEmployee != employee.ID || reason != "Kunde hat abgesagt" || auditAt != cancellation.CancelledAt {
		t.Fatalf("audit: employee=%d reason=%q at=%q", auditEmployee, reason, auditAt)
	}
	if err = db.QueryRow("SELECT count(*) FROM reservation_cancellations").Scan(&auditCount); err != nil || auditCount != 1 {
		t.Fatalf("audit rows: %d %v", auditCount, err)
	}
	if err = db.QueryRow("SELECT count(*) FROM history_events").Scan(&auditCount); err != nil || auditCount != historyBefore {
		t.Fatalf("history changed: %d/%d %v", auditCount, historyBefore, err)
	}
	statsAfter, err := EmployeeActivityStats(ctx, db, time.Time{}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	find := func(report EmployeeActivityReport) EmployeeActivity {
		for _, item := range report.Items {
			if item.EmployeeID == employee.ID {
				return item
			}
		}
		return EmployeeActivity{}
	}
	before, after := find(statsBefore), find(statsAfter)
	if before.Reservation != 1 || after.Reservation != before.Reservation || after.Total != before.Total {
		t.Fatalf("employee stats changed: before=%+v after=%+v", before, after)
	}
	place, err := GetPlaceContext(ctx, db, input.Area, input.Number)
	if err != nil || place.Status != "free" {
		t.Fatalf("place after cancel: %+v %v", place, err)
	}
	free, err := CapacityPlaces(ctx, db, "free")
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, group := range free.Groups {
		for _, value := range group.Places {
			if value == input.Place() {
				found = true
			}
		}
	}
	if !found {
		t.Fatalf("cancelled place not free: %+v", free)
	}
	if _, err = CancelReservation(ctx, db, input.Area, input.Number, claimID, employee.ID, "erneut"); !errors.Is(err, ErrReservationChanged) {
		t.Fatal("repeat accepted", err)
	}
	if _, err = CancelReservation(ctx, db, input.Area, input.Number, claimID+1000, employee.ID, ""); !errors.Is(err, ErrReservationChanged) {
		t.Fatal("wrong claim accepted", err)
	}
	occupancy := storageExample()
	occupancy.Number = 4
	occupancy.Name = "Storno Belegt"
	occupancy.Plate = "MZ-SB 123"
	occupancyID, err := CreateStorage(ctx, db, occupancy)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = CancelReservation(ctx, db, occupancy.Area, occupancy.Number, occupancyID, employee.ID, ""); !errors.Is(err, ErrReservationChanged) {
		t.Fatal("occupancy cancelled", err)
	}
	if err = db.QueryRow("SELECT count(*) FROM reservation_cancellations").Scan(&auditCount); err != nil || auditCount != 1 {
		t.Fatalf("unexpected audit rows: %d %v", auditCount, err)
	}
}

func TestReservationWithoutVehicleSelectionCanBeConverted(t *testing.T) {
	db := testDB(t)
	input := reservationInput()
	input.Brand = ""
	input.Model = ""
	id, err := CreateReservation(context.Background(), db, input)
	if err != nil {
		t.Fatal("reservation without vehicle selection rejected:", err)
	}
	var car, brand, model string
	if err = db.QueryRow(`SELECT v.car,v.brand,v.model FROM vehicles v
		JOIN tire_sets t ON t.vehicle_id=v.id JOIN storage_claims c ON c.tire_set_id=t.id
		WHERE c.id=?`, id).Scan(&car, &brand, &model); err != nil {
		t.Fatal(err)
	}
	if car != "" || brand != "" || model != "" {
		t.Fatalf("reservation unexpectedly stores vehicle details: %q, %q, %q", car, brand, model)
	}
	storage := storageExample()
	storage.Name = input.Name
	storage.Plate = input.Plate
	if _, err = CreateStorage(context.Background(), db, storage); err != nil {
		t.Fatal("reservation could not be converted to a fully specified storage:", err)
	}
}
func TestConcurrentReservations(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.sqlite")
	a, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	b, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	var wg sync.WaitGroup
	result := make(chan error, 2)
	for _, db := range []*sql.DB{a, b} {
		wg.Add(1)
		go func(db *sql.DB) {
			defer wg.Done()
			_, err := CreateReservation(context.Background(), db, reservationInput())
			result <- err
		}(db)
	}
	wg.Wait()
	close(result)
	success, conflict := 0, 0
	for err := range result {
		if err == nil {
			success++
		} else if errors.Is(err, ErrPlaceUnavailable) {
			conflict++
		} else {
			t.Fatal(err)
		}
	}
	if success != 1 || conflict != 1 {
		t.Fatalf("success=%d conflict=%d", success, conflict)
	}
}
