// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package handlers

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/karst3nl/reifenapp-2/internal/database"
)

func TestDashboardBundlesStartPageSummaries(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "dashboard.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err = database.SeedDevelopment(db); err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	Dashboard(db)(w, httptest.NewRequest("GET", "/api/dashboard", nil))
	if w.Code != 200 {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var data database.Dashboard
	if err = json.Unmarshal(w.Body.Bytes(), &data); err != nil {
		t.Fatal(err)
	}
	if data.Capacity == nil || data.Season == nil || data.Warnings == nil || data.Inactivity == nil || data.PrintQueues == nil || len(data.Errors) != 0 {
		t.Fatalf("incomplete dashboard: %+v", data)
	}
	if data.PrintQueues.Labels != (database.PrintQueueCounts{}) || data.PrintQueues.Documents != (database.PrintQueueCounts{}) {
		t.Fatalf("unexpected initial print queue counts: %+v", data.PrintQueues)
	}
	if data.Capacity.Total != 640 || data.Inactivity.Months == 0 {
		t.Fatalf("unexpected summaries: %+v", data)
	}
	if w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("dashboard must not be cached")
	}
}

func TestDashboardReportsIndividualSectionFailure(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "dashboard-broken.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = db.ExecContext(context.Background(), "DROP TABLE history_index"); err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	Dashboard(db)(w, httptest.NewRequest("GET", "/api/dashboard", nil))
	var data database.Dashboard
	if err = json.Unmarshal(w.Body.Bytes(), &data); err != nil {
		t.Fatal(err)
	}
	if data.Errors["warnings"] == "" {
		t.Fatalf("missing warning error: %+v", data.Errors)
	}
	if data.Capacity == nil || data.Season == nil || data.Inactivity == nil {
		t.Fatalf("healthy sections were dropped: %+v", data)
	}
}
