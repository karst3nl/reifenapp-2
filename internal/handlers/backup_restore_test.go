// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/karst3nl/reifenapp-2/internal/database"
	"github.com/karst3nl/reifenapp-2/internal/receipts"
)

func TestAdminRestoreUploadStagesBackupForRestart(t *testing.T) {
	dir := t.TempDir()
	currentPath := filepath.Join(dir, "current.sqlite")
	current, err := database.Open(currentPath)
	if err != nil {
		t.Fatal(err)
	}
	defer current.Close()
	headerPath := filepath.Join(dir, "local", "receipt-header.json")
	admin, err := NewAdmin(current, receipts.Header{Company: "Current"}, currentPath, headerPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = current.Exec("UPDATE admin_account SET must_change=0"); err != nil {
		t.Fatal(err)
	}
	session := httptest.NewRecorder()
	admin.putSession(session, httptest.NewRequest(http.MethodPost, "/", nil), "restore-test-session", "restore-test-csrf", 1, false, false)
	cookies := session.Result().Cookies()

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

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("backup", filepath.Base(backup.Path))
	if err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(backup.Path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = io.Copy(part, file); err != nil {
		file.Close()
		t.Fatal(err)
	}
	file.Close()
	if err = writer.Close(); err != nil {
		t.Fatal(err)
	}

	mux := http.NewServeMux()
	admin.Register(mux)
	request := httptest.NewRequest(http.MethodPost, "/api/admin/backup/restore", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	request.Header.Set("X-CSRF-Token", "restore-test-csrf")
	request.AddCookie(cookies[0])
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	if response.Code != http.StatusAccepted {
		t.Fatalf("restore status=%d body=%s", response.Code, response.Body)
	}
	var result map[string]string
	if err = json.Unmarshal(response.Body.Bytes(), &result); err != nil || result["message"] == "" {
		t.Fatalf("restore response=%s err=%v", response.Body, err)
	}

	pendingPath := currentPath + ".restore-pending.sqlite"
	pending, err := database.Open(pendingPath)
	if err != nil {
		t.Fatal(err)
	}
	var restoredCount int
	if err = pending.QueryRow("SELECT count(*) FROM customers WHERE name='Restored customer'").Scan(&restoredCount); err != nil || restoredCount != 1 {
		pending.Close()
		t.Fatalf("pending customer count=%d err=%v", restoredCount, err)
	}
	pending.Close()
	var currentCount int
	if err = current.QueryRow("SELECT count(*) FROM customers").Scan(&currentCount); err != nil || currentCount != 0 {
		t.Fatalf("current database changed before restart: count=%d err=%v", currentCount, err)
	}
	if _, err = os.Stat(currentPath + ".restore-pending"); err != nil {
		t.Fatal("missing restore marker", err)
	}
	if _, err = os.Stat(headerPath + ".restore-pending"); err != nil {
		t.Fatal("missing staged receipt header", err)
	}
	if safety, globErr := filepath.Glob(currentPath + ".before-restore-*.zip"); globErr != nil || len(safety) != 1 {
		t.Fatalf("safety backup files=%v err=%v", safety, globErr)
	}
}

func TestAdminRestoreUploadRejectsInstallationWithData(t *testing.T) {
	dir := t.TempDir()
	currentPath := filepath.Join(dir, "current.sqlite")
	current, err := database.Open(currentPath)
	if err != nil {
		t.Fatal(err)
	}
	defer current.Close()
	if _, err = current.Exec("INSERT INTO customers(name) VALUES('Existing customer')"); err != nil {
		t.Fatal(err)
	}
	admin, err := NewAdmin(current, receipts.Header{}, currentPath, filepath.Join(dir, "header.json"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = current.Exec("UPDATE admin_account SET must_change=0"); err != nil {
		t.Fatal(err)
	}
	source, err := database.Open(filepath.Join(dir, "source.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	backup, err := database.CreateBackup(context.Background(), source, nil)
	source.Close()
	if err != nil {
		t.Fatal(err)
	}
	defer backup.Close()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("backup", "backup.zip")
	if err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(backup.Path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = io.Copy(part, file); err != nil {
		file.Close()
		t.Fatal(err)
	}
	file.Close()
	if err = writer.Close(); err != nil {
		t.Fatal(err)
	}
	session := httptest.NewRecorder()
	admin.putSession(session, httptest.NewRequest(http.MethodPost, "/", nil), "restore-data-session", "restore-data-csrf", 1, false, false)
	request := httptest.NewRequest(http.MethodPost, "/api/admin/backup/restore", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	request.AddCookie(session.Result().Cookies()[0])
	request.Header.Set("X-CSRF-Token", "restore-data-csrf")
	response := httptest.NewRecorder()
	mux := http.NewServeMux()
	admin.Register(mux)
	mux.ServeHTTP(response, request)
	if response.Code != http.StatusConflict {
		t.Fatalf("non-empty installation was accepted: status=%d body=%s", response.Code, response.Body)
	}
}
