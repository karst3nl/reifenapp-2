package database

import (
	"context"
	"errors"
	"testing"

	"github.com/karst3nl/reifenapp-2/internal/models"
)

func TestWheelChangeContext(t *testing.T) {
	ctx := context.Background()
	db := testDB(t)
	if _, err := WheelChangeContext(ctx, db, "C1", 2); !errors.Is(err, ErrWheelContextEmpty) {
		t.Fatal("free place", err)
	}
	if _, err := WheelChangeContext(ctx, db, "bad area", 2); !errors.Is(err, ErrWheelContextInvalid) {
		t.Fatal("invalid area", err)
	}
	if _, err := WheelChangeContext(ctx, db, "C1", 0); !errors.Is(err, ErrWheelContextInvalid) {
		t.Fatal("invalid number", err)
	}
	if _, err := WheelChangeContext(ctx, db, "C2", 2); !errors.Is(err, ErrWheelContextInvalid) {
		t.Fatal("unknown place", err)
	}
	reserved := reservationInput()
	if _, err := CreateReservation(ctx, db, reserved); err != nil {
		t.Fatal(err)
	}
	if _, err := WheelChangeContext(ctx, db, "C1", 2); !errors.Is(err, ErrWheelContextReserved) {
		t.Fatal("reserved place", err)
	}
	input := storageExample()
	input.Number = 3
	input.Plate = "MZ-WC 321"
	input.TireType = "Sommer"
	input.RimType = "Aluminium"
	input.RearDepth = "4.5"
	input.Bolts = models.Accessory{Present: true, Location: "Kofferraum"}
	if _, err := CreateStorage(ctx, db, input); err != nil {
		t.Fatal(err)
	}
	result, err := WheelChangeContext(ctx, db, "C1", 3)
	if err != nil {
		t.Fatal(err)
	}
	if result.Place != "C1.3" || result.Name != input.Name || result.Plate != input.Plate || result.Car != "VW Golf" {
		t.Fatalf("place data: %+v", result)
	}
	if result.TireType != input.TireType || result.RimType != input.RimType || result.Front != input.Front || result.Rear != input.Rear || result.FrontDepth != input.FrontDepth || result.RearDepth != input.RearDepth {
		t.Fatalf("wheel data: %+v", result)
	}
	if got := result.Accessories["hubcaps"]; got != input.Hubcaps {
		t.Fatalf("hubcaps: %+v", got)
	}
	if got := result.Accessories["bolts"]; got != input.Bolts {
		t.Fatalf("bolts: %+v", got)
	}
	if got := result.Accessories["lock"]; got.Present {
		t.Fatalf("lock: %+v", got)
	}
	// An active occupancy without detail rows still returns the vehicle data.
	customer, err := db.Exec("INSERT INTO customers(name) VALUES('Detail Fiktiv')")
	if err != nil {
		t.Fatal(err)
	}
	customerID, _ := customer.LastInsertId()
	vehicle, err := db.Exec("INSERT INTO vehicles(customer_id,plate,car) VALUES(?,'MZ-OD 444','Audi A3')", customerID)
	if err != nil {
		t.Fatal(err)
	}
	vehicleID, _ := vehicle.LastInsertId()
	tire, err := db.Exec("INSERT INTO tire_sets(vehicle_id) VALUES(?)", vehicleID)
	if err != nil {
		t.Fatal(err)
	}
	tireID, _ := tire.LastInsertId()
	if _, err = db.Exec("INSERT INTO storage_claims(place_id,tire_set_id,kind,status,updated_at) VALUES('C1.4',?,'occupancy','active','2026-01-01T00:00:00Z')", tireID); err != nil {
		t.Fatal(err)
	}
	result, err = WheelChangeContext(ctx, db, "C1", 4)
	if err != nil {
		t.Fatal(err)
	}
	if result.Name != "Detail Fiktiv" || result.Plate != "MZ-OD 444" || result.Car != "Audi A3" || result.TireType != "" || result.Accessories == nil || len(result.Accessories) != 0 {
		t.Fatalf("missing details: %+v", result)
	}
}
