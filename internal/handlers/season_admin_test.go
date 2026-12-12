// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/karst3nl/reifenapp-2/internal/database"
	"github.com/karst3nl/reifenapp-2/internal/models"
	"github.com/karst3nl/reifenapp-2/internal/receipts"
)

func TestSeasonSettingsAdminHandler(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "season-admin.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	admin, err := NewAdmin(db, receipts.Header{})
	if err != nil {
		t.Fatal(err)
	}
	now, _ := time.Parse(time.RFC3339, "2026-11-20T12:00:00Z")
	admin.now = func() time.Time { return now }
	call := func(method, body string) *httptest.ResponseRecorder {
		t.Helper()
		request := httptest.NewRequest(method, "/api/admin/season", strings.NewReader(body))
		if body != "" {
			request.Header.Set("Content-Type", "application/json")
		}
		response := httptest.NewRecorder()
		admin.seasonSettings(response, request)
		return response
	}
	type payload struct {
		Settings database.SeasonSettings `json:"settings"`
		Current  models.Season           `json:"current"`
	}
	decode := func(response *httptest.ResponseRecorder) payload {
		t.Helper()
		if response.Code != 200 {
			t.Fatalf("season handler: %d %s", response.Code, response.Body)
		}
		var result payload
		if err = json.Unmarshal(response.Body.Bytes(), &result); err != nil {
			t.Fatal(err, response.Body)
		}
		return result
	}

	initial := decode(call("GET", ""))
	if initial.Settings.Custom || initial.Settings.Revision != 1 || initial.Current.Label != "Winter 2026/27" || !initial.Current.Active {
		t.Fatalf("initial response: %#v", initial)
	}
	body := `{"custom":true,"label":"Testsaison","kind":"summer","starts_on":"2026-11-01","ends_on":"2026-11-30","revision":1}`
	saved := decode(call("POST", body))
	if !saved.Settings.Custom || saved.Settings.Revision != 2 || saved.Current.Label != "Testsaison" ||
		!saved.Current.Active || saved.Current.Key != "summer:2026-11-01" {
		t.Fatalf("saved response: %#v", saved)
	}
	if response := call("POST", body); response.Code != 409 {
		t.Fatalf("stale revision accepted: %d %s", response.Code, response.Body)
	}
	if response := call("POST", `{"custom":true,"label":"Test","kind":"spring","starts_on":"2026-11-01","ends_on":"2026-11-30","revision":2}`); response.Code != 422 {
		t.Fatalf("invalid season accepted: %d %s", response.Code, response.Body)
	}
	if response := call("POST", `{"custom":true,"label":"Test","kind":"summer","starts_on":"2026-12-01","ends_on":"2026-11-30","revision":2}`); response.Code != 422 {
		t.Fatalf("reversed season accepted: %d %s", response.Code, response.Body)
	}
}

