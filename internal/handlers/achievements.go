// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/karst3nl/reifenapp-2/internal/database"
)

func achievementPathID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, 400, map[string]string{"error": "Ungültige Erfolgsnummer."})
		return 0, false
	}
	return id, true
}

func achievementError(w http.ResponseWriter, err error, item database.EmployeeAchievement) {
	switch {
	case err == nil:
		writeJSON(w, 200, item)
	case errors.Is(err, database.ErrAchievementInput), errors.Is(err, database.ErrAchievementName):
		writeJSON(w, 422, map[string]string{"error": err.Error()})
	case errors.Is(err, database.ErrAchievementRevision):
		writeJSON(w, 409, map[string]string{"error": err.Error()})
	default:
		writeJSON(w, 500, map[string]string{"error": "Erfolg konnte nicht gespeichert werden."})
	}
}

func (a *Admin) achievements(w http.ResponseWriter, r *http.Request) {
	items, err := database.ListAchievements(r.Context(), a.db, true)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "Erfolge derzeit nicht verfügbar."})
		return
	}
	writeJSON(w, 200, items)
}

func (a *Admin) achievementCreate(w http.ResponseWriter, r *http.Request) {
	var input database.AchievementDefinitionInput
	if !readStorageJSON(w, r, &input) {
		return
	}
	input.ID = 0
	item, err := database.SaveAchievement(r.Context(), a.db, input)
	achievementError(w, err, item)
}

func (a *Admin) achievementUpdate(w http.ResponseWriter, r *http.Request) {
	id, ok := achievementPathID(w, r)
	if !ok {
		return
	}
	var input database.AchievementDefinitionInput
	if !readStorageJSON(w, r, &input) {
		return
	}
	input.ID = id
	item, err := database.SaveAchievement(r.Context(), a.db, input)
	achievementError(w, err, item)
}

func (a *Admin) achievementDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := achievementPathID(w, r)
	if !ok {
		return
	}
	var input struct {
		Revision int `json:"revision"`
	}
	if !readStorageJSON(w, r, &input) {
		return
	}
	err := database.DeleteAchievement(r.Context(), a.db, id, input.Revision)
	if errors.Is(err, database.ErrAchievementRevision) {
		writeJSON(w, 409, map[string]string{"error": err.Error()})
		return
	}
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "Erfolg konnte nicht gelöscht werden."})
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (a *Admin) achievementRestoreDefaults(w http.ResponseWriter, r *http.Request) {
	items, err := database.RestoreDefaultAchievements(r.Context(), a.db)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "Standard-Erfolge konnten nicht wiederhergestellt werden."})
		return
	}
	writeJSON(w, 200, items)
}
