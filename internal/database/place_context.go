// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

// PlaceContext describes the current state of a single storage place without
// requiring customer name and plate. It is used by forms that only know the
// place and need to decide whether it is free, reserved or occupied.
type PlaceContext struct {
	Place      string `json:"place"`
	Status     string `json:"status"`
	ClaimID    int64  `json:"claim_id,omitempty"`
	Name       string `json:"name,omitempty"`
	Plate      string `json:"plate,omitempty"`
	Car        string `json:"car,omitempty"`
	Brand      string `json:"brand,omitempty"`
	Model      string `json:"model,omitempty"`
	TireType   string `json:"tire_type,omitempty"`
	ReservedAt string `json:"reserved_at,omitempty"`
	Message    string `json:"message"`
}

// GetPlaceContext loads the current claim for an enabled place. Unknown or
// disabled places return ErrInvalidPlace. When claimID is set, that exact
// active claim is described instead of an arbitrary one (needed after a
// deliberate double booking).
func GetPlaceContext(ctx context.Context, db *sql.DB, area string, number int) (PlaceContext, error) {
	return getPlaceContext(ctx, db, area, number, 0)
}

func GetPlaceContextForClaim(ctx context.Context, db *sql.DB, area string, number int, claimID int64) (PlaceContext, error) {
	return getPlaceContext(ctx, db, area, number, claimID)
}

func getPlaceContext(ctx context.Context, db *sql.DB, area string, number int, claimID int64) (PlaceContext, error) {
	result := PlaceContext{Place: fmt.Sprintf("%s.%d", strings.TrimSpace(area), number)}
	if strings.TrimSpace(area) == "" || number <= 0 {
		return result, ErrInvalidPlace
	}
	var claim sql.NullInt64
	var kind, name, plate, car, brand, model, tireType, updatedAt string
	err := db.QueryRowContext(ctx, `SELECT s.id,COALESCE(s.kind,''),COALESCE(cu.name,''),COALESCE(v.plate,''),COALESCE(v.car,''),
 COALESCE(v.brand,''),COALESCE(v.model,''),COALESCE(d.tire_type,''),COALESCE(s.updated_at,'')
 FROM storage_places p
 LEFT JOIN storage_claims s ON s.place_id=p.id AND s.status='active' AND (?=0 OR s.id=?)
 LEFT JOIN tire_sets t ON t.id=s.tire_set_id
 LEFT JOIN vehicles v ON v.id=t.vehicle_id
 LEFT JOIN customers cu ON cu.id=v.customer_id
 LEFT JOIN storage_details d ON d.claim_id=s.id
 WHERE p.id=? AND p.enabled=1
 ORDER BY s.id LIMIT 1`, claimID, claimID, result.Place).
		Scan(&claim, &kind, &name, &plate, &car, &brand, &model, &tireType, &updatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return result, ErrInvalidPlace
	}
	if err != nil {
		return result, err
	}
	if !claim.Valid {
		result.Status = "free"
		result.Message = "Lagerplatz " + result.Place + " ist frei."
		return result, nil
	}
	result.ClaimID = claim.Int64
	result.Name = name
	result.Plate = plate
	result.Car = car
	result.Brand = brand
	result.Model = model
	result.TireType = tireType
	switch kind {
	case "occupancy":
		result.Status = "occupied"
		result.Message = "Lagerplatz " + result.Place + " ist bereits belegt."
	case "reservation":
		result.Status = "reserved"
		result.ReservedAt = updatedAt
		result.TireType = ""
		result.Message = "Lagerplatz " + result.Place + " ist reserviert."
	default:
		return PlaceContext{Place: result.Place}, ErrInvalidPlace
	}
	return result, nil
}
