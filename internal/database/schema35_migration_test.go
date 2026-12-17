// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"database/sql"
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/karst3nl/reifenapp-2/internal/models"
	"github.com/karst3nl/reifenapp-2/migrations"
)

// TestSchema35MigrationFromSchema30 upgrades a database created with schema 30.
// Five new migrations follow (notes/rimless, season/employee, document
// printing, start-page without admin, JSON repair), so this guards the whole
// 30 -> 35 path against losing old claims, notes, employee data or the saved
// start layout.
func TestSchema35MigrationFromSchema30(t *testing.T) {
	path := filepath.Join(t.TempDir(), "schema30.sqlite")

	old, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = old.Exec("CREATE TABLE schema_migrations(version INTEGER PRIMARY KEY)"); err != nil {
		t.Fatal(err)
	}
	files := []string{
		"001_initial.sql", "002_storage_details.sql", "003_storage_operation.sql",
		"004_storage_releases.sql", "005_history_events.sql", "006_pdf_layouts.sql",
		"007_admin_account.sql", "008_storage_areas.sql", "009_csv_history.sql",
		"010_inactivity.sql", "011_label_printing.sql", "012_accessory_options.sql",
		"013_vehicle_brands.sql", "014_history_order_index.sql",
		"015_software_update_settings.sql", "016_storage_relocations.sql",
		"017_history_index.sql", "018_csv_live_stock.sql", "019_admin_stock_corrections.sql",
		"020_employees.sql", "021_note_warnings.sql", "022_csv_accessory_search.sql",
		"023_admin_stock_deletions.sql", "024_admin_restore_and_employee_colors.sql",
		"025_overlay_settings.sql", "026_employee_adjustment.sql",
		"027_start_page_settings.sql", "028_employee_achievements.sql",
		"029_employee_achievement_resets.sql", "030_reservation_cancellations.sql",
	}
	for i, name := range files {
		script, readErr := migrations.Files.ReadFile(name)
		if readErr != nil {
			t.Fatal(name, readErr)
		}
		if _, err = old.Exec(string(script)); err != nil {
			t.Fatal(name, err)
		}
		if _, err = old.Exec("INSERT INTO schema_migrations VALUES(?)", i+1); err != nil {
			t.Fatal(err)
		}
	}
	// Representative workshop data from a schema-30 installation.
	for _, statement := range []string{
		`INSERT INTO customers(id,name) VALUES(1,'Altkunde')`,
		`INSERT INTO vehicles(id,customer_id,plate,car) VALUES(1,1,'M-AB 123','VW Golf')`,
		`INSERT INTO tire_sets(id,vehicle_id) VALUES(1,1)`,
		`INSERT INTO storage_claims(id,place_id,tire_set_id,kind,status,updated_at)
		 VALUES(1,'C1.1',1,'occupancy','active','2026-01-05T10:00:00Z')`,
		`INSERT INTO storage_details(claim_id,tire_type,rim_type,front_size,rear_size,front_depth,rear_depth,accessories,mechanic,notes,operation)
		 VALUES(1,'Winter','Aluminium','{"width":"205"}','{"width":"205"}','4.0','4.5','{}','Alt-Monteur','Bestehende Notiz','storage')`,
		`INSERT INTO storage_claims(id,place_id,tire_set_id,kind,status,updated_at)
		 VALUES(2,'C1.2',NULL,'reservation','active','2026-01-06T10:00:00Z')`,
		`INSERT INTO storage_releases(id,claim_id,released_at) VALUES(1,1,'2026-01-07T10:00:00Z')`,
		`INSERT INTO employees(name,name_key,color,adjustment,active,revision,created_at,updated_at)
		 VALUES('Alt Monteur','alt monteur','#123456',7,1,1,'2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`,
	} {
		if _, err = old.Exec(statement); err != nil {
			t.Fatal(statement, err)
		}
	}
	if err = old.Close(); err != nil {
		t.Fatal(err)
	}

	db, err := OpenWithMigration(path, true)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	var version int
	if err = db.QueryRow("SELECT COALESCE(MAX(version),0) FROM schema_migrations").Scan(&version); err != nil {
		t.Fatal(err)
	}
	if version != currentSchema {
		t.Fatalf("schema version = %d, want %d", version, currentSchema)
	}

	// Old details survive, new optional columns default safely.
	var mechanic, notes string
	var withoutRims int
	if err = db.QueryRow(`SELECT mechanic,notes,without_rims FROM storage_details WHERE claim_id=1`).Scan(&mechanic, &notes, &withoutRims); err != nil {
		t.Fatal(err)
	}
	if mechanic != "Alt-Monteur" || notes != "Bestehende Notiz" || withoutRims != 0 {
		t.Fatalf("storage details changed during migration: %q %q %d", mechanic, notes, withoutRims)
	}
	var claimNotes, releaseNotes, deletedAt string
	if err = db.QueryRow(`SELECT notes FROM storage_claims WHERE id=1`).Scan(&claimNotes); err != nil {
		t.Fatal(err)
	}
	if err = db.QueryRow(`SELECT notes FROM storage_releases WHERE claim_id=1`).Scan(&releaseNotes); err != nil {
		t.Fatal(err)
	}
	if err = db.QueryRow(`SELECT deleted_at FROM employees WHERE name='Alt Monteur'`).Scan(&deletedAt); err != nil {
		t.Fatal(err)
	}
	if claimNotes != "" || releaseNotes != "" || deletedAt != "" {
		t.Fatalf("unexpected defaults: claim=%q release=%q deleted=%q", claimNotes, releaseNotes, deletedAt)
	}

	// The rebuilt history view must expose the new fields for old rows.
	var payload string
	if err = db.QueryRow(`SELECT payload FROM claim_history_snapshot WHERE claim_id=1`).Scan(&payload); err != nil {
		t.Fatal(err)
	}
	var details models.SearchDetails
	if err = json.Unmarshal([]byte(payload), &details); err != nil {
		t.Fatal(err)
	}
	if details.Notes != "Bestehende Notiz" || details.WithoutRims || details.ReleaseNotes != "" {
		t.Fatalf("history snapshot unexpected: %+v", details)
	}

	// season_settings and document printing tables arrive with valid defaults.
	var custom int
	if err = db.QueryRow(`SELECT custom FROM season_settings WHERE id=1`).Scan(&custom); err != nil {
		t.Fatal(err)
	}
	if custom != 0 {
		t.Fatalf("season custom = %d, want 0", custom)
	}
	var revision int
	if err = db.QueryRow(`SELECT revision FROM document_printer_settings WHERE id=1`).Scan(&revision); err != nil {
		t.Fatal(err)
	}
	if revision < 1 {
		t.Fatalf("document printer revision = %d", revision)
	}

	// Migration 034 removes the built-in admin button but keeps the others.
	var layout string
	if err = db.QueryRow(`SELECT layout FROM start_page_settings WHERE id=1`).Scan(&layout); err != nil {
		t.Fatal(err)
	}
	var parsed StartPageLayout
	if err = json.Unmarshal([]byte(layout), &parsed); err != nil {
		t.Fatal(err)
	}
	hasAdmin, hasWheel := false, false
	for _, button := range parsed.Buttons {
		if button.Kind == "builtin" && button.Action == "admin" {
			hasAdmin = true
		}
		if button.Kind == "builtin" && button.Action == "wheel_change" {
			hasWheel = true
		}
	}
	if hasAdmin || !hasWheel {
		t.Fatalf("start page layout after migration: admin=%t wheel=%t", hasAdmin, hasWheel)
	}
	var startRevision int
	if err = db.QueryRow(`SELECT revision FROM start_page_settings WHERE id=1`).Scan(&startRevision); err != nil {
		t.Fatal(err)
	}
	if startRevision != 3 {
		t.Fatalf("start page revision = %d, want 3", startRevision)
	}

	rows, err := db.Query("PRAGMA foreign_key_check")
	if err != nil {
		t.Fatal(err)
	}
	if rows.Next() {
		rows.Close()
		t.Fatal("foreign key violation after migration")
	}
	rows.Close()

	// The whole database stays usable through the normal query helpers.
	settings, err := LoadSeasonSettings(context.Background(), db)
	if err != nil {
		t.Fatal(err)
	}
	if settings.Custom {
		t.Fatal("season settings unexpectedly custom after migration")
	}
}

