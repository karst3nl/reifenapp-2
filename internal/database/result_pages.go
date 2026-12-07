package database

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/karst3nl/reifenapp-2/internal/models"
)

const ResultPageSize = 25

var ErrInvalidResultCursor = errors.New("Ungültiger Seitenzeiger.")

type ResultPage struct {
	Items      []models.SearchResult `json:"items"`
	NextCursor string                `json:"next_cursor,omitempty"`
	HasMore    bool                  `json:"has_more"`
}

type resultCursor struct {
	date string
	id   int64
}

func decodeResultCursor(value string) (*resultCursor, error) {
	if value == "" {
		return nil, nil
	}
	if len(value) > 256 {
		return nil, ErrInvalidResultCursor
	}
	raw, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil {
		return nil, ErrInvalidResultCursor
	}
	parts := strings.SplitN(string(raw), "\n", 2)
	if len(parts) != 2 {
		return nil, ErrInvalidResultCursor
	}
	if parts[0] != "" {
		if _, err = time.Parse(time.RFC3339Nano, parts[0]); err != nil {
			return nil, ErrInvalidResultCursor
		}
	}
	id, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil || id < 1 {
		return nil, ErrInvalidResultCursor
	}
	return &resultCursor{date: parts[0], id: id}, nil
}

func encodeResultCursor(item models.SearchResult) string {
	raw := item.Date + "\n" + strconv.FormatInt(item.EventID, 10)
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

// SearchPage reads only one page of result objects at a time. The keyset cursor
// keeps later pages from rescanning already-returned events.
func SearchPage(ctx context.Context, db *sql.DB, query, cursor string) (ResultPage, error) {
	query = normalize(strings.TrimSpace(query))
	if query == "" {
		return ResultPage{Items: []models.SearchResult{}}, nil
	}
	return resultPage(ctx, db, query, false, false, cursor)
}

func TreadWarningPage(ctx context.Context, db *sql.DB, activeOnly bool, cursor string) (ResultPage, error) {
	return resultPage(ctx, db, "", true, activeOnly, cursor)
}

func resultPage(ctx context.Context, db *sql.DB, query string, warningsOnly, activeOnly bool, rawCursor string) (ResultPage, error) {
	result := ResultPage{Items: []models.SearchResult{}}
	cursor, err := decodeResultCursor(rawCursor)
	if err != nil {
		return result, err
	}
	sqlQuery := `WITH latest AS (
 SELECT claim_id,MAX(id) AS id FROM history_events WHERE claim_id IS NOT NULL GROUP BY claim_id
)
 SELECT h.id,COALESCE(h.claim_id,0),h.place,h.name,h.plate,h.car,h.occurred_at,h.operation,
 CASE h.operation WHEN 'reservation' THEN 'reservation' WHEN 'release' THEN 'release' ELSE 'occupancy' END,
 COALESCE(s.status,'archived'),COALESCE((s.status='active' AND h.operation!='release' AND h.id=l.id),0),h.source,COALESCE(emp.name,''),h.payload
 FROM history_events h
 LEFT JOIN employees emp ON emp.id=h.employee_id
 LEFT JOIN storage_claims s ON s.id=h.claim_id
 LEFT JOIN latest l ON l.claim_id=h.claim_id
 JOIN history_index i ON i.event_id=h.id
 WHERE (?=0 OR (s.status='active' AND s.kind='occupancy' AND h.operation IN ('storage','wheel_change','relocation') AND h.id=l.id))`
	args := []any{activeOnly}
	if query != "" {
		sqlQuery += ` AND instr(i.search_text,?)>0`
		args = append(args, query)
	}
	if warningsOnly {
		sqlQuery += ` AND (i.warning_count>0 OR i.note_warning>0)`
	}
	if cursor != nil {
		sqlQuery += ` AND (i.occurred_ns<? OR (i.occurred_ns=? AND h.id<?))`
		args = append(args, unixNano(cursor.date), unixNano(cursor.date), cursor.id)
	}
	sqlQuery += " ORDER BY i.occurred_ns DESC,h.id DESC LIMIT ?"
	args = append(args, ResultPageSize+1)
	rows, err := db.QueryContext(ctx, sqlQuery, args...)
	if err != nil {
		return result, err
	}
	defer rows.Close()

	for rows.Next() {
		var item models.SearchResult
		var claimID int64
		var payload string
		if err = rows.Scan(&item.EventID, &claimID, &item.Place, &item.Name, &item.Plate, &item.Car, &item.Date, &item.Operation, &item.Kind, &item.Status, &item.Active, &item.Source, &item.Employee, &payload); err != nil {
			return result, err
		}
		if len(result.Items) == ResultPageSize {
			result.HasMore = true
			result.NextCursor = encodeResultCursor(result.Items[len(result.Items)-1])
			break
		}
		if item.Source == "csv" && !item.Active {
			item.Kind = "archive"
		}
		if claimID > 0 && item.Source != "csv" && item.Operation != "relocation" {
			item.ReceiptURL = models.ReceiptPath(claimID, item.Operation)
		}
		if err = json.Unmarshal([]byte(payload), &item.Details); err != nil {
			return result, err
		}
		item.TreadWarnings = item.Details.TreadWarnings()
		result.Items = append(result.Items, item)
	}
	return result, rows.Err()
}

// TreadWarningSummary counts active warned sets without retaining result rows.
func TreadWarningSummary(ctx context.Context, db *sql.DB) (int, int, error) {
	var count, axles int
	err := db.QueryRowContext(ctx, `WITH latest AS (
 SELECT claim_id,MAX(id) AS id FROM history_events WHERE claim_id IS NOT NULL GROUP BY claim_id
)
 SELECT count(*),COALESCE(sum(i.warning_count),0)
 FROM history_events h
 JOIN storage_claims s ON s.id=h.claim_id
 JOIN latest l ON l.claim_id=h.claim_id
 JOIN history_index i ON i.event_id=h.id
 WHERE s.status='active' AND s.kind='occupancy'
  AND h.operation IN ('storage','wheel_change','relocation') AND h.id=l.id
  AND (i.warning_count>0 OR i.note_warning>0)`).Scan(&count, &axles)
	return count, axles, err
}
