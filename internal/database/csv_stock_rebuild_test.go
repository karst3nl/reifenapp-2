// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"database/sql"
	"encoding/json"
	"testing"

	"github.com/karst3nl/reifenapp-2/internal/importcsv"
	"github.com/karst3nl/reifenapp-2/internal/models"
)

const rebuildAccessoryCSV = "DATUM,TÄTIGKEIT,NAME,KENNZEICHEN,LAGERPLATZ,AUTO,REIFENART,FELGENART,RADSCHRAUBEN,FELGENSCHLOSS,RADKAPPEN\n" +
	"01.01.2024,Neueinlagerung,CSV Zubehör,MZ-CZ 9,C2.201,Auto Z,Sommer,Alu,Kunde Müller,Beifahrerseite,Kofferraum\n"

const rebuildAccessoryDefaultOptions = `{"hubcaps":["Am Radsatz","Beutel am Radsatz","Im Fahrzeug","Beim Kunden","Kofferraum"],"bolts":["Am Radsatz","Beutel am Radsatz","Im Fahrzeug","Beim Kunden","Kofferraum"],"lock":["Am Radsatz","Beutel am Radsatz","Im Fahrzeug","Beim Kunden","Kofferraum"]}`

func rebuildAccessoryFixture(t *testing.T) (*sql.DB, context.Context, int64) {
	t.Helper()
	db := testDB(t)
	ctx := context.Background()
	importArchiveOnlyForRebuildTest(t, db, rebuildAccessoryCSV)
	result, err := RebuildCSVStock(ctx, db)
	if err != nil || result.Stock != 1 {
		t.Fatalf("initial rebuild: %+v %v", result, err)
	}
	var claimID int64
	if err = db.QueryRow("SELECT claim_id FROM history_events WHERE name='CSV Zubehör'").Scan(&claimID); err != nil || claimID == 0 {
		t.Fatalf("claim link: %d %v", claimID, err)
	}
	return db, ctx, claimID
}

