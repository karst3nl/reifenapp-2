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
	"time"

	"github.com/karst3nl/reifenapp-2/internal/database"
	"github.com/karst3nl/reifenapp-2/internal/models"
)

func TestCancelReservationHTTP(t *testing.T) {
	ctx := context.Background()
	db, err := database.Open(filepath.Join(t.TempDir(), "cancel-reservation.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	employeeID := testEmployee(t, db)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/reservations/cancel", CancelReservation(db))
	call := func(body string) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest("POST", "/api/reservations/cancel", strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}
	input := models.ReservationInput{Area: "C1", Number: 2, Name: "Storno Fiktiv", Plate: "MZ-SF 123", Brand: "VW", Model: "Golf", EmployeeID: employeeID}
	claimID, err := database.CreateReservation(ctx, db, input)
	if err != nil {
		t.Fatal(err)
	}
	statsBefore, err := database.EmployeeActivityStats(ctx, db, time.Time{}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	body, _ := json.Marshal(map[string]any{
		"area": "C1", "number": 2, "claim_id": claimID, "employee_id": employeeID,
		"confirmed": true, "reason": "Kunde abgesagt",
	})
	w := call(string(body))
	var cancellation database.ReservationCancellation
	if err = json.Unmarshal(w.Body.Bytes(), &cancellation); err != nil || w.Code != 200 ||
		cancellation.Place != "C1.2" || cancellation.Message == "" || cancellation.CancelledAt == "" ||
		w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("%d %s %v", w.Code, w.Body, err)
	}
	var auditEmployee int64
	var reason string
	if err = db.QueryRow("SELECT employee_id,reason FROM reservation_cancellations WHERE claim_id=?", claimID).Scan(&auditEmployee, &reason); err != nil || auditEmployee != employeeID || reason != "Kunde abgesagt" {
		t.Fatalf("audit: %d %q %v", auditEmployee, reason, err)
	}
	place, err := database.GetPlaceContext(ctx, db, "C1", 2)
	if err != nil || place.Status != "free" {
		t.Fatalf("place: %+v %v", place, err)
	}
	statsAfter, err := database.EmployeeActivityStats(ctx, db, time.Time{}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	find := func(report database.EmployeeActivityReport) database.EmployeeActivity {
		for _, item := range report.Items {
			if item.EmployeeID == employeeID {
				return item
			}
		}
		return database.EmployeeActivity{}
	}
	if before, after := find(statsBefore), find(statsAfter); before.Reservation != 1 || after.Reservation != before.Reservation || after.Total != before.Total {
		t.Fatalf("stats changed: before=%+v after=%+v", before, after)
	}
	if w = call(string(body)); w.Code != 409 {
		t.Fatalf("repeat: %d %s", w.Code, w.Body)
	}
	wrong, _ := json.Marshal(map[string]any{
		"area": "C1", "number": 2, "claim_id": claimID + 1000, "employee_id": employeeID, "confirmed": true,
	})
	if w = call(string(wrong)); w.Code != 409 {
		t.Fatalf("wrong claim: %d %s", w.Code, w.Body)
	}
	if w = call(`{"area":"C1","number":3,"claim_id":1,"employee_id":0,"confirmed":true}`); w.Code != 422 {
		t.Fatalf("missing employee: %d %s", w.Code, w.Body)
	}
	if w = call(`{"area":"C1","number":3,"claim_id":1,"employee_id":1,"confirmed":false}`); w.Code != 422 {
		t.Fatalf("unconfirmed: %d %s", w.Code, w.Body)
	}
	unconfirmed := models.ReservationInput{Area: "C1", Number: 6, Name: "Storno Offen", Plate: "MZ-SO 123"}
	openClaim, err := database.CreateReservation(ctx, db, unconfirmed)
	if err != nil {
		t.Fatal(err)
	}
	openBody, _ := json.Marshal(map[string]any{"area": "C1", "number": 6, "claim_id": openClaim, "employee_id": employeeID, "confirmed": true})
	if w = call(string(openBody)); w.Code != 200 {
		t.Fatalf("second success: %d %s", w.Code, w.Body)
	}
	storage := models.StorageInput{Area: "C1", Number: 7, Name: "Storno Belegt", Plate: "MZ-SB 123", Brand: "VW", Model: "Golf",
		TireType: "Winter", RimType: "Stahl",
		Front:      models.TireSize{Width: "205", Ratio: "55", Inches: "16", Load: "91", Speed: "H"},
		Rear:       models.TireSize{Width: "205", Ratio: "55", Inches: "16", Load: "91", Speed: "H"},
		FrontDepth: "6.0", RearDepth: "6.0"}
	occupancyID, err := database.CreateStorage(ctx, db, storage)
	if err != nil {
		t.Fatal(err)
	}
	occupiedBody, _ := json.Marshal(map[string]any{"area": "C1", "number": 7, "claim_id": occupancyID, "employee_id": employeeID, "confirmed": true})
	if w = call(string(occupiedBody)); w.Code != 409 {
		t.Fatalf("occupied: %d %s", w.Code, w.Body)
	}
	db.Close()
	if w = call(string(openBody)); w.Code != 500 {
		t.Fatalf("closed db: %d %s", w.Code, w.Body)
	}
}
