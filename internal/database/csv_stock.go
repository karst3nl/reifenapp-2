// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"

	"github.com/karst3nl/reifenapp-2/internal/importcsv"
)

const csvStockConflictWarning = "Letzter CSV-Vorgang würde einen aktuellen Bestand erzeugen; der Platz ist in der neuen App bereits belegt oder reserviert. Der bestehende Bestand bleibt unverändert."
const csvStockRecordedWarning = "Der Platz hat bereits Vorgänge in der neuen App. Der CSV-Bestand wird nicht erneut angelegt; die neueren App-Vorgänge bleiben maßgeblich."

type csvStockPlan struct {
	candidates map[int]importcsv.StockCandidate
	stock      int
	reserved   int
	conflicts  int
}

func appendCSVWarning(row *importcsv.Row, warning string) {
	for _, existing := range row.Warnings {
		if existing == warning {
			return
		}
	}
	row.Warnings = append(row.Warnings, warning)
}

// planCSVStock validates the reduced old state against the current catalogue
// and existing live claims. It never overwrites a claim created by the new app.
func planCSVStock(ctx context.Context, q batchQuerier, doc *importcsv.Document) (csvStockPlan, error) {
	plan := csvStockPlan{candidates: map[int]importcsv.StockCandidate{}}
	for _, candidate := range importcsv.DeriveStock(doc.Rows) {
		var enabled bool
		var active int
		err := q.QueryRowContext(ctx, `SELECT p.enabled,
		 (SELECT count(*) FROM storage_claims s WHERE s.place_id=p.id AND s.status='active')
		 FROM storage_places p WHERE p.id=?`, candidate.Place).Scan(&enabled, &active)
		if errors.Is(err, sql.ErrNoRows) {
			continue // The existing invalid-place warning explains the archive-only row.
		}
		if err != nil {
			return plan, err
		}
		if !enabled {
			continue
		}
		row := &doc.Rows[candidate.RowIndex]
		var existingClaim sql.NullInt64
		err = q.QueryRowContext(ctx, "SELECT claim_id FROM history_events WHERE import_key=?", row.Fingerprint).Scan(&existingClaim)
		if err == nil {
			continue // Duplicate archive event; never create an unlinked second claim.
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return plan, err
		}
		var recorded int
		if err = q.QueryRowContext(ctx, "SELECT count(*) FROM history_events WHERE place=? AND source='recorded'", candidate.Place).Scan(&recorded); err != nil {
			return plan, err
		}
		if recorded > 0 {
			plan.conflicts++
			appendCSVWarning(row, csvStockRecordedWarning)
			continue
		}
		if active > 0 {
			plan.conflicts++
			appendCSVWarning(row, csvStockConflictWarning)
			continue
		}
		plan.candidates[candidate.RowIndex] = candidate
		if candidate.Operation == "reservation" {
			plan.reserved++
		} else {
			plan.stock++
		}
	}
	return plan, nil
}

// createCSVStockClaim creates only native live records. The CSV event itself is
// inserted separately with the returned claim ID, keeping its CSV source and
// original payload while allowing normal new operations on this claim.
func createCSVStockClaim(ctx context.Context, tx *sql.Tx, row importcsv.Row, candidate importcsv.StockCandidate) (int64, error) {
	insertID := func(query string, args ...any) (int64, error) {
		result, err := tx.ExecContext(ctx, query, args...)
		if err != nil {
			return 0, err
		}
		return result.LastInsertId()
	}
	customer, err := insertID("INSERT INTO customers(name) VALUES(?)", row.Name)
	if err != nil {
		return 0, err
	}
	vehicle, err := insertID("INSERT INTO vehicles(customer_id,plate,car,brand,model) VALUES(?,?,?,'','')", customer, row.Plate, row.Car)
	if err != nil {
		return 0, err
	}
	tire, err := insertID("INSERT INTO tire_sets(vehicle_id) VALUES(?)", vehicle)
	if err != nil {
		return 0, err
	}
	kind := "occupancy"
	if candidate.Operation == "reservation" {
		kind = "reservation"
	}
	var claim int64
	if kind == "reservation" {
		claim, err = insertID("INSERT INTO storage_claims(place_id,tire_set_id,kind,status,updated_at,notes) VALUES(?,?,'reservation','active',?,?)", candidate.Place, tire, row.Date, row.Details.Notes)
	} else {
		claim, err = insertID("INSERT INTO storage_claims(place_id,tire_set_id,kind,status,updated_at) VALUES(?,?,'occupancy','active',?)", candidate.Place, tire, row.Date)
	}
	if err != nil {
		return 0, err
	}
	if kind == "reservation" {
		return claim, nil
	}
	if err = ensureAccessoryLocations(ctx, tx, row.Details.Accessories); err != nil {
		return 0, err
	}
	front, _ := json.Marshal(row.Details.Front)
	rear, _ := json.Marshal(row.Details.Rear)
	accessories, _ := json.Marshal(row.Details.Accessories)
	_, err = tx.ExecContext(ctx, `INSERT INTO storage_details(claim_id,tire_type,rim_type,front_size,rear_size,front_depth,rear_depth,accessories,mechanic,notes,operation)
	 VALUES(?,?,?,?,?,?,?,?,?,?,?)`, claim, row.Details.TireType, row.Details.RimType, string(front), string(rear), row.Details.FrontDepth, row.Details.RearDepth, string(accessories), row.Details.Mechanic, row.Details.Notes, candidate.Operation)
	if err != nil {
		return 0, err
	}
	return claim, nil
}

func csvOriginOperation(row importcsv.Row) string {
	for _, field := range row.Fields {
		if strings.EqualFold(strings.TrimSpace(field.Column), "TÄTIGKEIT") {
			return field.Value
		}
	}
	return ""
}
