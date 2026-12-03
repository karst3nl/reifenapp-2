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

//go:embed web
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
	upgrade := flag.Bool("migrate", false, "Upgrade existing database after automatic backup (stop other servers first)")
	install := flag.Bool("install", false, "Install this ARM64 binary as a Raspberry Pi systemd service")
	applyUpdate := flag.Bool("apply-update", false, "Apply a verified GitHub release (system updater service only)")
	backupExport := flag.Bool("backup-export", false, "Create a full update backup as the service user")
	updateRepository := flag.Bool("update-repository", false, "Print the configured GitHub release repository")
	headerPath := flag.String("receipt-config", "local/receipt-header.json", "Optional local workshop header JSON")
	flag.Parse()
	dbPath := "data/reifenapp.sqlite"
	if *dev {
		dbPath = "data/development.sqlite"
	}
	if *showVersion {
		fmt.Println(version)
		return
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
		backupPath := "update/backup.zip"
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
	if *install {
		if err := updater.Install(deployFiles, version); err != nil {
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
	web, _ := fs.Sub(assets, "web")
	mux := http.NewServeMux()
	admin, adminErr := handlers.NewAdmin(db, header)
	if adminErr != nil {
		log.Fatal(adminErr)
	}
	updateSettings, err := database.ReadSoftwareUpdateSettings(context.Background(), db)
	if err != nil {
		log.Fatal(err)
	}
	admin.SetSoftwareUpdater(updater.NewManager(version, updateSettings.Repository, updater.DefaultUpdateDir))
	stopPrinter, err := admin.StartLabelPrinter(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	defer stopPrinter()
	admin.Register(mux)
	mux.HandleFunc("GET /api/health", handlers.Health(db, version))
	mux.HandleFunc("GET /api/label-jobs/{id}", handlers.LabelJobStatus(db))
	mux.HandleFunc("GET /api/search", handlers.Search(db))
	mux.HandleFunc("GET /api/history", handlers.History(db))
	mux.HandleFunc("GET /api/warnings", handlers.TreadWarnings(db))
	mux.HandleFunc("GET /api/capacity", handlers.Capacity(db))
	mux.HandleFunc("GET /api/season", handlers.SeasonProgress(db))
	mux.HandleFunc("GET /api/inactivity", handlers.Inactivity(db))
	mux.HandleFunc("GET /api/receipts/{claim}/{operation}", handlers.Receipts(db, header))
	mux.HandleFunc("GET /api/customers", handlers.Customers(db))
	mux.HandleFunc("POST /api/storage", handlers.Storage(db))
	mux.HandleFunc("POST /api/releases/check", handlers.CheckRelease(db))
	mux.HandleFunc("POST /api/releases", handlers.Releases(db))
	mux.HandleFunc("POST /api/wheel-changes", handlers.WheelChanges(db))
	mux.HandleFunc("POST /api/reservations", handlers.Reservations(db))
	mux.HandleFunc("POST /api/storage/check", handlers.CheckStorage(db))
	mux.HandleFunc("GET /api/storage/options", handlers.StorageOptions(db))
	mux.Handle("GET /", http.FileServer(http.FS(web)))
	server := &http.Server{Addr: *addr, Handler: maintenanceMiddleware(mux, filepath.Join("update", "maintenance")), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second}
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
					_, _ = io.WriteString(w, `{"error":"Softwareupdate läuft. Bitte nach dem Neustart erneut versuchen."}`)
					return
				}
			}
		}
		next.ServeHTTP(w, r)
	})
}
