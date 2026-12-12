// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"database/sql"
	"sort"
	"time"
)

// WarningSummary is the badge-sized warning view for the start page.
type WarningSummary struct {
	Scope     string `json:"scope"`
	Count     int    `json:"count"`
	AxleCount int    `json:"axle_count"`
}

// PrintAlert is the shared start-page shape for label and A4 document jobs that
// need operator attention. Message never contains customer data.
type PrintAlert struct {
	Kind      string `json:"kind"`
	JobID     int64  `json:"job_id"`
	Status    string `json:"status"`
	Message   string `json:"message"`
	CreatedAt string `json:"created_at"`
	EventID   int64  `json:"event_id"`
}

// Dashboard bundles the start-page summaries into one request. A failing
// section is reported separately so a single slow query does not blank the
// whole header.
type Dashboard struct {
	Capacity    *Capacity         `json:"capacity,omitempty"`
	Season      *SeasonProgress   `json:"season,omitempty"`
	Warnings    *WarningSummary   `json:"warnings,omitempty"`
	Inactivity  *InactivityReport `json:"inactivity,omitempty"`
	PrintAlerts []PrintAlert      `json:"print_alerts,omitempty"`
	Errors      map[string]string `json:"errors,omitempty"`
}

// RecentPrintAlerts merges failed and uncertain label/document jobs, newest
// first. The caller decides how many entries the start page may display.
func RecentPrintAlerts(ctx context.Context, db *sql.DB, limit int) ([]PrintAlert, error) {
	if limit < 1 {
		limit = 10
	}
	labels, err := RecentLabelPrintProblems(ctx, db, limit)
	if err != nil {
		return nil, err
	}
	documents, err := RecentDocumentPrintProblems(ctx, db, limit)
	if err != nil {
		return nil, err
	}
	alerts := append(labels, documents...)
	sort.SliceStable(alerts, func(i, j int) bool {
		ti, ierr := time.Parse(time.RFC3339Nano, alerts[i].CreatedAt)
		tj, jerr := time.Parse(time.RFC3339Nano, alerts[j].CreatedAt)
		if ierr == nil && jerr == nil && !ti.Equal(tj) {
			return ti.After(tj)
		}
		if (ierr == nil) != (jerr == nil) {
			return ierr == nil
		}
		if alerts[i].CreatedAt != alerts[j].CreatedAt {
			return alerts[i].CreatedAt > alerts[j].CreatedAt
		}
		if alerts[i].Kind != alerts[j].Kind {
			return alerts[i].Kind < alerts[j].Kind
		}
		return alerts[i].JobID > alerts[j].JobID
	})
	if len(alerts) > limit {
		alerts = alerts[:limit]
	}
	if alerts == nil {
		alerts = []PrintAlert{}
	}
	return alerts, nil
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
	if alerts, err := RecentPrintAlerts(ctx, db, 10); err != nil {
		data.Errors["prints"] = "Druckaufträge derzeit nicht verfügbar."
	} else {
		data.PrintAlerts = alerts
	}
	return data
}
