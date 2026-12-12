// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/karst3nl/reifenapp-2/internal/database"
	"github.com/karst3nl/reifenapp-2/internal/receipts"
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

func TestWriteRestoredHeaderValidatesAndStoresPrivately(t *testing.T) {
	path := filepath.Join(t.TempDir(), "local", "receipt-header.json")
	want := []byte(`{"company":"Werkstatt","city":"Musterstadt"}`)
	if err := writeRestoredHeader(path, want); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("restored header=%s err=%v", got, err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatalf("header permissions=%v err=%v", info, err)
	}
}

func TestWriteRestoredHeaderRejectsInvalidDataWithoutReplacingExisting(t *testing.T) {
	path := filepath.Join(t.TempDir(), "receipt-header.json")
	old := []byte(`{"company":"Existing"}`)
	if err := os.WriteFile(path, old, 0600); err != nil {
		t.Fatal(err)
	}
	if err := writeRestoredHeader(path, []byte(`{"company":"`+string(bytes.Repeat([]byte("x"), 101))+`"}`)); err == nil {
		t.Fatal("invalid header was accepted")
	}
	got, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(got, old) {
		t.Fatalf("existing header changed: %s err=%v", got, err)
	}
}

func TestActivatePendingRestoreReplacesOnlyEmptyDatabase(t *testing.T) {
	dir := t.TempDir()
	databasePath := filepath.Join(dir, "reifenapp.sqlite")
	headerPath := filepath.Join(dir, "local", "receipt-header.json")
	current, err := database.Open(databasePath)
	if err != nil {
		t.Fatal(err)
	}
	if err = current.Close(); err != nil {
		t.Fatal(err)
	}

	source, err := database.Open(filepath.Join(dir, "source.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = source.Exec("INSERT INTO customers(name) VALUES('Restored customer')"); err != nil {
		source.Close()
		t.Fatal(err)
	}
	backup, err := database.CreateBackup(context.Background(), source, []byte(`{"company":"Restored company"}`))
	source.Close()
	if err != nil {
		t.Fatal(err)
	}
	defer backup.Close()
	pendingDB := databasePath + ".restore-pending.sqlite"
	header, err := database.RestoreBackup(context.Background(), backup.Path, pendingDB)
	if err != nil {
		t.Fatal(err)
	}
	if err = writeRestoredHeader(headerPath+".restore-pending", header); err != nil {
		t.Fatal(err)
	}
	safety := filepath.Base(databasePath + ".before-restore-test.zip")
	if err = os.WriteFile(filepath.Join(dir, safety), []byte("safety backup"), 0600); err != nil {
		t.Fatal(err)
	}
	state, err := json.Marshal(map[string]string{"safety_backup": safety})
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(databasePath+".restore-pending", state, 0600); err != nil {
		t.Fatal(err)
	}
	if err = activatePendingRestore(databasePath, headerPath); err != nil {
		t.Fatal(err)
	}

	restored, err := database.Open(databasePath)
	if err != nil {
		t.Fatal(err)
	}
	defer restored.Close()
	var count int
	if err = restored.QueryRow("SELECT count(*) FROM customers WHERE name='Restored customer'").Scan(&count); err != nil || count != 1 {
		t.Fatalf("restored customer count=%d err=%v", count, err)
	}
	headerConfig, err := receipts.LoadHeader(headerPath)
	if err != nil || headerConfig.Company != "Restored company" {
		t.Fatalf("restored receipt header=%+v err=%v", headerConfig, err)
	}
	if _, err = os.Stat(filepath.Join(dir, safety)); err != nil {
		t.Fatal("safety backup was not retained", err)
	}
	if _, err = os.Stat(databasePath + ".restore-pending"); !os.IsNotExist(err) {
		t.Fatal("restore marker was not removed", err)
	}
}

func TestActivatePendingRestoreRefusesNonEmptyDatabase(t *testing.T) {
	dir := t.TempDir()
	databasePath := filepath.Join(dir, "reifenapp.sqlite")
	db, err := database.Open(databasePath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec("INSERT INTO customers(name) VALUES('Existing customer')"); err != nil {
		db.Close()
		t.Fatal(err)
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(databasePath+".restore-pending.sqlite", []byte("not used"), 0600); err != nil {
		t.Fatal(err)
	}
	safety := filepath.Base(databasePath + ".before-restore-test.zip")
	if err = os.WriteFile(filepath.Join(dir, safety), []byte("safety backup"), 0600); err != nil {
		t.Fatal(err)
	}
	state, err := json.Marshal(map[string]string{"safety_backup": safety})
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(databasePath+".restore-pending", state, 0600); err != nil {
		t.Fatal(err)
	}
	if err = activatePendingRestore(databasePath, filepath.Join(dir, "header.json")); err == nil {
		t.Fatal("pending restore replaced a non-empty database")
	}
	discardPendingRestore(databasePath, filepath.Join(dir, "header.json"))
	db, err = database.Open(databasePath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var count int
	if err = db.QueryRow("SELECT count(*) FROM customers WHERE name='Existing customer'").Scan(&count); err != nil || count != 1 {
		t.Fatalf("existing database changed: count=%d err=%v", count, err)
	}
}

func TestEmbeddedLicenseAssetsAreServedAndPrintable(t *testing.T) {
	for _, tc := range []struct {
		name, path, want string
	}{
		{"LICENSE", "/LICENSE", "GNU AFFERO GENERAL PUBLIC LICENSE"},
		{"THIRD_PARTY_NOTICES.md", "/THIRD_PARTY_NOTICES.md", "Hinweise zu Drittkomponenten"},
	} {
		response := httptest.NewRecorder()
		embeddedText(assets, tc.name)(response, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if response.Code != http.StatusOK {
			t.Fatalf("%s status=%d", tc.path, response.Code)
		}
		if got := response.Header().Get("Content-Type"); got != "text/plain; charset=utf-8" {
			t.Fatalf("%s content type=%q", tc.path, got)
		}
		if !bytes.Contains(response.Body.Bytes(), []byte(tc.want)) {
			t.Fatalf("%s does not contain %q", tc.path, tc.want)
		}
	}
	var printed bytes.Buffer
	printLicense(&printed)
	if !bytes.Contains(printed.Bytes(), []byte("GNU AFFERO GENERAL PUBLIC LICENSE")) ||
		!bytes.Contains(printed.Bytes(), []byte("Hinweise zu Drittkomponenten")) {
		t.Fatalf("-license output incomplete:\n%s", printed.String())
	}
}
