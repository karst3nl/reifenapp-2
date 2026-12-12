// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package handlers

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"

	"github.com/karst3nl/reifenapp-2/internal/database"
)

// PlaceContext exposes the current state of a single place by area and number.
func PlaceContext(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		area := r.URL.Query().Get("area")
		number, err := strconv.Atoi(r.URL.Query().Get("number"))
		if err != nil || area == "" || number <= 0 {
			writeJSON(w, 422, map[string]string{"error": database.ErrInvalidPlace.Error()})
			return
		}
		claimID, _ := strconv.ParseInt(r.URL.Query().Get("claim_id"), 10, 64)
		var context database.PlaceContext
		if claimID > 0 {
			context, err = database.GetPlaceContextForClaim(r.Context(), db, area, number, claimID)
		} else {
			context, err = database.GetPlaceContext(r.Context(), db, area, number)
		}
		if errors.Is(err, database.ErrInvalidPlace) {
			writeJSON(w, 422, map[string]string{"error": err.Error()})
			return
		}
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": "Lagerplatzstatus derzeit nicht verfügbar."})
			return
		}
		writeJSON(w, 200, context)
	}
}
