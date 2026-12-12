// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package handlers

import (
	"database/sql"
	"errors"
	"net/http"

	"github.com/karst3nl/reifenapp-2/internal/database"
)

func TreadWarnings(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope := r.URL.Query().Get("scope")
		if scope == "" {
			scope = "active"
		}
		if scope != "active" && scope != "all" {
			writeJSON(w, 400, map[string]string{"error": "Ungültige Warnungsansicht."})
			return
		}
		if r.URL.Query().Get("summary") == "1" {
			if scope != "active" {
				writeJSON(w, 400, map[string]string{"error": "Eine Zählerübersicht ist nur für aktuell eingelagerte Radsätze verfügbar."})
				return
			}
			count, axles, err := database.TreadWarningSummary(r.Context(), db)
			if err != nil {
				writeJSON(w, 500, map[string]string{"error": "Reifenwarnungen derzeit nicht verfügbar."})
				return
			}
			writeJSON(w, 200, map[string]any{"scope": scope, "count": count, "axle_count": axles})
			return
		}
		page, err := database.TreadWarningPage(r.Context(), db, scope == "active", r.URL.Query().Get("cursor"))
		if errors.Is(err, database.ErrInvalidResultCursor) {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": "Reifenwarnungen derzeit nicht verfügbar."})
			return
		}
		axles := 0
		for _, item := range page.Items {
			axles += len(item.TreadWarnings)
		}
		writeJSON(w, 200, map[string]any{"scope": scope, "count": len(page.Items), "axle_count": axles, "items": page.Items, "next_cursor": page.NextCursor, "has_more": page.HasMore})
	}
}
