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

func WheelContext(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		number, err := strconv.Atoi(r.URL.Query().Get("number"))
		if err != nil {
			writeJSON(w, 422, map[string]string{"error": database.ErrWheelContextInvalid.Error()})
			return
		}
		result, err := database.WheelChangeContext(r.Context(), db, r.URL.Query().Get("area"), number)
		if errors.Is(err, database.ErrWheelContextInvalid) {
			writeJSON(w, 422, map[string]string{"error": err.Error()})
			return
		}
		if errors.Is(err, database.ErrWheelContextEmpty) {
			writeJSON(w, 404, map[string]string{"error": err.Error()})
			return
		}
		if errors.Is(err, database.ErrWheelContextReserved) {
			writeJSON(w, 409, map[string]string{"error": err.Error()})
			return
		}
		if errors.Is(err, database.ErrWheelContextMultiple) {
			writeJSON(w, 409, map[string]string{"error": err.Error()})
			return
		}
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": "Radsatzdaten derzeit nicht verfügbar."})
			return
		}
		writeJSON(w, 200, result)
	}
}