func expectedRebuildAccessories(t *testing.T) string {
	t.Helper()
	doc, err := importcsv.Parse([]byte(rebuildAccessoryCSV))
	if err != nil || len(doc.Rows) != 1 {
		t.Fatalf("parse fixture: %v", err)
	}
	raw, err := json.Marshal(doc.Rows[0].Details.Accessories)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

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
	if err = ReleaseStorage(ctx, db, "C1", 2, claim, ""); err != nil {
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

func TestCSVStockRebuildRepairsAccessories(t *testing.T) {
	db, ctx, claimID := rebuildAccessoryFixture(t)
	expected := expectedRebuildAccessories(t)
	var before string
	if err := db.QueryRow("SELECT payload FROM history_events WHERE name='CSV Zubehör'").Scan(&before); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("UPDATE storage_details SET accessories='{}' WHERE claim_id=?", claimID); err != nil {
		t.Fatal(err)
	}
	// Simulate an old import that never appended its custom accessory location.
	if _, err := db.Exec("UPDATE accessory_options SET locations=?,revision=revision+1 WHERE id=1", rebuildAccessoryDefaultOptions); err != nil {
		t.Fatal(err)
	}
	var revisionBefore int
	var locationsBefore string
	if err := db.QueryRow("SELECT revision,locations FROM accessory_options WHERE id=1").Scan(&revisionBefore, &locationsBefore); err != nil {
		t.Fatal(err)
	}

	preview, err := PreviewCSVStockRebuild(ctx, db)
	if err != nil || preview.Stock != 0 || preview.Reservations != 0 || preview.AlreadyLinked != 1 || preview.AccessoriesUpdated != 1 {
		t.Fatalf("accessory preview: %+v %v", preview, err)
	}
	result, err := RebuildCSVStock(ctx, db)
	if err != nil || result.Stock != 0 || result.Reservations != 0 || result.AccessoriesUpdated != 1 {
		t.Fatalf("accessory rebuild: %+v %v", result, err)
	}
	var stored, after string
	if err = db.QueryRow("SELECT accessories FROM storage_details WHERE claim_id=?", claimID).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if stored != expected {
		t.Fatalf("accessories not repaired: %s want %s", stored, expected)
	}
	if err = db.QueryRow("SELECT payload FROM history_events WHERE name='CSV Zubehör'").Scan(&after); err != nil {
		t.Fatal(err)
	}
	if after != before {
		t.Fatal("accessory repair changed the immutable history payload")
	}
	var revisionAfter int
	var locationsAfter string
	if err = db.QueryRow("SELECT revision,locations FROM accessory_options WHERE id=1").Scan(&revisionAfter, &locationsAfter); err != nil {
		t.Fatal(err)
	}
	var options struct {
		Bolts []string `json:"bolts"`
	}
	if err = json.Unmarshal([]byte(locationsAfter), &options); err != nil {
		t.Fatal(err)
	}
	if revisionAfter <= revisionBefore || len(options.Bolts) == 0 || options.Bolts[0] != "Am Radsatz" {
		t.Fatalf("accessory locations not appended append-only: revision %d -> %d, %v", revisionBefore, revisionAfter, options.Bolts)
	}
	found := 0
	for _, location := range options.Bolts {
		if location == "Kunde Müller" {
			found++
		}
	}
	if found != 1 {
		t.Fatalf("custom accessory location missing or duplicated: %v", options.Bolts)
	}

	second, err := PreviewCSVStockRebuild(ctx, db)
	if err != nil || second.AccessoriesUpdated != 0 || second.AlreadyLinked != 1 {
		t.Fatalf("second accessory preview is not idempotent: %+v %v", second, err)
	}
	secondRun, err := RebuildCSVStock(ctx, db)
	if err != nil || secondRun.AccessoriesUpdated != 0 {
		t.Fatalf("second accessory rebuild is not idempotent: %+v %v", secondRun, err)
	}
}

func TestCSVStockRebuildAddsMissingAccessoryLocations(t *testing.T) {
	db, ctx, claimID := rebuildAccessoryFixture(t)
	expected := expectedRebuildAccessories(t)
	var accessoriesBefore, payloadBefore string
	if err := db.QueryRow("SELECT accessories FROM storage_details WHERE claim_id=?", claimID).Scan(&accessoriesBefore); err != nil {
		t.Fatal(err)
	}
	if accessoriesBefore != expected {
		t.Fatalf("fixture accessories not correct: %s want %s", accessoriesBefore, expected)
	}
	if err := db.QueryRow("SELECT payload FROM history_events WHERE name='CSV Zubehör'").Scan(&payloadBefore); err != nil {
		t.Fatal(err)
	}
	// Simulate an older install whose dropdown lists were never extended.
	if _, err := db.Exec("UPDATE accessory_options SET locations=?,revision=revision+1 WHERE id=1", rebuildAccessoryDefaultOptions); err != nil {
		t.Fatal(err)
	}

	preview, err := PreviewCSVStockRebuild(ctx, db)
	if err != nil || preview.AccessoriesUpdated != 1 || preview.AlreadyLinked != 1 {
		t.Fatalf("location preview: %+v %v", preview, err)
	}
	result, err := RebuildCSVStock(ctx, db)
	if err != nil || result.AccessoriesUpdated != 1 {
		t.Fatalf("location rebuild: %+v %v", result, err)
	}
	var accessoriesAfter, payloadAfter, locationsAfter string
	if err = db.QueryRow("SELECT accessories FROM storage_details WHERE claim_id=?", claimID).Scan(&accessoriesAfter); err != nil {
		t.Fatal(err)
	}
	if err = db.QueryRow("SELECT payload FROM history_events WHERE name='CSV Zubehör'").Scan(&payloadAfter); err != nil {
		t.Fatal(err)
	}
	if accessoriesAfter != accessoriesBefore || payloadAfter != payloadBefore {
		t.Fatal("adding accessory locations changed storage details or history")
	}
	if err = db.QueryRow("SELECT locations FROM accessory_options WHERE id=1").Scan(&locationsAfter); err != nil {
		t.Fatal(err)
	}
	var options struct {
		Hubcaps []string `json:"hubcaps"`
		Bolts   []string `json:"bolts"`
		Lock    []string `json:"lock"`
	}
	if err = json.Unmarshal([]byte(locationsAfter), &options); err != nil {
		t.Fatal(err)
	}
	if len(options.Bolts) == 0 || options.Bolts[0] != "Am Radsatz" {
		t.Fatalf("existing option order not preserved: %v", options.Bolts)
	}
	for name, values := range map[string][]string{"hubcaps": options.Hubcaps, "bolts": options.Bolts, "lock": options.Lock} {
		count := 0
		for _, value := range values {
			if value == "Beifahrerseite" || value == "Kunde Müller" {
				count++
			}
		}
		if name == "lock" && count != 1 {
			t.Fatalf("lock locations not appended exactly once: %v", values)
		}
		if name == "bolts" && count != 1 {
			t.Fatalf("bolt locations not appended exactly once: %v", values)
		}
	}

	second, err := PreviewCSVStockRebuild(ctx, db)
	if err != nil || second.AccessoriesUpdated != 0 {
		t.Fatalf("second location preview is not idempotent: %+v %v", second, err)
	}
	secondRun, err := RebuildCSVStock(ctx, db)
	if err != nil || secondRun.AccessoriesUpdated != 0 {
		t.Fatalf("second location rebuild is not idempotent: %+v %v", secondRun, err)
	}
}

func TestCSVStockRebuildKeepsAccessoriesAfterAdminCorrection(t *testing.T) {
	db, ctx, claimID := rebuildAccessoryFixture(t)
	if _, err := db.Exec("UPDATE storage_details SET accessories='{}' WHERE claim_id=?", claimID); err != nil {
		t.Fatal(err)
	}
	if err := EnsureAdminAccount(ctx, db); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO admin_stock_corrections(claim_id,admin_account_id,corrected_at,summary,before_json,after_json)
	 VALUES(?,1,'2024-06-01T00:00:00Z','Fiktive Korrektur','{}','{}')`, claimID); err != nil {
		t.Fatal(err)
	}
	preview, err := PreviewCSVStockRebuild(ctx, db)
	if err != nil || preview.AccessoriesUpdated != 0 || preview.AlreadyLinked != 1 {
		t.Fatalf("admin correction preview: %+v %v", preview, err)
	}
	result, err := RebuildCSVStock(ctx, db)
	if err != nil || result.AccessoriesUpdated != 0 {
		t.Fatalf("admin correction rebuild: %+v %v", result, err)
	}
	var stored string
	if err = db.QueryRow("SELECT accessories FROM storage_details WHERE claim_id=?", claimID).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if stored != "{}" {
		t.Fatalf("admin-corrected accessories overwritten: %s", stored)
	}
}

func TestCSVStockRebuildKeepsAccessoriesWithNewerRecordedOperation(t *testing.T) {
	db, ctx, claimID := rebuildAccessoryFixture(t)
	if _, err := db.Exec("UPDATE storage_details SET accessories='{}' WHERE claim_id=?", claimID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO history_events(claim_id,operation,occurred_at,place,name,plate,car,payload,source)
	 VALUES(?,'storage','2024-06-01T00:00:00Z','C2.201','Neuere App','','','{}','recorded')`, claimID); err != nil {
		t.Fatal(err)
	}
	preview, err := PreviewCSVStockRebuild(ctx, db)
	if err != nil || preview.AccessoriesUpdated != 0 || preview.Superseded == 0 {
		t.Fatalf("newer operation preview: %+v %v", preview, err)
	}
	result, err := RebuildCSVStock(ctx, db)
	if err != nil || result.AccessoriesUpdated != 0 {
		t.Fatalf("newer operation rebuild: %+v %v", result, err)
	}
	var stored string
	if err = db.QueryRow("SELECT accessories FROM storage_details WHERE claim_id=?", claimID).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if stored != "{}" {
		t.Fatalf("accessories changed despite newer recorded operation: %s", stored)
	}
}
