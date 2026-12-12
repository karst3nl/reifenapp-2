// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package handlers

import (
	"database/sql"
	"errors"
	"net/http"
	"time"

	"github.com/karst3nl/reifenapp-2/internal/database"
)

func SeasonProgress(db *sql.DB) http.HandlerFunc { return seasonProgress(db, time.Now) }
func seasonProgress(db *sql.DB, now func() time.Time) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		progress, err := database.CurrentSeasonProgress(r.Context(), db, now())
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": "Saisonstand derzeit nicht verfügbar."})
			return
		}
		writeJSON(w, 200, progress)
	}
}

func SeasonUnknown(db *sql.DB) http.HandlerFunc { return seasonUnknown(db, time.Now) }
func seasonUnknown(db *sql.DB, now func() time.Time) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		report, err := database.SeasonUnknownPage(r.Context(), db, now(), r.URL.Query().Get("cursor"))
		if errors.Is(err, database.ErrInvalidResultCursor) {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": "Unklare Saisonbestände derzeit nicht verfügbar."})
			return
		}
		writeJSON(w, 200, report)
	}
}
