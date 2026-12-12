// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"testing"

	"github.com/karst3nl/reifenapp-2/internal/models"
)

func TestVehicleBrandsArePersistentAndValidateNewOperations(t *testing.T) {
	ctx := context.Background()
	db, err := Open(filepath.Join(t.TempDir(), "vehicle-brands.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	config, err := LoadVehicleBrands(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(config.Brands, "Mitsubishi") {
		t.Fatal("Mitsubishi missing from initial list:", config.Brands)
	}

	config.Brands = []string{"Mitsubishi", "VW"}
	if err = SaveVehicleBrands(ctx, db, config); err != nil {
		t.Fatal(err)
	}
	saved, err := LoadVehicleBrands(ctx, db)
	if err != nil || saved.Revision != config.Revision+1 || len(saved.Brands) != 2 {
		t.Fatal(saved, err)
	}

	input := storageExample()
	input.Brand = "Mitsubishi"
	if _, err = CreateStorage(ctx, db, input); err != nil {
		t.Fatal("configured manufacturer rejected:", err)
	}
	input = storageExample()
	input.Number = 3
	input.Brand = "Not in list"
	if _, err = CreateStorage(ctx, db, input); !errors.Is(err, ErrInvalidVehicleBrand) {
		t.Fatal("unconfigured manufacturer accepted:", err)
	}

	reservation := models.ReservationInput{Area: "C1", Number: 4, Name: "Fiktiver Marken-Test", Plate: "MZ-MT 123", Brand: "Mitsubishi", Model: "Outlander"}
	if _, err = CreateReservation(ctx, db, reservation); err != nil {
		t.Fatal("configured manufacturer rejected for reservation:", err)
	}
	reservation.Number = 5
	reservation.Brand = "Not in list"
	if _, err = CreateReservation(ctx, db, reservation); !errors.Is(err, ErrInvalidVehicleBrand) {
		t.Fatal("unconfigured manufacturer accepted for reservation:", err)
	}
}

func TestSaveVehicleBrandsValidationAndRevision(t *testing.T) {
	ctx := context.Background()
	db, err := Open(filepath.Join(t.TempDir(), "vehicle-brands-validation.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	config, err := LoadVehicleBrands(ctx, db)
	if err != nil {
		t.Fatal(err)
	}

	for _, invalid := range [][]string{nil, {}, {"VW", " vw "}, {""}, {string(make([]byte, 81))}} {
		candidate := config
		candidate.Brands = invalid
		if err = SaveVehicleBrands(ctx, db, candidate); !errors.Is(err, ErrVehicleBrands) {
			t.Fatalf("invalid list accepted: %#v; error: %v", invalid, err)
		}
	}
	stale := config
	stale.Brands = []string{"Mitsubishi"}
	if err = SaveVehicleBrands(ctx, db, stale); err != nil {
		t.Fatal(err)
	}
	if err = SaveVehicleBrands(ctx, db, stale); !errors.Is(err, ErrVehicleBrandsRevision) {
		t.Fatal("stale revision accepted:", err)
	}
}
