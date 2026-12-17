// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/karst3nl/reifenapp-2/internal/database"
)

func TestTireRunHTTP(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "tire-run-http.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	employee, err := database.SaveEmployee(context.Background(), db, 0, "Alex Beispiel", "#a84308", true, 0)
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/tire-run/leaderboard", TireRunLeaderboard(db))
	mux.HandleFunc("POST /api/tire-run/scores", TireRunScore(db))
	call := func(method, path string, body []byte) *httptest.ResponseRecorder {
		t.Helper()
		request := httptest.NewRequest(method, path, bytes.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, request)
		return response
	}
	response := call(http.MethodGet, "/api/tire-run/leaderboard", nil)
	if response.Code != 200 || response.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("leaderboard: %d %s", response.Code, response.Body)
	}
	var entries []database.TireRunLeaderboardEntry
	if err = json.Unmarshal(response.Body.Bytes(), &entries); err != nil || len(entries) != 1 || entries[0].EmployeeID != employee.ID || entries[0].Score != 0 {
		t.Fatalf("initial leaderboard: %+v err=%v", entries, err)
	}
	response = call(http.MethodPost, "/api/tire-run/scores", []byte(fmt.Sprintf(`{"employee_id":%d,"score":120}`, employee.ID)))
	if response.Code != 200 {
		t.Fatalf("save score: %d %s", response.Code, response.Body)
	}
	var result database.TireRunScoreResult
	if err = json.Unmarshal(response.Body.Bytes(), &result); err != nil || !result.Improved || result.Best.Score != 120 || result.Best.Name != employee.Name {
		t.Fatalf("score response: %+v err=%v", result, err)
	}
	response = call(http.MethodPost, "/api/tire-run/scores", []byte(fmt.Sprintf(`{"employee_id":%d,"score":80}`, employee.ID)))
	if err = json.Unmarshal(response.Body.Bytes(), &result); err != nil || result.Improved || result.Best.Score != 120 {
		t.Fatalf("lower score response: %+v err=%v", result, err)
	}
	for _, test := range []struct {
		name, body string
		want       int
	}{
		{"zero", fmt.Sprintf(`{"employee_id":%d,"score":0}`, employee.ID), 422},
		{"unknown employee", `{"employee_id":99999,"score":10}`, 422},
		{"unknown field", fmt.Sprintf(`{"employee_id":%d,"score":10,"admin":true}`, employee.ID), 400},
		{"malformed", `{"employee_id":`, 400},
	} {
		if response = call(http.MethodPost, "/api/tire-run/scores", []byte(test.body)); response.Code != test.want {
			t.Fatalf("%s: status=%d want=%d body=%s", test.name, response.Code, test.want, response.Body)
		}
	}
	request := httptest.NewRequest(http.MethodPost, "/api/tire-run/scores", bytes.NewReader([]byte(`{}`)))
	response = httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	if response.Code != 415 {
		t.Fatalf("content type: %d %s", response.Code, response.Body)
	}
	request = httptest.NewRequest(http.MethodPost, "/api/tire-run/scores", bytes.NewReader([]byte(`{}`)))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Origin", "https://example.invalid")
	response = httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	if response.Code != 403 {
		t.Fatalf("foreign origin: %d %s", response.Code, response.Body)
	}
}
