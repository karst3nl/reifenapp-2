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

var ErrReleaseChanged = errors.New("Die Belegung hat sich geändert oder ist nicht mehr aktiv. Bitte den Lagerplatz erneut prüfen.")

type ReleaseTarget struct {
	Place   string `json:"place"`
	Status  string `json:"status"`
	ClaimID int64  `json:"claim_id,omitempty"`
	Name    string `json:"name,omitempty"`
	Plate   string `json:"plate,omitempty"`
	Car     string `json:"car,omitempty"`
	Message string `json:"message"`
}

func LookupRelease(ctx context.Context, db *sql.DB, area string, number int) (ReleaseTarget, error) {
	return lookupRelease(ctx, db, area, number)
}
func lookupRelease(ctx context.Context, q rowQuerier, area string, number int) (ReleaseTarget, error) {
	result := ReleaseTarget{Place: fmt.Sprintf("%s.%d", area, number)}
	var id sql.NullInt64
	var kind, name, plate, car sql.NullString
	err := q.QueryRowContext(ctx, `SELECT s.id,s.kind,c.name,v.plate,v.car FROM storage_places p
 LEFT JOIN storage_claims s ON s.place_id=p.id AND s.status='active'
 LEFT JOIN tire_sets t ON t.id=s.tire_set_id LEFT JOIN vehicles v ON v.id=t.vehicle_id
 LEFT JOIN customers c ON c.id=v.customer_id WHERE p.id=? AND p.enabled=1`, result.Place).Scan(&id, &kind, &name, &plate, &car)
	if errors.Is(err, sql.ErrNoRows) {
		return result, ErrInvalidPlace
	}
	if err != nil {
		return result, err
	}
	if !id.Valid {
		result.Status = "free"
		result.Message = "Lagerplatz " + result.Place + " ist bereits frei. Keine Auslagerung möglich."
		return result, nil
	}
	if kind.String == "reservation" {
		result.Status = "reserved"
		result.Message = "Lagerplatz " + result.Place + " ist reserviert. Reservierungen können hier nicht ausgelagert werden."
		return result, nil
	}
	result.Status = "occupied"
	result.ClaimID = id.Int64
	result.Name = name.String
	result.Plate = plate.String
	result.Car = car.String
	result.Message = "Bitte Kunde und Kennzeichen prüfen und die Auslagerung bestätigen."
	return result, nil
}
func ReleaseStorage(ctx context.Context, db *sql.DB, area string, number int, claimID int64, notes string, employeeIDs ...int64) error {
	place := fmt.Sprintf("%s.%d", area, number)
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var enabled int
	err = tx.QueryRowContext(ctx, "SELECT enabled FROM storage_places WHERE id=?", place).Scan(&enabled)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrInvalidPlace
	}
	if err != nil {
		return err
	}
	if enabled != 1 {
		return ErrInvalidPlace
	}
	var kind, status, storedPlace string
	err = tx.QueryRowContext(ctx, "SELECT kind,status,place_id FROM storage_claims WHERE id=?", claimID).Scan(&kind, &status, &storedPlace)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrReleaseChanged
	}
	if err != nil {
		return err
	}
	if kind != "occupancy" || status != "active" || storedPlace != place || claimID <= 0 {
		return ErrReleaseChanged
	}
	if err = releaseClaim(ctx, tx, claimID, time.Now().UTC().Format(time.RFC3339Nano), notes, employeeIDs...); err != nil {
		return err
	}
	return tx.Commit()
}

// releaseClaim records an explicitly confirmed Auslagerung in its caller's transaction.
func releaseClaim(ctx context.Context, tx *sql.Tx, claimID int64, stamp, notes string, employeeIDs ...int64) error {
	notes = strings.TrimSpace(notes)
	result, err := tx.ExecContext(ctx, "UPDATE storage_claims SET status='released' WHERE id=? AND kind='occupancy' AND status='active'", claimID)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return ErrReleaseChanged
	}
	if _, err = tx.ExecContext(ctx, "INSERT INTO storage_releases(claim_id,released_at,notes) VALUES(?,?,?)", claimID, stamp, notes); err != nil {
		return err
	}
	if err = recordHistory(ctx, tx, claimID, "release", stamp, employeeIDs...); err != nil {
		return err
	}
	if err = enqueueDocument(ctx, tx, claimID, "release"); err != nil {
		return err
	}
	return nil
}
