// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package handlers

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/karst3nl/reifenapp-2/internal/database"
	"github.com/karst3nl/reifenapp-2/internal/receipts"
)

// employeeStatsEvent inserts a recorded event with an explicit timestamp so
// the period query can be exercised without waiting for wall-clock time.
func employeeStatsEvent(t *testing.T, db *sql.DB, number int, employeeID int64, operation, stamp string) {
	t.Helper()
	insert := func(query string, args ...any) int64 {
		t.Helper()
		result, err := db.Exec(query, args...)
		if err != nil {
			t.Fatal(err)
		}
		id, err := result.LastInsertId()
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	customer := insert("INSERT INTO customers(name) VALUES('HTTP-Statistik (fiktiv)')")
	plate := fmt.Sprintf("MZ-HS %d", number)
	vehicle := insert("INSERT INTO vehicles(customer_id,plate,car) VALUES(?,?,'Fiktives Testauto')", customer, plate)
	tire := insert("INSERT INTO tire_sets(vehicle_id) VALUES(?)", vehicle)
	kind := "occupancy"
	if operation == "reservation" {
		kind = "reservation"
	}
	place := fmt.Sprintf("C4.%d", number)
	claim := insert("INSERT INTO storage_claims(place_id,tire_set_id,kind,status,updated_at) VALUES(?,?,?,'active',?)", place, tire, kind, stamp)
	insert(`INSERT INTO history_events(claim_id,operation,occurred_at,place,name,plate,car,payload,source,employee_id)
 VALUES(?,?,?,?,?,?,?,?,?,?)`, claim, operation, stamp, place, "Fiktiver Kunde", plate, "Fiktives Testauto", "{}", "recorded", employeeID)
}

func TestEmployeeAdminHandlers(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "employees.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	admin, err := NewAdmin(db, receipts.Header{})
	if err != nil {
		t.Fatal(err)
	}
	call := func(handler http.HandlerFunc, method, body string, pathValues ...string) *httptest.ResponseRecorder {
		request := httptest.NewRequest(method, "/", bytes.NewReader([]byte(body)))
		request.Header.Set("Content-Type", "application/json")
		if len(pathValues) > 0 {
			request.SetPathValue("id", pathValues[0])
		}
		response := httptest.NewRecorder()
		handler(response, request)
		return response
	}
	decode := func(response *httptest.ResponseRecorder) database.Employee {
		t.Helper()
		var employee database.Employee
		if err = json.Unmarshal(response.Body.Bytes(), &employee); err != nil {
			t.Fatal(err, response.Body)
		}
		return employee
	}

	response := call(admin.employeeCreate, "POST", `{"name":"Anna Beispiel","color":"#AABBCC"}`)
	if response.Code != 200 {
		t.Fatalf("create: %d %s", response.Code, response.Body)
	}
	anna := decode(response)
	if anna.Name != "Anna Beispiel" || anna.Color != "#aabbcc" || !anna.Active || anna.Revision != 1 {
		t.Fatalf("unexpected employee: %#v", anna)
	}
	if response = call(admin.employeeCreate, "POST", `{"name":"anna beispiel"}`); response.Code != 422 {
		t.Fatalf("duplicate accepted: %d", response.Code)
	}
	if response = call(admin.employeeCreate, "POST", `{"name":"   "}`); response.Code != 422 {
		t.Fatalf("empty name accepted: %d", response.Code)
	}
	for _, invalid := range []string{"#abc", "red", "#12345g"} {
		response = call(admin.employeeCreate, "POST", `{"name":"Carla Beispiel","color":"`+invalid+`"}`)
		if response.Code != 422 {
			t.Fatalf("invalid color %q accepted: %d %s", invalid, response.Code, response.Body)
		}
	}

	response = call(admin.employeeCreate, "POST", `{"name":"Bert Beispiel","color":"#123456"}`)
	if response.Code != 200 {
		t.Fatalf("create second: %d %s", response.Code, response.Body)
	}
	_ = decode(response)

	response = call(admin.employeeUpdate, "POST", `{"name":"Anna Muster","color":"#00FF00","active":false,"revision":1}`, "1")
	if response.Code != 200 {
		t.Fatalf("update: %d %s", response.Code, response.Body)
	}
	anna = decode(response)
	if anna.Active || anna.Revision != 2 || anna.Name != "Anna Muster" || anna.Color != "#00ff00" {
		t.Fatalf("unexpected update: %#v", anna)
	}
	if response = call(admin.employeeUpdate, "POST", `{"name":"Anna Muster","color":"#00ff00","active":true,"revision":1}`, "1"); response.Code != 409 {
		t.Fatalf("stale revision accepted: %d", response.Code)
	}
	if response = call(admin.employeeUpdate, "POST", `{"name":"Bert Beispiel","active":false,"revision":1}`, "2"); response.Code != 422 {
		t.Fatalf("last active employee deactivated: %d", response.Code)
	}
	if response = call(admin.employeeUpdate, "POST", `{"name":"Bert Beispiel","color":"#12","active":true,"revision":1}`, "2"); response.Code != 422 {
		t.Fatalf("invalid update color accepted: %d %s", response.Code, response.Body)
	}
	if response = call(admin.employeeUpdate, "POST", `{"name":"Bert Beispiel","active":true,"revision":0}`, "x"); response.Code != 400 {
		t.Fatalf("invalid id accepted: %d", response.Code)
	}

	response = call(admin.employeeList, "GET", "")
	if response.Code != 200 || !strings.Contains(response.Body.String(), "Anna Muster") || !strings.Contains(response.Body.String(), "Bert Beispiel") || !strings.Contains(response.Body.String(), `"color":"#00ff00"`) {
		t.Fatalf("admin list: %d %s", response.Code, response.Body)
	}
	response = call(ActiveEmployees(db), "GET", "")
	if response.Code != 200 || strings.Contains(response.Body.String(), "Anna Muster") || !strings.Contains(response.Body.String(), "Bert Beispiel") || !strings.Contains(response.Body.String(), `"color":"#123456"`) {
		t.Fatalf("public active list: %d %s", response.Code, response.Body)
	}
	response = call(EmployeeStats(db), "GET", "")
	if response.Code != 200 || !strings.Contains(response.Body.String(), "Bert Beispiel") || !strings.Contains(response.Body.String(), `"color":"#123456"`) {
		t.Fatalf("stats: %d %s", response.Code, response.Body)
	}
}

func TestEmployeeStatsPeriodHTTP(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "employee-stats-http.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	employee, err := database.SaveEmployee(context.Background(), db, 0, "Anna HTTP", "#abcdef", true, 0)
	if err != nil {
		t.Fatal(err)
	}
	employeeStatsEvent(t, db, 1, employee.ID, "storage", "2026-11-01T12:00:00Z")
	employeeStatsEvent(t, db, 2, employee.ID, "wheel_change", "2026-09-15T12:00:00Z")

	now, _ := time.Parse(time.RFC3339, "2026-11-20T12:00:00Z")
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/employee-stats", employeeStats(db, func() time.Time { return now }))
	get := func(target string) *httptest.ResponseRecorder {
		t.Helper()
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, httptest.NewRequest("GET", target, nil))
		return response
	}
	decodeReport := func(response *httptest.ResponseRecorder) database.EmployeeActivityReport {
		t.Helper()
		if response.Code != 200 {
			t.Fatalf("stats: %d %s", response.Code, response.Body)
		}
		var report database.EmployeeActivityReport
		if err = json.Unmarshal(response.Body.Bytes(), &report); err != nil {
			t.Fatal(err, response.Body)
		}
		return report
	}

	seasonReport := decodeReport(get("/api/employee-stats?period=season"))
	if seasonReport.Scope != "season" || seasonReport.Season == nil || seasonReport.Season.Label != "Winter 2026/27" {
		t.Fatalf("season summary: %#v", seasonReport)
	}
	if seasonReport.Total != 1 || len(seasonReport.Items) != 1 || seasonReport.Items[0].Storage != 1 || seasonReport.Items[0].WheelChange != 0 || seasonReport.Items[0].Color != "#abcdef" {
		t.Fatalf("season items: %#v", seasonReport)
	}

	allReport := decodeReport(get("/api/employee-stats?period=all"))
	if allReport.Scope != "all" || allReport.Season != nil || allReport.Total != 2 {
		t.Fatalf("all-time summary: %#v", allReport)
	}

	defaultReport := decodeReport(get("/api/employee-stats"))
	if defaultReport.Scope != "all" || defaultReport.Total != 2 {
		t.Fatalf("default period: %#v", defaultReport)
	}

	if response := get("/api/employee-stats?period=year"); response.Code != 400 {
		t.Fatalf("invalid period accepted: %d %s", response.Code, response.Body)
	}
}

