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

var ErrInactivityMonths = errors.New("Die Frist muss zwischen 1 und 120 Monaten liegen.")

type InactivitySettings struct {
	Months int `json:"months"`
}
type InactivePlace struct {
	models.SearchResult
	LastMovement string `json:"last_movement"`
	Days         int    `json:"days"`
}
type InactivityReport struct {
	Months     int             `json:"months"`
	Count      int             `json:"count"`
	Unknown    int             `json:"unknown"`
	Items      []InactivePlace `json:"items"`
	NextCursor string          `json:"next_cursor,omitempty"`
	HasMore    bool            `json:"has_more"`
}

func ReadInactivitySettings(ctx context.Context, db *sql.DB) (InactivitySettings, error) {
	var settings InactivitySettings
	err := db.QueryRowContext(ctx, "SELECT months FROM inactivity_settings WHERE id=1").Scan(&settings.Months)
	return settings, err
}
func SaveInactivitySettings(ctx context.Context, db *sql.DB, settings InactivitySettings) error {
	if settings.Months < 1 || settings.Months > 120 {
		return ErrInactivityMonths
	}
	_, err := db.ExecContext(ctx, "UPDATE inactivity_settings SET months=? WHERE id=1", settings.Months)
	return err
}

// Only recorded events of the current occupancy prove physical movement.
// CSV archive records, reservations and reconstructed legacy timestamps do not.
func InactivePlaces(ctx context.Context, db *sql.DB, now time.Time) (InactivityReport, error) {
	result := InactivityReport{Items: []InactivePlace{}}
	settings, err := ReadInactivitySettings(ctx, db)
	if err != nil {
		return result, err
	}
	result.Months = settings.Months
	rows, err := db.QueryContext(ctx, `WITH latest AS (
 SELECT claim_id,MAX(id) AS id FROM history_events
 WHERE claim_id IS NOT NULL AND source='recorded' AND operation IN ('storage','wheel_change','relocation')
 GROUP BY claim_id
)
 SELECT COALESCE(h.id,0),s.id,s.place_id,COALESCE(h.name,c.name,''),COALESCE(h.plate,v.plate,''),COALESCE(h.car,v.car,''),COALESCE(h.operation,''),COALESCE(h.occurred_at,''),COALESCE(h.payload,'{}')
 FROM storage_claims s LEFT JOIN tire_sets t ON t.id=s.tire_set_id LEFT JOIN vehicles v ON v.id=t.vehicle_id LEFT JOIN customers c ON c.id=v.customer_id
 LEFT JOIN latest l ON l.claim_id=s.id
 LEFT JOIN history_events h ON h.id=l.id
 WHERE s.status='active' AND s.kind='occupancy'
  ORDER BY COALESCE(julianday(h.occurred_at),-1),s.place_id`)
	if err != nil {
		return result, err
	}
	defer rows.Close()
	location, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		return result, err
	}
	for rows.Next() {
		var item InactivePlace
		var claim int64
		var payload string
		if err = rows.Scan(&item.EventID, &claim, &item.Place, &item.Name, &item.Plate, &item.Car, &item.Operation, &item.Date, &payload); err != nil {
			return result, err
		}
		stamp, e := time.Parse(time.RFC3339Nano, item.Date)
		if e != nil || stamp.After(now) {
			result.Unknown++
			continue
		}
		if stamp.In(location).AddDate(0, settings.Months, 0).After(now) {
			continue
		}
		if err = json.Unmarshal([]byte(payload), &item.Details); err != nil {
			return result, err
		}
		item.LastMovement = item.Date
		item.Days = int(now.Sub(stamp).Hours() / 24)
		item.Active = true
		item.Status = "active"
		item.Kind = "occupancy"
		item.Source = "recorded"
		if item.Operation != "relocation" {
			item.ReceiptURL = models.ReceiptPath(claim, item.Operation)
		}
		item.TreadWarnings = item.Details.TreadWarnings()
		result.Items = append(result.Items, item)
	}
	result.Count = len(result.Items)
	return result, rows.Err()
}

func InactivePlaceSummary(ctx context.Context, db *sql.DB, now time.Time) (InactivityReport, error) {
	result := InactivityReport{Items: []InactivePlace{}}
	settings, err := ReadInactivitySettings(ctx, db)
	if err != nil {
		return result, err
	}
	result.Months = settings.Months
	rows, err := db.QueryContext(ctx, `WITH latest AS (
 SELECT claim_id,MAX(id) AS id FROM history_events
 WHERE claim_id IS NOT NULL AND source='recorded' AND operation IN ('storage','wheel_change','relocation')
 GROUP BY claim_id
)
 SELECT COALESCE(h.occurred_at,'')
	 FROM storage_claims s
	 LEFT JOIN latest l ON l.claim_id=s.id
	 LEFT JOIN history_events h ON h.id=l.id
	 WHERE s.status='active' AND s.kind='occupancy'`)
	if err != nil {
		return result, err
	}
	defer rows.Close()
	location, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		return result, err
	}
	for rows.Next() {
		var date string
		if err = rows.Scan(&date); err != nil {
			return result, err
		}
		stamp, parseErr := time.Parse(time.RFC3339Nano, date)
		if parseErr != nil || stamp.After(now) {
			result.Unknown++
			continue
		}
		if !stamp.In(location).AddDate(0, settings.Months, 0).After(now) {
			result.Count++
		}
	}
	return result, rows.Err()
}

