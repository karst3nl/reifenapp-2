// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package handlers

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/karst3nl/reifenapp-2/internal/database"
	"github.com/karst3nl/reifenapp-2/internal/models"
	"github.com/karst3nl/reifenapp-2/internal/receipts"
)

func (a *Admin) documentPrintConfig(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		var c database.DocumentPrintConfig
		if !readStorageJSON(w, r, &c) {
			return
		}
		if err := c.Settings.Validate(); err != nil {
			writeJSON(w, 422, map[string]string{"error": err.Error()})
			return
		}
		if c.Settings.Enabled {
			if err := a.printer.CheckDocument(r.Context(), c.Settings.Queue); err != nil {
				writeJSON(w, 422, map[string]string{"error": err.Error()})
				return
			}
		}
		err := database.SaveDocumentPrintConfiguration(r.Context(), a.db, c)
		if errors.Is(err, database.ErrDocumentPrintRevision) {
			writeJSON(w, 409, map[string]string{"error": err.Error()})
			return
		}
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": "Belegdruck-Einstellungen konnten nicht gespeichert werden."})
			return
		}
	}
	c, err := database.DocumentPrintConfiguration(r.Context(), a.db)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "Belegdruck-Einstellungen derzeit nicht verfügbar."})
		return
	}
	writeJSON(w, 200, map[string]any{"config": c})
}

func (a *Admin) documentPrintPrinters(w http.ResponseWriter, r *http.Request) {
	printers, err := a.printer.DocumentPrinters(r.Context())
	if err != nil {
		writeJSON(w, 200, map[string]any{"available": false, "printers": []any{}, "message": err.Error()})
		return
	}
	if len(printers) == 0 {
		writeJSON(w, 200, map[string]any{"available": false, "printers": []any{}, "message": "Keine lokale USB-CUPS-Warteschlange gefunden. Netzwerkdrucker werden nicht angezeigt."})
		return
	}
	writeJSON(w, 200, map[string]any{"available": true, "printers": printers, "message": "Nur lokal per USB angeschlossene CUPS-Warteschlangen. Netzwerkdrucker werden nicht angezeigt; Druckerstatus vor Ort prüfen."})
}

func (a *Admin) documentPrintTest(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Confirmed bool `json:"confirmed"`
	}
	if !readStorageJSON(w, r, &input) {
		return
	}
	if !input.Confirmed {
		writeJSON(w, 422, map[string]string{"error": "Testdruck bitte bestätigen."})
		return
	}
	c, err := database.DocumentPrintConfiguration(r.Context(), a.db)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "Einstellungen nicht verfügbar."})
		return
	}
	if !models.ValidPrinterQueue(c.Settings.Queue) {
		writeJSON(w, 422, map[string]string{"error": "Drucker zuerst konfigurieren."})
		return
	}
	if err = a.printer.CheckDocument(r.Context(), c.Settings.Queue); err != nil {
		writeJSON(w, 422, map[string]string{"error": err.Error()})
		return
	}
	// A test always prints one fictional A4 receipt.
	c.Settings.Copies = 1
	receipt := receipts.ExampleReceipt("storage")
	receipt.EventID = 0
	receipt.ClaimID = 0
	id, err := database.TestDocumentJob(r.Context(), a.db, c.Settings, receipt)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "Testdruck nicht vorgemerkt."})
		return
	}
	writeJSON(w, 202, map[string]any{"id": id})
}

func (a *Admin) documentPrintJobs(w http.ResponseWriter, r *http.Request) {
	jobs, err := database.DocumentJobs(r.Context(), a.db)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "Belegdruck-Aufträge derzeit nicht verfügbar."})
		return
	}
	writeJSON(w, 200, jobs)
}

func (a *Admin) documentPrintJobAction(w http.ResponseWriter, r *http.Request) {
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
	if err = database.UpdateDocumentJob(r.Context(), a.db, id, input.Action == "retry"); err != nil {
		writeJSON(w, 409, map[string]string{"error": "Auftrag nicht geändert. Status neu laden."})
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// DocumentPrintJobPDF renders the stored A4 receipt snapshot regardless of
// print status. It uses the same unauthenticated access as manual receipts.
func DocumentPrintJobPDF(db *sql.DB, headers ...receipts.Header) http.HandlerFunc {
	header := receipts.Header{}
	if len(headers) > 0 {
		header = headers[0]
	}
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil || id < 1 {
			writeJSON(w, 400, map[string]string{"error": "Ungültiger Auftrag."})
			return
		}
		j, err := database.DocumentJobByID(r.Context(), db, id)
		if errors.Is(err, sql.ErrNoRows) {
			writeJSON(w, 404, map[string]string{"error": "Auftrag nicht gefunden."})
			return
		}
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": "Beleg derzeit nicht verfügbar."})
			return
		}
		layout, err := database.LoadPDFLayout(r.Context(), db, j.Receipt.Operation)
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": "Druckvorlage derzeit nicht verfügbar."})
			return
		}
		var data []byte
		if layout.Enabled {
			data, _, err = receipts.GenerateWithFallback(j.Receipt, header, layout.Template)
		} else {
			data, err = receipts.GenerateWithHeader(j.Receipt, header)
		}
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": "Beleg konnte nicht erstellt werden."})
			return
		}
		w.Header().Set("Content-Type", "application/pdf")
		w.Header().Set("Cache-Control", "private, no-store")
		w.Header().Set("Content-Disposition", fmt.Sprintf(`inline; filename="reifenapp-beleg-%d.pdf"`, id))
		w.Write(data)
	}
}
