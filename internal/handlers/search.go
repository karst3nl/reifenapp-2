// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package handlers

import (
	"database/sql"
	"errors"
	"net/http"
	"unicode/utf8"

	"github.com/karst3nl/reifenapp-2/internal/database"
)

func Search(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		if utf8.RuneCountInString(q) > 200 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Suchtext zu lang."})
			return
		}
		result, err := database.SearchPage(r.Context(), db, q, r.URL.Query().Get("cursor"))
		if errors.Is(err, database.ErrInvalidResultCursor) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Ungültiger Seitenzeiger."})
			return
		}
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Suche derzeit nicht verfügbar."})
			return
		}
		writeJSON(w, http.StatusOK, result)
	}
}
