package handlers

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/karst3nl/reifenapp-2/internal/database"
	"github.com/karst3nl/reifenapp-2/internal/receipts"
)

// newAdminTestClient logs a fresh admin account in and returns a mux with all
// admin routes plus a JSON caller that carries cookie and CSRF token.
func newAdminTestClient(t *testing.T, db *sql.DB) (*http.ServeMux, func(method, path string, body []byte, withCSRF bool) *httptest.ResponseRecorder) {
	t.Helper()
	admin, err := NewAdmin(db, receipts.Header{})
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	admin.Register(mux)
	var cookie *http.Cookie
	var csrf string
	call := func(method, path string, body []byte, withCSRF bool) *httptest.ResponseRecorder {
		request := httptest.NewRequest(method, path, bytes.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		if cookie != nil {
			request.AddCookie(cookie)
		}
		if withCSRF {
			request.Header.Set("X-CSRF-Token", csrf)
		}
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, request)
		return response
	}
	session := func(response *httptest.ResponseRecorder) {
		t.Helper()
		if response.Code != 200 {
			t.Fatalf("admin session: %d %s", response.Code, response.Body)
		}
		cookie = response.Result().Cookies()[0]
		var payload struct {
			CSRF string `json:"csrf"`
		}
		if err = json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
			t.Fatal(err)
		}
		csrf = payload.CSRF
	}
	session(call("POST", "/api/admin/login", []byte(`{"username":"admin","password":"`+database.DefaultAdminPassword+`"}`), false))
	session(call("POST", "/api/admin/password", []byte(`{"new_password":"NeuesFiktivesPasswort123!","confirm_password":"NeuesFiktivesPasswort123!"}`), true))
	return mux, call
}

func TestStartPagePublicHandler(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "start-page-public.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/start-page", StartPage(db))
	get := func() *httptest.ResponseRecorder {
		t.Helper()
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, httptest.NewRequest("GET", "/api/start-page", nil))
		return response
	}
	decode := func(response *httptest.ResponseRecorder) database.StartPageSettings {
		t.Helper()
		if response.Code != 200 {
			t.Fatalf("start page: %d %s", response.Code, response.Body)
		}
		var settings database.StartPageSettings
		if err = json.Unmarshal(response.Body.Bytes(), &settings); err != nil {
			t.Fatal(err, response.Body)
		}
		return settings
	}

	response := get()
	if response.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("cache header: %q", response.Header().Get("Cache-Control"))
	}
	defaults := decode(response)
	if defaults.Revision != 0 || len(defaults.Buttons) != 7 {
		t.Fatalf("public defaults: %#v", defaults)
	}

	settings, err := database.ReadStartPageSettings(context.Background(), db)
	if err != nil {
		t.Fatal(err)
	}
	for index := range settings.Buttons {
		if settings.Buttons[index].Key == "admin" {
			settings.Buttons[index].Visible = false
		}
	}
	settings.Buttons = append(settings.Buttons, database.StartPageButton{
		Key: "custom", Label: "Werkstatt", Icon: "link", Kind: "custom", URL: "/history.html", Visible: true,
	})
	if _, err = database.SaveStartPageSettings(context.Background(), db, settings); err != nil {
		t.Fatal(err)
	}
	visible := decode(get())
	if visible.Revision != 0 || len(visible.Buttons) != 7 {
		t.Fatalf("public visible layout: %#v", visible)
	}
	for _, button := range visible.Buttons {
		if button.Key == "admin" {
			t.Fatal("hidden admin button exposed")
		}
	}
	if visible.Buttons[len(visible.Buttons)-1].Key != "custom" {
		t.Fatalf("custom button missing: %#v", visible.Buttons)
	}

	if _, err = db.Exec("DROP TABLE start_page_settings"); err != nil {
		t.Fatal(err)
	}
	fallback := decode(get())
	if len(fallback.Buttons) != 7 || fallback.Buttons[0].Key != "wheel_change" {
		t.Fatalf("fallback layout: %#v", fallback)
	}
}

func TestStartPageAdminHandler(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "start-page-admin.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, call := newAdminTestClient(t, db)

	response := call("GET", "/api/admin/start-page", nil, false)
	if response.Code != 200 {
		t.Fatalf("get: %d %s", response.Code, response.Body)
	}
	var settings database.StartPageSettings
	if err = json.Unmarshal(response.Body.Bytes(), &settings); err != nil {
		t.Fatal(err)
	}
	if settings.Revision != 1 || len(settings.Buttons) != 7 {
		t.Fatalf("admin defaults: %#v", settings)
	}

	duplicate := settings
	duplicate.Buttons = append([]database.StartPageButton{}, settings.Buttons...)
	duplicate.Buttons[1].Action = "storage"
	body, _ := json.Marshal(duplicate)
	if response = call("POST", "/api/admin/start-page", body, false); response.Code != 403 {
		t.Fatalf("missing CSRF accepted: %d", response.Code)
	}
	if response = call("POST", "/api/admin/start-page", body, true); response.Code != 422 {
		t.Fatalf("duplicate action accepted: %d %s", response.Code, response.Body)
	}

	settings.Buttons[0].Label = "Radwechsel neu"
	for index := range settings.Buttons {
		if settings.Buttons[index].Key == "admin" {
			settings.Buttons[index].Visible = false
		}
	}
	body, _ = json.Marshal(settings)
	response = call("POST", "/api/admin/start-page", body, true)
	if response.Code != 200 {
		t.Fatalf("save: %d %s", response.Code, response.Body)
	}
	var saved database.StartPageSettings
	if err = json.Unmarshal(response.Body.Bytes(), &saved); err != nil {
		t.Fatal(err)
	}
	if saved.Revision != 2 || saved.Buttons[0].Label != "Radwechsel neu" {
		t.Fatalf("saved settings: %#v", saved)
	}
	body, _ = json.Marshal(settings)
	if response = call("POST", "/api/admin/start-page", body, true); response.Code != 409 {
		t.Fatalf("stale revision accepted: %d", response.Code)
	}

	invalidURL := saved
	invalidURL.Buttons = append([]database.StartPageButton{}, saved.Buttons...)
	invalidURL.Buttons = append(invalidURL.Buttons, database.StartPageButton{
		Key: "bad", Label: "Bad", Icon: "link", Kind: "custom", URL: "javascript:alert(1)", Visible: true,
	})
	invalidURL.Revision = 2
	body, _ = json.Marshal(invalidURL)
	if response = call("POST", "/api/admin/start-page", body, true); response.Code != 422 {
		t.Fatalf("javascript URL accepted: %d %s", response.Code, response.Body)
	}

	admin, err := NewAdmin(db, receipts.Header{})
	if err != nil {
		t.Fatal(err)
	}
	fresh := http.NewServeMux()
	admin.Register(fresh)
	response = httptest.NewRecorder()
	fresh.ServeHTTP(response, httptest.NewRequest("GET", "/api/admin/start-page", nil))
	if response.Code != 401 {
		t.Fatalf("admin start page not protected: %d", response.Code)
	}
}
