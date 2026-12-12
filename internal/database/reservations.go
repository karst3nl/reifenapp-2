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

	"github.com/karst3nl/reifenapp-2/internal/models"
)

var ErrReservationChanged = errors.New("Die Reservierung ist nicht mehr aktiv oder wurde zwischenzeitlich geändert. Bitte neu laden.")

type ReservationCancellation struct {
	Place       string `json:"place"`
	Message     string `json:"message"`
	CancelledAt string `json:"cancelled_at"`
}

// CancelReservation cancels an active reservation after verifying the claim and
// place. Cancelling frees the place, bumps the revision and writes an audit row.
// It intentionally creates no history event and does not count as an employee
// achievement operation.
func CancelReservation(ctx context.Context, db *sql.DB, area string, number int, claimID, employeeID int64, reason string) (ReservationCancellation, error) {
	result := ReservationCancellation{Place: fmt.Sprintf("%s.%d", strings.TrimSpace(area), number)}
	if strings.TrimSpace(area) == "" || number <= 0 || claimID <= 0 {
		return result, ErrReservationChanged
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return result, err
	}
	defer tx.Rollback()
	var kind, status, place string
	var revision int
	err = tx.QueryRowContext(ctx, `SELECT kind,status,place_id,revision FROM storage_claims WHERE id=?`, claimID).
		Scan(&kind, &status, &place, &revision)
	if errors.Is(err, sql.ErrNoRows) {
		return result, ErrReservationChanged
	}
	if err != nil {
		return result, err
	}
	if kind != "reservation" || status != "active" || place != result.Place {
		return result, ErrReservationChanged
	}
	stamp := time.Now().UTC().Format(time.RFC3339Nano)
	changed, err := tx.ExecContext(ctx, `UPDATE storage_claims SET status='cancelled',revision=revision+1,updated_at=?
	 WHERE id=? AND revision=? AND status='active' AND kind='reservation'`, stamp, claimID, revision)
	if err != nil {
		return result, err
	}
	if n, affectedErr := changed.RowsAffected(); affectedErr != nil || n != 1 {
		return result, ErrReservationChanged
	}
	var employee any
	if employeeID > 0 {
		employee = employeeID
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO reservation_cancellations(claim_id,employee_id,cancelled_at,reason) VALUES(?,?,?,?)`,
		claimID, employee, stamp, strings.TrimSpace(reason)); err != nil {
		return result, err
	}
	if err = tx.Commit(); err != nil {
		return result, err
	}
	result.CancelledAt = stamp
	result.Message = "Reservierung für " + result.Place + " wurde storniert."
	return result, nil
}

func CreateReservation(ctx context.Context, db *sql.DB, input models.ReservationInput) (int64, error) {
	if len(input.Validate()) > 0 {
		return 0, ErrInvalidStorage
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	if input.Brand != "" {
		if err = validateVehicleBrand(ctx, tx, input.Brand); err != nil {
			return 0, err
		}
	}
	checked, err := checkPlace(ctx, tx, input.Area, input.Number, input.Name, input.Plate)
	if err != nil {
		return 0, err
	}
	// Matching an existing reservation permits conversion, never a second reservation.
	if checked.Status != "free" {
		return 0, ErrPlaceUnavailable
	}
	insertID := func(query string, args ...any) (int64, error) {
		r, e := tx.ExecContext(ctx, query, args...)
		if e != nil {
			return 0, e
		}
		return r.LastInsertId()
	}
	customer, err := insertID("INSERT INTO customers(name) VALUES(?)", input.Name)
	if err != nil {
		return 0, err
	}
	car := strings.TrimSpace(input.Brand + " " + input.Model)
	vehicle, err := insertID("INSERT INTO vehicles(customer_id,plate,car,brand,model) VALUES(?,?,?,?,?)", customer, input.Plate, car, input.Brand, input.Model)
	if err != nil {
		return 0, err
	}
	tire, err := insertID("INSERT INTO tire_sets(vehicle_id) VALUES(?)", vehicle)
	if err != nil {
		return 0, err
	}
	stamp := time.Now().UTC().Format(time.RFC3339Nano)
	claim, err := insertID("INSERT INTO storage_claims(place_id,tire_set_id,kind,status,updated_at,notes) VALUES(?,?,'reservation','active',?,?)", input.Place(), tire, stamp, input.Notes)
	if err != nil {
		return 0, err
	}
	if err = recordHistory(ctx, tx, claim, "reservation", stamp, input.EmployeeID); err != nil {
		return 0, err
	}
	if err = enqueueDocument(ctx, tx, claim, "reservation"); err != nil {
		return 0, err
	}
	if err = tx.Commit(); err != nil {
		return 0, err
	}
	return claim, nil
}
