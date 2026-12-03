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
	sqlQuery := `SELECT h.id,COALESCE(h.claim_id,0),h.place,h.name,h.plate,h.car,h.occurred_at,h.operation,
	 CASE h.operation WHEN 'reservation' THEN 'reservation' WHEN 'release' THEN 'release' ELSE 'occupancy' END,
	 COALESCE(s.status,'archived'),COALESCE((s.status='active' AND h.operation!='release' AND h.id=(SELECT MAX(e.id) FROM history_events e WHERE e.claim_id=h.claim_id)),0),h.source,h.payload
	 FROM history_events h LEFT JOIN storage_claims s ON s.id=h.claim_id
	 WHERE (?=0 OR (s.status='active' AND s.kind='occupancy' AND h.operation IN ('storage','wheel_change','relocation') AND h.id=(SELECT MAX(e.id) FROM history_events e WHERE e.claim_id=h.claim_id)))`
	args := []any{activeOnly}
	if cursor != nil {
		sqlQuery += ` AND (COALESCE(julianday(h.occurred_at),-1)<COALESCE(julianday(?),-1) OR
			(COALESCE(julianday(h.occurred_at),-1)=COALESCE(julianday(?),-1) AND h.id<?))`
		args = append(args, cursor.date, cursor.date, cursor.id)
	}
	sqlQuery += " ORDER BY COALESCE(julianday(h.occurred_at),-1) DESC,h.id DESC"
	rows, err := db.QueryContext(ctx, sqlQuery, args...)
	if err != nil {
		return result, err
	}
	defer rows.Close()

	for rows.Next() {
		var item models.SearchResult
		var claimID int64
		var payload string
		if err = rows.Scan(&item.EventID, &claimID, &item.Place, &item.Name, &item.Plate, &item.Car, &item.Date, &item.Operation, &item.Kind, &item.Status, &item.Active, &item.Source, &payload); err != nil {
			return result, err
		}
		if item.Source == "csv" {
			item.Kind = "archive"
		}
		if claimID > 0 && item.Operation != "relocation" {
			item.ReceiptURL = models.ReceiptPath(claimID, item.Operation)
		}
		if err = json.Unmarshal([]byte(payload), &item.Details); err != nil {
			return result, err
		}
		label := map[string]string{"storage": "Neueinlagerung", "wheel_change": "Radwechsel", "reservation": "Reservierung", "release": "Auslagerung", "relocation": "Umlagerung", "imported": "Altvorgang"}[item.Operation]
		if query != "" && !searchResultMatches(item, label, query) {
			continue
		}
		item.TreadWarnings = item.Details.TreadWarnings()
		if warningsOnly && len(item.TreadWarnings) == 0 {
			continue
		}
		if len(result.Items) == ResultPageSize {
			result.HasMore = true
			result.NextCursor = encodeResultCursor(result.Items[len(result.Items)-1])
			break
		}
		result.Items = append(result.Items, item)
	}
	return result, rows.Err()
}

func searchResultMatches(item models.SearchResult, label, query string) bool {
	extra := ""
	if item.Details.Import != nil {
		for _, field := range item.Details.Import.Fields {
			extra += " " + field.Value
		}
	}
	return strings.Contains(normalize(label), query) ||
		strings.Contains(normalize(item.Name), query) ||
		strings.Contains(normalize(item.Plate), query) ||
		strings.Contains(normalize(item.Place), query) ||
		strings.Contains(normalize(item.Car), query) ||
		(item.Details.Relocation != nil && (strings.Contains(normalize(item.Details.Relocation.FromPlace), query) || strings.Contains(normalize(item.Details.Relocation.ToPlace), query))) ||
		strings.Contains(normalize(extra), query)
}

// TreadWarningSummary counts active warned sets without retaining result rows.
func TreadWarningSummary(ctx context.Context, db *sql.DB) (int, int, error) {
	rows, err := db.QueryContext(ctx, `SELECT h.payload FROM history_events h
	 JOIN storage_claims s ON s.id=h.claim_id
	 WHERE s.status='active' AND s.kind='occupancy' AND h.operation IN ('storage','wheel_change','relocation') AND h.id=(SELECT MAX(e.id) FROM history_events e WHERE e.claim_id=h.claim_id)`)
	if err != nil {
		return 0, 0, err
	}
	defer rows.Close()
	count, axles := 0, 0
	for rows.Next() {
		var payload string
		if err = rows.Scan(&payload); err != nil {
			return 0, 0, err
		}
		var details models.SearchDetails
		if err = json.Unmarshal([]byte(payload), &details); err != nil {
			return 0, 0, err
		}
		warnings := details.TreadWarnings()
		if len(warnings) > 0 {
			count++
			axles += len(warnings)
		}
	}
	return count, axles, rows.Err()
}
