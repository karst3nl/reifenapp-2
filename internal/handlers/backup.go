// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/karst3nl/reifenapp-2/internal/database"
)

const maxRestoreUploadBytes int64 = 9 << 30

type pendingRestore struct {
	SafetyBackup string `json:"safety_backup"`
}

func (a *Admin) backupInfo(w http.ResponseWriter, r *http.Request) {
	info, err := database.ReadBackupInfo(r.Context(), a.db)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "Datenbankinformationen derzeit nicht verfügbar."})
		return
	}
	writeJSON(w, 200, info)
}
func (a *Admin) backup(w http.ResponseWriter, r *http.Request) {
	var input struct{}
	if !readStorageJSON(w, r, &input) {
		return
	}
	if !a.backupMu.TryLock() {
		w.Header().Set("Retry-After", "5")
		writeJSON(w, 429, map[string]string{"error": "Eine Sicherung wird bereits erstellt. Bitte kurz warten."})
		return
	}
	defer a.backupMu.Unlock()
	// Backups may need longer than ordinary API calls; no global timeout changes.
	_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(5 * time.Minute))
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Minute)
	defer cancel()
	header, err := json.MarshalIndent(a.header, "", "  ")
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "Firmenkopf konnte nicht gesichert werden."})
		return
	}
	backup, err := database.CreateBackup(ctx, a.db, header)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "Backup konnte nicht erstellt werden. Bitte freien Speicherplatz prüfen und erneut versuchen."})
		return
	}
	defer backup.Close()
	file, err := os.Open(backup.Path)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "Backup konnte nicht bereitgestellt werden."})
		return
	}
	defer file.Close()
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", "attachment; filename=\""+backup.Filename+"\"")
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeContent(w, r, backup.Filename, backup.Manifest.CreatedAt, file)
}

