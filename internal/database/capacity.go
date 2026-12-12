// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

var ErrCapacityKind = errors.New("Bitte frei, reserviert oder belegt wählen.")

type Capacity struct {
	Total    int `json:"total"`
	Reserved int `json:"reserved"`
	Occupied int `json:"occupied"`
	Free     int `json:"free"`
}

type CapacityPlace struct {
	Place      string `json:"place"`
	ClaimID    int64  `json:"claim_id,omitempty"`
	Name       string `json:"name,omitempty"`
	Plate      string `json:"plate,omitempty"`
	Car        string `json:"car,omitempty"`
	TireType   string `json:"tire_type,omitempty"`
	ReservedAt string `json:"reserved_at,omitempty"`
}

type CapacityGroup struct {
	Area        string          `json:"area"`
	FirstNumber int             `json:"first_number"`
	LastNumber  int             `json:"last_number"`
	Count       int             `json:"count"`
	Places      []string        `json:"places,omitempty"`
	Items       []CapacityPlace `json:"items,omitempty"`
}

type CapacityPlaceList struct {
	Kind   string          `json:"kind"`
	Total  int             `json:"total"`
	Groups []CapacityGroup `json:"groups"`
}

// Count enabled places once, excluding historical and inactive claims.
func StorageCapacity(ctx context.Context, db *sql.DB) (Capacity, error) {
	var result Capacity
	err := db.QueryRowContext(ctx, `SELECT
 (SELECT count(*) FROM storage_places WHERE enabled=1),
 (SELECT count(*) FROM storage_claims c JOIN storage_places p ON p.id=c.place_id WHERE p.enabled=1 AND c.status='active' AND c.kind='reservation'),
 (SELECT count(*) FROM storage_claims c JOIN storage_places p ON p.id=c.place_id WHERE p.enabled=1 AND c.status='active' AND c.kind='occupancy'),
 (SELECT count(*) FROM storage_places p WHERE p.enabled=1
   AND NOT EXISTS(SELECT 1 FROM storage_claims c WHERE c.place_id=p.id AND c.status='active'))`).
		Scan(&result.Total, &result.Reserved, &result.Occupied, &result.Free)
	return result, err
}

// CapacityPlaces lists enabled free, actively reserved or occupied places grouped by area.
func CapacityPlaces(ctx context.Context, db *sql.DB, kind string) (CapacityPlaceList, error) {
	result := CapacityPlaceList{Kind: kind, Groups: []CapacityGroup{}}
	switch kind {
	case "free":
		return capacityFreePlaces(ctx, db)
	case "reserved":
		return capacityReservedPlaces(ctx, db)
	case "occupied":
		return capacityOccupiedPlaces(ctx, db)
	default:
		return result, ErrCapacityKind
	}
}

func capacityFreePlaces(ctx context.Context, db *sql.DB) (CapacityPlaceList, error) {
	result := CapacityPlaceList{Kind: "free", Groups: []CapacityGroup{}}
	rows, err := db.QueryContext(ctx, `SELECT p.area,p.number,a.first_number,a.last_number
 FROM storage_places p JOIN storage_areas a ON a.code=p.area
 LEFT JOIN storage_claims c ON c.place_id=p.id AND c.status='active'
 WHERE p.enabled=1 AND c.id IS NULL
 ORDER BY p.area,p.number`)
	if err != nil {
		return result, err
	}
	defer rows.Close()
	group := -1
	for rows.Next() {
		var area string
		var number, first, last int
		if err = rows.Scan(&area, &number, &first, &last); err != nil {
			return result, err
		}
		if group < 0 || result.Groups[group].Area != area {
			result.Groups = append(result.Groups, CapacityGroup{Area: area, FirstNumber: first, LastNumber: last})
			group = len(result.Groups) - 1
		}
		entry := &result.Groups[group]
		entry.Places = append(entry.Places, fmt.Sprintf("%s.%d", area, number))
		entry.Count = len(entry.Places)
		result.Total++
	}
	return result, rows.Err()
}