func TestEmployeeStatsAdminRouteProtected(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "employee-stats-admin.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	admin, err := NewAdmin(db, receipts.Header{})
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	admin.Register(mux)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, httptest.NewRequest("GET", "/api/admin/employee-stats?period=all", nil))
	if response.Code != 401 {
		t.Fatalf("admin stats route is not protected: %d %s", response.Code, response.Body)
	}
}

func TestEmployeeAdjustmentAndAchievementStatsHTTP(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "employee-adjustment-http.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	admin, err := NewAdmin(db, receipts.Header{})
	if err != nil {
		t.Fatal(err)
	}
	call := func(handler http.HandlerFunc, method, body string, pathValues ...string) *httptest.ResponseRecorder {
		request := httptest.NewRequest(method, "/", bytes.NewReader([]byte(body)))
		request.Header.Set("Content-Type", "application/json")
		if len(pathValues) > 0 {
			request.SetPathValue("id", pathValues[0])
		}
		response := httptest.NewRecorder()
		handler(response, request)
		return response
	}
	decodeEmployee := func(response *httptest.ResponseRecorder) database.Employee {
		t.Helper()
		if response.Code != 200 {
			t.Fatalf("employee: %d %s", response.Code, response.Body)
		}
		var employee database.Employee
		if err = json.Unmarshal(response.Body.Bytes(), &employee); err != nil {
			t.Fatal(err, response.Body)
		}
		return employee
	}

	employee := decodeEmployee(call(admin.employeeCreate, "POST", `{"name":"Anna Korrektur","color":"","adjustment":5}`))
	if employee.Adjustment != 5 {
		t.Fatalf("create adjustment: %#v", employee)
	}
	employee = decodeEmployee(call(admin.employeeUpdate, "POST", `{"name":"Anna Korrektur","color":"","adjustment":4,"active":true,"revision":1}`, "1"))
	if employee.Adjustment != 4 {
		t.Fatalf("update adjustment: %#v", employee)
	}
	if response := call(admin.employeeCreate, "POST", `{"name":"Zu Groß","adjustment":9007199254740992}`); response.Code != 422 {
		t.Fatalf("out-of-range adjustment accepted: %d %s", response.Code, response.Body)
	}
	response := call(admin.employeeList, "GET", "")
	if response.Code != 200 || !strings.Contains(response.Body.String(), `"adjustment":4`) {
		t.Fatalf("admin list adjustment: %d %s", response.Code, response.Body)
	}

	employeeStatsEvent(t, db, 1, employee.ID, "storage", "2026-11-01T12:00:00Z")
	now, _ := time.Parse(time.RFC3339, "2026-11-20T12:00:00Z")
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/employee-stats", employeeStats(db, func() time.Time { return now }))
	get := func(target string) database.EmployeeActivityReport {
		t.Helper()
		recorder := httptest.NewRecorder()
		mux.ServeHTTP(recorder, httptest.NewRequest("GET", target, nil))
		if recorder.Code != 200 {
			t.Fatalf("stats: %d %s", recorder.Code, recorder.Body)
		}
		var report database.EmployeeActivityReport
		if err = json.Unmarshal(recorder.Body.Bytes(), &report); err != nil {
			t.Fatal(err, recorder.Body)
		}
		return report
	}
	find := func(report database.EmployeeActivityReport) database.EmployeeActivity {
		t.Helper()
		for _, item := range report.Items {
			if item.EmployeeID == employee.ID {
				return item
			}
		}
		t.Fatalf("employee missing from report: %#v", report)
		return database.EmployeeActivity{}
	}

	allTime := find(get("/api/employee-stats?period=all"))
	if allTime.Adjustment != 4 || allTime.RecordedTotal != 1 || allTime.Total != 5 || allTime.AchievementCount != 1 || len(allTime.Achievements) != 8 {
		t.Fatalf("all-time stats: %#v", allTime)
	}
	first := allTime.Achievements[0]
	if first.Name != "Erster Vorgang" || !first.Unlocked || first.Value != 1 {
		t.Fatalf("achievement progress: %#v", first)
	}
	season := find(get("/api/employee-stats?period=season"))
	if season.Adjustment != 0 || season.RecordedTotal != 1 || season.Total != 1 || season.AchievementCount != 1 {
		t.Fatalf("season stats must ignore adjustment: %#v", season)
	}
}

