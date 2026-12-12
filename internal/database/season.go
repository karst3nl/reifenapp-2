// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/karst3nl/reifenapp-2/internal/models"
)

const SeasonUnknownPageSize = 50

const seasonMaxRangeDays = 366

var (
	ErrSeasonInput    = errors.New("Saisoneinstellungen sind ungültig.")
	ErrSeasonRevision = errors.New("Saisoneinstellungen wurden zwischenzeitlich geändert. Bitte neu laden.")
)

// SeasonSettings mirrors one row of season_settings. StartsOn and EndsOn are
// inclusive calendar dates in the workshop time zone.
type SeasonSettings struct {
	Custom   bool   `json:"custom"`
	Label    string `json:"label"`
	Kind     string `json:"kind"`
	StartsOn string `json:"starts_on"`
	EndsOn   string `json:"ends_on"`
	Revision int    `json:"revision"`
}

func seasonInputError(format string, args ...any) error {
	return fmt.Errorf("%w %s", ErrSeasonInput, fmt.Sprintf(format, args...))
}

func normalizeSeasonSettings(settings SeasonSettings) (SeasonSettings, error) {
	settings.Label = strings.TrimSpace(settings.Label)
	settings.Kind = strings.ToLower(strings.TrimSpace(settings.Kind))
	settings.StartsOn = strings.TrimSpace(settings.StartsOn)
	settings.EndsOn = strings.TrimSpace(settings.EndsOn)
	if utf8.RuneCountInString(settings.Label) > 80 {
		return settings, seasonInputError("Die Saisonbezeichnung darf höchstens 80 Zeichen lang sein.")
	}
	for _, r := range settings.Label {
		if unicode.IsControl(r) {
			return settings, seasonInputError("Die Saisonbezeichnung enthält unzulässige Zeichen.")
		}
	}
	if settings.Kind != "" && settings.Kind != "summer" && settings.Kind != "winter" {
		return settings, seasonInputError("Saisonart muss summer oder winter sein.")
	}
	if settings.Custom {
		if settings.Kind != "summer" && settings.Kind != "winter" {
			return settings, seasonInputError("Bitte Sommer oder Winter als Saisonart wählen.")
		}
		if settings.Label == "" {
			return settings, seasonInputError("Eine Saisonbezeichnung ist erforderlich.")
		}
	}
	// Dates are only required for a fixed range, but any supplied date pair is
	// validated so a later toggle to custom cannot activate a broken range.
	if !settings.Custom && settings.StartsOn == "" && settings.EndsOn == "" {
		return settings, nil
	}
	start, err := time.ParseInLocation(models.SeasonDateLayout, settings.StartsOn, workshopLocation())
	if err != nil {
		return settings, seasonInputError("Startdatum muss im Format JJJJ-MM-TT angegeben werden.")
	}
	end, err := time.ParseInLocation(models.SeasonDateLayout, settings.EndsOn, workshopLocation())
	if err != nil {
		return settings, seasonInputError("Enddatum muss im Format JJJJ-MM-TT angegeben werden.")
	}
	if !end.After(start) {
		return settings, seasonInputError("Das Saisonende muss nach dem Startdatum liegen.")
	}
	if end.After(start.AddDate(0, 0, seasonMaxRangeDays-1)) {
		return settings, seasonInputError("Der Saisonbereich darf höchstens %d Tage umfassen.", seasonMaxRangeDays)
	}
	return settings, nil
}

func workshopLocation() *time.Location {
	location, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		return time.UTC
	}
	return location
}

func LoadSeasonSettings(ctx context.Context, db *sql.DB) (SeasonSettings, error) {
	var settings SeasonSettings
	err := db.QueryRowContext(ctx, "SELECT custom,label,kind,starts_on,ends_on,revision FROM season_settings WHERE id=1").
		Scan(&settings.Custom, &settings.Label, &settings.Kind, &settings.StartsOn, &settings.EndsOn, &settings.Revision)
	return settings, err
}