func capacityReservedPlaces(ctx context.Context, db *sql.DB) (CapacityPlaceList, error) {
	result := CapacityPlaceList{Kind: "reserved", Groups: []CapacityGroup{}}
	rows, err := db.QueryContext(ctx, `SELECT p.area,p.number,a.first_number,a.last_number,
 c.id,COALESCE(cu.name,''),COALESCE(v.plate,''),COALESCE(v.car,''),c.updated_at
 FROM storage_places p JOIN storage_areas a ON a.code=p.area
 JOIN storage_claims c ON c.place_id=p.id AND c.status='active' AND c.kind='reservation'
 LEFT JOIN tire_sets t ON t.id=c.tire_set_id
 LEFT JOIN vehicles v ON v.id=t.vehicle_id
 LEFT JOIN customers cu ON cu.id=v.customer_id
 WHERE p.enabled=1
 ORDER BY p.area,p.number`)
	if err != nil {
		return result, err
	}
	defer rows.Close()
	group := -1
	for rows.Next() {
		var area, name, plate, car, reservedAt string
		var number, first, last int
		var claimID int64
		if err = rows.Scan(&area, &number, &first, &last, &claimID, &name, &plate, &car, &reservedAt); err != nil {
			return result, err
		}
		if group < 0 || result.Groups[group].Area != area {
			result.Groups = append(result.Groups, CapacityGroup{Area: area, FirstNumber: first, LastNumber: last})
			group = len(result.Groups) - 1
		}
		entry := &result.Groups[group]
		entry.Items = append(entry.Items, CapacityPlace{
			Place:      fmt.Sprintf("%s.%d", area, number),
			ClaimID:    claimID,
			Name:       name,
			Plate:      plate,
			Car:        car,
			ReservedAt: reservedAt,
		})
		entry.Count = len(entry.Items)
		result.Total++
	}
	return result, rows.Err()
}

func capacityOccupiedPlaces(ctx context.Context, db *sql.DB) (CapacityPlaceList, error) {
	result := CapacityPlaceList{Kind: "occupied", Groups: []CapacityGroup{}}
	rows, err := db.QueryContext(ctx, `SELECT p.area,p.number,a.first_number,a.last_number,
 c.id,COALESCE(cu.name,''),COALESCE(v.plate,''),COALESCE(v.car,''),COALESCE(d.tire_type,'')
 FROM storage_places p JOIN storage_areas a ON a.code=p.area
 JOIN storage_claims c ON c.place_id=p.id AND c.status='active' AND c.kind='occupancy'
 LEFT JOIN tire_sets t ON t.id=c.tire_set_id
 LEFT JOIN vehicles v ON v.id=t.vehicle_id
 LEFT JOIN customers cu ON cu.id=v.customer_id
 LEFT JOIN storage_details d ON d.claim_id=c.id
 WHERE p.enabled=1
 ORDER BY p.area,p.number`)
	if err != nil {
		return result, err
	}
	defer rows.Close()
	group := -1
	for rows.Next() {
		var area, name, plate, car, tireType string
		var number, first, last int
		var claimID int64
		if err = rows.Scan(&area, &number, &first, &last, &claimID, &name, &plate, &car, &tireType); err != nil {
			return result, err
		}
		if group < 0 || result.Groups[group].Area != area {
			result.Groups = append(result.Groups, CapacityGroup{Area: area, FirstNumber: first, LastNumber: last})
			group = len(result.Groups) - 1
		}
		entry := &result.Groups[group]
		entry.Items = append(entry.Items, CapacityPlace{
			Place:    fmt.Sprintf("%s.%d", area, number),
			ClaimID:  claimID,
			Name:     name,
			Plate:    plate,
			Car:      car,
			TireType: tireType,
		})
		entry.Count = len(entry.Items)
		result.Total++
	}
	return result, rows.Err()
}
