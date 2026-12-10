package database

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/karst3nl/reifenapp-2/internal/models"
	"github.com/karst3nl/reifenapp-2/migrations"
	sqlite3 "github.com/mattn/go-sqlite3"
)

const currentSchema = 34

const openConnections = 4

const sqliteDriverName = "reifenapp-sqlite3"

func init() {
	sql.Register(sqliteDriverName, &sqlite3.SQLiteDriver{ConnectHook: func(conn *sqlite3.SQLiteConn) error {
		// mattn/go-sqlite3 has no DSN switch for these two PRAGMAs.
		_, _ = conn.Exec("PRAGMA temp_store=MEMORY; PRAGMA mmap_size=67108864;", nil)
		return nil
	}})
}

// Open opens the current schema without upgrading an existing database.
func Open(path string) (*sql.DB, error) { return OpenWithMigration(path, false) }

// OpenWithMigration requires explicit authorization for upgrades and creates
// a consistent SQLite backup before changing an existing schema.
func OpenWithMigration(path string, upgrade bool) (*sql.DB, error) {
	_, err := os.Stat(path)
	fresh := os.IsNotExist(err)
	if err != nil && !fresh {
		return nil, err
	}
	if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return nil, err
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	u := url.URL{Scheme: "file", Path: absolute}
	db, err := sql.Open(sqliteDriverName, u.String()+"?_foreign_keys=on&_journal_mode=WAL&_busy_timeout=5000&_txlock=immediate&_synchronous=NORMAL&_cache_size=-32768")
	if err != nil {
		return nil, err
	}
	// Migration changes connection-local PRAGMAs, so keep one connection until
	// the schema is current. Reads can then use the pool in parallel.
	db.SetMaxOpenConns(1)
	fail := func(err error) (*sql.DB, error) { db.Close(); return nil, err }
	if err = db.Ping(); err != nil {
		return fail(err)
	}
	version := 0
	if !fresh {
		if err = db.QueryRow("SELECT COALESCE(MAX(version),0) FROM schema_migrations").Scan(&version); err != nil {
			return fail(err)
		}
		if version < 1 || version > currentSchema {
			return fail(fmt.Errorf("unbekannte Schemaversion %d", version))
		}
		if version < currentSchema {
			if !upgrade {
				return fail(fmt.Errorf("Schemaversion %d: Server stoppen, dann mit -migrate starten; vorher wird automatisch ein Backup erzeugt", version))
			}
			var integrity string
			if err = db.QueryRow("PRAGMA integrity_check").Scan(&integrity); err != nil {
				return fail(err)
			}
			if integrity != "ok" {
				return fail(fmt.Errorf("Integritätsprüfung fehlgeschlagen; kein Upgrade"))
			}
			backup := absolute + ".backup-" + time.Now().UTC().Format("20060102T150405.000000000Z")
			if _, err = db.Exec("VACUUM INTO ?", backup); err != nil {
				return fail(fmt.Errorf("Backup fehlgeschlagen: %w", err))
			}
			if err = os.Chmod(backup, 0600); err != nil {
				return fail(err)
			}
		}
	}
	upgraded := version < currentSchema
	if err = migrate(db, version); err != nil {
		return fail(err)
	}
	if upgraded {
		if err = backfillHistoryIndexTimes(context.Background(), db); err != nil {
			return fail(err)
		}
	}
	db.SetMaxOpenConns(openConnections)
	// Let SQLite refresh planner statistics when they have become stale.
	// This is cheap on startup and after imports, and never changes user data.
	_, _ = db.Exec("PRAGMA optimize")
	return db, nil
}

func migrate(db *sql.DB, version int) error {
	if version == currentSchema {
		return nil
	}
	// SQLite requires foreign keys off outside the transaction to rebuild a parent table.
	// All references are checked before commit; enforcement is restored on every exit.
	if _, err := db.Exec("PRAGMA foreign_keys=OFF"); err != nil {
		return err
	}
	defer db.Exec("PRAGMA foreign_keys=ON")
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if version == 0 {
		if _, err = tx.Exec("CREATE TABLE schema_migrations(version INTEGER PRIMARY KEY)"); err != nil {
			return err
		}
	}
	files := []string{"001_initial.sql", "002_storage_details.sql", "003_storage_operation.sql", "004_storage_releases.sql", "005_history_events.sql", "006_pdf_layouts.sql", "007_admin_account.sql", "008_storage_areas.sql", "009_csv_history.sql", "010_inactivity.sql", "011_label_printing.sql", "012_accessory_options.sql", "013_vehicle_brands.sql", "014_history_order_index.sql", "015_software_update_settings.sql", "016_storage_relocations.sql", "017_history_index.sql", "018_csv_live_stock.sql", "019_admin_stock_corrections.sql", "020_employees.sql", "021_note_warnings.sql", "022_csv_accessory_search.sql", "023_admin_stock_deletions.sql", "024_admin_restore_and_employee_colors.sql", "025_overlay_settings.sql", "026_employee_adjustment.sql", "027_start_page_settings.sql", "028_employee_achievements.sql", "029_employee_achievement_resets.sql", "030_reservation_cancellations.sql", "031_notes_rimless.sql", "032_season_employee.sql", "033_document_printing.sql", "034_start_page_without_admin.sql"}
	for i := version; i < len(files); i++ {
		script, err := migrations.Files.ReadFile(files[i])
		if err != nil {
			return err
		}
		if _, err = tx.Exec(string(script)); err != nil {
			return err
		}
		if _, err = tx.Exec("INSERT INTO schema_migrations VALUES(?)", i+1); err != nil {
			return err
		}
	}
	rows, err := tx.Query("PRAGMA foreign_key_check")
	if err != nil {
		return err
	}
	hasViolation := rows.Next()
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	if hasViolation {
		return fmt.Errorf("Migration verletzt Fremdschlüssel; Änderungen zurückgerollt")
	}
	return tx.Commit()
}