func SaveSeasonSettings(ctx context.Context, db *sql.DB, settings SeasonSettings) (SeasonSettings, error) {
	if settings.Revision < 1 {
		return SeasonSettings{}, ErrSeasonRevision
	}
	settings, err := normalizeSeasonSettings(settings)
	if err != nil {
		return SeasonSettings{}, err
	}
	result, err := db.ExecContext(ctx, `UPDATE season_settings
 SET custom=?,label=?,kind=?,starts_on=?,ends_on=?,revision=revision+1,updated_at=?
 WHERE id=1 AND revision=?`,
		settings.Custom, settings.Label, settings.Kind, settings.StartsOn, settings.EndsOn,
		time.Now().UTC().Format(time.RFC3339Nano), settings.Revision)
	if err != nil {
		return SeasonSettings{}, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return SeasonSettings{}, err
	}
	if affected != 1 {
		return SeasonSettings{}, ErrSeasonRevision
	}
	settings.Revision++
	return settings, nil
}

// CurrentSeason loads the administrator's settings and resolves today's
// effective season. If custom is enabled but today is outside the fixed range,
// the returned Season has Active=false and the label "Kein aktiver
// Saisonbereich"; callers must not substitute the automatic season.
func CurrentSeason(ctx context.Context, db *sql.DB, now time.Time) (models.Season, error) {
	settings, err := LoadSeasonSettings(ctx, db)
	if err != nil {
		return models.Season{}, err
	}
	return models.CurrentSeasonFor(now, settings.Custom, settings.Kind, settings.Label, settings.StartsOn, settings.EndsOn)
}

const (
	SeasonUnknownTireTypeMissing = "reifenart_fehlt"
	SeasonUnknownCSVStock        = "csv_bestand_ohne_app_radwechsel"
	SeasonUnknownLegacyStock     = "altbestand_ohne_radwechsel"
	SeasonUnknownNoWheelChange   = "kein_radwechsel_in_saison"
)

type SeasonProgress struct {
	Season       models.Season `json:"season"`
	Completed    int           `json:"completed"`
	CSVCompleted int           `json:"csv_completed"`
	Open         int           `json:"open"`
	Total        int           `json:"total"`
	Unknown      int           `json:"unknown"`
	AllSeason    int           `json:"all_season"`
	Active       int           `json:"active"`
}

// SeasonUnknownItem explains one active occupancy that cannot be assigned to a
// wheel change of the current season. Progress and list use the same rules.
type SeasonUnknownItem struct {
	ClaimID   int64  `json:"claim_id"`
	Place     string `json:"place"`
	Name      string `json:"name"`
	Plate     string `json:"plate"`
	Car       string `json:"car"`
	TireType  string `json:"tire_type"`
	Operation string `json:"operation"`
	Date      string `json:"date"`
	Source    string `json:"source"`
	Reason    string `json:"reason"`
}

type SeasonUnknownReport struct {
	Count      int                 `json:"count"`
	Items      []SeasonUnknownItem `json:"items"`
	HasMore    bool                `json:"has_more"`
	NextCursor string              `json:"next_cursor,omitempty"`
}

// Seasonal progress describes current occupied sets, not reservations or an
// inferred physical swap. A wheel-change booking is the evidence for completion.
// Imported CSV wheel changes of the season count once, provided no recorded
// event with the same customer/vehicle, place and day already exists.
func CurrentSeasonProgress(ctx context.Context, db *sql.DB, now time.Time) (SeasonProgress, error) {
	progress, _, err := currentSeasonState(ctx, db, now)
	return progress, err
}

func SeasonUnknownPage(ctx context.Context, db *sql.DB, now time.Time, rawCursor string) (SeasonUnknownReport, error) {
	cursor, err := decodeSeasonUnknownCursor(rawCursor)
	if err != nil {
		return SeasonUnknownReport{Items: []SeasonUnknownItem{}}, err
	}
	_, unknown, err := currentSeasonState(ctx, db, now)
	if err != nil {
		return SeasonUnknownReport{Items: []SeasonUnknownItem{}}, err
	}
	report := SeasonUnknownReport{Count: len(unknown), Items: []SeasonUnknownItem{}}
	start := 0
	for start < len(unknown) && unknown[start].ClaimID <= cursor {
		start++
	}
	end := start + SeasonUnknownPageSize
	if end > len(unknown) {
		end = len(unknown)
	}
	if start < end {
		report.Items = unknown[start:end]
		report.NextCursor = strconv.FormatInt(report.Items[len(report.Items)-1].ClaimID, 10)
	}
	report.HasMore = end < len(unknown)
	if !report.HasMore {
		report.NextCursor = ""
	}
	return report, nil
}

