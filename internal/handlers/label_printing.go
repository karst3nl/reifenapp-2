// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package handlers

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/karst3nl/reifenapp-2/internal/database"
	"github.com/karst3nl/reifenapp-2/internal/labels"
	"github.com/karst3nl/reifenapp-2/internal/models"
	"github.com/karst3nl/reifenapp-2/internal/receipts"
)

func (a *Admin) StartLabelPrinter(ctx context.Context) (func(), error) {
	return a.printer.Start(ctx)
}
func (a *Admin) labelConfig(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		var c database.LabelConfig
		if !readStorageJSON(w, r, &c) {
			return
		}
		if err := c.Settings.Validate(); err != nil {
			writeJSON(w, 422, map[string]string{"error": err.Error()})
			return
		}
		if c.Settings.Enabled {
			if err := a.printer.Check(r.Context(), c.Settings.Queue); err != nil {
				writeJSON(w, 422, map[string]string{"error": err.Error()})
				return
			}
		}
		err := database.SaveLabelConfiguration(r.Context(), a.db, c)
		if errors.Is(err, database.ErrLabelRevision) {
			writeJSON(w, 409, map[string]string{"error": err.Error()})
			return
		}
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": "Druckereinstellungen konnten nicht gespeichert werden."})
			return
		}
	}
	c, err := database.LabelConfiguration(r.Context(), a.db)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "Druckereinstellungen derzeit nicht verfügbar."})
		return
	}
	writeJSON(w, 200, map[string]any{"config": c, "fields": models.LabelFields, "default": models.DefaultLabelSettings()})
}
func (a *Admin) labelPrinters(w http.ResponseWriter, r *http.Request) {
	printers, err := a.printer.Printers(r.Context())
	if err != nil {
		writeJSON(w, 200, map[string]any{"available": false, "printers": []any{}, "message": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"available": true, "printers": printers, "message": "USB-Warteschlangen des App-Servers. Physische Verbindung und Druckerzustand vor Ort prüfen."})
}
func (a *Admin) labelPreview(w http.ResponseWriter, r *http.Request) {
	var s models.LabelSettings
	if !readStorageJSON(w, r, &s) {
		return
	}
	data, err := labels.PDF(s, receipts.ExampleReceipt("storage"))
	if err != nil {
		writeJSON(w, 422, map[string]string{"error": err.Error()})
		return
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Content-Disposition", "inline; filename=etikett-vorschau.pdf")
	w.Write(data)
}
func (a *Admin) labelTest(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Confirmed bool `json:"confirmed"`
	}
	if !readStorageJSON(w, r, &input) {
		return
	}
	if !input.Confirmed {
		writeJSON(w, 422, map[string]string{"error": "Kalibrierungsdruck bitte bestätigen."})
		return
	}
	c, err := database.LabelConfiguration(r.Context(), a.db)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "Einstellungen nicht verfügbar."})
		return
	}
	if !models.ValidPrinterQueue(c.Settings.Queue) {
		writeJSON(w, 422, map[string]string{"error": "Drucker zuerst konfigurieren."})
		return
	}
	if err = a.printer.Check(r.Context(), c.Settings.Queue); err != nil {
		writeJSON(w, 422, map[string]string{"error": err.Error()})
		return
	}
	// Test always prints one fictional label, regardless of configured production copies.
	c.Settings.Copies = 1
	rct := receipts.ExampleReceipt("storage")
	rct.EventID = 0
	rct.ClaimID = 0
	id, err := database.TestLabelJob(r.Context(), a.db, c.Settings, rct)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "Kalibrierungsdruck nicht vorgemerkt."})
		return
	}
	writeJSON(w, 202, map[string]any{"id": id})
}
func (a *Admin) labelJobs(w http.ResponseWriter, r *http.Request) {
	jobs, err := database.LabelJobs(r.Context(), a.db)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "Druckaufträge derzeit nicht verfügbar."})
		return
	}
	writeJSON(w, 200, jobs)
}
func (a *Admin) labelJobAction(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		writeJSON(w, 400, map[string]string{"error": "Ungültiger Auftrag."})
		return
	}
	var input struct {
		Action    string `json:"action"`
		Confirmed bool   `json:"confirmed"`
	}
	if !readStorageJSON(w, r, &input) {
		return
	}
	if (input.Action != "retry" && input.Action != "cancel") || !input.Confirmed {
		writeJSON(w, 422, map[string]string{"error": "Aktion bitte ausdrücklich bestätigen. Bei erneutem Druck zuvor CUPS und Drucker prüfen."})
		return
	}
	if err = database.UpdateLabelJob(r.Context(), a.db, id, input.Action == "retry"); err != nil {
		writeJSON(w, 409, map[string]string{"error": "Auftrag nicht geändert. Status neu laden."})
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// manualLabelPrint queues a one-off reprint independently of automatic label
// printing. It still requires a configured local USB CUPS queue.
func (a *Admin) manualLabelPrint(w http.ResponseWriter, r *http.Request) {
	var input struct{}
	if !readStorageJSON(w, r, &input) {
		return
	}
	eventID, err := strconv.ParseInt(r.PathValue("event"), 10, 64)
	if err != nil || eventID < 1 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Ungültiger Historieneintrag."})
		return
	}
	config, err := database.LabelConfiguration(r.Context(), a.db)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Etikettendruck-Einstellungen derzeit nicht verfügbar."})
		return
	}
	if !models.ValidPrinterQueue(config.Settings.Queue) {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": database.ErrManualPrintQueue.Error()})
		return
	}
	if err = config.Settings.Validate(); err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
		return
	}
	if a.printer == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Druckdienst derzeit nicht verfügbar."})
		return
	}
	if err = a.printer.Check(r.Context(), config.Settings.Queue); err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
		return
	}
	id, err := database.EnqueueManualLabelJob(r.Context(), a.db, eventID, config.Revision)
	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "Historieneintrag nicht gefunden."})
		case errors.Is(err, database.ErrManualPrintConfig):
			writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		case errors.Is(err, database.ErrManualPrintSource), errors.Is(err, database.ErrUnsupportedManualPrint), errors.Is(err, database.ErrManualPrintQueue):
			writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
		default:
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Manueller Etikettendruck konnte nicht vorgemerkt werden."})
		}
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]any{
		"id":      id,
		"status":  "pending",
		"message": fmt.Sprintf("Etikettendruckauftrag #%d vorgemerkt. Die Übergabe an CUPS und der physische Ausdruck sind noch nicht bestätigt.", id),
	})
}

