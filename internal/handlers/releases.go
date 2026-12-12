// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package handlers

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/karst3nl/reifenapp-2/internal/database"
	"github.com/karst3nl/reifenapp-2/internal/models"
)

func CheckRelease(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Area   string `json:"area"`
			Number int    `json:"number"`
		}
		if !readStorageJSON(w, r, &input) {
			return
		}
		target, err := database.LookupRelease(r.Context(), db, input.Area, input.Number)
		if errors.Is(err, database.ErrInvalidPlace) {
			writeJSON(w, 422, map[string]string{"error": err.Error()})
			return
		}
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": "Belegung derzeit nicht abrufbar."})
			return
		}
		writeJSON(w, 200, target)
	}
}
func Releases(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Area       string `json:"area"`
			Number     int    `json:"number"`
			ClaimID    int64  `json:"claim_id"`
			EmployeeID int64  `json:"employee_id"`
			Confirmed  bool   `json:"confirmed"`
			Notes      string `json:"notes"`
		}
		if !readStorageJSON(w, r, &input) {
			return
		}
		if !input.Confirmed || input.ClaimID <= 0 {
			writeJSON(w, 422, map[string]string{"error": "Bitte die angezeigte Belegung prüfen und die Auslagerung bestätigen."})
			return
		}
		notes := strings.TrimSpace(input.Notes)
		if utf8.RuneCountInString(notes) > 2000 {
			writeJSON(w, 422, map[string]any{"error": "Bitte die markierten Felder prüfen.", "fields": map[string]string{"notes": "Höchstens 2000 Zeichen erlaubt."}})
			return
		}
		if !requireEmployeeField(w, r, db, input.EmployeeID) {
			return
		}
		err := database.ReleaseStorage(r.Context(), db, input.Area, input.Number, input.ClaimID, notes, input.EmployeeID)
		if errors.Is(err, database.ErrInvalidPlace) {
			writeJSON(w, 422, map[string]string{"error": err.Error()})
			return
		}
		if errors.Is(err, database.ErrReleaseChanged) {
			writeJSON(w, 409, map[string]string{"error": err.Error()})
			return
		}
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": "Auslagerung konnte nicht bestätigt werden. Bitte Belegung erneut prüfen."})
			return
		}
		writeJSON(w, 200, map[string]any{"place": fmt.Sprintf("%s.%d", input.Area, input.Number), "message": "Auslagerung gespeichert. Lagerplatz ist wieder frei.", "pdf_url": models.ReceiptPath(input.ClaimID, "release")})
	}
}
