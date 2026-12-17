// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package handlers

import (
	"database/sql"
	"errors"
	"net/http"

	"github.com/karst3nl/reifenapp-2/internal/database"
)

// TireRunLeaderboard exposes employee names and game scores without requiring
// an admin session, just like the existing public workshop employee selection.
func TireRunLeaderboard(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		items, err := database.ListTireRunLeaderboard(r.Context(), db)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Bestenliste derzeit nicht verfügbar."})
			return
		}
		writeJSON(w, http.StatusOK, items)
	}
}

func TireRunScore(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			EmployeeID int64 `json:"employee_id"`
			Score      int64 `json:"score"`
		}
		if !readStorageJSON(w, r, &input) {
			return
		}
		result, err := database.SaveTireRunScore(r.Context(), db, input.EmployeeID, input.Score)
		switch {
		case err == nil:
			writeJSON(w, http.StatusOK, result)
		case errors.Is(err, database.ErrTireRunScore), errors.Is(err, database.ErrEmployeeChoice):
			writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
		default:
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Punktzahl konnte nicht gespeichert werden."})
		}
	}
}
