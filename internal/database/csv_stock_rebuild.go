// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/karst3nl/reifenapp-2/internal/importcsv"
	"github.com/karst3nl/reifenapp-2/internal/models"
)

// CSVStockRebuildResult describes the non-destructive upgrade for CSV files
// imported by older app versions. New app operations always win over old CSV.
type CSVStockRebuildResult struct {
	Batches            int    `json:"batches"`
	Candidates         int    `json:"candidates"`
	Stock              int    `json:"stock"`
	Reservations       int    `json:"reservations"`
	Conflicts          int    `json:"conflicts"`
	Superseded         int    `json:"superseded"`
	AlreadyLinked      int    `json:"already_linked"`
	AccessoriesUpdated int    `json:"accessories_updated"`
	Backup             string `json:"backup,omitempty"`
}

type csvRebuildEvent struct {
	id      int64
	claimID sql.NullInt64
}

type csvRebuildCandidate struct {
	eventID int64
	row     importcsv.Row
	place   string
	kind    string
	claimID sql.NullInt64
}

type csvRebuildPlan struct {
	create     []csvRebuildCandidate
	repair     []csvRebuildCandidate
	candidates int
	conflicts  int
	superseded int
	already    int
}

// csvAccessoriesHaveValues reports whether the stored CSV row contains at
// least one usable accessory value. Rows without accessories must never
// overwrite native accessory data with an empty result.
func csvAccessoriesHaveValues(accessories map[string]models.Accessory) bool {
	for _, accessory := range accessories {
		if accessory.Present || strings.TrimSpace(accessory.Location) != "" {
			return true
		}
	}
	return false
}

// csvAccessoriesDiffer compares both accessory JSON documents canonically so
// formatting differences alone do not trigger a repair.
func csvAccessoriesDiffer(stored string, wanted map[string]models.Accessory) (bool, error) {
	current := map[string]models.Accessory{}
	if err := json.Unmarshal([]byte(stored), &current); err != nil {
		return false, err
	}
	if wanted == nil {
		wanted = map[string]models.Accessory{}
	}
	currentJSON, err := json.Marshal(current)
	if err != nil {
		return false, err
	}
	wantedJSON, err := json.Marshal(wanted)
	if err != nil {
		return false, err
	}
	return string(currentJSON) != string(wantedJSON), nil
}

// accessoryLocationMissing mirrors the append rules of ensureAccessoryLocations
// so a repair is only scheduled when a commit would really add a location.
func accessoryLocationMissing(options map[string][]string, accessories map[string]models.Accessory) bool {
	for _, key := range []string{"hubcaps", "bolts", "lock"} {
		accessory := accessories[key]
		if !accessory.Present {
			continue
		}
		location := strings.TrimSpace(accessory.Location)
		if location == "" || utf8.RuneCountInString(location) > 200 {
			continue
		}
		invalid := false
		for _, r := range location {
			if unicode.IsControl(r) {
				invalid = true
				break
			}
		}
		if invalid {
			continue
		}
		values := options[key]
		if len(values) >= 50 {
			continue
		}
		known := false
		for _, value := range values {
			if strings.EqualFold(strings.TrimSpace(value), location) {
				known = true
				break
			}
		}
		if !known {
			return true
		}
	}
	return false
}

