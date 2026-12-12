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

// TestOverlayMigrationFromSchema24 is an independent QA check for the
// 024 -> 025 upgrade: schema bump, overlay defaults and backup file.
func TestOverlayMigrationFromSchema24(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "schema24.sqlite")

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
		"024_admin_restore_and_employee_colors.sql",
	}
	for i, name := range files {
		script, err := migrations.Files.ReadFile(name)
		if err != nil {
			t.Fatal(name, err)
		}
		if _, err = old.Exec(string(script)); err != nil {
			t.Fatal(name, err)
		}
		if _, err = old.Exec("INSERT INTO schema_migrations VALUES(?)", i+1); err != nil {
			t.Fatal(name, err)
		}
	}
	if err = SeedDevelopment(old); err != nil {
		t.Fatal(err)
	}
	if err = EnsureAdminAccount(ctx, old); err != nil {
		t.Fatal(err)
	}
	var before int
	if err = old.QueryRow("SELECT COUNT(*) FROM storage_places").Scan(&before); err != nil {
		t.Fatal(err)
	}
	if err = old.Close(); err != nil {
		t.Fatal(err)
	}

	if db, err := Open(path); err == nil {
		db.Close()
		t.Fatal("Open without upgrade flag must refuse schema 24")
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

	settings, err := ReadOverlaySettings(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	want := DefaultOverlaySettings()
	if settings != want {
		t.Fatalf("overlay defaults = %+v, want %+v", settings, want)
	}

	var after int
	if err = db.QueryRow("SELECT COUNT(*) FROM storage_places").Scan(&after); err != nil {
		t.Fatal(err)
	}
	if after != before {
		t.Fatalf("storage_places changed during migration: %d -> %d", before, after)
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

	backups, err := filepath.Glob(path + ".backup-*")
	if err != nil {
		t.Fatal(err)
	}
	if len(backups) != 1 {
		t.Fatalf("backup files = %v, want exactly one", backups)
	}
	backup, err := sql.Open("sqlite3", backups[0])
	if err != nil {
		t.Fatal(err)
	}
	defer backup.Close()
	var backupVersion int
	if err = backup.QueryRow("SELECT COALESCE(MAX(version),0) FROM schema_migrations").Scan(&backupVersion); err != nil {
		t.Fatal(err)
	}
	if backupVersion != 24 {
		t.Fatalf("backup schema version = %d, want 24", backupVersion)
	}
	var overlayTables int
	if err = backup.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='overlay_settings'").Scan(&overlayTables); err != nil {
		t.Fatal(err)
	}
	if overlayTables != 0 {
		t.Fatal("backup unexpectedly contains overlay_settings")
	}
}
