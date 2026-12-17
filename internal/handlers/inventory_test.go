// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/karst3nl/reifenapp-2/internal/database"
	"github.com/karst3nl/reifenapp-2/internal/receipts"
)

func TestInventoryAdminWorkflowAndPDFs(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "inventory-admin.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err = database.SaveStorageArea(t.Context(), db, database.StorageArea{Code: "INV", First: 1, Last: 2}); err != nil {
		t.Fatal(err)
	}
	employee, err := database.SaveEmployee(t.Context(), db, 0, "Prüfer Fiktiv", "", true, 0)
	if err != nil {
		t.Fatal(err)
	}
	_, call := newAdminTestClient(t, db)

	if response := call("GET", "/api/admin/inventory/rounds", nil, false); response.Code != http.StatusOK {
		t.Fatalf("list rounds: %d %s", response.Code, response.Body)
	}
	body := []byte(`{"area":"INV","employee_id":` + strconv.FormatInt(employee.ID, 10) + `}`)
	if response := call("POST", "/api/admin/inventory/rounds", body, false); response.Code != http.StatusForbidden {
		t.Fatalf("create without CSRF: %d %s", response.Code, response.Body)
	}
	response := call("POST", "/api/admin/inventory/rounds", body, true)
	if response.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", response.Code, response.Body)
	}
	var round database.InventoryRound
	if err = json.Unmarshal(response.Body.Bytes(), &round); err != nil {
		t.Fatal(err)
	}
	if round.Total != 2 || len(round.Items) != 2 || round.Area != "INV" {
		t.Fatalf("created round: %+v", round)
	}

	checklist := call("GET", "/api/admin/inventory/rounds/"+strconv.FormatInt(round.ID, 10)+"/pdf?view=checklist", nil, false)
	if checklist.Code != http.StatusOK || checklist.Header().Get("Content-Type") != "application/pdf" ||
		checklist.Header().Get("Cache-Control") != "private, no-store" || len(checklist.Body.Bytes()) < 1000 {
		t.Fatalf("checklist PDF: %d %v (%d bytes)", checklist.Code, checklist.Header(), checklist.Body.Len())
	}
	if response = call("POST", "/api/admin/inventory/rounds/"+strconv.FormatInt(round.ID, 10)+"/items/"+strconv.FormatInt(round.Items[0].ID, 10),
		[]byte(`{"result":"matches","notes":""}`), false); response.Code != http.StatusForbidden {
		t.Fatalf("save without CSRF: %d %s", response.Code, response.Body)
	}
	if response = call("POST", "/api/admin/inventory/rounds/"+strconv.FormatInt(round.ID, 10)+"/items/"+strconv.FormatInt(round.Items[0].ID, 10),
		[]byte(`{"result":"missing","notes":""}`), true); response.Code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid result accepted: %d %s", response.Code, response.Body)
	}
	if response = call("POST", "/api/admin/inventory/rounds/"+strconv.FormatInt(round.ID, 10)+"/items/"+strconv.FormatInt(round.Items[0].ID, 10),
		[]byte(`{"result":"matches","notes":""}`), true); response.Code != http.StatusOK {
		t.Fatalf("save first item: %d %s", response.Code, response.Body)
	}
	if response = call("POST", "/api/admin/inventory/rounds/"+strconv.FormatInt(round.ID, 10)+"/complete", []byte(`{}`), true); response.Code != http.StatusConflict {
		t.Fatalf("incomplete round completed: %d %s", response.Code, response.Body)
	}
	if response = call("POST", "/api/admin/inventory/rounds/"+strconv.FormatInt(round.ID, 10)+"/items/"+strconv.FormatInt(round.Items[1].ID, 10),
		[]byte(`{"result":"unexpected","notes":"Fiktiver Hinweis"}`), true); response.Code != http.StatusOK {
		t.Fatalf("save second item: %d %s", response.Code, response.Body)
	}
	if response = call("POST", "/api/admin/inventory/rounds/"+strconv.FormatInt(round.ID, 10)+"/complete", []byte(`{}`), true); response.Code != http.StatusOK {
		t.Fatalf("complete round: %d %s", response.Code, response.Body)
	}
	resultPDF := call("GET", "/api/admin/inventory/rounds/"+strconv.FormatInt(round.ID, 10)+"/pdf?view=results", nil, false)
	if resultPDF.Code != http.StatusOK || resultPDF.Header().Get("Content-Type") != "application/pdf" {
		t.Fatalf("result PDF: %d %s", resultPDF.Code, resultPDF.Body)
	}
	if response = call("GET", "/api/admin/inventory/rounds/"+strconv.FormatInt(round.ID, 10)+"/pdf?view=invalid", nil, false); response.Code != http.StatusBadRequest {
		t.Fatalf("invalid PDF view accepted: %d %s", response.Code, response.Body)
	}

	admin, err := NewAdmin(db, receipts.Header{})
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	admin.Register(mux)
	unauthenticated := httptest.NewRecorder()
	mux.ServeHTTP(unauthenticated, httptest.NewRequest(http.MethodGet, "/api/admin/inventory/rounds", nil))
	if unauthenticated.Code != http.StatusUnauthorized {
		t.Fatalf("inventory route is not protected: %d", unauthenticated.Code)
	}
}
