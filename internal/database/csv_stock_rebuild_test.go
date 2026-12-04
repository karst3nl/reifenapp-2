package database

import (
	"context"
	"database/sql"
	"encoding/json"
	"testing"

	"github.com/karst3nl/reifenapp-2/internal/importcsv"
	"github.com/karst3nl/reifenapp-2/internal/models"
)

func importArchiveOnlyForRebuildTest(t *testing.T, db *sql.DB, raw string) {
	t.Helper()
	doc, err := importcsv.Parse([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	headers, _ := json.Marshal(doc.Headers)
	if _, err = db.Exec(`INSERT INTO csv_import_batches(file_sha256,filename,imported_at,encoding,delimiter,headers,row_count,imported_count,duplicate_count,warning_count,raw_csv)
	 VALUES(?,'alt-import.csv','2024-01-01T00:00:00Z',?,?,?,?,0,0,0,?)`, doc.Hash, doc.Encoding, doc.Delimiter, string(headers), len(doc.Rows), doc.Raw); err != nil {
		t.Fatal(err)
	}
	for _, row := range doc.Rows {
		details := row.Details
		details.Import = &models.CSVOrigin{Filename: "alt-import.csv", Line: row.Line, ImportedAt: "2024-01-01T00:00:00Z", Fields: row.Fields, Operation: csvOriginOperation(row)}
		payload, _ := json.Marshal(details)
		if _, err = db.Exec(`INSERT INTO history_events(claim_id,operation,occurred_at,place,name,plate,car,payload,source,import_key)
		 VALUES(NULL,?,?,?,?,?,?,?,'csv',?)`, row.Operation, row.Date, row.Place, row.Name, row.Plate, row.Car, string(payload), row.Fingerprint); err != nil {
			t.Fatal(err)
		}
	}
}

func TestCSVStockRebuildPreservesNewerAppOperations(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	raw := "DATUM,TÄTIGKEIT,NAME,KENNZEICHEN,LAGERPLATZ,AUTO,REIFENART,FELGENART\n" +
		"01.01.2024,Neueinlagerung,CSV Alt A,MZ-CA 1,C1.1,Auto A,Sommer,Alu\n" +
		"01.01.2024,Neueinlagerung,CSV Alt B,MZ-CB 2,C1.2,Auto B,Sommer,Stahl\n" +
		"01.01.2024,Reservierung,CSV Alt C,MZ-CC 3,C1.3\n" +
		"01.01.2024,Neueinlagerung,CSV Alt D,MZ-CD 4,C1.4,Auto D,Winter,Stahl\n" +
		"01.01.2024,Neueinlagerung,CSV Alt E,MZ-CE 5,C1.5,Auto E,Winter,Stahl\n" +
		"02.01.2024,Auslagerung,CSV Alt E,MZ-CE 5,C1.5,Auto E\n"
	importArchiveOnlyForRebuildTest(t, db, raw)

	released := storageExample()
	released.Area, released.Number = "C1", 2
	claim, err := CreateStorage(ctx, db, released)
	if err != nil {
		t.Fatal(err)
	}
	if err = ReleaseStorage(ctx, db, "C1", 2, claim); err != nil {
		t.Fatal(err)
	}
	current := storageExample()
	current.Area, current.Number = "C1", 4
	if _, err = CreateStorage(ctx, db, current); err != nil {
		t.Fatal(err)
	}

	preview, err := PreviewCSVStockRebuild(ctx, db)
	if err != nil || preview.Stock != 1 || preview.Reservations != 1 || preview.Superseded != 2 || preview.Conflicts != 0 {
		t.Fatalf("rebuild preview: %+v %v", preview, err)
	}
	var payloadBefore string
	if err = db.QueryRow("SELECT payload FROM history_events WHERE name='CSV Alt A'").Scan(&payloadBefore); err != nil {
		t.Fatal(err)
	}
	result, err := RebuildCSVStock(ctx, db)
	if err != nil || result.Stock != 1 || result.Reservations != 1 || result.Superseded != 2 || result.Backup == "" {
		t.Fatalf("rebuild: %+v %v", result, err)
	}
	var payloadAfter string
	var claimID int64
	if err = db.QueryRow("SELECT payload,claim_id FROM history_events WHERE name='CSV Alt A'").Scan(&payloadAfter, &claimID); err != nil {
		t.Fatal(err)
	}
	if payloadAfter != payloadBefore || claimID == 0 {
		t.Fatal("rebuild changed immutable payload or did not link claim")
	}
	if _, err = db.Exec("UPDATE history_events SET payload='{}'"); err == nil {
		t.Fatal("history payload update was accepted")
	}
	target, err := LookupRelease(ctx, db, "C1", 4)
	if err != nil || target.Name != current.Name {
		t.Fatalf("new app stock overwritten: %+v %v", target, err)
	}
	free, err := LookupRelease(ctx, db, "C1", 2)
	if err != nil || free.Status != "free" {
		t.Fatalf("released new app place resurrected: %+v %v", free, err)
	}
	capacity, err := StorageCapacity(ctx, db)
	if err != nil || capacity.Occupied != 2 || capacity.Reserved != 1 {
		t.Fatalf("capacity after rebuild: %+v %v", capacity, err)
	}
	second, err := PreviewCSVStockRebuild(ctx, db)
	if err != nil || second.Stock != 0 || second.Reservations != 0 || second.AlreadyLinked != 2 {
		t.Fatalf("second rebuild is not idempotent: %+v %v", second, err)
	}
}

func TestHistoryPayloadRemainsImmutable(t *testing.T) {
	db := testDB(t)
	if _, err := CreateStorage(context.Background(), db, storageExample()); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("UPDATE history_events SET payload='{}'"); err == nil {
		t.Fatal("history payload update was accepted")
	}
}
