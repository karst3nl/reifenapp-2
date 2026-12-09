package database

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/karst3nl/reifenapp-2/internal/models"
)

var ErrWheelContextInvalid = errors.New("Ungültiger Lagerplatz.")
var ErrWheelContextEmpty = errors.New("Dieser Lagerplatz ist frei. Es ist kein Radsatz eingelagert.")
var ErrWheelContextReserved = errors.New("Dieser Lagerplatz ist reserviert. Ein Radwechsel ist erst nach der Einlagerung möglich.")

type WheelContext struct {
	Place       string                      `json:"place"`
	Name        string                      `json:"name"`
	Plate       string                      `json:"plate"`
	Car         string                      `json:"car"`
	TireType    string                      `json:"tire_type"`
	RimType     string                      `json:"rim_type"`
	WithoutRims bool                        `json:"without_rims"`
	Front       models.TireSize             `json:"front"`
	Rear        models.TireSize             `json:"rear"`
	FrontDepth  string                      `json:"front_depth"`
	RearDepth   string                      `json:"rear_depth"`
	Accessories map[string]models.Accessory `json:"accessories"`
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
	var claim sql.NullInt64
	var kind, name, plate, car sql.NullString
	err := db.QueryRowContext(ctx, `SELECT s.id,s.kind,cu.name,v.plate,v.car
 FROM storage_places p
 LEFT JOIN storage_claims s ON s.place_id=p.id AND s.status='active'
 LEFT JOIN tire_sets t ON t.id=s.tire_set_id
 LEFT JOIN vehicles v ON v.id=t.vehicle_id
 LEFT JOIN customers cu ON cu.id=v.customer_id
 WHERE p.id=? AND p.enabled=1`, result.Place).Scan(&claim, &kind, &name, &plate, &car)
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
	return result, nil
}
