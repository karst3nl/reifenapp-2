// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package handlers

import (
	"database/sql"
	"errors"
	"net/http"

	"github.com/karst3nl/reifenapp-2/internal/database"
)

func Capacity(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		capacity, err := database.StorageCapacity(r.Context(), db)
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": "Lagerplatzübersicht derzeit nicht verfügbar."})
			return
		}
		writeJSON(w, 200, capacity)
	}
}

func CapacityPlaces(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		list, err := database.CapacityPlaces(r.Context(), db, r.URL.Query().Get("kind"))
		if errors.Is(err, database.ErrCapacityKind) {
			writeJSON(w, 422, map[string]string{"error": err.Error()})
			return
		}
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": "Lagerplatzliste derzeit nicht verfügbar."})
			return
		}
		writeJSON(w, 200, list)
	}
}
