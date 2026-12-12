// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package handlers

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/karst3nl/reifenapp-2/internal/database"
)

// RelocationTarget exposes the current occupants of a potential target place.
// The workshop uses it as a warning before deliberately creating a double
// booking.
func RelocationTarget(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		area := r.URL.Query().Get("area")
		number, err := strconv.Atoi(r.URL.Query().Get("number"))
		if err != nil || area == "" || number <= 0 {
			writeJSON(w, 422, map[string]string{"error": database.ErrRelocationInput.Error()})
			return
		}
		target, err := database.RelocationTargetContext(r.Context(), db, area, number)
		switch {
		case errors.Is(err, database.ErrRelocationInput):
			writeJSON(w, 422, map[string]string{"error": err.Error()})
		case errors.Is(err, database.ErrRelocationTarget):
			writeJSON(w, 422, map[string]string{"error": err.Error()})
		case err != nil:
			writeJSON(w, 500, map[string]string{"error": "Ziellagerplatz derzeit nicht prüfbar."})
		default:
			writeJSON(w, 200, target)
		}
	}
}

func Relocations(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			ClaimID    int64  `json:"claim_id"`
			FromArea   string `json:"from_area"`
			FromNumber int    `json:"from_number"`
			ToArea     string `json:"to_area"`
			ToNumber   int    `json:"to_number"`
			EmployeeID int64  `json:"employee_id"`
			Confirmed  bool   `json:"confirmed"`
		}
		if !readStorageJSON(w, r, &input) {
			return
		}
		if !input.Confirmed || input.ClaimID <= 0 {
			writeJSON(w, 422, map[string]string{"error": "Bitte den angezeigten Radsatz prüfen und die Umlagerung bestätigen."})
			return
		}
		if !requireEmployeeField(w, r, db, input.EmployeeID) {
			return
		}
		fromPlace := ""
		if input.FromArea != "" && input.FromNumber > 0 {
			fromPlace = strings.TrimSpace(input.FromArea) + "." + strconv.Itoa(input.FromNumber)
		}
		result, err := database.RelocateStorage(r.Context(), db, input.ClaimID, fromPlace, input.ToArea, input.ToNumber, input.EmployeeID)
		switch {
		case errors.Is(err, database.ErrRelocationInput):
			writeJSON(w, 422, map[string]any{"error": err.Error(), "fields": map[string]string{"to_number": err.Error()}})
		case errors.Is(err, database.ErrRelocationTarget):
			writeJSON(w, 422, map[string]any{"error": err.Error(), "fields": map[string]string{"to_number": err.Error()}})
		case errors.Is(err, database.ErrRelocationChanged):
			writeJSON(w, 409, map[string]string{"error": err.Error()})
		case err != nil:
			writeJSON(w, 500, map[string]string{"error": "Umlagerung derzeit nicht möglich. Bitte erneut versuchen."})
		default:
			writeJSON(w, 200, result)
		}
	}
}