func InactivePlacesPage(ctx context.Context, db *sql.DB, now time.Time, rawCursor string) (InactivityReport, error) {
	result := InactivityReport{Items: []InactivePlace{}}
	settings, err := ReadInactivitySettings(ctx, db)
	if err != nil {
		return result, err
	}
	result.Months = settings.Months
	cursor, err := decodeInactivityCursor(rawCursor)
	if err != nil {
		return result, err
	}
	query := `WITH latest AS (
	 SELECT claim_id,MAX(id) AS id FROM history_events
	 WHERE claim_id IS NOT NULL AND source='recorded' AND operation IN ('storage','wheel_change','relocation')
	 GROUP BY claim_id
	)
	 SELECT COALESCE(h.id,0),s.id,s.place_id,COALESCE(h.name,c.name,''),
	 COALESCE(h.plate,v.plate,''),COALESCE(h.car,v.car,''),COALESCE(h.operation,''),
	 COALESCE(h.occurred_at,''),COALESCE(h.payload,'{}')
	 FROM storage_claims s LEFT JOIN tire_sets t ON t.id=s.tire_set_id
	 LEFT JOIN vehicles v ON v.id=t.vehicle_id LEFT JOIN customers c ON c.id=v.customer_id
	 LEFT JOIN latest l ON l.claim_id=s.id
	 LEFT JOIN history_events h ON h.id=l.id
	 WHERE s.status='active' AND s.kind='occupancy'`
	args := []any{}
	if cursor != nil {
		query += ` AND (COALESCE(julianday(h.occurred_at),-1)>COALESCE(julianday(?),-1)
		 OR (COALESCE(julianday(h.occurred_at),-1)=COALESCE(julianday(?),-1) AND s.place_id>?))`
		args = append(args, cursor.date, cursor.date, cursor.place)
	}
	query += " ORDER BY COALESCE(julianday(h.occurred_at),-1),s.place_id"
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return result, err
	}
	defer rows.Close()
	location, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		return result, err
	}
	for rows.Next() {
		var item InactivePlace
		var claim int64
		var payload string
		if err = rows.Scan(&item.EventID, &claim, &item.Place, &item.Name, &item.Plate, &item.Car, &item.Operation, &item.Date, &payload); err != nil {
			return result, err
		}
		stamp, parseErr := time.Parse(time.RFC3339Nano, item.Date)
		if parseErr != nil || stamp.After(now) || stamp.In(location).AddDate(0, settings.Months, 0).After(now) {
			continue
		}
		if len(result.Items) == ResultPageSize {
			result.HasMore = true
			last := result.Items[len(result.Items)-1]
			result.NextCursor = encodeInactivityCursor(last.Date, last.Place)
			break
		}
		if err = json.Unmarshal([]byte(payload), &item.Details); err != nil {
			return result, err
		}
		item.LastMovement = item.Date
		item.Days = int(now.Sub(stamp).Hours() / 24)
		item.Active = true
		item.Status = "active"
		item.Kind = "occupancy"
		item.Source = "recorded"
		if item.Operation != "relocation" {
			item.ReceiptURL = models.ReceiptPath(claim, item.Operation)
		}
		item.TreadWarnings = item.Details.TreadWarnings()
		result.Items = append(result.Items, item)
	}
	result.Count = len(result.Items)
	return result, rows.Err()
}

type inactivityCursor struct {
	date  string
	place string
}

func encodeInactivityCursor(date, place string) string {
	return base64.RawURLEncoding.EncodeToString([]byte(date + "\n" + place))
}

func decodeInactivityCursor(value string) (*inactivityCursor, error) {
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
	if len(parts) != 2 || parts[1] == "" || len(parts[1]) > 32 {
		return nil, ErrInvalidResultCursor
	}
	if parts[0] != "" {
		if _, err = time.Parse(time.RFC3339Nano, parts[0]); err != nil {
			return nil, ErrInvalidResultCursor
		}
	}
	// A numeric suffix rejects empty or malformed place keys while allowing all
	// configured area identifiers.
	placeParts := strings.Split(parts[1], ".")
	if len(placeParts) != 2 {
		return nil, ErrInvalidResultCursor
	}
	if _, err = strconv.Atoi(placeParts[1]); err != nil {
		return nil, ErrInvalidResultCursor
	}
	return &inactivityCursor{date: parts[0], place: parts[1]}, nil
}
