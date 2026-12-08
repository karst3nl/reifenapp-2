package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/karst3nl/reifenapp-2/internal/database"
	"github.com/karst3nl/reifenapp-2/internal/models"
)

func (a *Admin) stockRecordList(w http.ResponseWriter, r *http.Request) {
	records, err := database.ListStockRecords(r.Context(), a.db)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "Bestandsliste derzeit nicht verfügbar."})
		return
	}
	writeJSON(w, 200, records)
}

func (a *Admin) stockRecordDetail(w http.ResponseWriter, r *http.Request) {
	claimID, ok := stockRecordID(w, r)
	if !ok {
		return
	}
	record, err := database.GetStockRecord(r.Context(), a.db, claimID)
	if errors.Is(err, sql.ErrNoRows) {
		writeJSON(w, 404, map[string]string{"error": database.ErrStockRecordNotFound.Error()})
		return
	}
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "Bestand derzeit nicht verfügbar."})
		return
	}
	writeJSON(w, 200, record)
}

func stockRecordID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, 400, map[string]string{"error": "Ungültige Bestandsnummer."})
		return 0, false
	}
	return id, true
}

func (a *Admin) stockRecordUpdate(w http.ResponseWriter, r *http.Request) {
	claimID, ok := stockRecordID(w, r)
	if !ok {
		return
	}
	var request struct {
		Revision int                 `json:"revision"`
		Input    models.StorageInput `json:"input"`
		Answers  map[string]bool     `json:"answers"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeJSON(w, 400, map[string]string{"error": "Ungültige Bestandsdaten."})
		return
	}
	if !requireEmployeeField(w, r, a.db, request.Input.EmployeeID) {
		return
	}
	record, err := database.UpdateStockRecord(r.Context(), a.db, claimID, request.Revision, request.Input, request.Answers)
	var validation *database.StockValidationError
	var accessory *database.AccessoryFieldsError
	switch {
	case errors.As(err, &validation):
		writeJSON(w, 422, map[string]any{"error": validation.Error(), "fields": validation.Fields})
	case errors.As(err, &accessory):
		writeJSON(w, 422, map[string]any{"error": accessory.Error(), "fields": accessory.Fields})
	case errors.Is(err, database.ErrInvalidVehicleBrand):
		writeJSON(w, 422, map[string]any{"error": err.Error(), "fields": map[string]string{"brand": err.Error()}})
	case errors.Is(err, database.ErrStockPlaceUnavailable):
		writeJSON(w, 409, map[string]any{"error": err.Error(), "fields": map[string]string{"area": err.Error(), "number": err.Error()}})
	case errors.Is(err, database.ErrStockRecordChanged):
		writeJSON(w, 409, map[string]string{"error": err.Error()})
	case errors.Is(err, database.ErrStockRecordNotFound):
		writeJSON(w, 404, map[string]string{"error": err.Error()})
	case errors.Is(err, database.ErrStockRecordUnchanged):
		writeJSON(w, 422, map[string]string{"error": err.Error()})
	case err != nil:
		writeJSON(w, 500, map[string]string{"error": "Änderung derzeit nicht möglich. Bitte Eingaben behalten und erneut versuchen."})
	default:
		writeJSON(w, 200, record)
	}
}

func (a *Admin) stockCorrectionList(w http.ResponseWriter, r *http.Request) {
	corrections, err := database.ListStockCorrections(r.Context(), a.db)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "Korrekturprotokoll derzeit nicht verfügbar."})
		return
	}
	writeJSON(w, 200, corrections)
}

func (a *Admin) stockRecordDelete(w http.ResponseWriter, r *http.Request) {
	claimID, ok := stockRecordID(w, r)
	if !ok {
		return
	}
	var request struct {
		Revision int    `json:"revision"`
		Reason   string `json:"reason"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeJSON(w, 400, map[string]string{"error": "Ungültige Löschdaten."})
		return
	}
	record, err := database.DeleteStockRecord(r.Context(), a.db, claimID, request.Revision, request.Reason)
	var validation *database.StockValidationError
	switch {
	case errors.As(err, &validation):
		writeJSON(w, 422, map[string]any{"error": validation.Error(), "fields": validation.Fields})
	case errors.Is(err, database.ErrStockRecordChanged):
		writeJSON(w, 409, map[string]string{"error": err.Error()})
	case errors.Is(err, database.ErrStockRecordNotFound):
		writeJSON(w, 404, map[string]string{"error": err.Error()})
	case err != nil:
		writeJSON(w, 500, map[string]string{"error": "Löschen derzeit nicht möglich. Bitte erneut versuchen."})
	default:
		writeJSON(w, 200, map[string]any{"deleted": record})
	}
}

func (a *Admin) stockDeletionList(w http.ResponseWriter, r *http.Request) {
	deletions, err := database.ListStockDeletions(r.Context(), a.db)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "Löschprotokoll derzeit nicht verfügbar."})
		return
	}
	writeJSON(w, 200, deletions)
}

func (a *Admin) stockDeletionRestore(w http.ResponseWriter, r *http.Request) {
	deletionID, ok := stockRecordID(w, r)
	if !ok {
		return
	}
	record, err := database.RestoreStockDeletion(r.Context(), a.db, deletionID)
	switch {
	case errors.Is(err, database.ErrStockRecordNotFound):
		writeJSON(w, 404, map[string]string{"error": err.Error()})
	case errors.Is(err, database.ErrStockDeletionRestored),
		errors.Is(err, database.ErrStockRestorePlaceOccupied),
		errors.Is(err, database.ErrStockRestoreTireSetActive),
		errors.Is(err, database.ErrStockRestoreState):
		writeJSON(w, 409, map[string]string{"error": err.Error()})
	case err != nil:
		writeJSON(w, 500, map[string]string{"error": "Wiederherstellen derzeit nicht möglich. Bitte erneut versuchen."})
	default:
		writeJSON(w, 200, map[string]any{"restored": record})
	}
}
