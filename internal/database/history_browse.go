// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/karst3nl/reifenapp-2/internal/models"
)

var ErrInvalidHistoryFilter = errors.New("Ungültige Historienfilter.")

type HistoryFilter struct {
	Query, Operation, Status, Source string
	From, Until                      time.Time
	WarningsOnly                     bool
	Page, PageSize                   int
	Snapshot                         int64
}
type HistoryPage struct {
	Items      []models.SearchResult `json:"items"`
	Total      int                   `json:"total"`
	Page       int                   `json:"page"`
	PageSize   int                   `json:"page_size"`
	Pages      int                   `json:"pages"`
	Snapshot   int64                 `json:"snapshot"`
	Operations map[string]int        `json:"operations"`
}

// The event-id boundary keeps pagination stable while new events are recorded.
// Filtering and pagination happen in SQL; only the visible page is unmarshalled.
func BrowseHistory(ctx context.Context, db *sql.DB, f HistoryFilter) (HistoryPage, error) {
	result := HistoryPage{Items: []models.SearchResult{}, Page: f.Page, PageSize: f.PageSize, Snapshot: f.Snapshot, Operations: map[string]int{"storage": 0, "wheel_change": 0, "reservation": 0, "release": 0, "relocation": 0, "imported": 0}}
	if f.Page < 1 || f.Page > 1000000 || f.PageSize < 1 || f.PageSize > 100 {
		return result, ErrInvalidHistoryFilter
	}

	const cte = `WITH boundary AS (
 SELECT CASE WHEN ?=0 THEN COALESCE(MAX(id),0) ELSE ? END AS id FROM history_events
), latest AS (
 SELECT h.claim_id,MAX(h.id) AS id FROM history_events h CROSS JOIN boundary b
 WHERE h.claim_id IS NOT NULL AND h.id<=b.id GROUP BY h.claim_id
) `
	const from = ` FROM history_events h
 LEFT JOIN employees emp ON emp.id=h.employee_id
 LEFT JOIN storage_claims s ON s.id=h.claim_id
 LEFT JOIN latest l ON l.claim_id=h.claim_id
 JOIN history_index i ON i.event_id=h.id
 CROSS JOIN boundary b
 WHERE h.id<=b.id`

	args := []any{f.Snapshot, f.Snapshot}
	conditions := []string{}
	if f.Operation != "" {
		conditions = append(conditions, "h.operation=?")
		args = append(args, f.Operation)
	}
	if f.Source != "" {
		conditions = append(conditions, "h.source=?")
		args = append(args, f.Source)
	}
	if f.Status != "" {
		const active = `(s.status='active' AND h.operation!='release' AND h.id=l.id)`
		conditions = append(conditions, `(?='' OR
 (?='active' AND `+active+`) OR
 (?='closed' AND NOT `+active+` AND h.source!='csv') OR
 (?='archived' AND h.source='csv' AND COALESCE(`+active+`,0)=0))`)
		args = append(args, f.Status, f.Status, f.Status, f.Status)
	}
	q := normalize(strings.TrimSpace(f.Query))
	if q != "" {
		conditions = append(conditions, "instr(i.search_text,?)>0")
		args = append(args, q)
	}
	if f.WarningsOnly {
		conditions = append(conditions, "(i.warning_count>0 OR i.note_warning>0)")
	}
	// history_index carries the exact nanosecond instant, so the SQL filter and
	// pagination match the stored RFC3339Nano timestamp.
	if !f.From.IsZero() {
		conditions = append(conditions, "i.occurred_ns>=?")
		args = append(args, timeToNano(f.From))
	}
	if !f.Until.IsZero() {
		conditions = append(conditions, "i.occurred_ns<?")
		args = append(args, timeToNano(f.Until))
	}
	where := ""
	if len(conditions) > 0 {
		where = " AND " + strings.Join(conditions, " AND ")
	}

	operationRows, err := db.QueryContext(ctx, cte+"SELECT h.operation,count(*)"+from+where+" GROUP BY h.operation", args...)
	if err != nil {
		return result, err
	}
	for operationRows.Next() {
		var operation string
		var count int
		if err = operationRows.Scan(&operation, &count); err != nil {
			operationRows.Close()
			return result, err
		}
		result.Operations[operation] = count
		result.Total += count
	}
	if err = operationRows.Err(); err != nil {
		operationRows.Close()
		return result, err
	}
	if err = operationRows.Close(); err != nil {
		return result, err
	}

	offset := (f.Page - 1) * f.PageSize
	pageArgs := append(append([]any{}, args...), f.PageSize, offset)
	rows, err := db.QueryContext(ctx, cte+` SELECT h.id,COALESCE(h.claim_id,0),h.operation,h.occurred_at,h.place,h.name,h.plate,h.car,h.source,COALESCE(emp.name,''),h.payload,COALESCE(s.status,'archived'),
 COALESCE((s.status='active' AND h.operation!='release' AND h.id=l.id),0),b.id`+from+where+`
 ORDER BY i.occurred_ns DESC,h.id DESC LIMIT ? OFFSET ?`, pageArgs...)
	if err != nil {
		return result, err
	}
	defer rows.Close()
	for rows.Next() {
		var r models.SearchResult
		var claimID int64
		var payload string
		if err = rows.Scan(&r.EventID, &claimID, &r.Operation, &r.Date, &r.Place, &r.Name, &r.Plate, &r.Car, &r.Source, &r.Employee, &payload, &r.Status, &r.Active, &result.Snapshot); err != nil {
			return result, err
		}
		r.ClaimID = claimID
		if err = json.Unmarshal([]byte(payload), &r.Details); err != nil {
			return result, err
		}
		r.TreadWarnings = r.Details.TreadWarnings()
		r.Kind = "occupancy"
		if r.Operation == "reservation" {
			r.Kind = "reservation"
		}
		if r.Operation == "release" {
			r.Kind = "release"
		}
		if r.Source == "csv" && !r.Active {
			r.Kind = "archive"
		}
		populateResultDocumentURLs(&r, claimID)
		result.Items = append(result.Items, r)
	}
	result.Pages = (result.Total + f.PageSize - 1) / f.PageSize
	return result, rows.Err()
}
