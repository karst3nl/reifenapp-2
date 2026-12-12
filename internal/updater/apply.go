// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package updater

import (
	"archive/zip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/karst3nl/reifenapp-2/internal/database"
)

type ApplyConfig struct {
	Repository     string
	CurrentVersion string
	BinaryPath     string
	DataDir        string
	UpdateDir      string
	BackupDir      string
	ServiceName    string
	ServiceUser    string
	HealthURL      string
}

type applyJournal struct {
	Version    string `json:"version"`
	Repository string `json:"repository"`
	BackupDir  string `json:"backup_dir"`
}

func DefaultApplyConfig(repository, currentVersion string) ApplyConfig {
	return ApplyConfig{
		Repository:     repository,
		CurrentVersion: currentVersion,
		BinaryPath:     "/opt/reifenapp/bin/reifenapp",
		DataDir:        "/var/lib/reifenapp",
		UpdateDir:      "/var/lib/reifenapp/update",
		BackupDir:      "/var/backups/reifenapp",
		ServiceName:    "reifenapp.service",
		ServiceUser:    "reifenapp",
		HealthURL:      updateHealthURL(os.Getenv("REIFENAPP_ADDR")),
	}
}

func updateHealthURL(address string) string {
	if address == "" {
		address = "0.0.0.0:8080"
	}
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		host, port = "127.0.0.1", "8080"
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "127.0.0.1"
	}
	return "http://" + net.JoinHostPort(host, port) + "/api/health"
}

