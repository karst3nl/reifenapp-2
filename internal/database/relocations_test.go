package database

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/karst3nl/reifenapp-2/migrations"
)

func TestHistoricalRelocationStaysReadable(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	claimID, err := CreateStorage(ctx, db, storageExample())
	if err != nil {
		t.Fatal(err)
	}
	// Legacy relocations exist only as immutable history rows after the admin
	// workflow was removed. They must remain visible in search and history.
	if _, err = db.Exec(`INSERT INTO history_events(claim_id,operation,occurred_at,place,name,plate,car,payload,source)
		VALUES(?,'relocation','2026-01-01T00:00:00Z','C1.3','Fiktiv Neueinlagerung','MZ-NE 987','VW Golf',
		'{"relocation":{"from_place":"C1.2","to_place":"C1.3"}}','recorded')`, claimID); err != nil {
		t.Fatal(err)
	}

	history, err := BrowseHistory(ctx, db, HistoryFilter{Operation: "relocation", Page: 1, PageSize: 20})
	if err != nil || history.Total != 1 || history.Operations["relocation"] != 1 {
		t.Fatalf("history=%+v err=%v", history, err)
	}
	page, err := SearchPage(ctx, db, "C1.3", "")
	if err != nil || len(page.Items) != 1 {
		t.Fatalf("search=%+v err=%v", page, err)
	}
	item := page.Items[0]
	if item.Operation != "relocation" || item.Place != "C1.3" || item.Details.Relocation == nil ||
		item.Details.Relocation.FromPlace != "C1.2" || item.Details.Relocation.ToPlace != "C1.3" {
		t.Fatalf("relocation event=%+v", item)
	}

	var place string
	if err = db.QueryRow("SELECT place_id FROM storage_claims WHERE id=?", claimID).Scan(&place); err != nil || place != "C1.2" {
		t.Fatalf("historical event changed live stock: %q %v", place, err)
	}
}

func TestRelocationMigrationPreservesCSVArchive(t *testing.T) {
	path := filepath.Join(t.TempDir(), "schema15.sqlite")
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec("CREATE TABLE schema_migrations(version INTEGER PRIMARY KEY)"); err != nil {
		t.Fatal(err)
	}
	files := []string{"001_initial.sql", "002_storage_details.sql", "003_storage_operation.sql", "004_storage_releases.sql", "005_history_events.sql", "006_pdf_layouts.sql", "007_admin_account.sql", "008_storage_areas.sql", "009_csv_history.sql", "010_inactivity.sql", "011_label_printing.sql", "012_accessory_options.sql", "013_vehicle_brands.sql", "014_history_order_index.sql", "015_software_update_settings.sql"}
	for i, name := range files {
		script, readErr := migrations.Files.ReadFile(name)
		if readErr != nil {
			t.Fatal(readErr)
		}
		if _, err = db.Exec(string(script)); err != nil {
			t.Fatalf("migration %s: %v", name, err)
		}
		if _, err = db.Exec("INSERT INTO schema_migrations VALUES(?)", i+1); err != nil {
			t.Fatal(err)
		}
	}
	if _, err = db.Exec(`INSERT INTO csv_import_batches
		(id,file_sha256,filename,imported_at,encoding,delimiter,headers,row_count,imported_count,duplicate_count,warning_count,raw_csv)
		VALUES(1,'fictional-hash','fiktiv.csv','2026-01-01T00:00:00Z','UTF-8',',','[]',1,1,0,0,'line')`); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(`INSERT INTO history_events(claim_id,operation,occurred_at,place,name,plate,car,payload,source,import_key)
		VALUES(NULL,'imported','2026-01-01T00:00:00Z','C1.1','Fiktiv','MZ-FT 123','Testwagen','{}','csv','fictional-key')`); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(`INSERT INTO csv_import_rows(batch_id,event_id,line_number,original_values,warnings)
		VALUES(1,1,1,'{}','[]')`); err != nil {
		t.Fatal(err)
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}

	db, err = OpenWithMigration(path, true)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var preserved int
	if err = db.QueryRow(`SELECT count(*) FROM csv_import_rows r
		JOIN history_events h ON h.id=r.event_id
		WHERE h.operation='imported' AND h.import_key='fictional-key'`).Scan(&preserved); err != nil || preserved != 1 {
		t.Fatalf("preserved CSV rows=%d err=%v", preserved, err)
	}
	rows, err := db.Query("PRAGMA foreign_key_check")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	if rows.Next() {
		t.Fatal("foreign-key violation after relocation migration")
	}
}
