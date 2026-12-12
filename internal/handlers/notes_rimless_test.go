// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/karst3nl/reifenapp-2/internal/database"
	"github.com/karst3nl/reifenapp-2/internal/models"
)

func TestReservationAndReleaseNotesHTTP(t *testing.T) {
	ctx := context.Background()
	db, err := database.Open(filepath.Join(t.TempDir(), "notes.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	employeeID := testEmployee(t, db)

	body := fmt.Sprintf(`{"area":"C1","number":2,"name":"API Notiz Fiktiv","plate":"MZ-AN 123","brand":"VW","model":"Golf","employee_id":%d,"notes":"  Bitte vorher anrufen.  "}`, employeeID)
	r := httptest.NewRequest("POST", "/api/reservations", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	Reservations(db)(w, r)
	if w.Code != 201 {
		t.Fatalf("reservation: %d %s", w.Code, w.Body)
	}
	var reservationID int64
	if err = db.QueryRow("SELECT id FROM storage_claims WHERE place_id='C1.2' AND kind='reservation'").Scan(&reservationID); err != nil {
		t.Fatal(err)
	}
	var notes string
	if err = db.QueryRow("SELECT notes FROM storage_claims WHERE id=?", reservationID).Scan(&notes); err != nil {
		t.Fatal(err)
	}
	if notes != "Bitte vorher anrufen." {
		t.Fatalf("reservation notes: %q", notes)
	}

	storage := models.StorageInput{Area: "C1", Number: 3, Name: "API Auslagerung Fiktiv", Plate: "MZ-AU 123", Brand: "VW", Model: "Golf", TireType: "Winter", RimType: "Stahl", Front: models.TireSize{Width: "205", Ratio: "55", Inches: "16", Load: "91", Speed: "H"}, Rear: models.TireSize{Width: "205", Ratio: "55", Inches: "16", Load: "91", Speed: "H"}, FrontDepth: "6.5", RearDepth: "6.0", Notes: "Alter Einlagerungshinweis", EmployeeID: employeeID}
	claimID, err := database.CreateStorage(ctx, db, storage)
	if err != nil {
		t.Fatal(err)
	}
	release := `{"area":"C1","number":3,"claim_id":` + notesJSONNumber(claimID) + `,"employee_id":` + notesJSONNumber(employeeID) + `,"confirmed":true,"notes":"  Nur an den Kunden.  "}`
	r = httptest.NewRequest("POST", "/api/releases", strings.NewReader(release))
	r.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	Releases(db)(w, r)
	if w.Code != 200 {
		t.Fatalf("release: %d %s", w.Code, w.Body)
	}
	if err = db.QueryRow("SELECT notes FROM storage_releases WHERE claim_id=?", claimID).Scan(&notes); err != nil {
		t.Fatal(err)
	}
	if notes != "Nur an den Kunden." {
		t.Fatalf("release notes: %q", notes)
	}
}

func TestRimlessStorageHTTP(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "rimless.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	employeeID := testEmployee(t, db)
	body := fmt.Sprintf(`{"area":"C1","number":2,"name":"API Lose Reifen","plate":"MZ-AL 123","brand":"VW","model":"Golf","tire_type":"Sommer","without_rims":true,"front":{"width":"205","ratio":"55","inches":"16","load":"91","speed":"H"},"rear":{"width":"205","ratio":"55","inches":"16","load":"91","speed":"H"},"front_depth":"6.5","rear_depth":"6.0","employee_id":%d}`, employeeID)
	r := httptest.NewRequest("POST", "/api/storage", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	Storage(db)(w, r)
	if w.Code != 201 {
		t.Fatalf("rimless storage: %d %s", w.Code, w.Body)
	}
	var withoutRims int
	if err = db.QueryRow("SELECT d.without_rims FROM storage_details d JOIN storage_claims s ON s.id=d.claim_id WHERE s.place_id='C1.2'").Scan(&withoutRims); err != nil || withoutRims != 1 {
		t.Fatalf("stored without_rims: %d %v", withoutRims, err)
	}
}

func notesJSONNumber(value int64) string {
	encoded, _ := json.Marshal(value)
	return string(encoded)
}