func normalize(s string) string {
	return strings.NewReplacer(" ", "", "-", "", "\t", "", "\n", "").Replace(strings.ToLower(s))
}

func Search(ctx context.Context, db *sql.DB, q string) ([]models.SearchResult, error) {
	q = normalize(strings.TrimSpace(q))
	if q == "" {
		return []models.SearchResult{}, nil
	}
	return historyResults(ctx, db, q, false, false)
}

func TreadWarnings(ctx context.Context, db *sql.DB, activeOnly bool) ([]models.SearchResult, error) {
	return historyResults(ctx, db, "", true, activeOnly)
}

func populateResultDocumentURLs(result *models.SearchResult, claimID int64) {
	if claimID <= 0 || result.Source == "csv" {
		return
	}
	if result.Operation != "relocation" {
		result.ReceiptURL = models.ReceiptPath(claimID, result.Operation)
	}
	if result.Operation == "storage" || result.Operation == "wheel_change" {
		result.LabelURL = models.LabelPath(claimID, result.Operation)
	}
}

func historyResults(ctx context.Context, db *sql.DB, q string, onlyWarnings, activeOnly bool) ([]models.SearchResult, error) {
	result := []models.SearchResult{}
	rows, err := db.QueryContext(ctx, `WITH latest AS (
 SELECT claim_id,MAX(id) AS id FROM history_events WHERE claim_id IS NOT NULL GROUP BY claim_id
)
 SELECT h.id,COALESCE(h.claim_id,0),h.place,h.name,h.plate,h.car,h.occurred_at,h.operation,
 CASE h.operation WHEN 'reservation' THEN 'reservation' WHEN 'release' THEN 'release' ELSE 'occupancy' END,
 COALESCE(s.status,'archived'),COALESCE((s.status='active' AND h.operation!='release' AND h.id=l.id),0),h.source,COALESCE(emp.name,''),h.payload
 FROM history_events h
 LEFT JOIN employees emp ON emp.id=h.employee_id
 LEFT JOIN storage_claims s ON s.id=h.claim_id
 LEFT JOIN latest l ON l.claim_id=h.claim_id
 JOIN history_index i ON i.event_id=h.id
 WHERE (?=0 OR (s.status='active' AND s.kind='occupancy' AND h.operation IN ('storage','wheel_change','relocation') AND h.id=l.id))
  AND (?='' OR instr(i.search_text,?))
  AND (?=0 OR i.warning_count>0 OR i.note_warning>0)
 ORDER BY i.occurred_ns DESC,h.id DESC`, activeOnly, q, q, onlyWarnings)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var r models.SearchResult
		var claimID int64
		var payload string
		if err = rows.Scan(&r.EventID, &claimID, &r.Place, &r.Name, &r.Plate, &r.Car, &r.Date, &r.Operation, &r.Kind, &r.Status, &r.Active, &r.Source, &r.Employee, &payload); err != nil {
			return nil, err
		}
		if r.Source == "csv" && !r.Active {
			r.Kind = "archive"
		}
		populateResultDocumentURLs(&r, claimID)
		if err = json.Unmarshal([]byte(payload), &r.Details); err != nil {
			return nil, err
		}
		r.TreadWarnings = r.Details.TreadWarnings()
		result = append(result, r)
	}
	return result, rows.Err()
}

// SeedDevelopment is allowed only on a newly created, separate development DB.
func SeedDevelopment(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var hasRevision int
	if err = tx.QueryRow("SELECT count(*) FROM pragma_table_info('storage_claims') WHERE name='revision'").Scan(&hasRevision); err != nil {
		return err
	}
	claimStatement := `INSERT INTO storage_claims VALUES(1,'C1.25',1,'occupancy','active','2026-11-09T14:40:00Z'),(2,'C2.215',2,'occupancy','active','2026-11-08T10:30:00Z')`
	if hasRevision > 0 {
		claimStatement = `INSERT INTO storage_claims(id,place_id,tire_set_id,kind,status,updated_at,revision) VALUES(1,'C1.25',1,'occupancy','active','2026-11-09T14:40:00Z',1),(2,'C2.215',2,'occupancy','active','2026-11-08T10:30:00Z',1)`
	}
	for _, s := range []string{
		`INSERT INTO customers VALUES(1,'Max Mustermann (fiktiv)'),(2,'Erika Beispiel (fiktiv)')`,
		`INSERT INTO vehicles(id,customer_id,plate,car) VALUES(1,1,'TEST-MM 123','VW Golf'),(2,2,'TEST-EB 456','Audi A3')`,
		`INSERT INTO tire_sets VALUES(1,1),(2,2)`,
		claimStatement,
	} {
		if _, err = tx.Exec(s); err != nil {
			return err
		}
	}
	var hasHistory int
	if err = tx.QueryRow("SELECT count(*) FROM sqlite_master WHERE type='table' AND name='history_events'").Scan(&hasHistory); err != nil {
		return err
	}
	if hasHistory > 0 {
		for _, event := range []struct {
			id    int64
			stamp string
		}{{1, "2026-11-09T14:40:00Z"}, {2, "2026-11-08T10:30:00Z"}} {
			if err = recordHistory(context.Background(), tx, event.id, "storage", event.stamp); err != nil {
				return err
			}
		}
	}

	return tx.Commit()
}
