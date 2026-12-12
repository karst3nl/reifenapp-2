// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package handlers

import (
	"bytes"
	"compress/zlib"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/karst3nl/reifenapp-2/internal/database"
	"github.com/karst3nl/reifenapp-2/internal/models"
)

func TestManualLabelPDFUsesCurrentSettingsWithoutPrintJob(t *testing.T) {
	ctx := context.Background()
	db, err := database.Open(filepath.Join(t.TempDir(), "manual-labels.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	config, err := database.LabelConfiguration(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	config.Settings.Enabled = false
	config.Settings.Storage = false
	config.Settings.WheelChange = false
	if err = database.SaveLabelConfiguration(ctx, db, config); err != nil {
		t.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/storage", Storage(db))
	mux.HandleFunc("POST /api/wheel-changes", WheelChanges(db))
	mux.HandleFunc("GET /api/labels/{claim}/{operation}", LabelPDF(db))
	employeeID := testEmployee(t, db)
	input := models.StorageInput{
		Area: "C1", Number: 41, Name: "Manuel Etikett Fiktiv", Plate: "MZ-ML 101",
		Brand: "VW", Model: "Golf", TireType: "Winter", RimType: "Stahl",
		Front:      models.TireSize{Width: "205", Ratio: "55", Inches: "16", Load: "91", Speed: "H"},
		Rear:       models.TireSize{Width: "205", Ratio: "55", Inches: "16", Load: "91", Speed: "H"},
		FrontDepth: "6.5", RearDepth: "6.0", EmployeeID: employeeID,
	}
	type saveResponse struct {
		ID        int64  `json:"id"`
		Operation string `json:"operation"`
		PDFURL    string `json:"pdf_url"`
		LabelURL  string `json:"label_url"`
		LabelJob  int64  `json:"label_job"`
	}
	post := func(path string, input models.StorageInput) saveResponse {
		t.Helper()
		body, marshalErr := json.Marshal(input)
		if marshalErr != nil {
			t.Fatal(marshalErr)
		}
		request := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, request)
		if response.Code != http.StatusCreated {
			t.Fatalf("%s: %d %s", path, response.Code, response.Body)
		}
		var result saveResponse
		if unmarshalErr := json.Unmarshal(response.Body.Bytes(), &result); unmarshalErr != nil {
			t.Fatal(unmarshalErr)
		}
		return result
	}

	stored := post("/api/storage", input)
	if stored.Operation != "storage" || stored.LabelURL != models.LabelPath(stored.ID, "storage") || stored.LabelJob != 0 {
		t.Fatalf("storage response: %+v", stored)
	}
	input.Number = 42
	changed := post("/api/wheel-changes", input)
	if changed.Operation != "wheel_change" || changed.LabelURL != models.LabelPath(changed.ID, "wheel_change") || changed.LabelJob != 0 {
		t.Fatalf("wheel-change response: %+v", changed)
	}

	assertJobCount := func(want int) {
		t.Helper()
		var count int
		if queryErr := db.QueryRow("SELECT count(*) FROM label_print_jobs").Scan(&count); queryErr != nil {
			t.Fatal(queryErr)
		}
		if count != want {
			t.Fatalf("label jobs=%d, want %d", count, want)
		}
	}
	assertJobCount(0)

	get := func(path string) *httptest.ResponseRecorder {
		t.Helper()
		request := httptest.NewRequest(http.MethodGet, path, nil)
		// Deliberately no admin cookie or CSRF token: this is a public workshop PDF.
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, request)
		return response
	}
	assertPDF := func(response *httptest.ResponseRecorder, claimID int64, operation string) {
		t.Helper()
		if response.Code != http.StatusOK {
			t.Fatalf("GET label: %d %s", response.Code, response.Body)
		}
		if response.Header().Get("Content-Type") != "application/pdf" ||
			response.Header().Get("Cache-Control") != "private, no-store" ||
			response.Header().Get("X-Content-Type-Options") != "nosniff" ||
			response.Header().Get("Content-Disposition") != fmt.Sprintf(`inline; filename="reifenapp-etikett-%s-%d.pdf"`, operation, claimID) {
			t.Fatalf("PDF headers: %+v", response.Header())
		}
		if !bytes.HasPrefix(response.Body.Bytes(), []byte("%PDF-")) ||
			!bytes.Contains(response.Body.Bytes(), []byte("/MediaBox [0 0 221.10 144.57]")) ||
			bytes.Count(response.Body.Bytes(), []byte("/Type /Page\n")) != 1 {
			t.Fatal("response is not one inline 78 x 51 mm PDF label")
		}
	}
	storagePDF := get(stored.LabelURL)
	assertPDF(storagePDF, stored.ID, "storage")
	if !manualLabelPDFContainsText(storagePDF.Body.Bytes(), "Manuel Etikett Fiktiv") || !manualLabelPDFContainsText(storagePDF.Body.Bytes(), "C1.41") {
		t.Fatal("manual PDF did not use the historical receipt data")
	}
	assertPDF(get(changed.LabelURL), changed.ID, "wheel_change")
	assertJobCount(0)

	// Manual labels use the currently saved template after a settings change.
	config, err = database.LabelConfiguration(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	config.Settings.Elements = []models.LabelElement{{Field: "text", Text: "NEUVORLAGE", X: 3, Y: 3, Width: 72, Height: 10, Size: 12}}
	if err = database.SaveLabelConfiguration(ctx, db, config); err != nil {
		t.Fatal(err)
	}
	response := get(stored.LabelURL)
	assertPDF(response, stored.ID, "storage")
	if !manualLabelPDFContainsText(response.Body.Bytes(), "NEUVORLAGE") {
		t.Fatal("manual PDF did not use the currently saved label settings")
	}
	assertJobCount(0)

	for _, test := range []struct {
		path string
		code int
	}{
		{"/api/labels/0/storage.pdf", http.StatusBadRequest},
		{"/api/labels/not-a-number/storage.pdf", http.StatusBadRequest},
		{"/api/labels/1/storage", http.StatusBadRequest},
		{"/api/labels/1/reservation.pdf", http.StatusBadRequest},
		{"/api/labels/1/release.pdf", http.StatusBadRequest},
		{"/api/labels/1/relocation.pdf", http.StatusBadRequest},
		{"/api/labels/1/unknown.pdf", http.StatusBadRequest},
		{"/api/labels/999999/storage.pdf", http.StatusNotFound},
	} {
		response = get(test.path)
		if response.Code != test.code {
			t.Fatalf("%s: status=%d, want %d; body=%s", test.path, response.Code, test.code, response.Body)
		}
		if response.Header().Get("Cache-Control") != "private, no-store" || response.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Fatalf("%s: missing safe response headers", test.path)
		}
	}
	request := httptest.NewRequest(http.MethodPost, stored.LabelURL, strings.NewReader(`{"confirmed":true}`))
	response = httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	if response.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST manual label: %d", response.Code)
	}
	assertJobCount(0)

	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	if response = get(stored.LabelURL); response.Code != http.StatusInternalServerError {
		t.Fatalf("closed database: %d %s", response.Code, response.Body)
	}
}

