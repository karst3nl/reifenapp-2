package database

import (
	"context"
	"database/sql"
	"time"
)

// WarningSummary is the badge-sized warning view for the start page.
type WarningSummary struct {
	Scope     string `json:"scope"`
	Count     int    `json:"count"`
	AxleCount int    `json:"axle_count"`
}

// Dashboard bundles the four start-page summaries into one request. A failing
// section is reported separately so a single slow query does not blank the
// whole header.
type Dashboard struct {
	Capacity   *Capacity         `json:"capacity,omitempty"`
	Season     *SeasonProgress   `json:"season,omitempty"`
	Warnings   *WarningSummary   `json:"warnings,omitempty"`
	Inactivity *InactivityReport `json:"inactivity,omitempty"`
	Errors     map[string]string `json:"errors,omitempty"`
}

func LoadDashboard(ctx context.Context, db *sql.DB, now time.Time) Dashboard {
	data := Dashboard{Errors: map[string]string{}}
	if capacity, err := StorageCapacity(ctx, db); err != nil {
		data.Errors["capacity"] = "Lagerplatzübersicht derzeit nicht verfügbar."
	} else {
		data.Capacity = &capacity
	}
	if season, err := CurrentSeasonProgress(ctx, db, now); err != nil {
		data.Errors["season"] = "Saisonstand derzeit nicht verfügbar."
	} else {
		data.Season = &season
	}
	if count, axles, err := TreadWarningSummary(ctx, db); err != nil {
		data.Errors["warnings"] = "Reifenwarnungen derzeit nicht verfügbar."
	} else {
		data.Warnings = &WarningSummary{Scope: "active", Count: count, AxleCount: axles}
	}
	if inactivity, err := InactivePlaceSummary(ctx, db, now); err != nil {
		data.Errors["inactivity"] = "Lagerbewegungen derzeit nicht verfügbar."
	} else {
		data.Inactivity = &inactivity
	}
	return data
}
