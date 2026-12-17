// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestStaticCacheHeaders(t *testing.T) {
	handler := staticCache(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("ok"))
	}))
	for _, tc := range []struct {
		path, want string
	}{
		{"/js/app.js?v=dashboard-1", "public, max-age=31536000, immutable"},
		{"/css/app.css?v=pi3-pages-1", "public, max-age=31536000, immutable"},
		{"/fonts/OpenSans-Regular.ttf?v=ui-1", "public, max-age=31536000, immutable"},
		{"/js/app.js", "no-cache"},
		{"/fonts/OFL.txt", "no-cache"},
		{"/", "no-store"},
		{"/api/dashboard", "no-store"},
	} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest("GET", tc.path, nil))
		if got := w.Header().Get("Cache-Control"); got != tc.want {
			t.Fatalf("%s: Cache-Control=%q want %q", tc.path, got, tc.want)
		}
	}
}
