// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package importcsv

import (
	"strings"
	"testing"
)

func TestDeriveStockUsesLastExplicitOperation(t *testing.T) {
	input := "DATUM,TÄTIGKEIT,NAME,KENNZEICHEN,LAGERPLATZ\n" +
		"01.01.2024,Neueinlagerung,Fiktiv A,MZ-FA 1,C1.1\n" +
		"02.01.2024,Radwechsel,Fiktiv A,MZ-FA 1,C1.1\n" +
		"03.01.2024,Neueinlagerung,Fiktiv B,MZ-FB 2,C1.2\n" +
		"04.01.2024,Auslagerung,Fiktiv B,MZ-FB 2,C1.2\n" +
		"05.01.2024,Reservierung,Fiktiv C,MZ-FC 3,C1.3\n" +
		"06.01.2024,Neueinlagerung,Fiktiv D,MZ-FD 4,C1.4\n" +
		",,Fiktiv D,MZ-FD 4,C1.4\n" +
		"07.01.2024,Neueinlagerung,Fiktiv E,MZ-FE 5,C1.5\n" +
		"08.01.2024,Unbekannt,Fiktiv E,MZ-FE 5,C1.5\n"
	doc, err := Parse([]byte(input))
	if err != nil {
		t.Fatal(err)
	}
	candidates := DeriveStock(doc.Rows)
	if len(candidates) != 3 {
		t.Fatalf("candidates=%+v", candidates)
	}
	got := map[string]string{}
	for _, candidate := range candidates {
		got[candidate.Place] = candidate.Operation
	}
	if got["C1.1"] != "wheel_change" || got["C1.3"] != "reservation" || got["C1.4"] != "storage" {
		t.Fatalf("wrong stock states: %+v", got)
	}
	if _, exists := got["C1.2"]; exists {
		t.Fatal("released place became occupied")
	}
	if _, exists := got["C1.5"]; exists {
		t.Fatal("unknown operation kept stale occupancy")
	}
}

func TestDeriveStockRealisticShortRows(t *testing.T) {
	input := "DATUM,TÄTIGKEIT,NAME,KENNZEICHEN,LAGERPLATZ,AUTO\n" +
		"01.01.2024,Neueinlagerung,Fiktiv A,MZ-FA 1,C1.1,Auto\n" +
		"02.01.2024,Auslagerung,Fiktiv A,MZ-FA 1,C1.1\n"
	doc, err := Parse([]byte(strings.ReplaceAll(input, "Auto", "Fiktiv")))
	if err != nil {
		t.Fatal(err)
	}
	if candidates := DeriveStock(doc.Rows); len(candidates) != 0 {
		t.Fatalf("release with short row did not clear stock: %+v", candidates)
	}
}
