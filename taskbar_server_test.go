package main

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/karst3nl/reifenapp-2/internal/database"
	"github.com/karst3nl/reifenapp-2/internal/handlers"
	"github.com/karst3nl/reifenapp-2/internal/receipts"
)

func TestServerRenderedTaskbarOnAllPages(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "taskbar-server.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	web, err := fs.Sub(assets, "web")
	if err != nil {
		t.Fatal(err)
	}
	admin, err := handlers.NewAdmin(db, receipts.Header{})
	if err != nil {
		t.Fatal(err)
	}
	handler := handlers.StaticSite(web, db, admin)

	for _, page := range []struct {
		path string
		home bool
	}{
		{"/", true},
		{"/index.html", true},
		{"/admin.html", false},
		{"/history.html", false},
		{"/ranking.html", false},
		{"/release.html", false},
		{"/reservation.html", false},
		{"/storage.html", false},
		{"/wheel-change.html", false},
	} {
		t.Run(page.path, func(t *testing.T) {
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, page.path, nil))
			if response.Code != http.StatusOK {
				t.Fatalf("status=%d body=%s", response.Code, response.Body)
			}
			body := response.Body.String()
			if strings.Contains(body, `<div id="app-taskbar"></div>`) {
				t.Fatal("taskbar placeholder was not replaced")
			}
			if got := strings.Count(body, `<div id="app-taskbar">`); got != 1 {
				t.Fatalf("taskbar host count=%d", got)
			}
			if got := strings.Count(body, `<div class="taskbar-main">`); got != 1 {
				t.Fatalf("taskbar markup count=%d", got)
			}
			if strings.Contains(body, "{{") {
				t.Fatal("unresolved template action")
			}
			current := strings.Count(body, `aria-current="page"`)
			if page.home && current != 1 {
				t.Fatalf("start page aria-current count=%d", current)
			}
			if !page.home && current != 0 {
				t.Fatalf("subpage aria-current count=%d", current)
			}
		})
	}
}
