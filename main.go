// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package main

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/karst3nl/reifenapp-2/internal/database"
	"github.com/karst3nl/reifenapp-2/internal/handlers"
	"github.com/karst3nl/reifenapp-2/internal/receipts"
	"github.com/karst3nl/reifenapp-2/internal/updater"
)

//go:embed web LICENSE THIRD_PARTY_NOTICES.md
var assets embed.FS

//go:embed deploy/reifenapp.service deploy/reifenapp-update.service deploy/reifenapp-update.path deploy/reifenapp.env.example
var deployFiles embed.FS

var version = "development"
var releaseRepository = updater.DefaultRepository

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "Listen address")
	dev := flag.Bool("dev", false, "Use separate fictional development database")
	migrationOnly := flag.Bool("migrate-only", false, "Apply migrations after backup and exit without starting HTTP or printing")
	showVersion := flag.Bool("version", false, "Print build version and exit")
	showLicense := flag.Bool("license", false, "Print license and third-party notices and exit")
	upgrade := flag.Bool("migrate", false, "Upgrade existing database after automatic backup (stop other servers first)")
	restoreBackup := flag.String("restore-backup", "", "Restore a backup ZIP into a new installation and exit")
	install := flag.Bool("install", false, "Guided Raspberry Pi systemd installation with persistent SSD storage")
	applyUpdate := flag.Bool("apply-update", false, "Apply a verified GitHub release (system updater service only)")
	backupExport := flag.Bool("backup-export", false, "Create a full update backup as the service user")
	updateRepository := flag.Bool("update-repository", false, "Print the configured GitHub release repository")
	dataDir := flag.String("data-dir", "", "Directory for database, local settings and update files (or "+dataDirEnvironment+")")
	dataDevice := flag.String("data-device", "", "Optional external SSD block device for --install, for example /dev/sda1")
	setup := flag.Bool("setup", false, "Choose and remember the data directory")
	headerPath := flag.String("receipt-config", "local/receipt-header.json", "Optional local workshop header JSON")
	flag.Parse()
	if *showVersion {
		fmt.Println(version)
		return
	}
	if *showLicense {
		printLicense(os.Stdout)
		return
	}
	if *install {
		options := updater.InstallOptions{DataDir: *dataDir, DataDevice: *dataDevice, Interactive: interactiveStdin(), Input: os.Stdin, Output: os.Stdout}
		if err := updater.Install(deployFiles, version, options); err != nil {
			log.Fatal(err)
		}
		return
	}
	if *applyUpdate {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
		defer cancel()
		if err := updater.Apply(ctx, updater.DefaultApplyConfig(releaseRepository, version)); err != nil {
			log.Fatal(err)
		}
		return
	}
	headerConfigured := false
	flag.Visit(func(current *flag.Flag) {
		if current.Name == "receipt-config" {
			headerConfigured = true
		}
	})
	requestedDataDir := *dataDir
	if requestedDataDir == "" && !*setup {
		requestedDataDir = os.Getenv(dataDirEnvironment)
	}
	selectedDataDir := ""
	var err error
	// Keep go run ./development builds predictable; released binaries offer the
	// interactive first-start setup and remember their selection.
	if version != "development" || requestedDataDir != "" || *setup {
		selectedDataDir, err = prepareDataDir(requestedDataDir, *setup, interactiveStdin(), os.Stdin, os.Stdout)
		if err != nil {
			log.Fatal(err)
		}
	}
	databaseName := "reifenapp.sqlite"
	if *dev {
		databaseName = "development.sqlite"
	}
	dbPath := filepath.Join("data", databaseName)
	updateDir := "update"
	softwareUpdateDir := updater.DefaultUpdateDir
	if selectedDataDir != "" {
		dbPath = filepath.Join(selectedDataDir, "data", databaseName)
		updateDir = filepath.Join(selectedDataDir, "update")
		// The privileged updater is tied to the systemd installation paths.
		softwareUpdateDir = ""
		if !headerConfigured {
			*headerPath = filepath.Join(selectedDataDir, "local", "receipt-header.json")
		}
	}
	if *backupExport {
		header, err := receipts.LoadHeader(*headerPath)
		if err != nil {
			log.Fatal(err)
		}
		db, err := database.Open(dbPath)
		if err != nil {
			log.Fatal(err)
		}
		defer db.Close()
		headerData, err := json.MarshalIndent(header, "", "  ")
		if err != nil {
			log.Fatal(err)
		}
		backup, err := database.CreateBackup(context.Background(), db, headerData)
		if err != nil {
			log.Fatal(err)
		}
		defer backup.Close()
		source, err := os.Open(backup.Path)
		if err != nil {
			log.Fatal(err)
		}
		backupPath := filepath.Join(updateDir, "backup.zip")
		if removeErr := os.Remove(backupPath); removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
			source.Close()
			log.Fatal(removeErr)
		}
		destination, err := os.OpenFile(backupPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			source.Close()
			log.Fatal(err)
		}
		_, copyErr := io.Copy(destination, source)
		source.Close()
		if copyErr == nil {
			copyErr = destination.Sync()
		}
		closeErr := destination.Close()
		if copyErr == nil {
			copyErr = closeErr
		}
		if copyErr != nil {
			log.Fatal(copyErr)
		}
		log.Print("Update-Backup erstellt.")
		return
	}
	if *restoreBackup != "" {
		headerData, restoreErr := database.RestoreBackup(context.Background(), *restoreBackup, dbPath)
		if restoreErr != nil {
			log.Fatal(restoreErr)
		}
		if len(headerData) > 0 {
			if err := writeRestoredHeader(*headerPath, headerData); err != nil {
				if removeErr := os.Remove(dbPath); removeErr != nil {
					log.Printf("Datenbank wurde wiederhergestellt, Firmenkopf konnte nicht geschrieben werden (%v); Datenbankdatei konnte auch nicht entfernt werden: %v", err, removeErr)
					os.Exit(1)
				}
				log.Fatal(err)
			}
		}
		restored, err := database.OpenWithMigration(dbPath, true)
		if err != nil {
			log.Fatalf("Backup wurde eingespielt, Datenbankupgrade fehlgeschlagen: %v", err)
		}
		if err = restored.Close(); err != nil {
			log.Fatal(err)
		}
		log.Printf("Backup nach %s wiederhergestellt. Das Admin-Passwort entspricht dem Sicherungszeitpunkt.", dbPath)
		return
	}
	if *updateRepository {
		db, err := database.Open(dbPath)
		if err != nil {
			log.Fatal(err)
		}
		defer db.Close()
		settings, err := database.ReadSoftwareUpdateSettings(context.Background(), db)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(settings.Repository)
		return
	}
	if err := activatePendingRestore(dbPath, *headerPath); err != nil {
		log.Printf("Vorgemerkte Wiederherstellung wurde abgebrochen; bestehende Datenbank bleibt aktiv: %v", err)
		discardPendingRestore(dbPath, *headerPath)
	}
	header, headerErr := receipts.LoadHeader(*headerPath)
	if headerErr != nil {
		log.Fatal(headerErr)
	}
	_, statErr := os.Stat(dbPath)
	fresh := os.IsNotExist(statErr)
	db, err := database.OpenWithMigration(dbPath, *upgrade || *migrationOnly)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if *dev && fresh {
		if err = database.SeedDevelopment(db); err != nil {
			log.Fatal(err)
		}
	}
	if *migrationOnly {
		log.Print("Datenbank bereit; keine HTTP- oder Druckdienste gestartet.")
		return
	}
	database.LogStartupDiagnostics(context.Background(), db, dbPath)
	web, _ := fs.Sub(assets, "web")
	mux := http.NewServeMux()
	admin, adminErr := handlers.NewAdmin(db, header, dbPath, *headerPath)
	if adminErr != nil {
		log.Fatal(adminErr)
	}
	updateSettings, err := database.ReadSoftwareUpdateSettings(context.Background(), db)
	if err != nil {
		log.Fatal(err)
	}
	admin.SetSoftwareUpdater(updater.NewManager(version, updateSettings.Repository, softwareUpdateDir))
	stopPrinter, err := admin.StartLabelPrinter(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	defer stopPrinter()
	admin.Register(mux)
	go admin.WarmTaskbarStatus(context.Background())
	mux.HandleFunc("GET /api/system-status", admin.SystemStatus())
	mux.HandleFunc("GET /api/health", handlers.Health(db, version))
	mux.HandleFunc("GET /LICENSE", embeddedText(assets, "LICENSE"))
	mux.HandleFunc("GET /THIRD_PARTY_NOTICES.md", embeddedText(assets, "THIRD_PARTY_NOTICES.md"))
	mux.HandleFunc("GET /api/dashboard", handlers.Dashboard(db))
	mux.HandleFunc("GET /api/employees", handlers.ActiveEmployees(db))
	mux.HandleFunc("GET /api/employee-stats", handlers.EmployeeStats(db))
	mux.HandleFunc("GET /api/start-page", handlers.StartPage(db))
	mux.HandleFunc("GET /api/tire-run/leaderboard", handlers.TireRunLeaderboard(db))
	mux.HandleFunc("POST /api/tire-run/scores", handlers.TireRunScore(db))
	mux.HandleFunc("GET /api/label-jobs/{id}", handlers.LabelJobStatus(db))
	mux.HandleFunc("GET /api/label-jobs/{id}/pdf", handlers.LabelJobPDF(db))
	mux.HandleFunc("GET /api/document-print-jobs/{id}/pdf", handlers.DocumentPrintJobPDF(db, header))
	mux.HandleFunc("GET /api/search", handlers.Search(db))
	mux.HandleFunc("GET /api/history", handlers.History(db))
	mux.HandleFunc("GET /api/warnings", handlers.TreadWarnings(db))
	mux.HandleFunc("GET /api/appearance", handlers.Appearance(db))
	mux.HandleFunc("GET /api/capacity", handlers.Capacity(db))
	mux.HandleFunc("GET /api/capacity/places", handlers.CapacityPlaces(db))
	mux.HandleFunc("GET /api/places/context", handlers.PlaceContext(db))
	mux.HandleFunc("GET /api/season", handlers.SeasonProgress(db))
	mux.HandleFunc("GET /api/season/unknown", handlers.SeasonUnknown(db))
	mux.HandleFunc("GET /api/inactivity", handlers.Inactivity(db))
	mux.HandleFunc("GET /api/receipts/{claim}/{operation}", handlers.Receipts(db, header))
	mux.HandleFunc("GET /api/labels/{claim}/{operation}", handlers.LabelPDF(db))
	mux.HandleFunc("GET /api/customers", handlers.Customers(db))
	mux.HandleFunc("POST /api/storage", handlers.Storage(db))
	mux.HandleFunc("POST /api/releases/check", handlers.CheckRelease(db))
	mux.HandleFunc("POST /api/releases", handlers.Releases(db))
	mux.HandleFunc("GET /api/relocations/target", handlers.RelocationTarget(db))
	mux.HandleFunc("POST /api/relocations", handlers.Relocations(db))
	mux.HandleFunc("GET /api/wheel-changes/context", handlers.WheelContext(db))
	mux.HandleFunc("POST /api/wheel-changes", handlers.WheelChanges(db))
	mux.HandleFunc("POST /api/reservations", handlers.Reservations(db))
	mux.HandleFunc("POST /api/reservations/cancel", handlers.CancelReservation(db))
	mux.HandleFunc("POST /api/storage/check", handlers.CheckStorage(db))
	mux.HandleFunc("GET /api/storage/options", handlers.StorageOptions(db))
	mux.Handle("GET /", staticCache(handlers.StaticSite(web, db, admin)))
	server := &http.Server{Addr: *addr, Handler: maintenanceMiddleware(mux, filepath.Join(updateDir, "maintenance"), dbPath+".restore-pending", dbPath+".restore-uploading"), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second}
	if selectedDataDir != "" {
		log.Printf("Datenverzeichnis: %s", selectedDataDir)
	}
	log.Printf("Reifenapp: http://%s (development=%t)", *addr, *dev)
	signals, stopSignals := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopSignals()
	serverDone := make(chan error, 1)
	go func() { serverDone <- server.ListenAndServe() }()
	select {
	case err := <-serverDone:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	case <-signals.Done():
		log.Print("Server wird beendet; laufende Anfragen werden abgeschlossen.")
		shutdown, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdown); err != nil {
			log.Print("Zeitlimit beim Beenden; offene Verbindungen werden geschlossen.")
			_ = server.Close()
		}
		stopPrinter()
		log.Print("Server beendet.")
	}
}

