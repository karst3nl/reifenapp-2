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
	"github.com/karst3nl/reifenapp-2/internal/updater"
)

func TestSoftwareUpdateRoutesRequireAdminSessionAndCSRF(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "software-updates.sqlite"))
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
	call := func(method, path string, body []byte, authenticated, withCSRF bool) *httptest.ResponseRecorder {
		request := httptest.NewRequest(method, path, bytes.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		if authenticated {
			request.AddCookie(&http.Cookie{Name: "reifenapp_admin", Value: "fictional-update-session"})
		}
		if withCSRF {
			request.Header.Set("X-CSRF-Token", "fictional-update-csrf")
		}
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, request)
		return response
	}
	if response := call("GET", "/api/admin/updates", nil, false, false); response.Code != http.StatusUnauthorized {
		t.Fatal("unauthenticated update check accepted:", response.Code)
	}
	if response := call("GET", "/api/admin/updates/status", nil, false, false); response.Code != http.StatusUnauthorized {
		t.Fatal("unauthenticated update status accepted:", response.Code)
	}
	account, err := database.LoadAdminAccount(context.Background(), db)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec("UPDATE admin_account SET must_change=0"); err != nil {
		t.Fatal(err)
	}
	admin.sessions[sha256.Sum256([]byte("fictional-update-session"))] = adminSession{
		csrf: "fictional-update-csrf", expires: time.Now().Add(time.Hour), revision: account.Revision,
	}
	body, _ := json.Marshal(map[string]string{"version": "v1.2.3"})
	if response := call("POST", "/api/admin/updates", body, true, false); response.Code != http.StatusForbidden {
		t.Fatal("update request without CSRF accepted:", response.Code)
	}
	settingsResponse := call("GET", "/api/admin/updates/repository", nil, true, false)
	var settings database.SoftwareUpdateSettings
	if err = json.Unmarshal(settingsResponse.Body.Bytes(), &settings); err != nil || settingsResponse.Code != http.StatusOK || settings.Repository != updater.DefaultRepository {
		t.Fatal("default repository:", settingsResponse.Code, settingsResponse.Body, err)
	}
	initialRevision := settings.Revision
	invalidBody, _ := json.Marshal(database.SoftwareUpdateSettings{Revision: initialRevision, Repository: "https://example.com/attacker/repo"})
	if response := call("POST", "/api/admin/updates/repository", invalidBody, true, true); response.Code != http.StatusUnprocessableEntity {
		t.Fatal("invalid repository accepted:", response.Code, response.Body)
	}
	settings.Repository = "https://github.com/example/workshop.git"
	settingsBody, _ := json.Marshal(settings)
	if response := call("POST", "/api/admin/updates/repository", settingsBody, true, false); response.Code != http.StatusForbidden {
		t.Fatal("repository save without CSRF accepted:", response.Code)
	}
	response := call("POST", "/api/admin/updates/repository", settingsBody, true, true)
	if err = json.Unmarshal(response.Body.Bytes(), &settings); err != nil || response.Code != http.StatusOK || settings.Repository != "example/workshop" {
		t.Fatal("repository save:", response.Code, response.Body, err)
	}
	staleBody, _ := json.Marshal(database.SoftwareUpdateSettings{Revision: initialRevision, Repository: updater.DefaultRepository})
	if response := call("POST", "/api/admin/updates/repository", staleBody, true, true); response.Code != http.StatusConflict {
		t.Fatal("stale repository revision accepted:", response.Code, response.Body)
	}
	if response := call("POST", "/api/admin/updates", body, true, true); response.Code != http.StatusServiceUnavailable {
		t.Fatal("unconfigured updater did not fail safely:", response.Code, response.Body)
	}
}