func TestEmployeeAchievementResetHTTP(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "employee-reset-http.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	admin, err := NewAdmin(db, receipts.Header{})
	if err != nil {
		t.Fatal(err)
	}
	account, err := database.LoadAdminAccount(context.Background(), db)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec("UPDATE admin_account SET must_change=0"); err != nil {
		t.Fatal(err)
	}
	admin.sessions[sha256.Sum256([]byte("reset-session"))] = adminSession{csrf: "reset-csrf", expires: time.Now().Add(time.Hour), revision: account.Revision}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/admin/employees/{id}/achievements/reset", admin.protect(admin.employeeAchievementReset))
	call := func(id string, cookie, csrf bool) *httptest.ResponseRecorder {
		t.Helper()
		request := httptest.NewRequest("POST", "/api/admin/employees/"+id+"/achievements/reset", nil)
		if cookie {
			request.AddCookie(&http.Cookie{Name: "reifenapp_admin", Value: "reset-session"})
		}
		if csrf {
			request.Header.Set("X-CSRF-Token", "reset-csrf")
		}
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, request)
		return response
	}

	if response := call("1", false, false); response.Code != 401 {
		t.Fatalf("missing admin session accepted: %d %s", response.Code, response.Body)
	}
	if response := call("1", true, false); response.Code != 403 {
		t.Fatalf("missing CSRF accepted: %d %s", response.Code, response.Body)
	}
	if response := call("x", true, true); response.Code != 400 {
		t.Fatalf("invalid id accepted: %d %s", response.Code, response.Body)
	}
	if response := call("9999", true, true); response.Code != 404 {
		t.Fatalf("missing employee accepted: %d %s", response.Code, response.Body)
	}

	employee, err := database.SaveEmployee(context.Background(), db, 0, "Anna Reset HTTP", "", true, 0, 4)
	if err != nil {
		t.Fatal(err)
	}
	employeeStatsEvent(t, db, 1, employee.ID, "storage", "2026-11-01T12:00:00Z")
	statsMux := http.NewServeMux()
	now, _ := time.Parse(time.RFC3339, "2026-11-20T12:00:00Z")
	statsMux.HandleFunc("GET /api/employee-stats", employeeStats(db, func() time.Time { return now }))
	find := func() database.EmployeeActivity {
		t.Helper()
		recorder := httptest.NewRecorder()
		statsMux.ServeHTTP(recorder, httptest.NewRequest("GET", "/api/employee-stats?period=all", nil))
		if recorder.Code != 200 {
			t.Fatalf("stats: %d %s", recorder.Code, recorder.Body)
		}
		var report database.EmployeeActivityReport
		if err = json.Unmarshal(recorder.Body.Bytes(), &report); err != nil {
			t.Fatal(err, recorder.Body)
		}
		for _, item := range report.Items {
			if item.EmployeeID == employee.ID {
				return item
			}
		}
		t.Fatalf("employee missing from stats: %#v", report)
		return database.EmployeeActivity{}
	}

	before := find()
	if before.RecordedTotal != 1 || before.Total != 5 || before.AchievementCount != 1 || before.AchievementResetAt != "" {
		t.Fatalf("stats before reset: %#v", before)
	}
	response := call(jsonNumber(employee.ID), true, true)
	if response.Code != 200 {
		t.Fatalf("reset: %d %s", response.Code, response.Body)
	}
	var reset struct {
		EmployeeID int64  `json:"employee_id"`
		ResetAt    string `json:"reset_at"`
		Message    string `json:"message"`
	}
	if err = json.Unmarshal(response.Body.Bytes(), &reset); err != nil {
		t.Fatal(err, response.Body)
	}
	if reset.EmployeeID != employee.ID || reset.ResetAt == "" || reset.Message == "" {
		t.Fatalf("reset response: %#v", reset)
	}
	after := find()
	if after.RecordedTotal != 1 || after.Total != 5 || after.AchievementCount != 0 || after.AchievementResetAt != reset.ResetAt {
		t.Fatalf("stats after reset: %#v", after)
	}
	for _, achievement := range after.Achievements {
		if achievement.Value != 0 || achievement.Unlocked {
			t.Fatalf("achievement not reset: %#v", achievement)
		}
	}

	employeeStatsEvent(t, db, 2, employee.ID, "storage", "2026-11-02T12:00:00Z")
	if got := find(); got.RecordedTotal != 2 || got.Total != 6 || got.AchievementCount != 1 {
		t.Fatalf("new operation after reset: %#v", got)
	}
}