func activatePendingRestore(databasePath, headerPath string) error {
	restoreMarker := databasePath + ".restore-pending"
	uploadMarker := databasePath + ".restore-uploading"
	pendingDB := databasePath + ".restore-pending.sqlite"
	pendingHeader := headerPath + ".restore-pending"
	stateData, err := os.ReadFile(restoreMarker)
	if errors.Is(err, os.ErrNotExist) {
		if _, uploadErr := os.Stat(uploadMarker); uploadErr == nil {
			_ = os.Remove(pendingDB)
			_ = os.Remove(pendingHeader)
			_ = os.Remove(uploadMarker)
		}
		return nil
	}
	if err != nil {
		return err
	}
	var state struct {
		SafetyBackup string `json:"safety_backup"`
	}
	if err = json.Unmarshal(stateData, &state); err != nil || state.SafetyBackup == "" ||
		filepath.Base(state.SafetyBackup) != state.SafetyBackup {
		return errors.New("Wiederherstellungsstatus ist ungültig")
	}
	safetyPath := filepath.Join(filepath.Dir(databasePath), state.SafetyBackup)
	if _, err = os.Stat(safetyPath); err != nil {
		return fmt.Errorf("Sicherung der bisherigen Datenbank fehlt: %w", err)
	}
	if _, err = os.Stat(pendingDB); err != nil {
		return fmt.Errorf("vorgemerkte Wiederherstellungsdatenbank fehlt: %w", err)
	}
	current, err := database.OpenWithMigration(databasePath, true)
	if err != nil {
		return fmt.Errorf("aktuelle Datenbank kann vor Wiederherstellung nicht geöffnet werden: %w", err)
	}
	empty, emptyErr := database.EmptyForRestore(context.Background(), current)
	closeErr := current.Close()
	if emptyErr != nil {
		return emptyErr
	}
	if closeErr != nil {
		return closeErr
	}
	if !empty {
		return errors.New("aktuelle Datenbank enthält inzwischen Vorgänge; vorgemerkte Wiederherstellung wird nicht angewendet")
	}
	staged, err := database.OpenWithMigration(pendingDB, true)
	if err != nil {
		return fmt.Errorf("vorgemerkte Datenbank kann nicht geöffnet werden: %w", err)
	}
	if err = staged.Close(); err != nil {
		return err
	}
	if _, err = os.Stat(pendingHeader); err == nil {
		if _, err = receipts.LoadHeader(pendingHeader); err != nil {
			return fmt.Errorf("Firmenkopf im vorgemerkten Backup ist ungültig: %w", err)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	for _, suffix := range []string{"-wal", "-shm"} {
		if err = os.Remove(databasePath + suffix); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	if err = os.Rename(pendingDB, databasePath); err != nil {
		return fmt.Errorf("vorgemerkte Datenbank kann nicht aktiviert werden: %w", err)
	}
	if err = os.Rename(pendingHeader, headerPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Printf("Firmenkopf aus dem Backup konnte nicht übernommen werden: %v", err)
	}
	for _, path := range []string{restoreMarker, uploadMarker} {
		if removeErr := os.Remove(path); removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
			log.Printf("Wiederherstellungsmarker konnte nicht entfernt werden: %v", removeErr)
		}
	}
	for _, path := range []string{pendingDB + "-wal", pendingDB + "-shm"} {
		_ = os.Remove(path)
	}
	matches, _ := filepath.Glob(pendingDB + ".backup-*")
	for _, path := range matches {
		_ = os.Remove(path)
	}
	log.Printf("Vorgemerktes Backup aktiviert. Sicherheitskopie der vorherigen Datenbank: %s", safetyPath)
	return nil
}

func discardPendingRestore(databasePath, headerPath string) {
	pendingDB := databasePath + ".restore-pending.sqlite"
	for _, path := range []string{databasePath + ".restore-pending", databasePath + ".restore-uploading", pendingDB, headerPath + ".restore-pending"} {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			log.Printf("Unvollständige Wiederherstellung konnte nicht bereinigt werden (%s): %v", path, err)
		}
	}
	matches, _ := filepath.Glob(pendingDB + ".backup-*")
	for _, path := range matches {
		_ = os.Remove(path)
	}
}

func writeRestoredHeader(path string, data []byte) error {
	directory := filepath.Dir(path)
	if err := os.MkdirAll(directory, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(directory, ".receipt-header-*.json")
	if err != nil {
		return err
	}
	tempPath := file.Name()
	defer os.Remove(tempPath)
	if err = file.Chmod(0600); err == nil {
		_, err = file.Write(data)
	}
	if err == nil {
		err = file.Sync()
	}
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if _, err = receipts.LoadHeader(tempPath); err != nil {
		return err
	}
	return os.Rename(tempPath, path)
}

func maintenanceMiddleware(next http.Handler, markers ...string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			for _, marker := range markers {
				_, err := os.Stat(marker)
				if err == nil || !errors.Is(err, os.ErrNotExist) {
					w.Header().Set("Content-Type", "application/json; charset=utf-8")
					w.Header().Set("Cache-Control", "no-store")
					w.Header().Set("Retry-After", "10")
					w.WriteHeader(http.StatusServiceUnavailable)
					_, _ = io.WriteString(w, `{"error":"Wartungsarbeiten laufen. Bitte nach dem Neustart erneut versuchen."}`)
					return
				}
			}
		}
		next.ServeHTTP(w, r)
	})
}

// printLicense writes the embedded AGPL license text and the third-party
// notices so a released binary always carries its legal notices.
func printLicense(out io.Writer) {
	for _, name := range []string{"LICENSE", "THIRD_PARTY_NOTICES.md"} {
		data, err := assets.ReadFile(name)
		if err != nil {
			log.Fatalf("%s: %v", name, err)
		}
		fmt.Fprintf(out, "%s\n\n", data)
	}
}

// embeddedText serves an embedded plain-text file such as the license.
func embeddedText(fsys fs.FS, name string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		data, err := fs.ReadFile(fsys, name)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		if r.Method == http.MethodHead {
			return
		}
		_, _ = w.Write(data)
	}
}