func decodeSeasonUnknownCursor(value string) (int64, error) {
	if value == "" {
		return 0, nil
	}
	if len(value) > 20 {
		return 0, ErrInvalidResultCursor
	}
	cursor, err := strconv.ParseInt(value, 10, 64)
	if err != nil || cursor < 0 {
		return 0, ErrInvalidResultCursor
	}
	return cursor, nil
}

func currentSeasonState(ctx context.Context, db *sql.DB, now time.Time) (SeasonProgress, []SeasonUnknownItem, error) {
	season, err := CurrentSeason(ctx, db, now)
	if err != nil {
		return SeasonProgress{}, nil, err
	}
	result := SeasonProgress{Season: season}
	// Without an active configured range there is no meaningful season bucket.
	// Return the explicit inactive season instead of classifying stock against
	// unrelated dates.
	if !season.Active {
		return result, []SeasonUnknownItem{}, nil
	}
	location, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		return result, nil, err
	}
	csvCompleted, countedClaims, err := seasonCSVWheelChanges(ctx, db, result.Season, now, location)
	if err != nil {
		return result, nil, err
	}
	rows, err := db.QueryContext(ctx, `WITH latest AS (
 SELECT claim_id,MAX(id) AS id FROM history_events
 WHERE claim_id IS NOT NULL AND operation IN ('storage','wheel_change') GROUP BY claim_id
)
 SELECT s.id,COALESCE(h.operation,''),COALESCE(h.occurred_at,''),COALESCE(h.source,''),
 CASE WHEN h.id IS NOT NULL THEN COALESCE(json_extract(h.payload,'$.tire_type'),'') ELSE COALESCE(d.tire_type,'') END,
 s.place_id,COALESCE(h.name,c.name,''),COALESCE(h.plate,v.plate,''),COALESCE(h.car,v.car,''),
 COALESCE(h.occurred_at,s.updated_at)
 FROM storage_claims s LEFT JOIN storage_details d ON d.claim_id=s.id
 LEFT JOIN tire_sets t ON t.id=s.tire_set_id
 LEFT JOIN vehicles v ON v.id=t.vehicle_id
 LEFT JOIN customers c ON c.id=v.customer_id
 LEFT JOIN latest l ON l.claim_id=s.id
 LEFT JOIN history_events h ON h.id=l.id
 WHERE s.status='active' AND s.kind='occupancy'
 ORDER BY s.id`)
	if err != nil {
		return result, nil, err
	}
	defer rows.Close()
	unknown := []SeasonUnknownItem{}
	for rows.Next() {
		var claimID int64
		var operation, stamp, source, kind string
		var item SeasonUnknownItem
		if err = rows.Scan(&claimID, &operation, &stamp, &source, &kind, &item.Place, &item.Name, &item.Plate, &item.Car, &item.Date); err != nil {
			return result, nil, err
		}
		result.Active++
		completed := false
		switch kind {
		case "Ganzjahr":
			result.AllSeason++
		case result.Season.MountedType:
			result.Open++
		case result.Season.StoredType:
			date, parseErr := time.Parse(time.RFC3339Nano, stamp)
			if operation == "wheel_change" && source == "recorded" && parseErr == nil && !date.Before(result.Season.Start) && date.Before(result.Season.End) && !date.After(now) {
				result.Completed++
				completed = true
			}
		}
		if kind == "Ganzjahr" || kind == result.Season.MountedType || completed {
			continue
		}
		if countedClaims[claimID] {
			// The CSV wheel change already proves this stock; never count it twice
			// as unknown just because its tire type is missing.
			continue
		}
		item.ClaimID = claimID
		item.TireType = kind
		item.Operation = operation
		item.Source = source
		if kind != result.Season.StoredType {
			item.Reason = SeasonUnknownTireTypeMissing
		} else if source == "csv" {
			item.Reason = SeasonUnknownCSVStock
		} else if source == "legacy" {
			item.Reason = SeasonUnknownLegacyStock
		} else {
			item.Reason = SeasonUnknownNoWheelChange
		}
		unknown = append(unknown, item)
	}
	if err = rows.Err(); err != nil {
		return result, nil, err
	}
	result.CSVCompleted = csvCompleted
	result.Completed += csvCompleted
	result.Unknown = len(unknown)
	result.Total = result.Completed + result.Open
	return result, unknown, nil
}