func TestManualLabelPDFPreservesAutomaticJobFallback(t *testing.T) {
	ctx := context.Background()
	db, err := database.Open(filepath.Join(t.TempDir(), "automatic-and-manual-labels.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	config, err := database.LabelConfiguration(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	config.Settings.Enabled = true
	config.Settings.Queue = "Argox_Fiktiv"
	config.Settings.Storage = true
	config.Settings.WheelChange = false
	if err = database.SaveLabelConfiguration(ctx, db, config); err != nil {
		t.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/storage", Storage(db))
	mux.HandleFunc("GET /api/labels/{claim}/{operation}", LabelPDF(db))
	input := models.StorageInput{
		Area: "C1", Number: 43, Name: "Automatik Und Manuell Fiktiv", Plate: "MZ-AM 102",
		Brand: "VW", Model: "Golf", TireType: "Sommer", RimType: "Aluminium",
		Front:      models.TireSize{Width: "205", Ratio: "55", Inches: "16", Load: "91", Speed: "H"},
		Rear:       models.TireSize{Width: "205", Ratio: "55", Inches: "16", Load: "91", Speed: "H"},
		FrontDepth: "6.5", RearDepth: "6.0", EmployeeID: testEmployee(t, db),
	}
	body, _ := json.Marshal(input)
	request := httptest.NewRequest(http.MethodPost, "/api/storage", bytes.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	if response.Code != http.StatusCreated {
		t.Fatal(response.Code, response.Body)
	}
	var saved struct {
		ID       int64  `json:"id"`
		LabelURL string `json:"label_url"`
		LabelJob int64  `json:"label_job"`
	}
	if err = json.Unmarshal(response.Body.Bytes(), &saved); err != nil {
		t.Fatal(err)
	}
	if saved.LabelJob <= 0 || saved.LabelURL != models.LabelPath(saved.ID, "storage") {
		t.Fatalf("automatic fallback changed: %+v", saved)
	}
	jobID, err := database.LabelJobForClaim(ctx, db, saved.ID, "storage")
	if err != nil || jobID != saved.LabelJob {
		t.Fatalf("stored automatic job=%d, response=%d, err=%v", jobID, saved.LabelJob, err)
	}

	response = httptest.NewRecorder()
	mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, saved.LabelURL, nil))
	if response.Code != http.StatusOK || !bytes.HasPrefix(response.Body.Bytes(), []byte("%PDF-")) {
		t.Fatalf("manual PDF with automatic job: %d %s", response.Code, response.Body)
	}
	var count int
	if err = db.QueryRow("SELECT count(*) FROM label_print_jobs").Scan(&count); err != nil || count != 1 {
		t.Fatalf("manual GET created a job: count=%d err=%v", count, err)
	}
	job, err := database.LabelJobStatus(ctx, db, saved.LabelJob)
	if err != nil || job.Status != "pending" || job.Attempts != 0 {
		t.Fatalf("manual GET touched CUPS job state: %+v, err=%v", job, err)
	}
}

func manualLabelPDFContainsText(data []byte, text string) bool {
	for offset := 0; offset < len(data); {
		start := bytes.Index(data[offset:], []byte("stream\n"))
		if start < 0 {
			return false
		}
		start += offset + len("stream\n")
		end := bytes.Index(data[start:], []byte("\nendstream"))
		if end < 0 {
			return false
		}
		end += start
		reader, err := zlib.NewReader(bytes.NewReader(data[start:end]))
		if err == nil {
			decoded, readErr := io.ReadAll(reader)
			closeErr := reader.Close()
			if readErr == nil && closeErr == nil {
				// UTF-16BE PDF text stores ASCII with a zero byte before each rune.
				decoded = bytes.ReplaceAll(decoded, []byte{0}, nil)
				if bytes.Contains(decoded, []byte(text)) {
					return true
				}
			}
		}
		offset = end + len("\nendstream")
	}
	return false
}
