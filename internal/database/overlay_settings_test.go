// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"errors"
	"testing"
)

func TestOverlaySettingsDefaultsAndSave(t *testing.T) {
	ctx := context.Background()
	db := testDB(t)
	settings, err := ReadOverlaySettings(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if settings != DefaultOverlaySettings() {
		t.Fatalf("defaults: %+v", settings)
	}
	settings.SearchLatestBorder = "#123abc"
	settings.SearchLatestBackground = "#ABCDEF"
	settings.PlaceText = "#000000"
	settings.PlaceBackground = "#ffffff"
	saved, err := SaveOverlaySettings(ctx, db, settings)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Revision != 2 {
		t.Fatalf("revision=%d", saved.Revision)
	}
	stored, err := ReadOverlaySettings(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if stored != saved {
		t.Fatalf("stored=%+v saved=%+v", stored, saved)
	}
	// A second tab with the stale revision must not overwrite the newer values.
	settings.SearchLatestBorder = "#ff0000"
	if _, err = SaveOverlaySettings(ctx, db, settings); !errors.Is(err, ErrOverlayRevision) {
		t.Fatal("stale revision accepted", err)
	}
	stored, err = ReadOverlaySettings(ctx, db)
	if err != nil || stored.SearchLatestBorder != "#123abc" {
		t.Fatalf("stale write changed data: %+v %v", stored, err)
	}
}

func TestOverlaySettingsRejectsInvalidColor(t *testing.T) {
	ctx := context.Background()
	db := testDB(t)
	settings := DefaultOverlaySettings()
	for _, color := range []string{"", "a84308", "#a8430", "#a843088", "#gggggg", "#a8430g", " #a84308"} {
		settings.SearchLatestBorder = color
		if _, err := SaveOverlaySettings(ctx, db, settings); !errors.Is(err, ErrOverlayColor) {
			t.Fatalf("colour %q accepted: %v", color, err)
		}
	}
	stored, err := ReadOverlaySettings(ctx, db)
	if err != nil || stored != DefaultOverlaySettings() {
		t.Fatalf("invalid write changed data: %+v %v", stored, err)
	}
	if _, err = SaveOverlaySettings(ctx, db, OverlaySettings{SearchLatestBorder: "#a84308", SearchLatestBackground: "#fff7ef", PlaceText: "#a84308", PlaceBackground: "#fff0e3", Revision: 0}); !errors.Is(err, ErrOverlayRevision) {
		t.Fatal("missing revision accepted", err)
	}
}
