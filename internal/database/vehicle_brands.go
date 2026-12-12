// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"
)

type VehicleBrands struct {
	Revision int      `json:"revision"`
	Brands   []string `json:"brands"`
}

var ErrVehicleBrands = errors.New("Es sind 1–100 eindeutige Fahrzeughersteller mit jeweils 1–80 Zeichen erforderlich.")
var ErrVehicleBrandsRevision = errors.New("Die Fahrzeugherstellerliste wurde inzwischen geändert. Bitte neu laden.")
var ErrInvalidVehicleBrand = errors.New("Bitte einen Fahrzeughersteller aus der aktuellen Auswahlliste wählen.")

func loadVehicleBrands(ctx context.Context, q batchQuerier) (VehicleBrands, error) {
	var config VehicleBrands
	var raw string
	err := q.QueryRowContext(ctx, "SELECT revision,brands FROM vehicle_brands WHERE id=1").Scan(&config.Revision, &raw)
	if err != nil {
		return config, err
	}
	err = json.Unmarshal([]byte(raw), &config.Brands)
	return config, err
}

func LoadVehicleBrands(ctx context.Context, db *sql.DB) (VehicleBrands, error) {
	return loadVehicleBrands(ctx, db)
}

func SaveVehicleBrands(ctx context.Context, db *sql.DB, config VehicleBrands) error {
	if len(config.Brands) < 1 || len(config.Brands) > 100 {
		return ErrVehicleBrands
	}
	seen := map[string]bool{}
	for i, brand := range config.Brands {
		brand = strings.TrimSpace(brand)
		if brand == "" || utf8.RuneCountInString(brand) > 80 {
			return ErrVehicleBrands
		}
		for _, r := range brand {
			if unicode.IsControl(r) {
				return ErrVehicleBrands
			}
		}
		folded := strings.ToLower(brand)
		if seen[folded] {
			return ErrVehicleBrands
		}
		seen[folded] = true
		config.Brands[i] = brand
	}
	raw, err := json.Marshal(config.Brands)
	if err != nil {
		return err
	}
	result, err := db.ExecContext(ctx, "UPDATE vehicle_brands SET brands=?,revision=revision+1 WHERE id=1 AND revision=?", string(raw), config.Revision)
	if err != nil {
		return err
	}
	updated, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if updated != 1 {
		return ErrVehicleBrandsRevision
	}
	return nil
}

func validateVehicleBrand(ctx context.Context, q batchQuerier, brand string) error {
	config, err := loadVehicleBrands(ctx, q)
	if err != nil {
		return err
	}
	for _, current := range config.Brands {
		if current == brand {
			return nil
		}
	}
	return ErrInvalidVehicleBrand
}
