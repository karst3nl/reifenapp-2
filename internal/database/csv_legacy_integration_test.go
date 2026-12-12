// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"testing"

	"github.com/karst3nl/reifenapp-2/internal/importcsv"
)

func TestCSVLegacyFieldsBecomeNativeSearchDetails(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	raw := "DATUM,TÄTIGKEIT,NAME,KENNZEICHEN,LAGERPLATZ,AUTO,REIFENART,FELGENART,PROFILTIEFEVORNE,PROFILTIEFEHINTEN,RADSCHRAUBEN,FELGENSCHLOSS,RADKAPPEN,HINWEISE\n" +
		"01.02.24 von KL,Radwechsel,Fiktiver Kunde,MZ-FI 123,C1.1,Fiktives Auto,Sommer,Alu,6,6,Kofferraum,Gleich,Keine,Fiktiver Hinweis\n"
	doc, err := importcsv.Parse([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = ImportCSV(ctx, db, doc, "fiktiv-alt.csv"); err != nil {
		t.Fatal(err)
	}
	results, err := Search(ctx, db, "KL")
	if err != nil || len(results) != 1 {
		t.Fatalf("mechanic search: %+v %v", results, err)
	}
	item := results[0]
	if item.Source != "csv" || item.Details.Mechanic != "KL" || item.Details.RimType != "Aluminium" {
		t.Fatalf("native CSV fields missing: %+v", item)
	}
	if item.Details.Accessories["bolts"].Location != "Kofferraum" || item.Details.Accessories["lock"].Present || item.Details.Accessories["hubcaps"].Present {
		t.Fatalf("native accessories missing: %+v", item.Details.Accessories)
	}
	if item.Details.Import == nil || item.Details.Import.Fields[10].Value != "Kofferraum" {
		t.Fatal("CSV origin or original accessory value lost")
	}
}