func TestMigration035RepairsStringifiedStartPageButtons(t *testing.T) {
	path := filepath.Join(t.TempDir(), "schema34-json.sqlite")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	// Reproduce the layout written by the old migration 034 on newer SQLite:
	// the buttons array was stored as a JSON string instead of an array.
	var buttons string
	if err = db.QueryRow(`SELECT json_extract(layout,'$.buttons') FROM start_page_settings WHERE id=1`).Scan(&buttons); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(`UPDATE start_page_settings SET layout=json_object('buttons',?) WHERE id=1`, buttons); err != nil {
		t.Fatal(err)
	}
	var kind string
	if err = db.QueryRow(`SELECT json_type(layout,'$.buttons') FROM start_page_settings WHERE id=1`).Scan(&kind); err != nil || kind != "text" {
		t.Fatalf("fixture type = %q, %v", kind, err)
	}
	if _, err = db.Exec(`DROP TABLE tire_run_scores; DELETE FROM schema_migrations WHERE version>=35`); err != nil {
		t.Fatal(err)
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := OpenWithMigration(path, true)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	settings, err := ReadStartPageSettings(context.Background(), reopened)
	if err != nil {
		t.Fatal(err)
	}
	if len(settings.Buttons) != 6 || settings.Buttons[0].Action != "wheel_change" {
		t.Fatalf("repaired buttons = %+v", settings.Buttons)
	}
	var version int
	if err = reopened.QueryRow(`SELECT MAX(version) FROM schema_migrations`).Scan(&version); err != nil || version != currentSchema {
		t.Fatalf("schema version = %d, %v", version, err)
	}
}
