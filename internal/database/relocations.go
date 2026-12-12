// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	ErrRelocationInput   = errors.New("Bitte einen gültigen Ziellagerplatz angeben.")
	ErrRelocationChanged = errors.New("Der ausgewählte Bestand hat sich geändert. Bitte den Radsatz erneut wählen.")
	ErrRelocationTarget  = errors.New("Der Ziellagerplatz existiert nicht oder ist deaktiviert.")
)

type RelocationOccupant struct {
	ClaimID  int64  `json:"claim_id"`
	Kind     string `json:"kind"`
	Name     string `json:"name,omitempty"`
	Plate    string `json:"plate,omitempty"`
	Car      string `json:"car,omitempty"`
	TireType string `json:"tire_type,omitempty"`
}

type RelocationTarget struct {
	Place   string               `json:"place"`
	Status  string               `json:"status"`
	Message string               `json:"message"`
	Claims  []RelocationOccupant `json:"claims,omitempty"`
}

type RelocationResult struct {
	ClaimID      int64  `json:"claim_id"`
	FromPlace    string `json:"from_place"`
	ToPlace      string `json:"to_place"`
	TargetStatus string `json:"target_status"`
	DoubleBooked bool   `json:"double_booked"`
}

// RelocationTargetContext describes who currently uses a potential target
// place. Umlagerungen deliberately allow occupied or reserved targets, so this
// information is only a warning for the workshop and never blocks the move.
func RelocationTargetContext(ctx context.Context, db *sql.DB, area string, number int) (RelocationTarget, error) {
	area = strings.TrimSpace(area)
	result := RelocationTarget{Place: fmt.Sprintf("%s.%d", area, number), Claims: []RelocationOccupant{}}
	if !areaCode.MatchString(area) || number < 1 || number > 100000 {
		return result, ErrRelocationInput
	}
	var enabled int
	err := db.QueryRowContext(ctx, "SELECT enabled FROM storage_places WHERE id=?", result.Place).Scan(&enabled)
	if errors.Is(err, sql.ErrNoRows) {
		return result, ErrRelocationTarget
	}
	if err != nil {
		return result, err
	}
	if enabled != 1 {
		return result, ErrRelocationTarget
	}
	rows, err := db.QueryContext(ctx, `SELECT s.id,s.kind,COALESCE(cu.name,''),COALESCE(v.plate,''),COALESCE(v.car,''),COALESCE(d.tire_type,'')
	 FROM storage_claims s
	 LEFT JOIN tire_sets t ON t.id=s.tire_set_id
	 LEFT JOIN vehicles v ON v.id=t.vehicle_id
	 LEFT JOIN customers cu ON cu.id=v.customer_id
	 LEFT JOIN storage_details d ON d.claim_id=s.id
	 WHERE s.place_id=? AND s.status='active'
	 ORDER BY s.id`, result.Place)
	if err != nil {
		return result, err
	}
	defer rows.Close()
	hasOccupancy, hasReservation := false, false
	for rows.Next() {
		var item RelocationOccupant
		if err = rows.Scan(&item.ClaimID, &item.Kind, &item.Name, &item.Plate, &item.Car, &item.TireType); err != nil {
			return result, err
		}
		result.Claims = append(result.Claims, item)
		if item.Kind == "occupancy" {
			hasOccupancy = true
		} else {
			hasReservation = true
		}
	}
	if err = rows.Err(); err != nil {
		return result, err
	}
	switch {
	case len(result.Claims) == 0:
		result.Status = "free"
		result.Message = "Lagerplatz " + result.Place + " ist frei."
	case hasOccupancy && hasReservation:
		result.Status = "occupied"
		result.Message = "Lagerplatz " + result.Place + " enthält bereits eine Belegung und eine Reservierung."
	case hasOccupancy && len(result.Claims) > 1:
		result.Status = "occupied"
		result.Message = "Lagerplatz " + result.Place + " ist bereits mehrfach belegt."
	case hasOccupancy:
		result.Status = "occupied"
		result.Message = "Lagerplatz " + result.Place + " ist bereits belegt."
	default:
		result.Status = "reserved"
		result.Message = "Lagerplatz " + result.Place + " ist reserviert."
	}
	return result, nil
}

// RelocateStorage moves an active occupancy directly to another enabled place.
// An occupied target intentionally creates a double booking instead of a swap;
// an administrator later removes one of the two stock records.
func RelocateStorage(ctx context.Context, db *sql.DB, claimID int64, fromPlace, targetArea string, targetNumber int, employeeID int64) (RelocationResult, error) {
	result := RelocationResult{ClaimID: claimID, FromPlace: strings.TrimSpace(fromPlace)}
	targetPlace := fmt.Sprintf("%s.%d", strings.TrimSpace(targetArea), targetNumber)
	if claimID <= 0 || result.FromPlace == "" || !areaCode.MatchString(strings.TrimSpace(targetArea)) || targetNumber < 1 || targetNumber > 100000 {
		return result, ErrRelocationInput
	}
	if targetPlace == result.FromPlace {
		return result, ErrRelocationInput
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return result, err
	}
	defer tx.Rollback()

	var currentPlace, kind, status string
	err = tx.QueryRowContext(ctx, "SELECT place_id,kind,status FROM storage_claims WHERE id=?", claimID).Scan(&currentPlace, &kind, &status)
	if errors.Is(err, sql.ErrNoRows) {
		return result, ErrRelocationChanged
	}
	if err != nil {
		return result, err
	}
	if kind != "occupancy" || status != "active" || currentPlace != result.FromPlace {
		return result, ErrRelocationChanged
	}
	var enabled int
	err = tx.QueryRowContext(ctx, "SELECT enabled FROM storage_places WHERE id=?", targetPlace).Scan(&enabled)
	if errors.Is(err, sql.ErrNoRows) {
		return result, ErrRelocationTarget
	}
	if err != nil {
		return result, err
	}
	if enabled != 1 {
		return result, ErrRelocationTarget
	}

	var targetClaims, targetOccupancies, targetReservations int
	if err = tx.QueryRowContext(ctx, `SELECT count(*),COALESCE(sum(kind='occupancy'),0),COALESCE(sum(kind='reservation'),0)
		FROM storage_claims WHERE place_id=? AND status='active'`, targetPlace).Scan(&targetClaims, &targetOccupancies, &targetReservations); err != nil {
		return result, err
	}
	stamp := time.Now().UTC().Format(time.RFC3339Nano)
	moved, err := tx.ExecContext(ctx, `UPDATE storage_claims SET place_id=?,revision=revision+1,updated_at=?
	 WHERE id=? AND place_id=? AND status='active' AND kind='occupancy'`, targetPlace, stamp, claimID, result.FromPlace)
	if err != nil {
		return result, err
	}
	changed, err := moved.RowsAffected()
	if err != nil {
		return result, err
	}
	if changed != 1 {
		return result, ErrRelocationChanged
	}
	if err = recordStockRelocation(ctx, tx, claimID, result.FromPlace, targetPlace, stamp, employeeID); err != nil {
		return result, err
	}
	if err = tx.Commit(); err != nil {
		return result, err
	}
	result.ToPlace = targetPlace
	result.DoubleBooked = targetClaims > 0
	if targetOccupancies > 0 {
		result.TargetStatus = "occupied"
	} else if targetReservations > 0 {
		result.TargetStatus = "reserved"
	} else {
		result.TargetStatus = "free"
	}
	return result, nil
}
