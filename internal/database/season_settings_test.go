// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestSeasonSettingsValidationFallbackAndFixedProgress(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	now, _ := time.Parse(time.RFC3339, "2026-11-20T12:00:00Z")

	defaults, err := LoadSeasonSettings(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if defaults.Custom || defaults.Revision != 1 {
		t.Fatalf("unexpected defaults: %#v", defaults)
	}
	season, err := CurrentSeason(ctx, db, now)
	if err != nil || season.Label != "Winter 2026/27" || !season.Active {
		t.Fatalf("automatic fallback: %#v %v", season, err)
	}

	for _, invalid := range []SeasonSettings{
		{Custom: true, Label: "Test", Kind: "spring", StartsOn: "2026-11-01", EndsOn: "2026-11-30", Revision: 1},
		{Custom: true, Label: "", Kind: "summer", StartsOn: "2026-11-01", EndsOn: "2026-11-30", Revision: 1},
		{Custom: true, Label: "Test", Kind: "summer", StartsOn: "2026-02-31", EndsOn: "2026-03-01", Revision: 1},
		{Custom: true, Label: "Test", Kind: "summer", StartsOn: "2026-11-01", EndsOn: "2026-11-01", Revision: 1},
		{Custom: true, Label: "Test", Kind: "summer", StartsOn: "2026-12-01", EndsOn: "2026-11-30", Revision: 1},
		{Custom: true, Label: "Test", Kind: "summer", StartsOn: "2026-01-01", EndsOn: "2027-01-02", Revision: 1},
	} {
		if _, err = SaveSeasonSettings(ctx, db, invalid); !errors.Is(err, ErrSeasonInput) {
			t.Fatalf("invalid settings accepted: %#v %v", invalid, err)
		}
	}
	loaded, err := LoadSeasonSettings(ctx, db)
	if err != nil || loaded.Revision != 1 {
		t.Fatalf("invalid save changed settings: %#v %v", loaded, err)
	}

	saved, err := SaveSeasonSettings(ctx, db, SeasonSettings{
		Custom: true, Label: "  Test-Sommer  ", Kind: "summer",
		StartsOn: "2026-11-01", EndsOn: "2026-11-30", Revision: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if saved.Label != "Test-Sommer" || saved.Revision != 2 {
		t.Fatalf("saved settings: %#v", saved)
	}
	if _, err = SaveSeasonSettings(ctx, db, SeasonSettings{
		Custom: true, Label: "Stale", Kind: "summer",
		StartsOn: "2026-11-01", EndsOn: "2026-11-30", Revision: 1,
	}); !errors.Is(err, ErrSeasonRevision) {
		t.Fatalf("stale revision accepted: %v", err)
	}

	seasonClaim(t, db, 1, "Sommer", "storage", "2026-11-05T10:00:00Z", "recorded", "active")
	progress, err := CurrentSeasonProgress(ctx, db, now)
	if err != nil {
		t.Fatal(err)
	}
	if !progress.Season.Active || progress.Season.Label != "Test-Sommer" || progress.Season.Key != "summer:2026-11-01" ||
		progress.Season.MountedType != "Sommer" || progress.Season.StoredType != "Winter" || progress.Open != 1 || progress.Total != 1 {
		t.Fatalf("fixed season progress: %#v", progress)
	}

	outside, err := SaveSeasonSettings(ctx, db, SeasonSettings{
		Custom: true, Label: "Dezember", Kind: "winter",
		StartsOn: "2026-12-01", EndsOn: "2026-12-31", Revision: saved.Revision,
	})
	if err != nil {
		t.Fatal(err)
	}
	inactive, err := CurrentSeason(ctx, db, now)
	if err != nil || inactive.Active || inactive.Label != "Kein aktiver Saisonbereich" {
		t.Fatalf("inactive fixed season: %#v %v", inactive, err)
	}
	progress, err = CurrentSeasonProgress(ctx, db, now)
	if err != nil || progress.Season.Active || progress.Total != 0 || progress.Open != 0 {
		t.Fatalf("inactive progress must stay empty: %#v %v", progress, err)
	}
	if _, err = SaveSeasonSettings(ctx, db, SeasonSettings{
		Custom: false, Label: "Dezember", Kind: "winter",
		StartsOn: "2026-12-01", EndsOn: "2026-12-31", Revision: outside.Revision,
	}); err != nil {
		t.Fatal(err)
	}
	fallback, err := CurrentSeason(ctx, db, now)
	if err != nil || !fallback.Active || fallback.Label != "Winter 2026/27" {
		t.Fatalf("fallback after disabling custom: %#v %v", fallback, err)
	}
}
