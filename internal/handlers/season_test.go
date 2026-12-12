// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/karst3nl/reifenapp-2/internal/database"
)

func TestSeasonProgressHTTP(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "season.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	now, _ := time.Parse(time.RFC3339, "2027-01-10T12:00:00Z")
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/season", seasonProgress(db, func() time.Time { return now }))
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("GET", "/api/season", nil))
	var progress database.SeasonProgress
	if err = json.Unmarshal(w.Body.Bytes(), &progress); err != nil || w.Code != 200 || progress.Season.Label != "Winter 2026/27" || progress.Total != 0 {
		t.Fatal(w.Body, err)
	}
	if w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("missing no-store")
	}
	if err = database.SeedDevelopment(db); err != nil {
		t.Fatal(err)
	}
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("GET", "/api/season", nil))
	if err = json.Unmarshal(w.Body.Bytes(), &progress); err != nil || progress.Unknown != 2 || progress.Total != 0 {
		t.Fatal(w.Body, err)
	}
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("POST", "/api/season", nil))
	if w.Code != 405 {
		t.Fatal(w.Code)
	}
	db.Close()
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("GET", "/api/season", nil))
	if w.Code != 500 || strings.Contains(w.Body.String(), "sqlite") {
		t.Fatal(w.Code, w.Body)
	}
}

func TestSeasonHTTPWithCSVAndUnknownPagination(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "season-csv.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	now, _ := time.Parse(time.RFC3339, "2027-01-10T12:00:00Z")
	if _, err = db.Exec(`INSERT INTO history_events(claim_id,operation,occurred_at,place,name,plate,car,payload,source,import_key)
	 VALUES(NULL,'wheel_change','2026-11-01T10:00:00Z','C1.1','CSV Kunde (fiktiv)','MZ-CS 1','Fiktives Fahrzeug','{"tire_type":"Sommer"}','csv','csv-http-1')`); err != nil {
		t.Fatal(err)
	}
	customer, err := db.Exec("INSERT INTO customers(name) VALUES('Unklarer Bestand (fiktiv)')")
	if err != nil {
		t.Fatal(err)
	}
	customerID, _ := customer.LastInsertId()
	vehicle, err := db.Exec("INSERT INTO vehicles(customer_id,plate,car) VALUES(?,'MZ-UN 1','Fiktives Fahrzeug')", customerID)
	if err != nil {
		t.Fatal(err)
	}
	vehicleID, _ := vehicle.LastInsertId()
	for i := 0; i < 53; i++ {
		tire, insertErr := db.Exec("INSERT INTO tire_sets(vehicle_id) VALUES(?)", vehicleID)
		if insertErr != nil {
			t.Fatal(insertErr)
		}
		tireID, _ := tire.LastInsertId()
		if _, insertErr = db.Exec("INSERT INTO storage_claims(place_id,tire_set_id,kind,status,updated_at) VALUES(?,?,'occupancy','active','2026-11-01T10:00:00Z')", fmt.Sprintf("C2.%d", 201+i), tireID); insertErr != nil {
			t.Fatal(insertErr)
		}
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/season", seasonProgress(db, func() time.Time { return now }))
	mux.HandleFunc("GET /api/season/unknown", seasonUnknown(db, func() time.Time { return now }))
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("GET", "/api/season", nil))
	var progress database.SeasonProgress
	if err = json.Unmarshal(w.Body.Bytes(), &progress); err != nil || w.Code != 200 ||
		progress.CSVCompleted != 1 || progress.Completed != 1 || progress.Total != 1 || progress.Unknown != 53 {
		t.Fatal(w.Body, err)
	}
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("GET", "/api/season/unknown", nil))
	var page database.SeasonUnknownReport
	if err = json.Unmarshal(w.Body.Bytes(), &page); err != nil || w.Code != 200 || page.Count != 53 || len(page.Items) != 50 || !page.HasMore || page.NextCursor == "" {
		t.Fatal(w.Body, err)
	}
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("GET", "/api/season/unknown?cursor="+page.NextCursor, nil))
	var second database.SeasonUnknownReport
	if err = json.Unmarshal(w.Body.Bytes(), &second); err != nil || w.Code != 200 || second.Count != 53 || len(second.Items) != 3 || second.HasMore || second.NextCursor != "" {
		t.Fatal(w.Body, err)
	}
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("GET", "/api/season/unknown?cursor=kaputt", nil))
	if w.Code != 400 || !strings.Contains(w.Body.String(), "Seitenzeiger") {
		t.Fatal(w.Code, w.Body)
	}
	db.Close()
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("GET", "/api/season/unknown", nil))
	if w.Code != 500 || strings.Contains(w.Body.String(), "sqlite") {
		t.Fatal(w.Code, w.Body)
	}
}
