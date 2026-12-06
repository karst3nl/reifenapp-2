package handlers

import (
	"errors"
	"net/http"

	"github.com/karst3nl/reifenapp-2/internal/database"
)

func (a *Admin) relocations(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		var input struct {
			ClaimID      int64  `json:"claim_id"`
			FromPlace    string `json:"from_place"`
			TargetArea   string `json:"target_area"`
			TargetNumber int    `json:"target_number"`
			EmployeeID   int64  `json:"employee_id"`
		}
		if !readStorageJSON(w, r, &input) {
			return
		}
		if !requireEmployeeField(w, r, a.db, input.EmployeeID) {
			return
		}
		err := database.RelocateStorage(r.Context(), a.db, input.ClaimID, input.FromPlace, input.TargetArea, input.TargetNumber, input.EmployeeID)
		switch {
		case errors.Is(err, database.ErrRelocationInput):
			writeJSON(w, 422, map[string]string{"error": err.Error()})
			return
		case errors.Is(err, database.ErrRelocationChanged), errors.Is(err, database.ErrRelocationTarget):
			writeJSON(w, 409, map[string]string{"error": err.Error()})
			return
		case err != nil:
			writeJSON(w, 500, map[string]string{"error": "Umlagerung konnte nicht gespeichert werden."})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "message": "Umlagerung gespeichert."})
		return
	}
	items, err := database.RelocationCandidates(r.Context(), a.db)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "Belegte Lagerplätze sind derzeit nicht verfügbar."})
		return
	}
	writeJSON(w, 200, items)
}