// seasonCSVWheelChanges returns the deduplicated count of imported wheel
// changes inside the season and the claim IDs they prove as completed.
func seasonCSVWheelChanges(ctx context.Context, db *sql.DB, season models.Season, now time.Time, location *time.Location) (int, map[int64]bool, error) {
	recorded, err := seasonRecordedKeys(ctx, db, season, now, location)
	if err != nil {
		return 0, nil, err
	}
	rows, err := db.QueryContext(ctx, `SELECT COALESCE(h.claim_id,0),h.occurred_at,h.name,h.plate,h.place
 FROM history_events h
 WHERE h.source='csv' AND h.operation='wheel_change'
  AND NOT EXISTS(SELECT 1 FROM admin_stock_deletions d WHERE d.claim_id=h.claim_id AND d.restored_at IS NULL)`)
	if err != nil {
		return 0, nil, err
	}
	defer rows.Close()
	seen := map[string]bool{}
	claims := map[int64]bool{}
	count := 0
	for rows.Next() {
		var claimID int64
		var stamp, name, plate, place string
		if err = rows.Scan(&claimID, &stamp, &name, &plate, &place); err != nil {
			return 0, nil, err
		}
		date, parseErr := time.Parse(time.RFC3339Nano, stamp)
		if parseErr != nil || date.Before(season.Start) || !date.Before(season.End) || date.After(now) {
			continue
		}
		key := seasonDedupKey(name, plate, place, date, location)
		if recorded[key] {
			continue
		}
		if !seen[key] {
			seen[key] = true
			count++
		}
		if claimID > 0 {
			claims[claimID] = true
		}
	}
	return count, claims, rows.Err()
}

func seasonRecordedKeys(ctx context.Context, db *sql.DB, season models.Season, now time.Time, location *time.Location) (map[string]bool, error) {
	rows, err := db.QueryContext(ctx, `SELECT h.occurred_at,h.name,h.plate,h.place
 FROM history_events h
 WHERE h.source='recorded' AND h.operation='wheel_change'
  AND NOT EXISTS(SELECT 1 FROM admin_stock_deletions d WHERE d.claim_id=h.claim_id AND d.restored_at IS NULL)`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	keys := map[string]bool{}
	for rows.Next() {
		var stamp, name, plate, place string
		if err = rows.Scan(&stamp, &name, &plate, &place); err != nil {
			return nil, err
		}
		date, parseErr := time.Parse(time.RFC3339Nano, stamp)
		if parseErr != nil || date.Before(season.Start) || !date.Before(season.End) || date.After(now) {
			continue
		}
		keys[seasonDedupKey(name, plate, place, date, location)] = true
	}
	return keys, rows.Err()
}

// seasonDedupKey identifies the same physical wheel change across repeated CSV
// rows and overlapping exports. The plate is authoritative; only rows without
// a plate fall back to the customer name.
func seasonDedupKey(name, plate, place string, date time.Time, location *time.Location) string {
	var identity strings.Builder
	for _, r := range strings.ToUpper(plate) {
		if r != '-' && !unicode.IsSpace(r) {
			identity.WriteRune(r)
		}
	}
	if identity.Len() == 0 {
		identity.WriteString(strings.ToLower(strings.Join(strings.Fields(name), " ")))
	}
	return identity.String() + "\x00" + strings.ToUpper(strings.TrimSpace(place)) + "\x00" + date.In(location).Format("2006-01-02")
}