func Apply(ctx context.Context, config ApplyConfig) error {
	if os.Geteuid() != 0 {
		return errors.New("Der Systemupdate-Helfer muss als root laufen.")
	}
	requestPath := filepath.Join(config.UpdateDir, "request.json")
	maintenancePath := filepath.Join(config.UpdateDir, "maintenance")
	rawRequest, err := os.ReadFile(requestPath)
	if errors.Is(err, os.ErrNotExist) {
		rawRequest, err = os.ReadFile(maintenancePath)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
	}
	if err != nil {
		return fmt.Errorf("Updateanforderung konnte nicht gelesen werden: %w", err)
	}
	var requested request
	if err = json.Unmarshal(rawRequest, &requested); err != nil {
		// Accept a previous marker format that only stored the release tag.
		requested.Version = strings.TrimSpace(string(rawRequest))
	}
	if !stableTag.MatchString(requested.Version) {
		return writeFailure(config.UpdateDir, "", "Ungültige Updateanforderung.")
	}
	setStatus := func(state, version, message, backup string) error {
		return writeStatus(config.UpdateDir, UpdateStatus{State: state, Version: version, Message: message, Backup: backup})
	}
	if err = setStatus("checking", requested.Version, "GitHub-Release wird geprüft.", ""); err != nil {
		return err
	}
	repositoryData, err := runAsServiceUserOutput(ctx, config.ServiceUser, config.DataDir, config.BinaryPath, "-update-repository")
	if err != nil {
		return writeFailure(config.UpdateDir, requested.Version, "GitHub-Repository konnte nicht aus der Admin-Einstellung gelesen werden.")
	}
	storedRepository, err := database.NormalizeGitHubRepository(strings.TrimSpace(string(repositoryData)))
	if err != nil {
		return writeFailure(config.UpdateDir, requested.Version, "GitHub-Repository-Einstellung ist ungültig.")
	}
	if requested.Repository == "" {
		requested.Repository = storedRepository
	} else if storedRepository != requested.Repository {
		return writeFailure(config.UpdateDir, requested.Version, "GitHub-Repository wurde seit der Updateprüfung geändert. Bitte erneut prüfen.")
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Minute)
	defer cancel()
	journal, err := readJournal(config)
	if err != nil {
		_ = writeStatus(config.UpdateDir, UpdateStatus{State: "failed", Version: requested.Version, Message: "Update-Wiederherstellungsdaten sind ungültig."})
		return err
	}
	resume := config.CurrentVersion == requested.Version && journal != nil && journal.Version == requested.Version && journal.Repository == requested.Repository
	if config.CurrentVersion == requested.Version && journal != nil && !resume {
		return writeFailure(config.UpdateDir, requested.Version, "Update-Repository stimmt nicht mit den Wiederherstellungsdaten überein.")
	}
	if config.CurrentVersion == requested.Version && journal == nil {
		if err = systemctl(ctx, "start", config.ServiceName); err != nil {
			return err
		}
		if err = waitHealthy(ctx, config.HealthURL, requested.Version); err != nil {
			return err
		}
		if err = setStatus("completed", requested.Version, "Diese Version ist bereits installiert.", ""); err != nil {
			return err
		}
		_ = os.Remove(maintenancePath)
		if err = os.Remove(requestPath); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}
	if !resume && !isNewerVersion(requested.Version, config.CurrentVersion) {
		return writeFailure(config.UpdateDir, requested.Version, ErrUpdateNotNewer.Error())
	}

	var backupDir, backupPath, oldBinary, stagedPath string
	if resume {
		backupDir = journal.BackupDir
		backupPath = filepath.Join(backupDir, "reifenapp-backup.zip")
		oldBinary = filepath.Join(backupDir, "reifenapp.previous")
		if err = verifyVersionAsServiceUser(ctx, config.ServiceUser, config.DataDir, config.BinaryPath, requested.Version); err != nil {
			return err
		}
	} else {
		client := NewClient(requested.Repository)
		releaseInfo, asset, releaseErr := client.tagged(ctx, requested.Version)
		if releaseErr != nil {
			return writeFailure(config.UpdateDir, requested.Version, publicError(releaseErr))
		}
		if releaseInfo.TagName != requested.Version {
			return writeFailure(config.UpdateDir, requested.Version, ErrReleaseChanged.Error())
		}
		if err = setStatus("downloading", requested.Version, "Release-Datei wird geladen und geprüft.", ""); err != nil {
			return err
		}
		staged, createErr := os.CreateTemp(filepath.Dir(config.BinaryPath), ".reifenapp-update-")
		if createErr != nil {
			return writeFailure(config.UpdateDir, requested.Version, "Temporärer Speicherplatz für das Update ist nicht verfügbar.")
		}
		stagedPath = staged.Name()
		if closeErr := staged.Close(); closeErr != nil {
			_ = os.Remove(stagedPath)
			return closeErr
		}
		_ = os.Remove(stagedPath)
		defer os.Remove(stagedPath)
		if err = client.Download(ctx, asset, stagedPath); err != nil {
			return writeFailure(config.UpdateDir, requested.Version, publicError(err))
		}
		if err = verifyVersionAsServiceUser(ctx, config.ServiceUser, config.DataDir, stagedPath, requested.Version); err != nil {
			return writeFailure(config.UpdateDir, requested.Version, err.Error())
		}
		if err = os.MkdirAll(config.BackupDir, 0700); err != nil {
			return writeFailure(config.UpdateDir, requested.Version, "Sicherungsverzeichnis konnte nicht vorbereitet werden.")
		}
		backupDir = filepath.Join(config.BackupDir, "update-"+time.Now().UTC().Format("20060102T150405.000000000Z"))
		if err = os.Mkdir(backupDir, 0700); err != nil {
			return writeFailure(config.UpdateDir, requested.Version, "Sicherungsverzeichnis konnte nicht erstellt werden.")
		}
		backupPath = filepath.Join(backupDir, "reifenapp-backup.zip")
		oldBinary = filepath.Join(backupDir, "reifenapp.previous")
		if err = copyFile(config.BinaryPath, oldBinary, 0700); err != nil {
			return writeFailure(config.UpdateDir, requested.Version, "Bisherige Programmdatei konnte nicht gesichert werden.")
		}
	}
	if err = setStatus("stopping", requested.Version, "Dienst wird für Sicherung und Migration angehalten.", backupPath); err != nil {
		return err
	}
	maintenanceData, _ := json.Marshal(requested)
	if err = os.WriteFile(maintenancePath, maintenanceData, 0600); err != nil {
		return writeFailure(config.UpdateDir, requested.Version, "Wartungsmodus konnte nicht aktiviert werden.")
	}
	if err = systemctl(ctx, "stop", config.ServiceName); err != nil {
		_ = os.Remove(maintenancePath)
		return writeFailure(config.UpdateDir, requested.Version, "Dienst konnte nicht kontrolliert angehalten werden.")
	}
	stopped := true
	defer func() {
		if stopped {
			_ = systemctl(context.Background(), "start", config.ServiceName)
		}
	}()

	if !resume {
		if err = setStatus("backup", requested.Version, "Konsistentes Datenbankbackup wird erstellt.", backupPath); err != nil {
			return err
		}
		stagedBackup := filepath.Join(config.UpdateDir, "backup.zip")
		if err = os.Remove(stagedBackup); err != nil && !errors.Is(err, os.ErrNotExist) {
			return writeFailure(config.UpdateDir, requested.Version, "Vorhandene temporäre Sicherung konnte nicht entfernt werden.")
		}
		if err = makeBackup(ctx, config); err != nil {
			return writeFailure(config.UpdateDir, requested.Version, publicError(err))
		}
		if err = copyFile(stagedBackup, backupPath, 0600); err != nil {
			_ = os.Remove(stagedBackup)
			return writeFailure(config.UpdateDir, requested.Version, "Datenbankbackup konnte nicht dauerhaft gespeichert werden.")
		}
		if err = os.Remove(stagedBackup); err != nil {
			return writeFailure(config.UpdateDir, requested.Version, "Temporäres Update-Backup konnte nicht entfernt werden.")
		}
		if err = writeJournal(config, applyJournal{Version: requested.Version, Repository: requested.Repository, BackupDir: backupDir}); err != nil {
			return err
		}
		if err = setStatus("installing", requested.Version, "Neue Programmdatei wird aktiviert.", backupPath); err != nil {
			return err
		}
		if err = os.Rename(stagedPath, config.BinaryPath); err != nil {
			return writeFailure(config.UpdateDir, requested.Version, "Neue Programmdatei konnte nicht aktiviert werden.")
		}
	}
	if err = setStatus("migration", requested.Version, "Datenbankmigration wird mit der neuen Version ausgeführt.", backupPath); err != nil {
		if rollbackErr := rollbackSafely(config, backupPath, oldBinary); rollbackErr != nil {
			stopped = false
			_ = writeStatus(config.UpdateDir, UpdateStatus{State: "failed", Version: requested.Version, Message: "Update-Status konnte nicht gespeichert werden; Rückfall nicht abgeschlossen.", Backup: backupPath})
			return rollbackErr
		}
		stopped = false
		return writeFailure(config.UpdateDir, requested.Version, err.Error())
	}
	if err = runAsServiceUser(ctx, config.ServiceUser, config.DataDir, config.BinaryPath, "-migrate-only"); err != nil {
		if rollbackErr := rollbackSafely(config, backupPath, oldBinary); rollbackErr != nil {
			stopped = false
			_ = writeStatus(config.UpdateDir, UpdateStatus{State: "failed", Version: requested.Version, Message: "Migration fehlgeschlagen; Rückfall nicht abgeschlossen. Dienst bleibt im Wartungsmodus.", Backup: backupPath})
			return rollbackErr
		}
		stopped = false
		return writeFailure(config.UpdateDir, requested.Version, "Migration fehlgeschlagen; vorherige Version und Datenbank wurden wiederhergestellt.")
	}
	if err = setStatus("restarting", requested.Version, "Dienst wird mit der neuen Version gestartet.", backupPath); err != nil {
		if rollbackErr := rollbackSafely(config, backupPath, oldBinary); rollbackErr != nil {
			stopped = false
			_ = writeStatus(config.UpdateDir, UpdateStatus{State: "failed", Version: requested.Version, Message: "Update-Status konnte nicht gespeichert werden; Rückfall nicht abgeschlossen.", Backup: backupPath})
			return rollbackErr
		}
		stopped = false
		return writeFailure(config.UpdateDir, requested.Version, err.Error())
	}
	if err = systemctl(ctx, "start", config.ServiceName); err != nil {
		if rollbackErr := rollbackSafely(config, backupPath, oldBinary); rollbackErr != nil {
			stopped = false
			_ = writeStatus(config.UpdateDir, UpdateStatus{State: "failed", Version: requested.Version, Message: "Neuer Dienst konnte nicht gestartet werden; Rückfall nicht abgeschlossen.", Backup: backupPath})
			return rollbackErr
		}
		stopped = false
		return writeFailure(config.UpdateDir, requested.Version, "Neuer Dienst konnte nicht gestartet werden; Rückfall wurde ausgeführt.")
	}
	stopped = false
	if err = waitHealthy(ctx, config.HealthURL, requested.Version); err != nil {
		if rollbackErr := rollbackSafely(config, backupPath, oldBinary); rollbackErr != nil {
			_ = writeStatus(config.UpdateDir, UpdateStatus{State: "failed", Version: requested.Version, Message: "Healthcheck fehlgeschlagen; Rückfall nicht abgeschlossen.", Backup: backupPath})
			return rollbackErr
		}
		return writeFailure(config.UpdateDir, requested.Version, "Neue Version wurde nicht gesund. Rückfall auf die vorherige Programmdatei und Datenbank wurde ausgeführt.")
	}
	if err = setStatus("completed", requested.Version, "Update erfolgreich installiert.", backupPath); err != nil {
		return err
	}
	if err = clearJournal(config); err != nil {
		return err
	}
	if err = os.Remove(maintenancePath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err = os.Remove(requestPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}
func makeBackup(ctx context.Context, config ApplyConfig) error {
	return runAsServiceUser(ctx, config.ServiceUser, config.DataDir, config.BinaryPath, "-backup-export")
}

func journalPath(config ApplyConfig) string {
	return filepath.Join(config.BackupDir, "update-in-progress.json")
}

func writeJournal(config ApplyConfig, journal applyJournal) error {
	if !stableTag.MatchString(journal.Version) || !validRepository(journal.Repository) {
		return errors.New("Update-Wiederherstellungsdaten sind ungültig.")
	}
	data, err := json.Marshal(journal)
	if err != nil {
		return err
	}
	file, err := os.CreateTemp(config.BackupDir, ".update-journal-")
	if err != nil {
		return err
	}
	path := file.Name()
	if _, err = file.Write(data); err == nil {
		err = file.Sync()
	}
	closeErr := file.Close()
	if err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Chmod(path, 0600)
	}
	if err == nil {
		err = os.Rename(path, journalPath(config))
	}
	if err != nil {
		_ = os.Remove(path)
	}
	return err
}

func readJournal(config ApplyConfig) (*applyJournal, error) {
	data, err := os.ReadFile(journalPath(config))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var journal applyJournal
	if err = json.Unmarshal(data, &journal); err != nil || !stableTag.MatchString(journal.Version) || !validRepository(journal.Repository) {
		return nil, errors.New("Update-Wiederherstellungsdaten sind ungültig.")
	}
	root, err := filepath.Abs(config.BackupDir)
	if err != nil {
		return nil, err
	}
	dir, err := filepath.Abs(journal.BackupDir)
	if err != nil {
		return nil, err
	}
	relative, err := filepath.Rel(root, dir)
	if err != nil || relative == "." || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return nil, errors.New("Update-Backup liegt außerhalb des Sicherungsverzeichnisses.")
	}
	for _, path := range []string{filepath.Join(dir, "reifenapp-backup.zip"), filepath.Join(dir, "reifenapp.previous")} {
		info, statErr := os.Lstat(path)
		if statErr != nil || !info.Mode().IsRegular() {
			return nil, errors.New("Update-Backup oder vorherige Programmdatei fehlt.")
		}
	}
	return &journal, nil
}

