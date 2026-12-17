// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package inventorypdf

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/karst3nl/reifenapp-2/internal/database"
)

func TestOpenSansAssetsMatchApplicationFonts(t *testing.T) {
	for _, font := range []struct {
		name string
		data []byte
	}{
		{name: "OpenSans-Regular.ttf", data: openSansRegular},
		{name: "OpenSans-Bold.ttf", data: openSansBold},
	} {
		applicationFont, err := os.ReadFile(filepath.Join("..", "..", "web", "fonts", font.name))
		if err != nil {
			t.Fatalf("read application font %s: %v", font.name, err)
		}
		if !bytes.Equal(font.data, applicationFont) {
			t.Errorf("inventory PDF font %s differs from the application font", font.name)
		}
	}
}

func TestGenerateChecklistAndResultPDF(t *testing.T) {
	round := database.InventoryRound{
		ID: 7, Area: "INV", Status: "completed", EmployeeName: "Prüfer Fiktiv",
		CreatedAt: "2026-12-16T10:00:00Z", Total: 2, Checked: 2, Discrepancies: 1, Conflicts: 1,
		Items: []database.InventoryItem{
			{ID: 1, Place: "INV.1", ExpectedKind: "occupied", Expected: []database.InventorySnapshotRecord{
				{ClaimID: 12, Kind: "occupancy", Name: "Kunde Fiktiv", Plate: "XX-AB 123", Car: "VW Golf", TireType: "Winter"},
			}, Result: "matches"},
			{ID: 2, Place: "INV.2", ExpectedKind: "free", Expected: []database.InventorySnapshotRecord{}, Result: "unexpected", Notes: "Radsatz ohne Eintrag gefunden", Conflict: true},
		},
	}
	for _, view := range []string{"checklist", "results"} {
		data, err := Generate(round, view)
		if err != nil {
			t.Fatalf("%s PDF: %v", view, err)
		}
		if !bytes.HasPrefix(data, []byte("%PDF-")) || len(data) < 1000 {
			t.Fatalf("%s PDF is invalid or unexpectedly small: %d bytes", view, len(data))
		}
	}
	if _, err := Generate(round, "unknown"); err == nil {
		t.Fatal("unknown PDF view was accepted")
	}
}
