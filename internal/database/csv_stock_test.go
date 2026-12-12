// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"testing"

	"github.com/karst3nl/reifenapp-2/internal/importcsv"
)

func TestCSVImportCreatesInitialStockForNewInstallation(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	raw := "DATUM,TÄTIGKEIT,NAME,KENNZEICHEN,LAGERPLATZ,AUTO,REIFENART,FELGENART\n" +
		"01.01.2024,Neueinlagerung,Fiktiv A,MZ-FA 1,C1.1,Auto A,Sommer,Alu\n" +
		"02.01.2024,Radwechsel,Fiktiv A,MZ-FA 1,C1.1,Auto A,Winter,Alu\n" +
		"01.01.2024,Neueinlagerung,Fiktiv B,MZ-FB 2,C1.2,Auto B,Sommer,Stahl\n" +
		"02.01.2024,Auslagerung,Fiktiv B,MZ-FB 2,C1.2,Auto B\n" +
		"03.01.2024,Reservierung,Fiktiv C,MZ-FC 3,C1.3\n" +
		"04.01.2024,Neueinlagerung,Fiktiv D,MZ-FD 4,C1.4,Auto D,Winter,Stahl\n" +
		",,Fiktiv D,MZ-FD 4,C1.4,Auto D,,\n" +
		"05.01.2024,Neueinlagerung,Fiktiv E,MZ-FE 5,U.1,Auto E,Winter,Stahl\n"
	doc, err := importcsv.Parse([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	preview, err := PreviewCSV(ctx, db, doc, "fiktiv-bestand.csv")
	if err != nil || preview.Stock != 2 || preview.Reservations != 1 || preview.Conflicts != 0 {
		t.Fatalf("preview stock: %+v %v", preview, err)
	}
	result, err := ImportCSV(ctx, db, doc, "fiktiv-bestand.csv")
	if err != nil || result.Stock != 2 || result.Reservations != 1 || result.Conflicts != 0 {
		t.Fatalf("import stock: %+v %v", result, err)
	}
	for table, want := range map[string]int{"history_events": 8, "storage_claims": 3, "customers": 3, "vehicles": 3, "tire_sets": 3} {
		var got int
		if err = db.QueryRow("SELECT count(*) FROM " + table).Scan(&got); err != nil || got != want {
			t.Fatalf("%s=%d want %d (%v)", table, got, want, err)
		}
	}
	capacity, err := StorageCapacity(ctx, db)
	if err != nil || capacity.Occupied != 2 || capacity.Reserved != 1 {
		t.Fatalf("capacity: %+v %v", capacity, err)
	}
	results, err := Search(ctx, db, "Fiktiv A")
	if err != nil || len(results) != 2 {
		t.Fatalf("search: %+v %v", results, err)
	}
	active := 0
	for _, item := range results {
		if item.Source != "csv" || item.ReceiptURL != "" {
			t.Fatalf("CSV identity/PDF changed: %+v", item)
		}
		if item.Active {
			active++
			if item.Operation != "wheel_change" || item.Kind != "occupancy" || item.Details.TireType != "Winter" {
				t.Fatalf("wrong active CSV state: %+v", item)
			}
		} else if item.Kind != "archive" {
			t.Fatalf("old CSV row is not archive: %+v", item)
		}
	}
	if active != 1 {
		t.Fatalf("active results=%d", active)
	}
	activeHistory, err := BrowseHistory(ctx, db, HistoryFilter{Source: "csv", Status: "active", Page: 1, PageSize: 20})
	if err != nil || activeHistory.Total != 3 {
		t.Fatalf("active CSV history: %+v %v", activeHistory, err)
	}
	archiveHistory, err := BrowseHistory(ctx, db, HistoryFilter{Source: "csv", Status: "archived", Page: 1, PageSize: 20})
	if err != nil || archiveHistory.Total != 5 {
		t.Fatalf("archive CSV history: %+v %v", archiveHistory, err)
	}
	target, err := LookupRelease(ctx, db, "C1", 1)
	if err != nil || target.Status != "occupied" || target.Name != "Fiktiv A" {
		t.Fatalf("release lookup: %+v %v", target, err)
	}
	if err = ReleaseStorage(ctx, db, "C1", 1, target.ClaimID, ""); err != nil {
		t.Fatalf("release imported stock: %v", err)
	}

	input := storageExample()
	input.Area, input.Number = "C1", 3
	input.Name, input.Plate = "Fiktiv C", "MZ-FC 3"
	if _, err = CreateStorage(ctx, db, input); err != nil {
		t.Fatalf("convert imported reservation: %v", err)
	}
	capacity, err = StorageCapacity(ctx, db)
	if err != nil || capacity.Occupied != 2 || capacity.Reserved != 0 {
		t.Fatalf("capacity after new operations: %+v %v", capacity, err)
	}
}

func TestCSVNotesCountAsTireWarnings(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	raw := "DATUM,TÄTIGKEIT,NAME,KENNZEICHEN,LAGERPLATZ,HINWEISE\n" +
		"01.01.2024,Neueinlagerung,Fiktiv Aktiv,MZ-CN 1,C1.1,Aktiver CSV-Hinweis\n" +
		"01.01.2024,Neueinlagerung,Fiktiv Alt,MZ-CN 2,C1.2,Archivierter CSV-Hinweis\n" +
		"02.01.2024,Auslagerung,Fiktiv Alt,MZ-CN 2,C1.2,Auslagerungshinweis\n"
	doc, err := importcsv.Parse([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = ImportCSV(ctx, db, doc, "fiktiv-hinweise.csv"); err != nil {
		t.Fatal(err)
	}
	count, axles, err := TreadWarningSummary(ctx, db)
	if err != nil || count != 1 || axles != 0 {
		t.Fatalf("active CSV note summary: count=%d axles=%d err=%v", count, axles, err)
	}
	page, err := TreadWarningPage(ctx, db, true, "")
	if err != nil || len(page.Items) != 1 || page.Items[0].Details.Notes != "Aktiver CSV-Hinweis" || len(page.Items[0].TreadWarnings) != 0 {
		t.Fatalf("active CSV note page: %+v %v", page, err)
	}
	all, err := TreadWarnings(ctx, db, false)
	if err != nil || len(all) != 3 {
		t.Fatalf("historical CSV notes: %+v %v", all, err)
	}
}

func TestCSVImportDoesNotOverwriteExistingClaim(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	input := storageExample()
	input.Area, input.Number = "C1", 1
	if _, err := CreateStorage(ctx, db, input); err != nil {
		t.Fatal(err)
	}
	doc, err := importcsv.Parse([]byte("DATUM,TÄTIGKEIT,NAME,KENNZEICHEN,LAGERPLATZ\n01.01.2024,Neueinlagerung,Anderer Fiktiver Kunde,MZ-AF 9,C1.1\n"))
	if err != nil {
		t.Fatal(err)
	}
	preview, err := PreviewCSV(ctx, db, doc, "konflikt.csv")
	if err != nil || preview.Stock != 0 || preview.Conflicts != 1 {
		t.Fatalf("conflict preview: %+v %v", preview, err)
	}
	result, err := ImportCSV(ctx, db, doc, "konflikt.csv")
	if err != nil || result.Stock != 0 || result.Conflicts != 1 {
		t.Fatalf("conflict import: %+v %v", result, err)
	}
	var claims int
	var claimID any
	if err = db.QueryRow("SELECT count(*) FROM storage_claims WHERE status='active'").Scan(&claims); err != nil || claims != 1 {
		t.Fatalf("existing claim changed: %d %v", claims, err)
	}
	if err = db.QueryRow("SELECT claim_id FROM history_events WHERE source='csv'").Scan(&claimID); err != nil || claimID != nil {
		t.Fatalf("conflicting archive was linked: %v %v", claimID, err)
	}
	target, err := LookupRelease(ctx, db, "C1", 1)
	if err != nil || target.Name != input.Name {
		t.Fatalf("existing owner overwritten: %+v %v", target, err)
	}
}

func TestCSVImportAppendsLegacyAccessoryLocations(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	same := func(a, b []string) bool {
		if len(a) != len(b) {
			return false
		}
		for i := range a {
			if a[i] != b[i] {
				return false
			}
		}
		return true
	}
	contains := func(values []string, want string) bool {
		for _, value := range values {
			if value == want {
				return true
			}
		}
		return false
	}
	before, err := LoadAccessoryOptions(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	raw := "DATUM,TÄTIGKEIT,NAME,KENNZEICHEN,LAGERPLATZ,AUTO,REIFENART,FELGENART,RADSCHRAUBEN,FELGENSCHLOSS,RADKAPPEN\n" +
		"01.01.2024,Neueinlagerung,Fiktiv Zubehör,MZ-FZ 1,C1.1,Fiktives Auto,Sommer,Alu,Beifahrerseite,Auf montiertem Radsatz,Kofferraum\n"
	doc, err := importcsv.Parse([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = ImportCSV(ctx, db, doc, "fiktiv-zubehoer.csv"); err != nil {
		t.Fatal(err)
	}
	after, err := LoadAccessoryOptions(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if after.Revision != before.Revision+1 {
		t.Fatalf("revision %d want %d", after.Revision, before.Revision+1)
	}
	if want := append(append([]string{}, before.Locations["bolts"]...), "Beifahrerseite"); !same(after.Locations["bolts"], want) {
		t.Fatalf("bolts locations not appended: %v want %v", after.Locations["bolts"], want)
	}
	if want := append(append([]string{}, before.Locations["lock"]...), "Auf montiertem Radsatz"); !same(after.Locations["lock"], want) {
		t.Fatalf("lock locations not appended: %v want %v", after.Locations["lock"], want)
	}
	if !same(after.Locations["hubcaps"], before.Locations["hubcaps"]) || !contains(after.Locations["hubcaps"], "Kofferraum") {
		t.Fatalf("known hubcaps location changed list: %v", after.Locations["hubcaps"])
	}
	results, err := Search(ctx, db, "Fiktiv Zubehör")
	if err != nil || len(results) != 1 {
		t.Fatalf("search: %+v %v", results, err)
	}
	if a := results[0].Details.Accessories; !a["bolts"].Present || a["bolts"].Location != "Beifahrerseite" || !a["lock"].Present || a["lock"].Location != "Auf montiertem Radsatz" {
		t.Fatalf("active CSV accessories missing: %+v", a)
	}
	repeat, err := ImportCSV(ctx, db, doc, "fiktiv-zubehoer.csv")
	if err != nil || !repeat.AlreadyImported {
		t.Fatalf("repeat import: %+v %v", repeat, err)
	}
	again, err := LoadAccessoryOptions(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if again.Revision != after.Revision || !same(again.Locations["bolts"], after.Locations["bolts"]) || !same(again.Locations["lock"], after.Locations["lock"]) || !same(again.Locations["hubcaps"], after.Locations["hubcaps"]) {
		t.Fatalf("repeat import changed options: %+v -> %+v", after, again)
	}
}

func TestCSVIdenticalRowsLinkOnlyOneLiveClaim(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	raw := "DATUM,TÄTIGKEIT,NAME,KENNZEICHEN,LAGERPLATZ,AUTO\n" +
		"01.01.2024,Neueinlagerung,Fiktiv Doppelt,MZ-FD 7,C1.1,Auto D\n" +
		"01.01.2024,Neueinlagerung,Fiktiv Doppelt,MZ-FD 7,C1.1,Auto D\n"
	doc, err := importcsv.Parse([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	result, err := ImportCSV(ctx, db, doc, "fiktiv-doppelt.csv")
	if err != nil || result.Stock != 1 || result.Duplicates != 1 {
		t.Fatalf("import: %+v %v", result, err)
	}
	var claims, orphaned int
	if err = db.QueryRow("SELECT count(*) FROM storage_claims WHERE status='active'").Scan(&claims); err != nil {
		t.Fatal(err)
	}
	if err = db.QueryRow(`SELECT count(*) FROM storage_claims c
		LEFT JOIN history_events h ON h.claim_id=c.id
		WHERE c.status='active' AND h.id IS NULL`).Scan(&orphaned); err != nil {
		t.Fatal(err)
	}
	if claims != 1 || orphaned != 0 {
		t.Fatalf("claims=%d orphaned=%d", claims, orphaned)
	}
}

func TestCSVReservationNotesReachLiveClaim(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	raw := "DATUM,TÄTIGKEIT,NAME,KENNZEICHEN,LAGERPLATZ,HINWEISE\n" +
		"01.01.2024,Reservierung,Fiktiv Reserviert,MZ-FR 8,C1.1,Telefonisch erreichbar\n"
	doc, err := importcsv.Parse([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = ImportCSV(ctx, db, doc, "fiktiv-reservierung.csv"); err != nil {
		t.Fatal(err)
	}
	var notes string
	if err = db.QueryRow("SELECT notes FROM storage_claims WHERE status='active' AND kind='reservation'").Scan(&notes); err != nil {
		t.Fatal(err)
	}
	if notes != "Telefonisch erreichbar" {
		t.Fatalf("reservation notes = %q", notes)
	}
}
