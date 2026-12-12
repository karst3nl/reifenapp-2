// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/karst3nl/reifenapp-2/internal/database"
	"github.com/karst3nl/reifenapp-2/internal/models"
)

func TestPlaceContextHTTP(t *testing.T) {
	ctx := context.Background()
	db, err := database.Open(filepath.Join(t.TempDir(), "place-context.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/places/context", PlaceContext(db))
	get := func(query string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", "/api/places/context?"+query, nil))
		return w
	}
	read := func(w *httptest.ResponseRecorder) database.PlaceContext {
		t.Helper()
		var result database.PlaceContext
		if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
			t.Fatalf("%s: %v", w.Body, err)
		}
		return result
	}
	w := get("area=OL&number=12")
	if free := read(w); w.Code != 200 || free.Status != "free" || free.Place != "OL.12" || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("%d %+v", w.Code, free)
	}
	reservation := models.ReservationInput{Area: "OL", Number: 13, Name: "Kontext Fiktiv", Plate: "MZ-KX 123", Brand: "VW", Model: "Golf"}
	claimID, err := database.CreateReservation(ctx, db, reservation)
	if err != nil {
		t.Fatal(err)
	}
	w = get("area=OL&number=13")
	if reserved := read(w); w.Code != 200 || reserved.Status != "reserved" || reserved.ClaimID != claimID || reserved.Name != reservation.Name || reserved.Plate != reservation.Plate || reserved.Car != "VW Golf" {
		t.Fatalf("%d %+v", w.Code, reserved)
	}
	storage := models.StorageInput{Area: "OL", Number: 14, Name: "Kontext Belegt", Plate: "MZ-KB 123", Brand: "VW", Model: "Golf",
		TireType: "Winter", RimType: "Stahl",
		Front:      models.TireSize{Width: "205", Ratio: "55", Inches: "16", Load: "91", Speed: "H"},
		Rear:       models.TireSize{Width: "205", Ratio: "55", Inches: "16", Load: "91", Speed: "H"},
		FrontDepth: "6.0", RearDepth: "6.0"}
	occupancyID, err := database.CreateStorage(ctx, db, storage)
	if err != nil {
		t.Fatal(err)
	}
	w = get("area=OL&number=14")
	if occupied := read(w); w.Code != 200 || occupied.Status != "occupied" || occupied.ClaimID != occupancyID || occupied.TireType != "Winter" {
		t.Fatalf("%d %+v", w.Code, occupied)
	}
	for _, query := range []string{"area=OL&number=99", "area=&number=1", "area=OL&number=x", "area=OL"} {
		if w = get(query); w.Code != 422 {
			t.Fatalf("%s: %d %s", query, w.Code, w.Body)
		}
		if w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("cache")
		}
	}
	db.Close()
	if w = get("area=OL&number=12"); w.Code != 500 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
}
