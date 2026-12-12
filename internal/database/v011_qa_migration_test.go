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

// TestV011QAMigrationFromSchema25 is an independent QA check for the
// 025 -> 030 upgrade: schema bump, start page defaults, achievement defaults,
// employee adjustment column, backup file and foreign keys.
func TestV011QAMigrationFromSchema25(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "schema25.sqlite")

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
		t.Fatal("Open without upgrade flag must refuse schema 25")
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

	// Start page defaults: six visible built-in buttons in the documented order.
	settings, err := ReadStartPageSettings(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if settings.Revision != 3 {
		t.Fatalf("start page revision = %d, want 3", settings.Revision)
	}
	wantActions := []string{"wheel_change", "storage", "release", "reservation", "history", "relocation"}
	if len(settings.Buttons) != len(wantActions) {
		t.Fatalf("start page buttons = %d, want %d", len(settings.Buttons), len(wantActions))
	}
	for i, action := range wantActions {
		button := settings.Buttons[i]
		if button.Kind != "builtin" || button.Action != action || !button.Visible {
			t.Fatalf("button %d = %+v, want builtin/%s visible", i, button, action)
		}
		if button.Label == "" || button.Icon == "" {
			t.Fatalf("button %d has empty label/icon: %+v", i, button)
		}
	}

	// Achievement defaults: exactly the eight seeded definitions, all active.
	achievements, err := ListAchievements(ctx, db, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(achievements) != 8 {
		t.Fatalf("achievements = %d, want 8", len(achievements))
	}
	seen := map[string]bool{}
	for _, item := range achievements {
		if !item.Active {
			t.Fatalf("seeded achievement %q is not active", item.Name)
		}
		if item.Threshold < 1 || item.Metric == "" || item.Icon == "" {
			t.Fatalf("seeded achievement incomplete: %+v", item)
		}
		key := achievementKey(item.Name)
		if seen[key] {
			t.Fatalf("duplicate seeded achievement %q", item.Name)
		}
		seen[key] = true
	}
	for _, name := range []string{"Erster Vorgang", "Rädertauscher", "Saisonprofi", "Einlagerer", "Reservierungsprofi", "Auslagerungsprofi", "Allrounder", "Lagermeister"} {
		if !seen[achievementKey(name)] {
			t.Fatalf("seeded achievement %q missing", name)
		}
	}

	// employees.adjustment exists with a zero default and no NULL rows.
	var columnType string
	var notNull int
	var defaultValue sql.NullString
	if err = db.QueryRow("SELECT type,\"notnull\",dflt_value FROM pragma_table_info('employees') WHERE name='adjustment'").Scan(&columnType, &notNull, &defaultValue); err != nil {
		t.Fatalf("employees.adjustment missing: %v", err)
	}
	if notNull != 1 {
		t.Fatalf("employees.adjustment notnull = %d, want 1", notNull)
	}
	if !defaultValue.Valid || defaultValue.String != "0" {
		t.Fatalf("employees.adjustment default = %v, want 0", defaultValue)
	}
	var nullAdjustments int
	if err = db.QueryRow("SELECT COUNT(*) FROM employees WHERE adjustment IS NULL").Scan(&nullAdjustments); err != nil {
		t.Fatal(err)
	}
	if nullAdjustments != 0 {
		t.Fatalf("employees with NULL adjustment = %d, want 0", nullAdjustments)
	}

	// No storage places lost during migration.
	var after int
	if err = db.QueryRow("SELECT COUNT(*) FROM storage_places").Scan(&after); err != nil {
		t.Fatal(err)
	}
	if after != before {
		t.Fatalf("storage_places changed during migration: %d -> %d", before, after)
	}

	// Foreign keys stay consistent.
	rows, err := db.Query("PRAGMA foreign_key_check")
	if err != nil {
		t.Fatal(err)
	}
	if rows.Next() {
		rows.Close()
		t.Fatal("foreign key violation after migration")
	}
	rows.Close()

	// Exactly one backup of the schema 25 database was written.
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
	if backupVersion != 25 {
		t.Fatalf("backup schema version = %d, want 25", backupVersion)
	}
	var newTables int
	if err = backup.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name IN ('start_page_settings','employee_achievements')").Scan(&newTables); err != nil {
		t.Fatal(err)
	}
	if newTables != 0 {
		t.Fatal("backup unexpectedly contains v0.11.0 tables")
	}
}