// LabelPDF renders a historical storage or wheel-change event with the current
// label template. Opening the PDF never accesses CUPS or creates a print job.
func LabelPDF(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "private, no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		claimID, err := strconv.ParseInt(r.PathValue("claim"), 10, 64)
		operation, ok := strings.CutSuffix(r.PathValue("operation"), ".pdf")
		if err != nil || claimID <= 0 || !ok || (operation != "storage" && operation != "wheel_change") {
			http.Error(w, "Ungültiges PDF-Etikett.", http.StatusBadRequest)
			return
		}
		receipt, err := database.Receipt(r.Context(), db, claimID, operation)
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Vorgangsetikett nicht gefunden.", http.StatusNotFound)
			return
		}
		if err != nil {
			http.Error(w, "Etikett derzeit nicht abrufbar. Bitte erneut versuchen.", http.StatusInternalServerError)
			return
		}
		config, err := database.LabelConfiguration(r.Context(), db)
		if err != nil {
			http.Error(w, "Etikettenvorlage derzeit nicht abrufbar. Bitte erneut versuchen.", http.StatusInternalServerError)
			return
		}
		data, err := labels.PDF(config.Settings, receipt)
		if err != nil {
			http.Error(w, "Etikett konnte nicht erstellt werden. Der Vorgang bleibt gespeichert. Bitte erneut versuchen.", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/pdf")
		w.Header().Set("Content-Disposition", fmt.Sprintf(`inline; filename="reifenapp-etikett-%s-%d.pdf"`, operation, claimID))
		_, _ = w.Write(data)
	}
}

// LabelJobPDF renders the stored label snapshot regardless of print status.
// It uses the same unauthenticated access as the label job status endpoint.
func LabelJobPDF(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil || id < 1 {
			writeJSON(w, 400, map[string]string{"error": "Ungültiger Auftrag."})
			return
		}
		j, err := database.LabelJobStatus(r.Context(), db, id)
		if errors.Is(err, sql.ErrNoRows) {
			writeJSON(w, 404, map[string]string{"error": "Auftrag nicht gefunden."})
			return
		}
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": "Etikett derzeit nicht verfügbar."})
			return
		}
		data, err := labels.PDF(j.Settings, j.Receipt)
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": "Etikett konnte nicht erstellt werden."})
			return
		}
		w.Header().Set("Content-Type", "application/pdf")
		w.Header().Set("Cache-Control", "private, no-store")
		w.Header().Set("Content-Disposition", "inline; filename=etikett-auftrag.pdf")
		w.Write(data)
	}
}

func LabelJobStatus(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil || id < 1 {
			writeJSON(w, 400, map[string]string{"error": "Ungültiger Auftrag."})
			return
		}
		j, err := database.LabelJobStatus(r.Context(), db, id)
		if errors.Is(err, sql.ErrNoRows) {
			writeJSON(w, 404, map[string]string{"error": "Auftrag nicht gefunden."})
			return
		}
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": "Druckstatus derzeit nicht verfügbar."})
			return
		}
		writeJSON(w, 200, map[string]any{"id": j.ID, "status": j.Status, "message": j.Message, "cups_id": j.CUPSID})
	}
}
