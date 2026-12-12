// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/karst3nl/reifenapp-2/internal/database"
	"github.com/karst3nl/reifenapp-2/internal/receipts"
)

func TestAchievementAdminHandlers(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "achievements-admin.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, call := newAdminTestClient(t, db)

	response := call("GET", "/api/admin/achievements", nil, false)
	if response.Code != 200 {
		t.Fatalf("list: %d %s", response.Code, response.Body)
	}
	var items []database.EmployeeAchievement
	if err = json.Unmarshal(response.Body.Bytes(), &items); err != nil {
		t.Fatal(err)
	}
	if len(items) != 8 {
		t.Fatalf("defaults: %d", len(items))
	}

	create := []byte(`{"name":"Werkstattprofi","description":"Fünf Relocationen.","icon":"crown","metric":"relocation","threshold":5,"sort_order":15,"active":true}`)
	if response = call("POST", "/api/admin/achievements", create, false); response.Code != 403 {
		t.Fatalf("missing CSRF accepted: %d", response.Code)
	}
	response = call("POST", "/api/admin/achievements", create, true)
	if response.Code != 200 {
		t.Fatalf("create: %d %s", response.Code, response.Body)
	}
	var created database.EmployeeAchievement
	if err = json.Unmarshal(response.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.ID == 0 || created.Revision != 1 || created.Icon != "crown" {
		t.Fatalf("created: %#v", created)
	}
	if response = call("POST", "/api/admin/achievements", create, true); response.Code != 422 {
		t.Fatalf("duplicate name accepted: %d %s", response.Code, response.Body)
	}
	for _, invalid := range []string{
		`{"name":"Bad","icon":"rocket","metric":"total","threshold":1,"active":true}`,
		`{"name":"Bad","icon":"star","metric":"unknown","threshold":1,"active":true}`,
		`{"name":"Bad","icon":"star","metric":"total","threshold":0,"active":true}`,
	} {
		if response = call("POST", "/api/admin/achievements", []byte(invalid), true); response.Code != 422 {
			t.Fatalf("invalid achievement accepted: %d %s", response.Code, response.Body)
		}
	}

	update := []byte(`{"name":"Werkstatt-Meister","description":"Sieben Relocationen.","icon":"bolt","metric":"relocation","threshold":7,"sort_order":15,"active":false,"revision":1}`)
	response = call("POST", "/api/admin/achievements/"+jsonNumber(created.ID), update, true)
	if response.Code != 200 {
		t.Fatalf("update: %d %s", response.Code, response.Body)
	}
	var updated database.EmployeeAchievement
	if err = json.Unmarshal(response.Body.Bytes(), &updated); err != nil {
		t.Fatal(err)
	}
	if updated.Name != "Werkstatt-Meister" || updated.Active || updated.Revision != 2 {
		t.Fatalf("updated: %#v", updated)
	}
	if response = call("POST", "/api/admin/achievements/"+jsonNumber(created.ID), update, true); response.Code != 409 {
		t.Fatalf("stale revision accepted: %d", response.Code)
	}
	if response = call("DELETE", "/api/admin/achievements/"+jsonNumber(created.ID), []byte(`{"revision":2}`), false); response.Code != 403 {
		t.Fatalf("delete without CSRF accepted: %d", response.Code)
	}
	if response = call("DELETE", "/api/admin/achievements/"+jsonNumber(created.ID), []byte(`{"revision":1}`), true); response.Code != 409 {
		t.Fatalf("stale delete accepted: %d", response.Code)
	}
	if response = call("DELETE", "/api/admin/achievements/"+jsonNumber(created.ID), []byte(`{"revision":2}`), true); response.Code != 200 {
		t.Fatalf("delete: %d %s", response.Code, response.Body)
	}

	response = call("POST", "/api/admin/achievements/restore-defaults", []byte("{}"), true)
	if response.Code != 200 {
		t.Fatalf("restore defaults: %d %s", response.Code, response.Body)
	}
	if err = json.Unmarshal(response.Body.Bytes(), &items); err != nil {
		t.Fatal(err)
	}
	if len(items) != 8 {
		t.Fatalf("restored defaults: %d", len(items))
	}

	admin, err := NewAdmin(db, receipts.Header{})
	if err != nil {
		t.Fatal(err)
	}
	fresh := http.NewServeMux()
	admin.Register(fresh)
	response = httptest.NewRecorder()
	fresh.ServeHTTP(response, httptest.NewRequest("GET", "/api/admin/achievements", nil))
	if response.Code != 401 {
		t.Fatalf("achievements route not protected: %d", response.Code)
	}
}

func jsonNumber(value int64) string {
	data, _ := json.Marshal(value)
	return string(data)
}
