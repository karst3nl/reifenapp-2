// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/karst3nl/reifenapp-2/migrations"
)

// TestV012MigrationFromSchema28 verifies the 028 -> 030 upgrade creates the
// achievement reset and reservation cancellation tables without touching
// existing employee data.
func TestV012MigrationFromSchema28(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "schema28.sqlite")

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
		"013_vehicle_brands.sql", "014_history_order_index.sql", "015_software_update_settings.sql",
		"016_storage_relocations.sql", "017_history_index.sql", "018_csv_live_stock.sql",
		"019_admin_stock_corrections.sql", "020_employees.sql", "021_note_warnings.sql",
		"022_csv_accessory_search.sql", "023_admin_stock_deletions.sql",
		"024_admin_restore_and_employee_colors.sql", "025_overlay_settings.sql",
		"026_employee_adjustment.sql", "027_start_page_settings.sql",
		"028_employee_achievements.sql",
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
			t.Fatal(name, err)
		}
	}
	if _, err = old.Exec(`INSERT INTO employees(name,name_key,color,adjustment,active,revision,created_at,updated_at)
 VALUES('Migration Fiktiv','migration fiktiv','#123456',7,1,1,'2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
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
	for _, table := range []string{"employee_achievement_resets", "reservation_cancellations"} {
		var count int
		if err = db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Fatalf("%s missing after migration", table)
		}
	}
	var name string
	var adjustment int
	if err = db.QueryRow("SELECT name,adjustment FROM employees WHERE name='Migration Fiktiv'").Scan(&name, &adjustment); err != nil {
		t.Fatal(err)
	}
	if name != "Migration Fiktiv" || adjustment != 7 {
		t.Fatalf("employee changed during migration: %q %d", name, adjustment)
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
	_ = ctx
}
