// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/karst3nl/reifenapp-2/internal/database"
	"github.com/karst3nl/reifenapp-2/internal/models"
)

func TestWheelChangesHTTP(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "test.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/wheel-changes", WheelChanges(db))
	call := func(body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "/api/wheel-changes", strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}
	if w := call("{}"); w.Code != 422 {
		t.Fatal(w.Body)
	}
	if w := call(`{"operation":"storage"}`); w.Code != 400 {
		t.Fatal(w.Body)
	}
	input := models.StorageInput{Area: "C1", Number: 2, Name: "Radwechsel API Fiktiv", Plate: "MZ-RW 123", Brand: "VW", Model: "Golf", TireType: "Winter", RimType: "Stahl", Front: models.TireSize{Width: "205", Ratio: "55", Inches: "16", Load: "91", Speed: "H"}, Rear: models.TireSize{Width: "205", Ratio: "55", Inches: "16", Load: "91", Speed: "H"}, FrontDepth: "6.5", RearDepth: "6.0", EmployeeID: testEmployee(t, db)}
	body, _ := json.Marshal(input)
	w := call(string(body))
	if w.Code != 201 {
		t.Fatal(w.Body)
	}
	var result struct {
		Operation string `json:"operation"`
	}
	if err = json.Unmarshal(w.Body.Bytes(), &result); err != nil || result.Operation != "wheel_change" {
		t.Fatal(w.Body, err)
	}
	if w = call(string(body)); w.Code != 409 {
		t.Fatal(w.Body)
	}
	input.TireType = "Sommer"
	body, _ = json.Marshal(input)
	w = call(string(body))
	if w.Code != 201 {
		t.Fatal("occupied own place must swap", w.Code, w.Body)
	}
	var count int
	if err = db.QueryRow("SELECT count(*) FROM storage_claims WHERE status='active' AND place_id='C1.2'").Scan(&count); err != nil || count != 1 {
		t.Fatal(count, err)
	}
	w = call(string(body))
	if err = db.QueryRow("SELECT count(*) FROM history_events WHERE operation='release'").Scan(&count); err != nil || count != 0 {
		t.Fatal("swap generated release event", count, err)
	}
	if err = db.QueryRow("SELECT count(*) FROM storage_releases").Scan(&count); err != nil || count != 0 {
		t.Fatal("swap generated release log", count, err)
	}
	var duplicate struct{ Fields map[string]string }
	if err = json.Unmarshal(w.Body.Bytes(), &duplicate); err != nil || w.Code != 409 || duplicate.Fields["tire_type"] == "" {
		t.Fatal(w.Code, w.Body, err)
	}
	input.Name = "Fremder Kunde (fiktiv)"
	input.TireType = "Winter"
	body, _ = json.Marshal(input)
	w = call(string(body))
	var owner struct{ Fields map[string]string }
	if err = json.Unmarshal(w.Body.Bytes(), &owner); err != nil || w.Code != 409 || owner.Fields["name"] == "" || owner.Fields["plate"] == "" {
		t.Fatal(w.Code, w.Body, err)
	}
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("GET", "/api/wheel-changes", nil))
	if w.Code != 405 {
		t.Fatal(w.Code)
	}
	db.Close()
	if w = call(string(body)); w.Code != 500 {
		t.Fatal(w.Body)
	}
}

func TestWheelContextHTTP(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "wheel-context.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/wheel-changes/context", WheelContext(db))
	call := func(area string, number int) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", fmt.Sprintf("/api/wheel-changes/context?area=%s&number=%d", area, number), nil))
		return w
	}
	for _, tc := range []struct {
		area   string
		number int
		code   int
	}{{"C1", 2, 404}, {"bad!", 2, 422}, {"C1", 0, 422}, {"C2", 2, 422}} {
		if w := call(tc.area, tc.number); w.Code != tc.code {
			t.Fatalf("%s.%d: %d %s", tc.area, tc.number, w.Code, w.Body)
		}
	}
	input := models.StorageInput{Area: "C1", Number: 3, Name: "Kontext Fiktiv", Plate: "MZ-KX 123", Brand: "VW", Model: "Golf", TireType: "Winter", RimType: "Stahl", Front: models.TireSize{Width: "205", Ratio: "55", Inches: "16", Load: "91", Speed: "H"}, Rear: models.TireSize{Width: "205", Ratio: "55", Inches: "16", Load: "91", Speed: "H"}, FrontDepth: "6.5", RearDepth: "7.0", Hubcaps: models.Accessory{Present: true, Location: "Am Radsatz"}}
	if _, err = database.CreateStorage(context.Background(), db, input); err != nil {
		t.Fatal(err)
	}
	w := call("C1", 3)
	var result database.WheelContext
	if err = json.Unmarshal(w.Body.Bytes(), &result); err != nil || w.Code != 200 || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal(w.Code, w.Body, err)
	}
	if result.Place != "C1.3" || result.Name != input.Name || result.Plate != input.Plate || result.Car != "VW Golf" || result.TireType != input.TireType || result.Front != input.Front || result.FrontDepth != input.FrontDepth || !result.Accessories["hubcaps"].Present {
		t.Fatalf("context: %+v", result)
	}
	reservation := models.ReservationInput{Area: "C1", Number: 2, Name: "Reserviert Fiktiv", Plate: "MZ-RV 123", Brand: "VW", Model: "Golf"}
	if _, err = database.CreateReservation(context.Background(), db, reservation); err != nil {
		t.Fatal(err)
	}
	if w = call("C1", 2); w.Code != 409 {
		t.Fatal(w.Code, w.Body)
	}
	db.Close()
	if w = call("C1", 3); w.Code != 500 {
		t.Fatal(w.Code, w.Body)
	}
}
