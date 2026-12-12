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
	"testing"
	"time"

	"github.com/karst3nl/reifenapp-2/internal/database"
	"github.com/karst3nl/reifenapp-2/internal/receipts"
)

func TestAppearanceHTTP(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "appearance.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/appearance", Appearance(db))
	get := func() *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", "/api/appearance", nil))
		return w
	}
	w := get()
	var settings database.OverlaySettings
	if err = json.Unmarshal(w.Body.Bytes(), &settings); err != nil || w.Code != 200 || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal(w.Code, w.Body, err)
	}
	defaults := database.DefaultOverlaySettings()
	if settings.SearchLatestBorder != defaults.SearchLatestBorder || settings.SearchLatestBackground != defaults.SearchLatestBackground || settings.PlaceText != defaults.PlaceText || settings.PlaceBackground != defaults.PlaceBackground {
		t.Fatalf("public defaults: %+v", settings)
	}
	db.Close()
	w = get()
	if err = json.Unmarshal(w.Body.Bytes(), &settings); err != nil || w.Code != 200 || settings.SearchLatestBorder != defaults.SearchLatestBorder {
		t.Fatalf("fallback: %d %s %v", w.Code, w.Body, err)
	}
}

func TestAdminAppearanceHTTP(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "admin-appearance.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	a, err := NewAdmin(db, receipts.Header{})
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	a.Register(mux)
	mux.HandleFunc("GET /api/appearance", Appearance(db))
	call := func(method string, body any, auth, csrf bool) *httptest.ResponseRecorder {
		raw, _ := json.Marshal(body)
		r := httptest.NewRequest(method, "/api/admin/appearance", bytes.NewReader(raw))
		r.Header.Set("Content-Type", "application/json")
		if auth {
			r.AddCookie(&http.Cookie{Name: "reifenapp_admin", Value: "appearance-session"})
		}
		if csrf {
			r.Header.Set("X-CSRF-Token", "appearance-csrf")
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}
	if w := call("GET", nil, false, false); w.Code != 401 {
		t.Fatal(w.Code)
	}
	account, err := database.LoadAdminAccount(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec("UPDATE admin_account SET must_change=0"); err != nil {
		t.Fatal(err)
	}
	a.sessions[sha256.Sum256([]byte("appearance-session"))] = adminSession{csrf: "appearance-csrf", expires: time.Now().Add(time.Hour), revision: account.Revision}
	w := call("GET", nil, true, false)
	var settings database.OverlaySettings
	if err = json.Unmarshal(w.Body.Bytes(), &settings); err != nil || w.Code != 200 || settings.Revision != 1 {
		t.Fatal(w.Code, w.Body, err)
	}
	settings.SearchLatestBorder = "not-a-colour"
	if w = call("POST", settings, true, true); w.Code != 422 {
		t.Fatal("invalid colour", w.Code, w.Body)
	}
	if w = call("POST", settings, true, false); w.Code != 403 {
		t.Fatal("csrf bypass", w.Code, w.Body)
	}
	settings.SearchLatestBorder = "#123abc"
	settings.SearchLatestBackground = "#abcdef"
	settings.PlaceText = "#0f0f0f"
	settings.PlaceBackground = "#f0f0f0"
	w = call("POST", settings, true, true)
	var saved database.OverlaySettings
	if err = json.Unmarshal(w.Body.Bytes(), &saved); err != nil || w.Code != 200 || saved.Revision != 2 || saved.SearchLatestBorder != "#123abc" {
		t.Fatal(w.Code, w.Body, err)
	}
	if w = call("POST", settings, true, true); w.Code != 409 {
		t.Fatal("stale revision", w.Code, w.Body)
	}
	w = call("GET", nil, true, false)
	if err = json.Unmarshal(w.Body.Bytes(), &saved); err != nil || w.Code != 200 || saved.Revision != 2 || saved.SearchLatestBorder != "#123abc" {
		t.Fatal(w.Code, w.Body, err)
	}
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("GET", "/api/appearance", nil))
	if err = json.Unmarshal(w.Body.Bytes(), &settings); err != nil || w.Code != 200 || settings.Revision != 0 || settings.SearchLatestBorder != "#123abc" {
		t.Fatal("public view", w.Code, w.Body, err)
	}
}
