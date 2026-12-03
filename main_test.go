package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestMaintenanceMiddlewareBlocksWritesOnlyWhileMarkerExists(t *testing.T) {
	updateDir := filepath.Join(t.TempDir(), "update")
	maintenanceMarker := filepath.Join(updateDir, "maintenance")
	if err := os.Mkdir(updateDir, 0700); err != nil {
		t.Fatal(err)
	}
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	handler := maintenanceMiddleware(next, maintenanceMarker)

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/storage", nil))
	if response.Code != http.StatusNoContent {
		t.Fatal("writes should pass outside maintenance:", response.Code)
	}
	if err := os.WriteFile(maintenanceMarker, []byte("updating"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, method := range []string{http.MethodGet, http.MethodHead} {
		response = httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(method, "/api/health", nil))
		if response.Code != http.StatusNoContent {
			t.Fatalf("%s blocked during maintenance: %d", method, response.Code)
		}
	}
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/storage", nil))
	if response.Code != http.StatusServiceUnavailable || response.Header().Get("Retry-After") == "" {
		t.Fatal("write should be blocked during maintenance:", response.Code)
	}
}
