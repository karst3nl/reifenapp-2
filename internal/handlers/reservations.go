// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package handlers

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/karst3nl/reifenapp-2/internal/database"
	"github.com/karst3nl/reifenapp-2/internal/models"
)

func CancelReservation(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Area       string `json:"area"`
			Number     int    `json:"number"`
			ClaimID    int64  `json:"claim_id"`
			EmployeeID int64  `json:"employee_id"`
			Confirmed  bool   `json:"confirmed"`
			Reason     string `json:"reason"`
		}
		if !readStorageJSON(w, r, &input) {
			return
		}
		fields := map[string]string{}
		if strings.TrimSpace(input.Area) == "" {
			fields["area"] = "Lagerbereich erforderlich."
		}
		if input.Number <= 0 {
			fields["number"] = "Lagerplatznummer erforderlich."
		}
		if input.ClaimID <= 0 {
			fields["claim_id"] = "Reservierung erforderlich."
		}
		if !input.Confirmed {
			fields["confirmed"] = "Bitte Storno bestätigen."
		}
		if utf8.RuneCountInString(input.Reason) > 2000 {
			fields["reason"] = "Die Begründung darf höchstens 2000 Zeichen lang sein."
		}
		if len(fields) > 0 {
			writeJSON(w, 422, map[string]any{"error": "Bitte die markierten Felder prüfen.", "fields": fields})
			return
		}
		if !requireEmployeeField(w, r, db, input.EmployeeID) {
			return
		}
		cancellation, err := database.CancelReservation(r.Context(), db, input.Area, input.Number, input.ClaimID, input.EmployeeID, input.Reason)
		if errors.Is(err, database.ErrReservationChanged) {
			writeJSON(w, 409, map[string]string{"error": err.Error()})
			return
		}
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": "Storno derzeit nicht möglich. Bitte erneut versuchen."})
			return
		}
		writeJSON(w, 200, cancellation)
	}
}

func Reservations(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var input models.ReservationInput
		if !readStorageJSON(w, r, &input) {
			return
		}
		if fields := input.Validate(); len(fields) > 0 {
			writeJSON(w, 422, map[string]any{"error": "Bitte die markierten Felder prüfen.", "fields": fields})
			return
		}
		if !requireEmployeeField(w, r, db, input.EmployeeID) {
			return
		}
		id, err := database.CreateReservation(r.Context(), db, input)
		if errors.Is(err, database.ErrInvalidVehicleBrand) {
			writeJSON(w, 422, map[string]any{"error": err.Error(), "fields": map[string]string{"brand": err.Error()}})
			return
		}
		if errors.Is(err, database.ErrInvalidPlace) {
			writeJSON(w, 422, map[string]any{"error": err.Error(), "fields": map[string]string{"number": err.Error()}})
			return
		}
		if errors.Is(err, database.ErrPlaceUnavailable) {
			writeJSON(w, 409, map[string]string{"error": "Lagerplatz ist bereits belegt oder reserviert. Keine weitere Reservierung möglich."})
			return
		}
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": "Reservierung derzeit nicht möglich. Bitte erneut versuchen."})
			return
		}
		writeJSON(w, 201, map[string]any{"id": id, "place": input.Place(), "message": "Reservierung gespeichert.", "pdf_url": models.ReceiptPath(id, "reservation")})
	}
}
