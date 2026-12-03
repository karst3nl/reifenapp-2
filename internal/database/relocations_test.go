package database

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"

	"github.com/karst3nl/reifenapp-2/migrations"
)

func TestRelocateStoragePreservesHistoryAndActiveOccupancy(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "relocations.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	input := storageExample()
	input.FrontDepth = "3.5"
	claimID, err := CreateStorage(context.Background(), db, input)
	if err != nil {
		t.Fatal(err)
	}
	candidates, err := RelocationCandidates(context.Background(), db)
	if err != nil || len(candidates) != 1 || candidates[0].ClaimID != claimID || candidates[0].Place != "C1.2" {
		t.Fatalf("candidates=%+v err=%v", candidates, err)
	}

	if err = RelocateStorage(context.Background(), db, claimID, "C1.2", "C1", 3); err != nil {
		t.Fatal(err)
	}
	if err = RelocateStorage(context.Background(), db, claimID, "C1.2", "C1", 4); !errors.Is(err, ErrRelocationChanged) {
		t.Fatalf("stale source error=%v", err)
	}
	if err = RelocateStorage(context.Background(), db, claimID, "C1.3", "C1", 3); !errors.Is(err, ErrRelocationInput) {
		t.Fatalf("same place error=%v", err)
	}

	var activeAtTarget, activeAtSource int
	if err = db.QueryRow("SELECT count(*) FROM storage_claims WHERE place_id='C1.3' AND status='active'").Scan(&activeAtTarget); err != nil {
		t.Fatal(err)
	}
	if err = db.QueryRow("SELECT count(*) FROM storage_claims WHERE place_id='C1.2' AND status='active'").Scan(&activeAtSource); err != nil {
		t.Fatal(err)
	}
	if activeAtTarget != 1 || activeAtSource != 0 {
		t.Fatalf("active target=%d source=%d", activeAtTarget, activeAtSource)
	}

	page, err := SearchPage(context.Background(), db, "C1.2", "")
	if err != nil || len(page.Items) != 2 {
		t.Fatalf("search=%+v err=%v", page, err)
	}
	var foundRelocation, foundOriginal bool
	for _, item := range page.Items {
		switch item.Operation {
		case "relocation":
			foundRelocation = true
			if !item.Active || item.Place != "C1.3" || item.ReceiptURL != "" || item.Details.Relocation == nil ||
				item.Details.Relocation.FromPlace != "C1.2" || item.Details.Relocation.ToPlace != "C1.3" {
				t.Fatalf("relocation event=%+v", item)
			}
		case "storage":
			foundOriginal = true
			if item.Active || item.Place != "C1.2" {
				t.Fatalf("original event=%+v", item)
			}
		}
	}
	if !foundRelocation || !foundOriginal {
		t.Fatalf("missing history entries: %+v", page.Items)
	}

	count, axles, err := TreadWarningSummary(context.Background(), db)
	if err != nil || count != 1 || axles != 1 {
		t.Fatalf("warnings count=%d axles=%d err=%v", count, axles, err)
	}
	history, err := BrowseHistory(context.Background(), db, HistoryFilter{Operation: "relocation", Page: 1, PageSize: 20})
	if err != nil || history.Total != 1 || history.Operations["relocation"] != 1 {
		t.Fatalf("history=%+v err=%v", history, err)
	}
	if err = RelocateStorage(context.Background(), db, claimID, "C1.3", "C1", 5); err != nil {
		t.Fatalf("second relocation: %v", err)
	}
	history, err = BrowseHistory(context.Background(), db, HistoryFilter{Operation: "relocation", Page: 1, PageSize: 20})
	if err != nil || history.Total != 2 || history.Operations["relocation"] != 2 {
		t.Fatalf("history after second relocation=%+v err=%v", history, err)
	}
	page, err = SearchPage(context.Background(), db, "C1.3", "")
	if err != nil || len(page.Items) != 2 || !page.Items[0].Active || page.Items[0].Place != "C1.5" || page.Items[1].Active {
		t.Fatalf("repeated relocation history=%+v err=%v", page.Items, err)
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

func TestRelocationSwapsOccupiedTarget(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "relocations.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	first := storageExample()
	firstID, err := CreateStorage(context.Background(), db, first)
	if err != nil {
		t.Fatal(err)
	}
	second := storageExample()
	second.Number = 4
	second.Plate = "MZ-NE 988"
	secondID, err := CreateStorage(context.Background(), db, second)
	if err != nil {
		t.Fatal(err)
	}
	if err = RelocateStorage(context.Background(), db, firstID, "C1.2", "C1", 4); err != nil {
		t.Fatalf("swap occupied target: %v", err)
	}

	var firstPlace, secondPlace string
	if err = db.QueryRow("SELECT place_id FROM storage_claims WHERE id=?", firstID).Scan(&firstPlace); err != nil {
		t.Fatal(err)
	}
	if err = db.QueryRow("SELECT place_id FROM storage_claims WHERE id=?", secondID).Scan(&secondPlace); err != nil {
		t.Fatal(err)
	}
	if firstPlace != "C1.4" || secondPlace != "C1.2" {
		t.Fatalf("swapped places: first=%s second=%s", firstPlace, secondPlace)
	}
	var relocations int
	if err = db.QueryRow("SELECT count(*) FROM history_events WHERE operation='relocation'").Scan(&relocations); err != nil || relocations != 2 {
		t.Fatalf("relocation history count=%d err=%v", relocations, err)
	}
	for _, test := range []struct {
		claimID int64
		from    string
		to      string
	}{{firstID, "C1.2", "C1.4"}, {secondID, "C1.4", "C1.2"}} {
		var from, to string
		if err = db.QueryRow(`SELECT json_extract(payload,'$.relocation.from_place'),
			json_extract(payload,'$.relocation.to_place') FROM history_events WHERE claim_id=? AND operation='relocation'`,
			test.claimID).Scan(&from, &to); err != nil {
			t.Fatal(err)
		}
		if from != test.from || to != test.to {
			t.Fatalf("claim %d relocation=%s -> %s", test.claimID, from, to)
		}
	}
	if err = RelocateStorage(context.Background(), db, firstID, "C1.4", "C9", 1); !errors.Is(err, ErrRelocationTarget) {
		t.Fatalf("unknown target error=%v", err)
	}
}
