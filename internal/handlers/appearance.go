// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package handlers

import (
	"database/sql"
	"errors"
	"net/http"

	"github.com/karst3nl/reifenapp-2/internal/database"
)

// Appearance exposes the public overlay colours; the start page must keep
// working with the CSS defaults if the database is temporarily unavailable.
func Appearance(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		settings, err := database.ReadOverlaySettings(r.Context(), db)
		if err != nil {
			settings = database.DefaultOverlaySettings()
		}
		settings.Revision = 0
		writeJSON(w, 200, settings)
	}
}

func (a *Admin) appearance(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		var settings database.OverlaySettings
		if !readStorageJSON(w, r, &settings) {
			return
		}
		saved, err := database.SaveOverlaySettings(r.Context(), a.db, settings)
		if errors.Is(err, database.ErrOverlayColor) {
			writeJSON(w, 422, map[string]string{"error": err.Error()})
			return
		}
		if errors.Is(err, database.ErrOverlayRevision) {
			writeJSON(w, 409, map[string]string{"error": err.Error()})
			return
		}
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": "Overlay-Einstellungen konnten nicht gespeichert werden."})
			return
		}
		writeJSON(w, 200, saved)
		return
	}
	settings, err := database.ReadOverlaySettings(r.Context(), a.db)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "Overlay-Einstellungen derzeit nicht verfügbar."})
		return
	}
	writeJSON(w, 200, settings)
}
