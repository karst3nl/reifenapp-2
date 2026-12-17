// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/karst3nl/reifenapp-2/internal/database"
	"github.com/karst3nl/reifenapp-2/internal/inventorypdf"
)

func (a *Admin) inventoryRounds(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		var input struct {
			Area       string `json:"area"`
			EmployeeID int64  `json:"employee_id"`
		}
		if !readLimitedJSON(w, r, &input, 4096) {
			return
		}
		round, err := database.CreateInventoryRound(r.Context(), a.db, input.Area, input.EmployeeID)
		switch {
		case errors.Is(err, database.ErrInventoryInput), errors.Is(err, database.ErrInventoryInvalidArea),
			errors.Is(err, database.ErrInventoryNoPlaces), errors.Is(err, database.ErrEmployeeChoice):
			writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
		case err != nil:
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Inventurrunde konnte nicht vorbereitet werden."})
		default:
			writeJSON(w, http.StatusCreated, round)
		}
		return
	}

	rounds, err := database.ListInventoryRounds(r.Context(), a.db)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Inventurrunden derzeit nicht verfügbar."})
		return
	}
	writeJSON(w, http.StatusOK, rounds)
}

func (a *Admin) inventoryRound(w http.ResponseWriter, r *http.Request) {
	roundID, ok := inventoryPathID(w, r, "id")
	if !ok {
		return
	}
	round, err := database.GetInventoryRound(r.Context(), a.db, roundID)
	if errors.Is(err, database.ErrInventoryNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Inventurrunde derzeit nicht verfügbar."})
		return
	}
	writeJSON(w, http.StatusOK, round)
}

func (a *Admin) inventoryItem(w http.ResponseWriter, r *http.Request) {
	roundID, ok := inventoryPathID(w, r, "id")
	if !ok {
		return
	}
	itemID, ok := inventoryPathID(w, r, "itemID")
	if !ok {
		return
	}
	var update database.InventoryItemUpdate
	if !readLimitedJSON(w, r, &update, 16<<10) {
		return
	}
	item, err := database.UpdateInventoryItem(r.Context(), a.db, roundID, itemID, update)
	switch {
	case errors.Is(err, database.ErrInventoryInput):
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
	case errors.Is(err, database.ErrInventoryNotFound):
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
	case errors.Is(err, database.ErrInventoryClosed):
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
	case err != nil:
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Inventurergebnis konnte nicht gespeichert werden."})
	default:
		writeJSON(w, http.StatusOK, item)
	}
}

func (a *Admin) inventoryComplete(w http.ResponseWriter, r *http.Request) {
	roundID, ok := inventoryPathID(w, r, "id")
	if !ok {
		return
	}
	round, err := database.CompleteInventoryRound(r.Context(), a.db, roundID)
	switch {
	case errors.Is(err, database.ErrInventoryNotFound):
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
	case errors.Is(err, database.ErrInventoryClosed), errors.Is(err, database.ErrInventoryIncomplete):
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
	case err != nil:
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Inventurrunde konnte nicht abgeschlossen werden."})
	default:
		writeJSON(w, http.StatusOK, round)
	}
}

func (a *Admin) inventoryPDF(w http.ResponseWriter, r *http.Request) {
	roundID, ok := inventoryPathID(w, r, "id")
	if !ok {
		return
	}
	view := r.URL.Query().Get("view")
	if view == "" {
		view = "results"
	}
	if view != "checklist" && view != "results" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Unbekannte PDF-Ansicht."})
		return
	}
	round, err := database.GetInventoryRound(r.Context(), a.db, roundID)
	if errors.Is(err, database.ErrInventoryNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Inventurrunde derzeit nicht verfügbar."})
		return
	}
	data, err := inventorypdf.Generate(round, view)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Inventur-PDF konnte nicht erstellt werden."})
		return
	}
	filename := fmt.Sprintf("reifenapp-inventur-%d-%s.pdf", round.ID, view)
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`inline; filename="%s"`, filename))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func inventoryPathID(w http.ResponseWriter, r *http.Request, name string) (int64, bool) {
	value, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	if err != nil || value <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Ungültige Inventurnummer."})
		return 0, false
	}
	return value, true
}