func clearJournal(config ApplyConfig) error {
	err := os.Remove(journalPath(config))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

func verifyVersionAsServiceUser(ctx context.Context, username, dir, path, expected string) error {
	version, err := versionAsServiceUser(ctx, username, dir, path)
	if err != nil {
		return errors.New("Release-Binärdatei lässt sich nicht starten.")
	}
	if version != expected {
		return errors.New("Release-Version der Programmdatei stimmt nicht mit dem Tag überein.")
	}
	return nil
}

func versionAsServiceUser(ctx context.Context, username, dir, path string) (string, error) {
	output, err := runAsServiceUserOutput(ctx, username, dir, path, "-version")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(output)), nil
}

func runAsServiceUser(ctx context.Context, username, dir, binary string, args ...string) error {
	_, err := runAsServiceUserOutput(ctx, username, dir, binary, args...)
	return err
}

func runAsServiceUserOutput(ctx context.Context, username, dir, binary string, args ...string) ([]byte, error) {
	account, err := user.Lookup(username)
	if err != nil {
		return nil, errors.New("Dienstkonto ist nicht vorhanden.")
	}
	uid, err := strconv.ParseUint(account.Uid, 10, 32)
	if err != nil {
		return nil, err
	}
	gid, err := strconv.ParseUint(account.Gid, 10, 32)
	if err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, binary, args...)
	cmd.Dir = dir
	cmd.Env = []string{"HOME=" + dir, "PATH=/usr/bin:/bin", "GOMAXPROCS=2", "GOMEMLIMIT=384MiB", "TMPDIR=" + dir}
	cmd.SysProcAttr = &syscall.SysProcAttr{Credential: &syscall.Credential{Uid: uint32(uid), Gid: uint32(gid)}}
	output, err := cmd.CombinedOutput()
	if err != nil {
		return output, fmt.Errorf("Programm als Dienstbenutzer fehlgeschlagen: %s", strings.TrimSpace(string(output)))
	}
	return output, nil
}

