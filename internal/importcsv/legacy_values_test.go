// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package importcsv

import (
	"strings"
	"testing"
	"time"
)

func TestLegacyAccessoryVocabulary(t *testing.T) {
	warnings := []string{}
	// "Gleich" on the wheel lock means no lock and is independent of the
	// bolts column; the old form never derived the lock from wheel bolts.
	accessories := legacyAccessories(map[string]string{
		"RADSCHRAUBEN": "Kofferraum", "FELGENSCHLOSS": "Gleich", "RADKAPPEN": "Auf montiertem Radsatz",
	}, &warnings)
	if len(warnings) != 0 {
		t.Fatalf("known values produced warnings: %v", warnings)
	}
	if !accessories["bolts"].Present || accessories["bolts"].Location != "Kofferraum" {
		t.Fatalf("bolts not mapped: %+v", accessories["bolts"])
	}
	if accessories["lock"].Present {
		t.Fatalf("lock=Gleich must not be derived from bolts: %+v", accessories["lock"])
	}
	if !accessories["hubcaps"].Present || accessories["hubcaps"].Location != "Auf montiertem Radsatz" {
		t.Fatalf("hubcaps not mapped: %+v", accessories["hubcaps"])
	}

	warnings = []string{}
	accessories = legacyAccessories(map[string]string{
		"RADSCHRAUBEN": "Gleich", "FELGENSCHLOSS": "Keins", "RADKAPPEN": "Keine",
	}, &warnings)
	if len(warnings) != 0 {
		t.Fatalf("standard values produced warnings: %v", warnings)
	}
	if accessories["bolts"].Present || accessories["lock"].Present || accessories["hubcaps"].Present {
		t.Fatalf("standard values not mapped: %+v", accessories)
	}

	// A present bolts location must not resurrect a "Gleich" lock.
	warnings = []string{}
	accessories = legacyAccessories(map[string]string{
		"RADSCHRAUBEN": "Beiffahrerseite", "FELGENSCHLOSS": "Gleich",
	}, &warnings)
	if accessories["lock"].Present || accessories["bolts"].Location != "Beifahrerseite" || len(warnings) != 0 {
		t.Fatalf("lock/bolts independence not preserved: %+v %v", accessories, warnings)
	}

	// Real old-form locations, including typo and case/space normalisation.
	for _, tc := range []struct{ raw, location string }{
		{"Kofferraum", "Kofferraum"},
		{"  beifahrerseite  ", "Beifahrerseite"},
		{"Beiffahrerseite", "Beifahrerseite"},
		{"auf montiertem Radsatz", "Auf montiertem Radsatz"},
		{"EINGELAGERT", "Eingelagert"},
	} {
		warnings = []string{}
		accessories = legacyAccessories(map[string]string{"RADSCHRAUBEN": tc.raw}, &warnings)
		if a := accessories["bolts"]; !a.Present || a.Location != tc.location || len(warnings) != 0 {
			t.Fatalf("%q not mapped to %q: %+v %v", tc.raw, tc.location, accessories, warnings)
		}
	}

	// Empty, placeholder and pre-change rows stay unrecorded without warnings.
	for _, raw := range []string{"", "-", "noch kein Wechsel", "  noch   kein wechsel "} {
		warnings = []string{}
		accessories = legacyAccessories(map[string]string{"RADSCHRAUBEN": raw}, &warnings)
		if len(accessories) != 0 || len(warnings) != 0 {
			t.Fatalf("%q must stay unrecorded: %+v %v", raw, accessories, warnings)
		}
	}

	warnings = []string{}
	accessories = legacyAccessories(map[string]string{"RADSCHRAUBEN": "unbekannter Ort"}, &warnings)
	if len(warnings) != 1 || len(accessories) != 0 {
		t.Fatalf("unknown value must stay unmapped with warning: %+v %v", accessories, warnings)
	}
}

func TestLegacyDateAndMechanic(t *testing.T) {
	location, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		raw, stamp, mechanic string
	}{
		{"01.08.2024 12:00:00", "2024-08-01T10:00:00Z", ""},
		{"01.02.24 von KL", "2024-01-31T23:00:00Z", "KL"},
		{"02.03.2024 13:45:00 von MW", "2024-03-02T12:45:00Z", "MW"},
		{"reserviert am 04.05.2024 von FT", "2024-05-03T22:00:00Z", "FT"},
		{"05.06.24 - KL/MS", "2024-06-04T22:00:00Z", "KL/MS"},
		{"01.02.2024 von Robert + Felix", "2024-01-31T23:00:00Z", "Robert + Felix"},
		{"01.02.2024 vvon R", "2024-01-31T23:00:00Z", "R"},
		{"01.02.2024 von ?", "2024-01-31T23:00:00Z", ""},
		{"ausgelagert wann ?", "", ""},
		{"01.02.999 von LS", "", ""},
	} {
		stamp, mechanic := legacyDateAndMechanic(tc.raw, location)
		if stamp != tc.stamp || mechanic != tc.mechanic {
			t.Errorf("%q: got %q %q, want %q %q", tc.raw, stamp, mechanic, tc.stamp, tc.mechanic)
		}
	}
}

func TestLegacyIntegrationThroughParser(t *testing.T) {
	input := "DATUM,TÄTIGKEIT,NAME,KENNZEICHEN,LAGERPLATZ,AUTO,REIFENART,FELGENART,PROFILTIEFEVORNE,PROFILTIEFEHINTEN,RADSCHRAUBEN,FELGENSCHLOSS,RADKAPPEN,HINWEISE\n" +
		"01.02.24 von KL,Radwechsel,Fiktiver Kunde,MZ-FI 123,C1.1,Fiktives Auto,Sommer,Alu,6,6,Gleich,Gleich,Keine,Fiktiver Hinweis\n"
	doc, err := Parse([]byte(input))
	if err != nil {
		t.Fatal(err)
	}
	row := doc.Rows[0]
	if row.Date != "2024-01-31T23:00:00Z" || row.Details.Mechanic != "KL" || row.Details.RimType != "Aluminium" {
		t.Fatalf("native fields not populated: %+v", row)
	}
	if row.Details.Accessories["bolts"].Present || row.Details.Accessories["lock"].Present {
		t.Fatalf("accessories not integrated: %+v", row.Details.Accessories)
	}
	for _, warning := range row.Warnings {
		if strings.Contains(warning, "Bedeutung nicht sicher ableitbar") {
			t.Fatalf("known legacy value warned: %v", row.Warnings)
		}
	}
	if row.Fields[10].Value != "Gleich" || row.Fields[0].Value != "01.02.24 von KL" {
		t.Fatal("original values were changed")
	}
}
