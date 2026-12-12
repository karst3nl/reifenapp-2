// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package handlers

import (
	"database/sql"
	"errors"
	"net/http"

	"github.com/karst3nl/reifenapp-2/internal/database"
)

// StartPage exposes the visible start page buttons. It never fails hard: if the
// database is unavailable the built-in default layout keeps navigation working.
func StartPage(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		settings, err := database.ReadStartPageSettings(r.Context(), db)
		if err != nil {
			settings = database.DefaultStartPageSettings()
		}
		visible := []database.StartPageButton{}
		for _, button := range settings.Buttons {
			if button.Visible {
				visible = append(visible, button)
			}
		}
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, 200, database.StartPageSettings{Buttons: visible})
	}
}

type systemMetricsResponse struct {
	SystemMetrics *database.SystemMetrics `json:"system_metrics"`
	Revision      int                     `json:"revision"`
}

func (a *Admin) systemMetrics(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		var input struct {
			SystemMetrics *database.SystemMetrics `json:"system_metrics"`
			Revision      int                     `json:"revision"`
		}
		if !readStorageJSON(w, r, &input) {
			return
		}
		if input.SystemMetrics == nil {
			writeJSON(w, 422, map[string]string{"error": "Bitte mindestens eine Systemkennzahl auswählen."})
			return
		}
		settings, err := database.ReadStartPageSettings(r.Context(), a.db)
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": "Systemkachel-Einstellungen derzeit nicht verfügbar."})
			return
		}
		if settings.Revision != input.Revision {
			writeJSON(w, 409, map[string]string{"error": database.ErrStartPageRevision.Error()})
			return
		}
		settings.SystemMetrics = input.SystemMetrics
		saved, err := database.SaveStartPageSettings(r.Context(), a.db, settings)
		if errors.Is(err, database.ErrStartPageInput) {
			writeJSON(w, 422, map[string]string{"error": err.Error()})
			return
		}
		if errors.Is(err, database.ErrStartPageRevision) {
			writeJSON(w, 409, map[string]string{"error": err.Error()})
			return
		}
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": "Systemkachel-Einstellungen konnten nicht gespeichert werden."})
			return
		}
		writeJSON(w, 200, systemMetricsResponse{SystemMetrics: saved.SystemMetrics, Revision: saved.Revision})
		return
	}
	settings, err := database.ReadStartPageSettings(r.Context(), a.db)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "Systemkachel-Einstellungen derzeit nicht verfügbar."})
		return
	}
	writeJSON(w, 200, systemMetricsResponse{SystemMetrics: settings.SystemMetrics, Revision: settings.Revision})
}

func (a *Admin) startPage(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		var settings database.StartPageSettings
		if !readStorageJSON(w, r, &settings) {
			return
		}
		saved, err := database.SaveStartPageSettings(r.Context(), a.db, settings)
		if errors.Is(err, database.ErrStartPageInput) {
			writeJSON(w, 422, map[string]string{"error": err.Error()})
			return
		}
		if errors.Is(err, database.ErrStartPageRevision) {
			writeJSON(w, 409, map[string]string{"error": err.Error()})
			return
		}
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": "Startseiten-Konfiguration konnte nicht gespeichert werden."})
			return
		}
		writeJSON(w, 200, saved)
		return
	}
	settings, err := database.ReadStartPageSettings(r.Context(), a.db)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "Startseiten-Konfiguration derzeit nicht verfügbar."})
		return
	}
	writeJSON(w, 200, settings)
}
