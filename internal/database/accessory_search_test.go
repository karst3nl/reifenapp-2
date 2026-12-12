// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"testing"

	"github.com/karst3nl/reifenapp-2/internal/importcsv"
	"github.com/karst3nl/reifenapp-2/internal/models"
)

func TestCSVAccessoryColumnsAndValuesAreSearchable(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	raw := "DATUM,TÄTIGKEIT,NAME,KENNZEICHEN,LAGERPLATZ,AUTO,REIFENART,FELGENART,PROFILTIEFEVORNE,PROFILTIEFEHINTEN,RADSCHRAUBEN,FELGENSCHLOSS,RADKAPPEN,HINWEISE\n" +
		"01.02.24 von KL,Radwechsel,Fiktiv Zubehör A,MZ-ZA 1,C1.1,Fiktives Auto A,Sommer,Alu,6,6,Kofferraum,Beifahrerseite,noch kein Wechsel,Fiktiver Hinweis\n" +
		"02.02.24 von KL,Radwechsel,Fiktiv Zubehör B,MZ-ZB 2,C2.1,Fiktives Auto B,Winter,Stahl,5,5,Gleich,Gleich,Gleich,Fiktiver Hinweis B\n"
	doc, err := importcsv.Parse([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = ImportCSV(ctx, db, doc, "fiktiv-zubehoer.csv"); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		q string
		n int
	}{
		{"Radkappen", 2}, {"Radschrauben", 2}, {"Felgenschloss", 2},
		{"Kofferraum", 1}, {"Beifahrerseite", 1}, {"noch kein Wechsel", 1}, {"Gleich", 1},
	} {
		results, err := Search(ctx, db, tc.q)
		if err != nil || len(results) != tc.n {
			t.Fatalf("search %q: %d results, want %d (%v)", tc.q, len(results), tc.n, err)
		}
	}
}

func TestNativeAccessoriesAndLocationsAreSearchable(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	present := storageExample()
	present.Area, present.Number = "C3", 1
	present.Name, present.Plate = "Fiktiv Zubehör Vorhanden", "MZ-ZV 1"
	present.Hubcaps = models.Accessory{Present: true, Location: "Kofferraum"}
	present.Bolts = models.Accessory{Present: true, Location: "Im Fahrzeug"}
	present.Lock = models.Accessory{Present: true, Location: "Beim Kunden"}
	if _, err := CreateStorage(ctx, db, present); err != nil {
		t.Fatal(err)
	}
	absent := storageExample()
	absent.Area, absent.Number = "C3", 2
	absent.Name, absent.Plate = "Fiktiv Zubehör Fehlt", "MZ-ZF 2"
	absent.Hubcaps = models.Accessory{}
	absent.Bolts = models.Accessory{}
	absent.Lock = models.Accessory{}
	if _, err := CreateStorage(ctx, db, absent); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		q string
		n int
	}{
		{"Radkappen", 1}, {"Radschrauben", 1}, {"Felgenschloss", 1},
		{"Kofferraum", 1}, {"Im Fahrzeug", 1}, {"Beim Kunden", 1},
	} {
		results, err := Search(ctx, db, tc.q)
		if err != nil || len(results) != tc.n {
			t.Fatalf("search %q: %d results, want %d (%v)", tc.q, len(results), tc.n, err)
		}
	}
}