func loadCSVRebuildCandidates(ctx context.Context, db *sql.DB) ([]csvRebuildCandidate, int, error) {
	events := map[string]csvRebuildEvent{}
	rows, err := db.QueryContext(ctx, "SELECT id,import_key,claim_id FROM history_events WHERE source='csv'")
	if err != nil {
		return nil, 0, err
	}
	for rows.Next() {
		var event csvRebuildEvent
		var key string
		if err = rows.Scan(&event.id, &key, &event.claimID); err != nil {
			rows.Close()
			return nil, 0, err
		}
		events[key] = event
	}
	if err = rows.Err(); err != nil {
		rows.Close()
		return nil, 0, err
	}
	if err = rows.Close(); err != nil {
		return nil, 0, err
	}

	batches, err := db.QueryContext(ctx, "SELECT id,raw_csv FROM csv_import_batches ORDER BY id")
	if err != nil {
		return nil, 0, err
	}
	defer batches.Close()
	latest := map[string]csvRebuildCandidate{}
	batchCount := 0
	for batches.Next() {
		var batchID int64
		var raw []byte
		if err = batches.Scan(&batchID, &raw); err != nil {
			return nil, 0, err
		}
		batchCount++
		doc, parseErr := importcsv.Parse(raw)
		if parseErr != nil {
			return nil, 0, fmt.Errorf("gespeicherte CSV %d: %w", batchID, parseErr)
		}
		for _, row := range doc.Rows {
			event, ok := events[row.Fingerprint]
			if !ok {
				return nil, 0, fmt.Errorf("CSV-Zeile %d aus Import %d fehlt in der Historie", row.Line, batchID)
			}
			if strings.TrimSpace(csvOriginOperation(row)) == "" {
				continue
			}
			switch row.Operation {
			case "storage", "wheel_change", "reservation":
				latest[row.Place] = csvRebuildCandidate{eventID: event.id, row: row, place: row.Place, kind: row.Operation, claimID: event.claimID}
			default:
				delete(latest, row.Place)
			}
		}
	}
	if err = batches.Err(); err != nil {
		return nil, 0, err
	}
	result := make([]csvRebuildCandidate, 0, len(latest))
	for _, candidate := range latest {
		result = append(result, candidate)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].eventID < result[j].eventID })
	return result, batchCount, nil
}

func planCSVStockRebuild(ctx context.Context, q batchQuerier, candidates []csvRebuildCandidate) (csvRebuildPlan, error) {
	plan := csvRebuildPlan{candidates: len(candidates)}
	var locationsRaw string
	if err := q.QueryRowContext(ctx, "SELECT locations FROM accessory_options WHERE id=1").Scan(&locationsRaw); err != nil {
		return plan, err
	}
	accessoryOptions := map[string][]string{}
	if err := json.Unmarshal([]byte(locationsRaw), &accessoryOptions); err != nil {
		return plan, err
	}
	for _, candidate := range candidates {
		var enabled bool
		var active sql.NullInt64
		err := q.QueryRowContext(ctx, `SELECT p.enabled,
		 (SELECT s.id FROM storage_claims s WHERE s.place_id=p.id AND s.status='active' LIMIT 1)
		 FROM storage_places p WHERE p.id=?`, candidate.place).Scan(&enabled, &active)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return plan, err
		}
		if !enabled {
			continue
		}
		var newer int
		if err = q.QueryRowContext(ctx, "SELECT count(*) FROM history_events WHERE place=? AND source='recorded'", candidate.place).Scan(&newer); err != nil {
			return plan, err
		}
		if newer > 0 {
			plan.superseded++
			continue
		}
		if active.Valid {
			if candidate.claimID.Valid && candidate.claimID.Int64 == active.Int64 {
				plan.already++
				if candidate.kind != "reservation" && csvAccessoriesHaveValues(candidate.row.Details.Accessories) {
					var corrections int
					if err = q.QueryRowContext(ctx, "SELECT count(*) FROM admin_stock_corrections WHERE claim_id=?", active.Int64).Scan(&corrections); err != nil {
						return plan, err
					}
					if corrections == 0 {
						var stored string
						err = q.QueryRowContext(ctx, "SELECT COALESCE(accessories,'{}') FROM storage_details WHERE claim_id=?", active.Int64).Scan(&stored)
						if err != nil && !errors.Is(err, sql.ErrNoRows) {
							return plan, err
						}
						// Missing storage_details stay untouched; only existing
						// rows are repaired.
						if err == nil {
							changed, compareErr := csvAccessoriesDiffer(stored, candidate.row.Details.Accessories)
							if compareErr != nil {
								return plan, compareErr
							}
							if changed || accessoryLocationMissing(accessoryOptions, candidate.row.Details.Accessories) {
								plan.repair = append(plan.repair, candidate)
							}
						}
					}
				}
			} else {
				plan.conflicts++
			}
			continue
		}
		if candidate.claimID.Valid {
			plan.superseded++
			continue
		}
		plan.create = append(plan.create, candidate)
	}
	return plan, nil
}

func PreviewCSVStockRebuild(ctx context.Context, db *sql.DB) (CSVStockRebuildResult, error) {
	result := CSVStockRebuildResult{}
	candidates, batches, err := loadCSVRebuildCandidates(ctx, db)
	if err != nil {
		return result, err
	}
	plan, err := planCSVStockRebuild(ctx, db, candidates)
	if err != nil {
		return result, err
	}
	result.Batches, result.Candidates = batches, plan.candidates
	result.Conflicts, result.Superseded, result.AlreadyLinked = plan.conflicts, plan.superseded, plan.already
	result.AccessoriesUpdated = len(plan.repair)
	for _, candidate := range plan.create {
		if candidate.kind == "reservation" {
			result.Reservations++
		} else {
			result.Stock++
		}
	}
	return result, nil
}

