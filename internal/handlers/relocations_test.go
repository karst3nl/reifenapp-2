// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/karst3nl/reifenapp-2/internal/database"
)

func TestRelocationHTTP(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "relocation-http.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err = database.SeedDevelopment(db); err != nil {
		t.Fatal(err)
	}
	employeeID := testEmployee(t, db)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/relocations/target", RelocationTarget(db))
	mux.HandleFunc("POST /api/relocations", Relocations(db))
	call := func(method, target, body string) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, target, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}

	w := call(http.MethodGet, "/api/relocations/target?area=C1&number=2", "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"status":"free"`) {
		t.Fatalf("free target: %d %s", w.Code, w.Body)
	}
	w = call(http.MethodPost, "/api/relocations", `{"claim_id":1,"from_area":"C1","from_number":25,"to_area":"C1","to_number":2,"employee_id":`+strconv.FormatInt(employeeID, 10)+`,"confirmed":true}`)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"to_place":"C1.2"`) || !strings.Contains(w.Body.String(), `"double_booked":false`) {
		t.Fatalf("relocation: %d %s", w.Code, w.Body)
	}
	w = call(http.MethodGet, "/api/relocations/target?area=C1&number=2", "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"status":"occupied"`) || !strings.Contains(w.Body.String(), `"claim_id":1`) {
		t.Fatalf("occupied target: %d %s", w.Code, w.Body)
	}

	// Moving the second set onto the same place deliberately creates the
	// double booking the administrator can clean up later.
	w = call(http.MethodPost, "/api/relocations", `{"claim_id":2,"from_area":"C2","from_number":215,"to_area":"C1","to_number":2,"employee_id":`+strconv.FormatInt(employeeID, 10)+`,"confirmed":true}`)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"double_booked":true`) {
		t.Fatalf("double booking: %d %s", w.Code, w.Body)
	}

	for _, test := range []struct {
		body string
		code int
	}{
		{`{"claim_id":1,"from_area":"C1","from_number":2,"to_area":"C1","to_number":2,"employee_id":1,"confirmed":true}`, 422},
		{`{"claim_id":1,"from_area":"C1","from_number":25,"to_area":"C1","to_number":3,"employee_id":1,"confirmed":true}`, 409},
		{`{"claim_id":1,"from_area":"C1","from_number":2,"to_area":"C1","to_number":2}`, 422},
		{`{"claim_id":1,"from_area":"C1","from_number":2,"to_area":"C1","to_number":2,"employee_id":0,"confirmed":true}`, 422},
	} {
		if w = call(http.MethodPost, "/api/relocations", test.body); w.Code != test.code {
			t.Fatalf("body %s: %d %s", test.body, w.Code, w.Body)
		}
	}
}

func TestRelocationTargetHTTPValidation(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "relocation-target-http.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/relocations/target", RelocationTarget(db))
	for _, target := range []string{
		"/api/relocations/target?area=&number=1",
		"/api/relocations/target?area=C1&number=x",
		"/api/relocations/target?area=C9&number=1",
	} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, target, nil))
		if w.Code != http.StatusUnprocessableEntity {
			t.Fatalf("%s: %d %s", target, w.Code, w.Body)
		}
		var payload map[string]string
		if err = json.Unmarshal(w.Body.Bytes(), &payload); err != nil || payload["error"] == "" {
			t.Fatalf("%s: %s %v", target, w.Body, err)
		}
	}
}