func systemctl(ctx context.Context, args ...string) error {
	cmd := exec.CommandContext(ctx, "systemctl", args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("systemd-Aktion fehlgeschlagen: %s", strings.TrimSpace(string(output)))
	}
	return nil
}

func waitHealthy(ctx context.Context, healthURL, expected string) error {
	client := &http.Client{Timeout: 2 * time.Second}
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	deadline := time.NewTimer(90 * time.Second)
	defer deadline.Stop()
	for {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, healthURL, nil)
		if err == nil {
			resp, requestErr := client.Do(req)
			if requestErr == nil {
				var health struct {
					Status  string `json:"status"`
					Version string `json:"version"`
				}
				decodeErr := json.NewDecoder(io.LimitReader(resp.Body, 64*1024)).Decode(&health)
				resp.Body.Close()
				if decodeErr == nil && resp.StatusCode == http.StatusOK && health.Status == "ok" && health.Version == expected {
					return nil
				}
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-deadline.C:
			return errors.New("Zeitüberschreitung beim Gesundheitscheck.")
		case <-ticker.C:
		}
	}
}

func rollbackSafely(config ApplyConfig, backupPath, oldBinary string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Minute)
	defer cancel()
	return rollback(ctx, config, backupPath, oldBinary)
}

func rollback(ctx context.Context, config ApplyConfig, backupPath, oldBinary string) error {
	if err := systemctl(ctx, "stop", config.ServiceName); err != nil {
		return err
	}
	if err := restoreDatabase(backupPath, config.DataDir, config.ServiceUser); err != nil {
		return err
	}
	temp, err := os.CreateTemp(filepath.Dir(config.BinaryPath), ".reifenapp-rollback-")
	if err != nil {
		return err
	}
	tempPath := temp.Name()
	temp.Close()
	os.Remove(tempPath)
	if err = copyFile(oldBinary, tempPath, 0755); err != nil {
		return err
	}
	if err = os.Rename(tempPath, config.BinaryPath); err != nil {
		os.Remove(tempPath)
		return err
	}
	oldVersion, err := versionAsServiceUser(ctx, config.ServiceUser, config.DataDir, config.BinaryPath)
	if err != nil {
		return err
	}
	if err = systemctl(ctx, "start", config.ServiceName); err != nil {
		return err
	}
	if err = waitHealthy(ctx, config.HealthURL, oldVersion); err != nil {
		return err
	}
	if err = clearJournal(config); err != nil {
		return err
	}
	if err = os.Remove(filepath.Join(config.UpdateDir, "maintenance")); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err = os.Remove(filepath.Join(config.UpdateDir, "request.json")); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func restoreDatabase(backupPath, dataDir, serviceUser string) error {
	archive, err := zip.OpenReader(backupPath)
	if err != nil {
		return err
	}
	defer archive.Close()
	var entry *zip.File
	for _, file := range archive.File {
		if filepath.Base(file.Name) == "datenbank.sqlite" {
			if entry != nil {
				return errors.New("Backup enthält mehrere Datenbanken.")
			}
			entry = file
		}
	}
	if entry == nil || entry.UncompressedSize64 > 8<<30 {
		return errors.New("Datenbankdatei im Backup fehlt oder ist zu groß.")
	}
	dataDirPath := filepath.Join(dataDir, "data")
	temp, err := os.CreateTemp(dataDirPath, ".reifenapp-restore-")
	if err != nil {
		return err
	}
	tempPath := temp.Name()
	src, err := entry.Open()
	if err != nil {
		temp.Close()
		os.Remove(tempPath)
		return err
	}
	n, copyErr := io.Copy(temp, io.LimitReader(src, int64(entry.UncompressedSize64)+1))
	src.Close()
	if copyErr == nil && uint64(n) != entry.UncompressedSize64 {
		copyErr = errors.New("Datenbankbackup ist unvollständig.")
	}
	if copyErr == nil {
		copyErr = temp.Sync()
	}
	closeErr := temp.Close()
	if copyErr == nil {
		copyErr = closeErr
	}
	if copyErr != nil {
		os.Remove(tempPath)
		return copyErr
	}
	account, err := user.Lookup(serviceUser)
	if err != nil {
		os.Remove(tempPath)
		return err
	}
	uid, _ := strconv.Atoi(account.Uid)
	gid, _ := strconv.Atoi(account.Gid)
	if err = os.Chown(tempPath, uid, gid); err == nil {
		err = os.Chmod(tempPath, 0600)
	}
	if err != nil {
		os.Remove(tempPath)
		return err
	}
	dbPath := filepath.Join(dataDirPath, "reifenapp.sqlite")
	_ = os.Remove(dbPath + "-wal")
	_ = os.Remove(dbPath + "-shm")
	if err = os.Rename(tempPath, dbPath); err != nil {
		os.Remove(tempPath)
		return err
	}
	return nil
}

func copyFile(source, destination string, mode os.FileMode) error {
	in, err := os.Open(source)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(destination, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(out, in)
	if copyErr == nil {
		copyErr = out.Sync()
	}
	closeErr := out.Close()
	if copyErr == nil {
		copyErr = closeErr
	}
	if copyErr != nil {
		_ = os.Remove(destination)
		return copyErr
	}
	return os.Chmod(destination, mode)
}

func writeFailure(updateDir, version, message string) error {
	_ = os.Remove(filepath.Join(updateDir, "request.json"))
	_ = os.Remove(filepath.Join(updateDir, "maintenance"))
	_ = writeStatus(updateDir, UpdateStatus{State: "failed", Version: version, Message: message})
	return errors.New(message)
}

func publicError(err error) string {
	if err == nil {
		return "Softwareupdate fehlgeschlagen."
	}
	return err.Error()
}