// RebuildCSVStock upgrades archive-only imports without deleting or rewriting
// history. It only adds a previously missing claim link and native live rows.
func RebuildCSVStock(ctx context.Context, db *sql.DB) (CSVStockRebuildResult, error) {
	result := CSVStockRebuildResult{}
	candidates, batches, err := loadCSVRebuildCandidates(ctx, db)
	if err != nil {
		return result, err
	}
	result.Batches = batches
	preview, err := planCSVStockRebuild(ctx, db, candidates)
	if err != nil {
		return result, err
	}
	result.Candidates, result.Conflicts = preview.candidates, preview.conflicts
	result.Superseded, result.AlreadyLinked = preview.superseded, preview.already
	result.AccessoriesUpdated = len(preview.repair)
	for _, candidate := range preview.create {
		if candidate.kind == "reservation" {
			result.Reservations++
		} else {
			result.Stock++
		}
	}
	if len(preview.create) == 0 && len(preview.repair) == 0 {
		return result, nil
	}
	backup, err := backupBeforeCSV(ctx, db)
	if err != nil {
		return result, err
	}
	result.Backup = filepath.Base(backup)
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return result, err
	}
	defer tx.Rollback()
	plan, err := planCSVStockRebuild(ctx, tx, candidates)
	if err != nil {
		return result, err
	}
	result.Candidates, result.Conflicts = plan.candidates, plan.conflicts
	result.Superseded, result.AlreadyLinked = plan.superseded, plan.already
	result.Stock, result.Reservations, result.AccessoriesUpdated = 0, 0, 0
	for _, candidate := range plan.create {
		stockCandidate := importcsv.StockCandidate{RowIndex: 0, Place: candidate.place, Operation: candidate.kind}
		claimID, createErr := createCSVStockClaim(ctx, tx, candidate.row, stockCandidate)
		if createErr != nil {
			return result, createErr
		}
		updated, updateErr := tx.ExecContext(ctx, "UPDATE history_events SET claim_id=? WHERE id=? AND source='csv' AND claim_id IS NULL", claimID, candidate.eventID)
		if updateErr != nil {
			return result, updateErr
		}
		n, updateErr := updated.RowsAffected()
		if updateErr != nil || n != 1 {
			return result, fmt.Errorf("CSV-Historienverknüpfung fehlgeschlagen")
		}
		if candidate.kind == "reservation" {
			result.Reservations++
		} else {
			result.Stock++
		}
	}
	for _, candidate := range plan.repair {
		if !candidate.claimID.Valid {
			return result, fmt.Errorf("CSV-Zubehörreparatur ohne Bestandsverknüpfung")
		}
		if err = ensureAccessoryLocations(ctx, tx, candidate.row.Details.Accessories); err != nil {
			return result, err
		}
		// The plan may have selected this candidate only because dropdown
		// locations were missing; then the stored JSON already matches.
		var stored string
		if err = tx.QueryRowContext(ctx, "SELECT COALESCE(accessories,'{}') FROM storage_details WHERE claim_id=?", candidate.claimID.Int64).Scan(&stored); err != nil {
			return result, err
		}
		changed, compareErr := csvAccessoriesDiffer(stored, candidate.row.Details.Accessories)
		if compareErr != nil {
			return result, compareErr
		}
		if changed {
			accessories, marshalErr := json.Marshal(candidate.row.Details.Accessories)
			if marshalErr != nil {
				return result, marshalErr
			}
			updated, updateErr := tx.ExecContext(ctx, "UPDATE storage_details SET accessories=? WHERE claim_id=?", string(accessories), candidate.claimID.Int64)
			if updateErr != nil {
				return result, updateErr
			}
			n, updateErr := updated.RowsAffected()
			if updateErr != nil || n != 1 {
				return result, fmt.Errorf("CSV-Zubehörreparatur fehlgeschlagen")
			}
		}
		result.AccessoriesUpdated++
	}
	if err = tx.Commit(); err != nil {
		return result, err
	}
	_, _ = db.ExecContext(ctx, "PRAGMA optimize")
	return result, nil
}
