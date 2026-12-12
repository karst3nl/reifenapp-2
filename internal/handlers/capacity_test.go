// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/karst3nl/reifenapp-2/internal/database"
	"github.com/karst3nl/reifenapp-2/internal/models"
)

func TestCapacityHTTP(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "capacity.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/capacity", Capacity(db))
	get := func() *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", "/api/capacity", nil))
		return w
	}
	w := get()
	var result database.Capacity
	if err = json.Unmarshal(w.Body.Bytes(), &result); err != nil || w.Code != 200 || result.Free != 640 || result.Reserved != 0 || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal(w.Code, w.Body, err)
	}
	db.Close()
	if w = get(); w.Code != 500 {
		t.Fatal(w.Code, w.Body)
	}
}

func TestCapacityPlacesHTTP(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "capacity-places.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/capacity/places", CapacityPlaces(db))
	get := func(query string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", "/api/capacity/places?"+query, nil))
		return w
	}
	w := get("kind=free")
	var free database.CapacityPlaceList
	if err = json.Unmarshal(w.Body.Bytes(), &free); err != nil || w.Code != 200 || free.Kind != "free" || free.Total != 640 || len(free.Groups) == 0 || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal(w.Code, w.Body, err)
	}
	if w = get("kind=invalid"); w.Code != 422 || !strings.Contains(w.Body.String(), "frei, reserviert oder belegt") {
		t.Fatal(w.Code, w.Body)
	}
	if w = get(""); w.Code != 422 {
		t.Fatal(w.Code, w.Body)
	}
	w = get("kind=reserved")
	var reserved database.CapacityPlaceList
	if err = json.Unmarshal(w.Body.Bytes(), &reserved); err != nil || w.Code != 200 || reserved.Total != 0 || len(reserved.Groups) != 0 {
		t.Fatal(w.Code, w.Body, err)
	}
	input := models.ReservationInput{Area: "C1", Number: 2, Name: "Kapazität Fiktiv", Plate: "MZ-KP 123", Brand: "VW", Model: "Golf"}
	if _, err = database.CreateReservation(context.Background(), db, input); err != nil {
		t.Fatal(err)
	}
	w = get("kind=reserved")
	if err = json.Unmarshal(w.Body.Bytes(), &reserved); err != nil || w.Code != 200 || reserved.Total != 1 || len(reserved.Groups) != 1 || len(reserved.Groups[0].Items) != 1 {
		t.Fatal(w.Code, w.Body, err)
	}
	item := reserved.Groups[0].Items[0]
	if item.Place != "C1.2" || item.ClaimID <= 0 || item.Name != input.Name || item.Plate != input.Plate || item.Car != "VW Golf" || item.ReservedAt == "" {
		t.Fatal(item)
	}
	storage := models.StorageInput{Area: "C1", Number: 5, Name: "Belegt Fiktiv", Plate: "MZ-BF 123", Brand: "VW", Model: "Golf",
		TireType: "Winter", RimType: "Stahl",
		Front:      models.TireSize{Width: "205", Ratio: "55", Inches: "16", Load: "91", Speed: "H"},
		Rear:       models.TireSize{Width: "205", Ratio: "55", Inches: "16", Load: "91", Speed: "H"},
		FrontDepth: "6.0", RearDepth: "6.0"}
	if _, err = database.CreateStorage(context.Background(), db, storage); err != nil {
		t.Fatal(err)
	}
	w = get("kind=occupied")
	var occupied database.CapacityPlaceList
	if err = json.Unmarshal(w.Body.Bytes(), &occupied); err != nil || w.Code != 200 || occupied.Kind != "occupied" || occupied.Total != 1 || len(occupied.Groups) != 1 || len(occupied.Groups[0].Items) != 1 {
		t.Fatal(w.Code, w.Body, err)
	}
	occupiedItem := occupied.Groups[0].Items[0]
	if occupiedItem.Place != "C1.5" || occupiedItem.ClaimID <= 0 || occupiedItem.Name != storage.Name || occupiedItem.Plate != storage.Plate || occupiedItem.Car != "VW Golf" || occupiedItem.TireType != "Winter" {
		t.Fatal(occupiedItem)
	}
	db.Close()
	if w = get("kind=free"); w.Code != 500 {
		t.Fatal(w.Code, w.Body)
	}
}
