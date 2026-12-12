// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/karst3nl/reifenapp-2/internal/models"
)

var ErrWheelContextInvalid = errors.New("Ungültiger Lagerplatz.")
var ErrWheelContextEmpty = errors.New("Dieser Lagerplatz ist frei. Es ist kein Radsatz eingelagert.")
var ErrWheelContextReserved = errors.New("Dieser Lagerplatz ist reserviert. Ein Radwechsel ist erst nach der Einlagerung möglich.")
var ErrWheelContextMultiple = errors.New("Dieser Lagerplatz ist mehrfach belegt. Bitte zuerst die Doppelbelegung durch einen Admin bereinigen.")

type WheelContext struct {
	Place         string                      `json:"place"`
	Name          string                      `json:"name"`
	Plate         string                      `json:"plate"`
	Car           string                      `json:"car"`
	TireType      string                      `json:"tire_type"`
	RimType       string                      `json:"rim_type"`
	WithoutRims   bool                        `json:"without_rims"`
	Front         models.TireSize             `json:"front"`
	Rear          models.TireSize             `json:"rear"`
	FrontDepth    string                      `json:"front_depth"`
	RearDepth     string                      `json:"rear_depth"`
	OtherTireType string                      `json:"other_tire_type,omitempty"`
	OtherFront    models.TireSize             `json:"other_front"`
	OtherRear     models.TireSize             `json:"other_rear"`
	Accessories   map[string]models.Accessory `json:"accessories"`
}

// WheelChangeContext returns the currently stored wheel set of an occupied place.
func WheelChangeContext(ctx context.Context, db *sql.DB, area string, number int) (WheelContext, error) {
	result := WheelContext{
		Place:       fmt.Sprintf("%s.%d", area, number),
		Accessories: map[string]models.Accessory{},
	}
	if !areaCode.MatchString(area) || number < 1 || number > 100000 {
		return result, ErrWheelContextInvalid
	}
	var activeClaims int
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM storage_claims WHERE place_id=? AND status='active'", result.Place).Scan(&activeClaims); err != nil {
		return result, err
	}
	if activeClaims > 1 {
		return result, ErrWheelContextMultiple
	}
	var claim, vehicleID sql.NullInt64
	var kind, name, plate, car sql.NullString
	err := db.QueryRowContext(ctx, `SELECT s.id,s.kind,cu.name,v.plate,v.car,v.id
 FROM storage_places p
 LEFT JOIN storage_claims s ON s.place_id=p.id AND s.status='active'
 LEFT JOIN tire_sets t ON t.id=s.tire_set_id
 LEFT JOIN vehicles v ON v.id=t.vehicle_id
 LEFT JOIN customers cu ON cu.id=v.customer_id
 WHERE p.id=? AND p.enabled=1`, result.Place).Scan(&claim, &kind, &name, &plate, &car, &vehicleID)
	if errors.Is(err, sql.ErrNoRows) {
		return result, ErrWheelContextInvalid
	}
	if err != nil {
		return result, err
	}
	if !claim.Valid {
		return result, ErrWheelContextEmpty
	}
	if kind.String == "reservation" {
		return result, ErrWheelContextReserved
	}
	result.Name = name.String
	result.Plate = plate.String
	result.Car = car.String
	var front, rear, accessories string
	var withoutRims int
	err = db.QueryRowContext(ctx, `SELECT tire_type,rim_type,without_rims,front_size,rear_size,front_depth,rear_depth,accessories
 FROM storage_details WHERE claim_id=?`, claim.Int64).Scan(&result.TireType, &result.RimType, &withoutRims, &front, &rear, &result.FrontDepth, &result.RearDepth, &accessories)
	if errors.Is(err, sql.ErrNoRows) {
		return result, nil
	}
	if err != nil {
		return result, err
	}
	result.WithoutRims = withoutRims != 0
	// Historical or manually repaired rows may carry incomplete JSON. Missing
	// values stay empty so the wizard can still show the customer and vehicle.
	_ = json.Unmarshal([]byte(front), &result.Front)
	_ = json.Unmarshal([]byte(rear), &result.Rear)
	if err = json.Unmarshal([]byte(accessories), &result.Accessories); err != nil || result.Accessories == nil {
		result.Accessories = map[string]models.Accessory{}
	}
	targetType := map[string]string{"sommer": "Winter", "winter": "Sommer"}[strings.ToLower(strings.TrimSpace(result.TireType))]
	if targetType != "" && vehicleID.Valid {
		result.OtherTireType = targetType
		var otherFront, otherRear string
		err = db.QueryRowContext(ctx, `SELECT d.front_size,d.rear_size
 FROM storage_claims c
 JOIN tire_sets t ON t.id=c.tire_set_id
 JOIN storage_details d ON d.claim_id=c.id
 WHERE t.vehicle_id=? AND lower(trim(d.tire_type))=lower(?) AND c.id<>?
 ORDER BY c.id DESC LIMIT 1`, vehicleID.Int64, targetType, claim.Int64).Scan(&otherFront, &otherRear)
		if err == nil {
			_ = json.Unmarshal([]byte(otherFront), &result.OtherFront)
			_ = json.Unmarshal([]byte(otherRear), &result.OtherRear)
		} else if !errors.Is(err, sql.ErrNoRows) {
			return result, err
		}
	}
	return result, nil
}
