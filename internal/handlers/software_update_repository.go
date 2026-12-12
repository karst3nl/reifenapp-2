// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package handlers

import (
	"errors"
	"net/http"

	"github.com/karst3nl/reifenapp-2/internal/database"
	"github.com/karst3nl/reifenapp-2/internal/updater"
)

func (a *Admin) softwareUpdateRepository(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		settings, err := database.ReadSoftwareUpdateSettings(r.Context(), a.db)
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": "GitHub-Repository-Einstellung derzeit nicht verfügbar."})
			return
		}
		writeJSON(w, 200, settings)
		return
	}
	if a.updates != nil && a.updates.InProgress() {
		writeJSON(w, 409, map[string]string{"error": updater.ErrUpdateInProgress.Error()})
		return
	}
	var settings database.SoftwareUpdateSettings
	if !readStorageJSON(w, r, &settings) {
		return
	}
	var saved database.SoftwareUpdateSettings
	var err error
	if a.updates != nil {
		saved, err = a.updates.SaveRepository(r.Context(), a.db, settings)
	} else {
		saved, err = database.SaveSoftwareUpdateSettings(r.Context(), a.db, settings)
	}
	if errors.Is(err, database.ErrInvalidUpdateRepository) {
		writeJSON(w, 422, map[string]string{"error": err.Error()})
		return
	}
	if errors.Is(err, updater.ErrUpdateInProgress) {
		writeJSON(w, 409, map[string]string{"error": err.Error()})
		return
	}
	if errors.Is(err, database.ErrUpdateRepositoryRevision) {
		writeJSON(w, 409, map[string]string{"error": err.Error()})
		return
	}
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "GitHub-Repository konnte nicht gespeichert werden."})
		return
	}
	writeJSON(w, 200, saved)
}
