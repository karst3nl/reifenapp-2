package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/karst3nl/reifenapp-2/internal/database"
	"github.com/karst3nl/reifenapp-2/internal/receipts"
)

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

	response := call(admin.employeeCreate, "POST", `{"name":"Anna Beispiel"}`)
	if response.Code != 200 {
		t.Fatalf("create: %d %s", response.Code, response.Body)
	}
	anna := decode(response)
	if anna.Name != "Anna Beispiel" || !anna.Active || anna.Revision != 1 {
		t.Fatalf("unexpected employee: %#v", anna)
	}
	if response = call(admin.employeeCreate, "POST", `{"name":"anna beispiel"}`); response.Code != 422 {
		t.Fatalf("duplicate accepted: %d", response.Code)
	}
	if response = call(admin.employeeCreate, "POST", `{"name":"   "}`); response.Code != 422 {
		t.Fatalf("empty name accepted: %d", response.Code)
	}

	response = call(admin.employeeCreate, "POST", `{"name":"Bert Beispiel"}`)
	if response.Code != 200 {
		t.Fatalf("create second: %d %s", response.Code, response.Body)
	}
	_ = decode(response)

	response = call(admin.employeeUpdate, "POST", `{"name":"Anna Muster","active":false,"revision":1}`, "1")
	if response.Code != 200 {
		t.Fatalf("update: %d %s", response.Code, response.Body)
	}
	anna = decode(response)
	if anna.Active || anna.Revision != 2 || anna.Name != "Anna Muster" {
		t.Fatalf("unexpected update: %#v", anna)
	}
	if response = call(admin.employeeUpdate, "POST", `{"name":"Anna Muster","active":true,"revision":1}`, "1"); response.Code != 409 {
		t.Fatalf("stale revision accepted: %d", response.Code)
	}
	if response = call(admin.employeeUpdate, "POST", `{"name":"Bert Beispiel","active":false,"revision":1}`, "2"); response.Code != 422 {
		t.Fatalf("last active employee deactivated: %d", response.Code)
	}
	if response = call(admin.employeeUpdate, "POST", `{"name":"Bert Beispiel","active":true,"revision":0}`, "x"); response.Code != 400 {
		t.Fatalf("invalid id accepted: %d", response.Code)
	}

	response = call(admin.employeeList, "GET", "")
	if response.Code != 200 || !strings.Contains(response.Body.String(), "Anna Muster") || !strings.Contains(response.Body.String(), "Bert Beispiel") {
		t.Fatalf("admin list: %d %s", response.Code, response.Body)
	}
	response = call(ActiveEmployees(db), "GET", "")
	if response.Code != 200 || strings.Contains(response.Body.String(), "Anna Muster") || !strings.Contains(response.Body.String(), "Bert Beispiel") {
		t.Fatalf("public active list: %d %s", response.Code, response.Body)
	}
	response = call(EmployeeStats(db), "GET", "")
	if response.Code != 200 || !strings.Contains(response.Body.String(), "Bert Beispiel") {
		t.Fatalf("stats: %d %s", response.Code, response.Body)
	}
}
