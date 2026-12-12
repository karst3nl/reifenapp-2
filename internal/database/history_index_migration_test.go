// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"database/sql"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/karst3nl/reifenapp-2/migrations"
)

// TestHistoryIndexMigrationFromSchema16 checks the upgrade path used by the
// updater: existing events are indexed, the exact timestamp is preserved and a
// backup is written before the schema changes.
func TestHistoryIndexMigrationFromSchema16(t *testing.T) {
	path := filepath.Join(t.TempDir(), "v16.sqlite")
	old, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = old.Exec("CREATE TABLE schema_migrations(version INTEGER PRIMARY KEY)"); err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 16; i++ {
		name := []string{"", "001_initial.sql", "002_storage_details.sql", "003_storage_operation.sql",
			"004_storage_releases.sql", "005_history_events.sql", "006_pdf_layouts.sql",
			"007_admin_account.sql", "008_storage_areas.sql", "009_csv_history.sql",
			"010_inactivity.sql", "011_label_printing.sql", "012_accessory_options.sql",
			"013_vehicle_brands.sql", "014_history_order_index.sql",
			"015_software_update_settings.sql", "016_storage_relocations.sql"}[i]
		script, readErr := migrations.Files.ReadFile(name)
		if readErr != nil {
			t.Fatal(readErr)
		}
		if _, err = old.Exec(string(script)); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if _, err = old.Exec("INSERT INTO schema_migrations VALUES(?)", i); err != nil {
			t.Fatal(err)
		}
	}
	const stamp = "2026-11-01T12:00:00.123456789Z"
	if _, err = old.Exec(`INSERT INTO history_events(claim_id,operation,occurred_at,place,name,plate,car,payload,source,import_key)
		VALUES(NULL,'imported',?,'C1.1','MÜLLER','MZ-ÜB 1','Testauto',
		'{"tire_type":"Sommer","front_depth":"2,5"}','csv','migration-test')`, stamp); err != nil {
		t.Fatal(err)
	}
	if _, err = old.Exec(`INSERT INTO history_events(claim_id,operation,occurred_at,place,name,plate,car,payload,source,import_key)
		VALUES(NULL,'imported',?,'C1.2','HINWEIS','MZ-HW 2','Testauto',
		'{"notes":"Nur ein Hinweis","tire_type":"Sommer","front_depth":"6,0","rear_depth":"7,0"}','csv','migration-note')`, stamp); err != nil {
		t.Fatal(err)
	}
	if _, err = old.Exec(`INSERT INTO history_events(claim_id,operation,occurred_at,place,name,plate,car,payload,source,import_key)
		VALUES(NULL,'imported',?,'C1.3','ZUBEHÖR','MZ-ZB 3','Testauto',
		'{"tire_type":"Sommer","front_depth":"6,0","rear_depth":"7,0",
		"accessories":{"bolts":{"present":true,"location":"Kofferraum"}},
		"import":{"fields":[{"column":"RADKAPPEN","value":"noch kein Wechsel"}]}}','csv','migration-accessories')`, stamp); err != nil {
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
	if err = db.QueryRow("SELECT MAX(version) FROM schema_migrations").Scan(&version); err != nil {
		t.Fatal(err)
	}
	if version != currentSchema {
		t.Fatalf("version=%d want %d", version, currentSchema)
	}
	var text string
	var warnings, noteWarnings int
	var occurred int64
	if err = db.QueryRow(`SELECT search_text,warning_count,note_warning,occurred_ns FROM history_index
		JOIN history_events ON history_events.id=history_index.event_id
		WHERE import_key='migration-test'`).Scan(&text, &warnings, &noteWarnings, &occurred); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(text, "müller") || warnings != 1 || noteWarnings != 0 {
		t.Fatalf("index not backfilled: text=%q warnings=%d note=%d", text, warnings, noteWarnings)
	}
	var noteText string
	var noteProfile, noteFlag int
	if err = db.QueryRow(`SELECT search_text,warning_count,note_warning FROM history_index
		JOIN history_events ON history_events.id=history_index.event_id
		WHERE import_key='migration-note'`).Scan(&noteText, &noteProfile, &noteFlag); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(noteText, "nureinhinweis") || noteProfile != 0 || noteFlag != 1 {
		t.Fatalf("note not backfilled: text=%q warnings=%d note=%d", noteText, noteProfile, noteFlag)
	}
	var accessoryText string
	var accessoryWarnings, accessoryNote, accessoryOccurred int64
	if err = db.QueryRow(`SELECT search_text,warning_count,note_warning,occurred_ns FROM history_index
		JOIN history_events ON history_events.id=history_index.event_id
		WHERE import_key='migration-accessories'`).Scan(&accessoryText, &accessoryWarnings, &accessoryNote, &accessoryOccurred); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(accessoryText, "radschraubenkofferraum") || !strings.Contains(accessoryText, "radkappennochkeinwechsel") {
		t.Fatalf("accessories not backfilled: %q", accessoryText)
	}
	want, err := time.Parse(time.RFC3339Nano, stamp)
	if err != nil {
		t.Fatal(err)
	}
	if accessoryWarnings != 0 || accessoryNote != 0 || accessoryOccurred != timeToNano(want) {
		t.Fatalf("accessory backfill changed counters: warnings=%d note=%d occurred=%d", accessoryWarnings, accessoryNote, accessoryOccurred)
	}
	if occurred != timeToNano(want) {
		t.Fatalf("occurred_ns=%d want %d", occurred, timeToNano(want))
	}
	backups, err := filepath.Glob(path + ".backup-*")
	if err != nil || len(backups) != 1 {
		t.Fatalf("backups=%v err=%v", backups, err)
	}
	page, err := BrowseHistory(context.Background(), db, HistoryFilter{Query: "MÜLLER", Page: 1, PageSize: 20})
	if err != nil || page.Total != 1 || page.Items[0].EventID == 0 {
		t.Fatalf("browse after migration: %+v %v", page, err)
	}
	var tempStore, mmapSize int64
	if err = db.QueryRow("PRAGMA temp_store").Scan(&tempStore); err != nil {
		t.Fatal(err)
	}
	if err = db.QueryRow("PRAGMA mmap_size").Scan(&mmapSize); err != nil {
		t.Fatal(err)
	}
	if tempStore != 2 || mmapSize != 67108864 {
		t.Fatalf("connection pragmas temp_store=%d mmap=%d", tempStore, mmapSize)
	}
}
