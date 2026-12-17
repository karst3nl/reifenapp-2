// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/karst3nl/reifenapp-2/internal/database"
	"github.com/karst3nl/reifenapp-2/internal/models"
	"github.com/karst3nl/reifenapp-2/internal/receipts"
)

func TestManualLabelPrintQueuesWithAutomaticPrintingDisabled(t *testing.T) {
	ctx := context.Background()
	db, err := database.Open(filepath.Join(t.TempDir(), "manual-label-print.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	config, err := database.LabelConfiguration(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	config.Settings.Queue = "Argox_USB"
	config.Settings.Enabled = false
	if err = database.SaveLabelConfiguration(ctx, db, config); err != nil {
		t.Fatal(err)
	}
	input := databaseTestStorageInput()
	input.Number = 74
	claim, err := database.CreateStorage(ctx, db, input)
	if err != nil {
		t.Fatal(err)
	}
	var eventID int64
	if err = db.QueryRowContext(ctx, "SELECT id FROM history_events WHERE claim_id=? AND operation='storage'", claim).Scan(&eventID); err != nil {
		t.Fatal(err)
	}

	admin, err := NewAdmin(db, receipts.Header{})
	if err != nil {
		t.Fatal(err)
	}
	admin.printer.Run = fakeManualPrintCommand(t, "Argox_USB")
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/labels/events/{event}/print", admin.manualLabelPrint)
	call := func(origin string) *httptest.ResponseRecorder {
		request := httptest.NewRequest(http.MethodPost, "/api/labels/events/"+strconv.FormatInt(eventID, 10)+"/print", bytes.NewBufferString("{}"))
		request.Header.Set("Content-Type", "application/json")
		if origin != "" {
			request.Header.Set("Origin", origin)
		}
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, request)
		return response
	}

	if response := call("https://foreign.example"); response.Code != http.StatusForbidden {
		t.Fatalf("cross-origin print accepted: %d %s", response.Code, response.Body)
	}
	for range 2 {
		response := call("")
		if response.Code != http.StatusAccepted {
			t.Fatalf("manual print status=%d body=%s", response.Code, response.Body)
		}
	}
	jobs, err := database.LabelJobs(ctx, db)
	if err != nil || len(jobs) != 2 {
		t.Fatalf("manual label jobs=%d err=%v", len(jobs), err)
	}
	for _, job := range jobs {
		if !job.Manual || job.EventID != eventID || job.Settings.Enabled {
			t.Fatalf("unexpected manual label job: %+v", job)
		}
	}
	config, err = database.LabelConfiguration(ctx, db)
	if err != nil || config.Settings.Enabled {
		t.Fatalf("manual print changed automatic setting: %+v err=%v", config, err)
	}
}

func TestManualDocumentPrintHasIndependentAdminSwitch(t *testing.T) {
	ctx := context.Background()
	db, err := database.Open(filepath.Join(t.TempDir(), "manual-document-print.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	config, err := database.DocumentPrintConfiguration(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	config.Settings.Queue = "A4_USB"
	config.Settings.Enabled = false
	config.Settings.ManualEnabled = false
	if err = database.SaveDocumentPrintConfiguration(ctx, db, config); err != nil {
		t.Fatal(err)
	}
	config, err = database.DocumentPrintConfiguration(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	input := databaseTestStorageInput()
	input.Number = 75
	claim, err := database.CreateStorage(ctx, db, input)
	if err != nil {
		t.Fatal(err)
	}
	var eventID int64
	if err = db.QueryRowContext(ctx, "SELECT id FROM history_events WHERE claim_id=? AND operation='storage'", claim).Scan(&eventID); err != nil {
		t.Fatal(err)
	}

	admin, err := NewAdmin(db, receipts.Header{})
	if err != nil {
		t.Fatal(err)
	}
	admin.printer.Run = fakeManualPrintCommand(t, "A4_USB")
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/receipts/events/{event}/print", admin.manualDocumentPrint)
	requestFor := func() *http.Request {
		request := httptest.NewRequest(http.MethodPost, "/api/receipts/events/"+strconv.FormatInt(eventID, 10)+"/print", bytes.NewBufferString("{}"))
		request.Header.Set("Content-Type", "application/json")
		return request
	}
	call := func() *httptest.ResponseRecorder {
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, requestFor())
		return response
	}

	if response := call(); response.Code != http.StatusForbidden {
		t.Fatalf("manual document print should default to disabled: %d %s", response.Code, response.Body)
	}
	config.Settings.Enabled = true
	if err = database.SaveDocumentPrintConfiguration(ctx, db, config); err != nil {
		t.Fatal(err)
	}
	config, err = database.DocumentPrintConfiguration(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if response := call(); response.Code != http.StatusForbidden {
		t.Fatalf("automatic switch unexpectedly enabled manual printing: %d %s", response.Code, response.Body)
	}
	config.Settings.ManualEnabled = true
	if err = database.SaveDocumentPrintConfiguration(ctx, db, config); err != nil {
		t.Fatal(err)
	}
	response := call()
	if response.Code != http.StatusAccepted {
		t.Fatalf("manual document print status=%d body=%s", response.Code, response.Body)
	}
	var result struct {
		ID      int64  `json:"id"`
		Status  string `json:"status"`
		Message string `json:"message"`
	}
	if err = json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.ID < 1 || result.Status != "pending" || !strings.Contains(result.Message, "nicht bestätigt") {
		t.Fatalf("unexpected response: %+v", result)
	}
	jobs, err := database.DocumentJobs(ctx, db)
	if err != nil || len(jobs) != 1 || !jobs[0].Manual || jobs[0].EventID != eventID || !jobs[0].Settings.Enabled || !jobs[0].Settings.ManualEnabled {
		t.Fatalf("manual document job=%+v err=%v", jobs, err)
	}
}

func fakeManualPrintCommand(t *testing.T, queue string) func(context.Context, string, []byte, ...string) ([]byte, error) {
	t.Helper()
	return func(_ context.Context, name string, _ []byte, args ...string) ([]byte, error) {
		if name == "lp" {
			t.Fatal("manual print request must enqueue, not print in the HTTP handler")
		}
		if name != "lpstat" {
			t.Fatalf("unexpected command %q", name)
		}
		if strings.Contains(strings.Join(args, " "), "-v") {
			return []byte("device for " + queue + ": usb://Example/Printer\n"), nil
		}
		return []byte("printer " + queue + " is idle. enabled since today"), nil
	}
}

func databaseTestStorageInput() models.StorageInput {
	return models.StorageInput{
		Area: "C1", Number: 1, Name: "Drucktest Fiktiv", Plate: "MZ-DR 123",
		Brand: "VW", Model: "Golf", TireType: "Winter", RimType: "Stahl",
		Front:      models.TireSize{Width: "205", Ratio: "55", Inches: "16", Load: "91", Speed: "H"},
		Rear:       models.TireSize{Width: "205", Ratio: "55", Inches: "16", Load: "91", Speed: "H"},
		FrontDepth: "6.5", RearDepth: "6.0",
	}
}