func (a *Admin) restoreBackup(w http.ResponseWriter, r *http.Request) {
	if a.dbPath == "" || a.headerPath == "" {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Wiederherstellung ist nicht konfiguriert."})
		return
	}
	if !a.backupMu.TryLock() {
		w.Header().Set("Retry-After", "5")
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "Ein Backup-Vorgang läuft bereits. Bitte kurz warten."})
		return
	}
	defer a.backupMu.Unlock()
	controller := http.NewResponseController(w)
	_ = controller.SetReadDeadline(time.Now().Add(30 * time.Minute))
	_ = controller.SetWriteDeadline(time.Now().Add(30 * time.Minute))
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Minute)
	defer cancel()

	restoreMarker := a.dbPath + ".restore-pending"
	uploadMarker := a.dbPath + ".restore-uploading"
	pendingDB := a.dbPath + ".restore-pending.sqlite"
	pendingHeader := a.headerPath + ".restore-pending"
	for _, path := range []string{restoreMarker, uploadMarker, pendingDB, pendingHeader} {
		if _, err := os.Stat(path); err == nil {
			writeJSON(w, http.StatusConflict, map[string]string{"error": "Eine Wiederherstellung ist bereits vorgemerkt. Bitte den Server neu starten."})
			return
		} else if !os.IsNotExist(err) {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Wiederherstellungsstatus kann nicht geprüft werden."})
			return
		}
	}
	if err := os.MkdirAll(filepath.Dir(a.dbPath), 0700); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Wiederherstellung kann nicht vorbereitet werden."})
		return
	}
	marker, err := os.OpenFile(uploadMarker, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "Wiederherstellung kann nicht gestartet werden."})
		return
	}
	_, markerErr := marker.WriteString("uploading")
	closeErr := marker.Close()
	if markerErr == nil {
		markerErr = closeErr
	}
	if markerErr != nil {
		os.Remove(uploadMarker)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Wiederherstellung kann nicht gestartet werden."})
		return
	}
	defer os.Remove(uploadMarker)

	r.Body = http.MaxBytesReader(w, r.Body, maxRestoreUploadBytes)
	if err = r.ParseMultipartForm(32 << 20); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeJSON(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "Das Backup ist zu groß."})
		} else {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Bitte ein gültiges Backup-ZIP auswählen."})
		}
		return
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	file, fileHeader, err := r.FormFile("backup")
	if err != nil || fileHeader.Size == 0 || fileHeader.Size > maxRestoreUploadBytes {
		if file != nil {
			file.Close()
		}
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Bitte ein gültiges Backup-ZIP auswählen."})
		return
	}
	defer file.Close()

	temp, err := os.CreateTemp(filepath.Dir(a.dbPath), ".restore-upload-*.zip")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Backup kann nicht temporär gespeichert werden."})
		return
	}
	tempPath := temp.Name()
	defer os.Remove(tempPath)
	if err = temp.Chmod(0600); err == nil {
		var copied int64
		copied, err = io.Copy(temp, io.LimitReader(file, maxRestoreUploadBytes+1))
		if err == nil && (copied == 0 || copied > maxRestoreUploadBytes) {
			err = fmt.Errorf("Backup überschreitet die zulässige Größe")
		}
	}
	if err == nil {
		err = temp.Sync()
	}
	if closeErr = temp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Backup konnte nicht vollständig hochgeladen werden."})
		return
	}
	empty, err := database.EmptyForRestore(ctx, a.db)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Aktueller Datenbankstatus kann nicht geprüft werden."})
		return
	}
	if !empty {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "Wiederherstellung ist nur möglich, solange diese Installation noch keine Kundendaten oder Vorgänge enthält."})
		return
	}
	receiptHeader, err := database.RestoreBackup(ctx, tempPath, pendingDB)
	if err != nil {
		log.Printf("Admin-Backup-Wiederherstellung abgelehnt: %v", err)
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "Backup ist ungültig, beschädigt oder wird nicht unterstützt."})
		return
	}
	cleanupPending := true
	defer func() {
		if cleanupPending {
			os.Remove(pendingDB)
			os.Remove(pendingHeader)
			matches, _ := filepath.Glob(pendingDB + ".backup-*")
			for _, path := range matches {
				os.Remove(path)
			}
		}
	}()
	restored, err := database.OpenWithMigration(pendingDB, true)
	if err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "Datenbankmigration des Backups fehlgeschlagen."})
		return
	}
	if err = restored.Close(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Wiederhergestellte Datenbank kann nicht geschlossen werden."})
		return
	}
	empty, err = database.EmptyForRestore(ctx, a.db)
	if err != nil || !empty {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "Die aktuelle Datenbank wurde zwischenzeitlich geändert; Wiederherstellung abgebrochen."})
		return
	}
	headerJSON, err := json.MarshalIndent(a.header, "", "  ")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Firmenkopf kann nicht gesichert werden."})
		return
	}
	safety, err := database.CreateBackup(ctx, a.db, headerJSON)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Sicherung der aktuellen Installation fehlgeschlagen."})
		return
	}
	defer safety.Close()
	safetyPath := a.dbPath + ".before-restore-" + time.Now().UTC().Format("20060102T150405.000000000Z") + ".zip"
	if err = copyPrivateFile(safety.Path, safetyPath); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Sicherung der aktuellen Installation kann nicht abgelegt werden."})
		return
	}
	keepSafety := false
	defer func() {
		if !keepSafety {
			os.Remove(safetyPath)
		}
	}()
	if len(receiptHeader) > 0 {
		if err = writeRestoreStagingFile(pendingHeader, receiptHeader); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Firmenkopf aus dem Backup kann nicht vorgemerkt werden."})
			return
		}
	}
	state, err := json.Marshal(pendingRestore{SafetyBackup: filepath.Base(safetyPath)})
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Wiederherstellungsstatus kann nicht gespeichert werden."})
		return
	}
	if err = writeRestoreStagingFile(restoreMarker, state); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Wiederherstellung kann nicht vorgemerkt werden."})
		return
	}
	cleanupPending = false
	keepSafety = true
	writeJSON(w, http.StatusAccepted, map[string]string{"message": "Backup geprüft und vorgemerkt. Zum Übernehmen bitte den Reifenapp-Server neu starten; danach gilt das Admin-Passwort aus dem Backup."})
}

func writeRestoreStagingFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	if _, err = file.Write(data); err == nil {
		err = file.Sync()
	}
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(path)
	}
	return err
}

func copyPrivateFile(sourcePath, destinationPath string) error {
	source, err := os.Open(sourcePath)
	if err != nil {
		return err
	}
	defer source.Close()
	destination, err := os.OpenFile(destinationPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, err = io.Copy(destination, source)
	if err == nil {
		err = destination.Sync()
	}
	if closeErr := destination.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(destinationPath)
	}
	return err
}
