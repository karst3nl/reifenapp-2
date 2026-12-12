// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package handlers

import (
	"errors"
	"net/http"

	"github.com/karst3nl/reifenapp-2/internal/database"
)

func (a *Admin) vehicleBrands(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		var config database.VehicleBrands
		if !readLimitedJSON(w, r, &config, 32*1024) {
			return
		}
		err := database.SaveVehicleBrands(r.Context(), a.db, config)
		if errors.Is(err, database.ErrVehicleBrands) {
			writeJSON(w, 422, map[string]string{"error": err.Error()})
			return
		}
		if errors.Is(err, database.ErrVehicleBrandsRevision) {
			writeJSON(w, 409, map[string]string{"error": err.Error()})
			return
		}
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": "Fahrzeugherstellerliste konnte nicht gespeichert werden."})
			return
		}
	}
	config, err := database.LoadVehicleBrands(r.Context(), a.db)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "Fahrzeugherstellerliste derzeit nicht verfügbar."})
		return
	}
	writeJSON(w, 200, config)
}
