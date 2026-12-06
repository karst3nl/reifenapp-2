package database

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"github.com/karst3nl/reifenapp-2/internal/models"
)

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
	claim, err := insertID("INSERT INTO storage_claims(place_id,tire_set_id,kind,status,updated_at) VALUES(?,?,'reservation','active',?)", input.Place(), tire, stamp)
	if err != nil {
		return 0, err
	}
	if err = recordHistory(ctx, tx, claim, "reservation", stamp, input.EmployeeID); err != nil {
		return 0, err
	}
	if err = tx.Commit(); err != nil {
		return 0, err
	}
	return claim, nil
}
