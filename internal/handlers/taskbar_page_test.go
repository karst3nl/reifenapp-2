// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package handlers

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/karst3nl/reifenapp-2/internal/database"
	"github.com/karst3nl/reifenapp-2/internal/receipts"
)

func TestStaticSiteRendersServerTaskbar(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "taskbar-page.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	page := `<html><body><div id="app-taskbar"></div><main>Seite</main></body></html>`
	web := fstest.MapFS{
		"index.html":        {Data: []byte(page)},
		"admin.html":        {Data: []byte(page)},
		"history.html":      {Data: []byte(page)},
		"lizenz.html":       {Data: []byte(page)},
		"ranking.html":      {Data: []byte(page)},
		"release.html":      {Data: []byte(page)},
		"relocation.html":   {Data: []byte(page)},
		"reservation.html":  {Data: []byte(page)},
		"storage.html":      {Data: []byte(page)},
		"wheel-change.html": {Data: []byte(page)},
		"css/taskbar.css":   {Data: []byte("body{color:red}")},
	}
	admin, err := NewAdmin(db, receipts.Header{})
	if err != nil {
		t.Fatal(err)
	}
	handler := StaticSite(web, db, admin)

	get := func(path string) *httptest.ResponseRecorder {
		t.Helper()
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
		return response
	}

	start := get("/")
	body := start.Body.String()
	if start.Code != http.StatusOK {
		t.Fatalf("start status: %d", start.Code)
	}
	if start.Header().Get("Content-Type") != "text/html; charset=utf-8" {
		t.Fatalf("content type: %q", start.Header().Get("Content-Type"))
	}
	for _, want := range []string{
		`<div class="taskbar-main">`,
		`id="capacity-total"`,
		`id="season-status"`,
		`id="warnings-button"`,
		`id="inactivity-button"`,
		`class="warnings-label">Reifenwarnungen</span>`,
		`class="warnings-label">Ohne Bewegung</span>`,
		`id="system-status"`,
		`id="notification-center-toggle"`,
		`class="system-status-toggle-handle" aria-hidden="true"`,
		`aria-controls="print-alerts" aria-expanded="false"`,
		`id="system-status-seed"`,
		`id="system-status-state"`,
		`aria-current="page"`,
		`aria-haspopup="dialog" aria-controls="capacity-dialog"`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("start page missing %q:\n%s", want, body)
		}
	}
	if strings.Contains(body, "{{") {
		t.Fatal("start page contains unresolved template actions")
	}
	if strings.Contains(body, "Lädt …") {
		t.Fatal("server taskbar still contains a loading placeholder")
	}
	if strings.Contains(body, "system-status-network") || strings.Contains(body, "<dt>Netz</dt>") {
		t.Fatal("system tile must not render network rates")
	}
	if got := strings.Count(body, `<div id="app-taskbar">`); got != 1 {
		t.Fatalf("taskbar host count=%d", got)
	}
	if got := strings.Count(body, `<div class="taskbar-main">`); got != 1 {
		t.Fatalf("taskbar markup count=%d", got)
	}

	subpage := get("/history.html").Body.String()
	if strings.Contains(subpage, `aria-current="page"`) {
		t.Fatal("subpage claims to be the start page")
	}
	for _, want := range []string{
		`class="system-status-wrap has-notification-toggle"`,
		`id="notification-center-toggle"`,
		`id="print-alerts"`,
	} {
		if !strings.Contains(subpage, want) {
			t.Fatalf("subpage missing shared notification center %q", want)
		}
	}
	if strings.Contains(subpage, `aria-controls="capacity-dialog"`) {
		t.Fatal("subpage capacity buttons must navigate instead of opening a dialog")
	}
	if !strings.Contains(subpage, `class="warnings-label">Reifenwarnungen</span>`) || !strings.Contains(subpage, `class="warnings-label">Ohne Bewegung</span>`) {
		t.Fatal("subpage warning buttons must contain their labels for wide screens")
	}

	for path := range taskbarPageFiles {
		pageBody := get(path).Body.String()
		if got := strings.Count(pageBody, `id="notification-center-toggle"`); got != 1 {
			t.Fatalf("%s: notification toggle count=%d", path, got)
		}
		if got := strings.Count(pageBody, `id="print-alerts"`); got != 1 {
			t.Fatalf("%s: notification center count=%d", path, got)
		}
	}

	asset := get("/css/taskbar.css")
	if asset.Code != http.StatusOK || asset.Body.String() != "body{color:red}" {
		t.Fatalf("static asset was modified: %d %q", asset.Code, asset.Body.String())
	}

	head := httptest.NewRecorder()
	handler.ServeHTTP(head, httptest.NewRequest(http.MethodHead, "/", nil))
	if head.Code != http.StatusOK || head.Body.Len() != 0 {
		t.Fatalf("HEAD response: %d %q", head.Code, head.Body.String())
	}

	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	degraded := get("/")
	if degraded.Code != http.StatusOK || !strings.Contains(degraded.Body.String(), `class="taskbar-inventory is-error"`) {
		t.Fatalf("degraded taskbar: %d %s", degraded.Code, degraded.Body.String())
	}
}

func TestTaskbarSystemFormatting(t *testing.T) {
	for _, test := range []struct {
		seconds int64
		want    string
	}{{0, "00:00:00"}, {59, "00:00:59"}, {3661, "01:01:01"}, {90061, "1 T 01:01:01"}} {
		if got := taskbarUptime(test.seconds); got != test.want {
			t.Fatalf("taskbarUptime(%d)=%q want %q", test.seconds, got, test.want)
		}
	}
	for _, test := range []struct {
		value    float64
		decimals int
		want     string
	}{
		{512, 1, "512 B"},
		{1536, 1, "1,5 KB"},
		{13.4 * 1024 * 1024 * 1024, 1, "13,4 GB"},
		{0, 1, "0 B"},
	} {
		if got := taskbarBytes(test.value, test.decimals); got != test.want {
			t.Fatalf("taskbarBytes(%v,%d)=%q want %q", test.value, test.decimals, got, test.want)
		}
	}
	if got := taskbarFixed(32.4, 0); got != "32" {
		t.Fatalf("taskbarFixed=%q", got)
	}
}

func TestTaskbarNumberFormatting(t *testing.T) {
	for value, want := range map[int]string{
		0:        "0",
		7:        "7",
		999:      "999",
		1000:     "1.000",
		1234567:  "1.234.567",
		-1200:    "-1.200",
		-1234567: "-1.234.567",
	} {
		if got := taskbarNumber(value); got != want {
			t.Fatalf("taskbarNumber(%d)=%q want %q", value, got, want)
		}
	}
	for _, test := range []struct {
		value, maximum, want int
	}{{-1, 10, 0}, {0, 10, 0}, {7, 10, 7}, {10, 10, 10}, {11, 10, 10}} {
		if got := clampTaskbarValue(test.value, test.maximum); got != test.want {
			t.Fatalf("clampTaskbarValue(%d,%d)=%d want %d", test.value, test.maximum, got, test.want)
		}
	}
}
