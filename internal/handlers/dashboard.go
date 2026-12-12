// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package handlers

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/karst3nl/reifenapp-2/internal/database"
)

func Dashboard(db *sql.DB) http.HandlerFunc { return dashboard(db, time.Now) }
func dashboard(db *sql.DB, now func() time.Time) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		data := database.LoadDashboard(r.Context(), db, now())
		status := http.StatusOK
		if data.Capacity == nil && data.Season == nil && data.Warnings == nil && data.Inactivity == nil {
			status = http.StatusServiceUnavailable
		}
		writeJSON(w, status, data)
	}
}
