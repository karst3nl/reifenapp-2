// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package handlers

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/karst3nl/reifenapp-2/internal/database"
	"github.com/karst3nl/reifenapp-2/internal/receipts"
)

func TestVehicleBrandsAdminAndLiveStorageOptions(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "vehicle-brands-admin.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	admin, err := NewAdmin(db, receipts.Header{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec("UPDATE admin_account SET must_change=0"); err != nil {
		t.Fatal(err)
	}
	account, err := database.LoadAdminAccount(context.Background(), db)
	if err != nil {
		t.Fatal(err)
	}
	const sessionValue, csrf = "fictional-vehicle-session", "fictional-vehicle-csrf"
	admin.sessions[sha256.Sum256([]byte(sessionValue))] = adminSession{
		csrf: csrf, expires: time.Now().Add(time.Hour), revision: account.Revision,
	}
	mux := http.NewServeMux()
	admin.Register(mux)
	mux.HandleFunc("GET /api/storage/options", StorageOptions(db))

	call := func(method, path string, body any, authenticated, withCSRF bool) *httptest.ResponseRecorder {
		var raw []byte
		if body != nil {
			raw, _ = json.Marshal(body)
		}
		request := httptest.NewRequest(method, path, bytes.NewReader(raw))
		request.Header.Set("Content-Type", "application/json")
		if authenticated {
			request.AddCookie(&http.Cookie{Name: "reifenapp_admin", Value: sessionValue})
		}
		if withCSRF {
			request.Header.Set("X-CSRF-Token", csrf)
		}
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, request)
		return response
	}

	if response := call("GET", "/api/admin/vehicle-brands", nil, false, false); response.Code != http.StatusUnauthorized {
		t.Fatal("unauthenticated admin request accepted:", response.Code)
	}
	if response := call("POST", "/api/admin/vehicle-brands", map[string]any{"revision": 1, "brands": []string{"Mitsubishi"}}, true, false); response.Code != http.StatusForbidden {
		t.Fatal("missing CSRF accepted:", response.Code)
	}
	config, err := database.LoadVehicleBrands(context.Background(), db)
	if err != nil {
		t.Fatal(err)
	}
	config.Brands = []string{"Mitsubishi", "Neue Marke"}
	if response := call("POST", "/api/admin/vehicle-brands", config, true, true); response.Code != http.StatusOK {
		t.Fatal("save failed:", response.Code, response.Body)
	}
	if response := call("POST", "/api/admin/vehicle-brands", config, true, true); response.Code != http.StatusConflict {
		t.Fatal("stale revision accepted:", response.Code, response.Body)
	}
	options := call("GET", "/api/storage/options", nil, false, false)
	if options.Code != http.StatusOK || !strings.Contains(options.Body.String(), `"brand":["Mitsubishi","Neue Marke"]`) {
		t.Fatal("updated manufacturer list not returned to forms:", options.Code, options.Body)
	}
}