func TestEmployeeSeasonAdjustmentAndSoftDeleteHandlers(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "employee-admin-season.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	admin, err := NewAdmin(db, receipts.Header{})
	if err != nil {
		t.Fatal(err)
	}
	now, _ := time.Parse(time.RFC3339, "2026-11-20T12:00:00Z")
	admin.now = func() time.Time { return now }
	call := func(handler http.HandlerFunc, method, body, id string, target string) *httptest.ResponseRecorder {
		t.Helper()
		request := httptest.NewRequest(method, target, bytes.NewReader([]byte(body)))
		request.Header.Set("Content-Type", "application/json")
		if id != "" {
			request.SetPathValue("id", id)
		}
		response := httptest.NewRecorder()
		handler(response, request)
		return response
	}
	decodeEmployee := func(response *httptest.ResponseRecorder) database.Employee {
		t.Helper()
		if response.Code != 200 {
			t.Fatalf("employee handler: %d %s", response.Code, response.Body)
		}
		var employee database.Employee
		if err = json.Unmarshal(response.Body.Bytes(), &employee); err != nil {
			t.Fatal(err, response.Body)
		}
		return employee
	}

	anna := decodeEmployee(call(admin.employeeCreate, "POST", `{"name":"Anna Saison","color":"","adjustment":2}`, "", "/"))
	bert := decodeEmployee(call(admin.employeeCreate, "POST", `{"name":"Bert Saison","color":""}`, "", "/"))
	employeeStatsEvent(t, db, 1, anna.ID, "storage", "2026-11-01T12:00:00Z")
	employeeStatsEvent(t, db, 2, bert.ID, "storage", "2026-11-02T12:00:00Z")

	anna = decodeEmployee(call(admin.employeeUpdate, "POST", `{"name":"Anna Saison","color":"","adjustment":2,"season_adjustment":4,"active":true,"revision":1}`, "1", "/"))
	if anna.Revision != 2 {
		t.Fatalf("unexpected update: %#v", anna)
	}
	// A later normal edit without the optional field must keep the stored
	// season adjustment.
	anna = decodeEmployee(call(admin.employeeUpdate, "POST", `{"name":"Anna Saison","color":"","adjustment":2,"active":true,"revision":2}`, "1", "/"))
	_ = anna

	statsMux := http.NewServeMux()
	statsMux.HandleFunc("GET /api/employee-stats", employeeStats(db, func() time.Time { return now }))
	stats := func(period string) database.EmployeeActivityReport {
		t.Helper()
		response := httptest.NewRecorder()
		statsMux.ServeHTTP(response, httptest.NewRequest("GET", "/api/employee-stats?period="+period, nil))
		if response.Code != 200 {
			t.Fatalf("stats %s: %d %s", period, response.Code, response.Body)
		}
		var report database.EmployeeActivityReport
		if err = json.Unmarshal(response.Body.Bytes(), &report); err != nil {
			t.Fatal(err, response.Body)
		}
		return report
	}
	season := stats("season")
	for _, item := range season.Items {
		if item.EmployeeID == anna.ID {
			if item.RecordedTotal != 1 || item.SeasonAdjustment != 4 || item.Total != 5 {
				t.Fatalf("season adjustment not applied: %#v", item)
			}
		}
	}
	if season.Total != 6 {
		t.Fatalf("season report total: %#v", season)
	}
	for _, item := range stats("all").Items {
		if item.EmployeeID == anna.ID && (item.SeasonAdjustment != 0 || item.Total != 3) {
			t.Fatalf("all-time must use existing adjustment only: %#v", item)
		}
	}

	if response := call(admin.employeeUpdate, "POST", `{"name":"Anna Saison","color":"","season_adjustment":9007199254740992,"active":true,"revision":3}`, "1", "/"); response.Code != 422 {
		t.Fatalf("unsafe season adjustment accepted: %d %s", response.Code, response.Body)
	}

	if response := call(admin.employeeDelete, "POST", `{"revision":3,"confirmed":false}`, "1", "/"); response.Code != 422 {
		t.Fatalf("unconfirmed delete accepted: %d %s", response.Code, response.Body)
	}
	deleted := decodeEmployee(call(admin.employeeDelete, "POST", `{"revision":3,"confirmed":true}`, "1", "/"))
	if deleted.DeletedAt == "" || deleted.Active {
		t.Fatalf("delete response: %#v", deleted)
	}
	if response := call(admin.employeeList, "GET", "", "", "/api/admin/employees"); response.Code != 200 || strings.Contains(response.Body.String(), "Anna Saison") {
		t.Fatalf("deleted employee in default list: %d %s", response.Code, response.Body)
	}
	if response := call(admin.employeeList, "GET", "", "", "/api/admin/employees?deleted=1"); response.Code != 200 || !strings.Contains(response.Body.String(), "Anna Saison") {
		t.Fatalf("deleted employee missing from admin list: %d %s", response.Code, response.Body)
	}
	if response := call(admin.employeeDelete, "POST", `{"revision":1,"confirmed":true}`, "2", "/"); response.Code != 422 {
		t.Fatalf("last active employee deleted: %d %s", response.Code, response.Body)
	}
	restored := decodeEmployee(call(admin.employeeRestore, "POST", `{"revision":4,"confirmed":true}`, "1", "/"))
	if restored.DeletedAt != "" || restored.Active || restored.Revision != 5 {
		t.Fatalf("restore response: %#v", restored)
	}
}
