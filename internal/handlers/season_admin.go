// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package handlers

import (
	"errors"
	"net/http"

	"github.com/karst3nl/reifenapp-2/internal/database"
	"github.com/karst3nl/reifenapp-2/internal/models"
)

// seasonSettings serves GET/POST /api/admin/season. The route itself is wired
// by Admin.Register; keeping the handler here avoids spreading season
// configuration across unrelated admin endpoints.
func (a *Admin) seasonSettings(w http.ResponseWriter, r *http.Request) {
	settings, err := database.LoadSeasonSettings(r.Context(), a.db)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "Saisoneinstellungen derzeit nicht verfügbar."})
		return
	}
	if r.Method == http.MethodPost {
		var input database.SeasonSettings
		if !readStorageJSON(w, r, &input) {
			return
		}
		settings, err = database.SaveSeasonSettings(r.Context(), a.db, input)
		if errors.Is(err, database.ErrSeasonInput) {
			writeJSON(w, 422, map[string]string{"error": err.Error()})
			return
		}
		if errors.Is(err, database.ErrSeasonRevision) {
			writeJSON(w, 409, map[string]string{"error": err.Error()})
			return
		}
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": "Saisoneinstellungen konnten nicht gespeichert werden."})
			return
		}
	}
	current, err := models.CurrentSeasonFor(a.now(), settings.Custom, settings.Kind, settings.Label, settings.StartsOn, settings.EndsOn)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "Aktuelle Saison konnte nicht ermittelt werden."})
		return
	}
	writeJSON(w, 200, map[string]any{"settings": settings, "current": current})
}
