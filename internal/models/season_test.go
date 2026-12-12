// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package models

import (
	"strings"
	"testing"
	"time"
)

func TestCurrentSeasonBerlinBoundaries(t *testing.T) {
	for _, tc := range []struct{ stamp, kind, label, stored string }{
		{"2026-03-31T21:59:59Z", "winter", "Winter 2025/26", "Sommer"},
		{"2026-03-31T22:00:00Z", "summer", "Sommer 2026", "Winter"},
		{"2026-09-30T21:59:59Z", "summer", "Sommer 2026", "Winter"},
		{"2026-09-30T22:00:00Z", "winter", "Winter 2026/27", "Sommer"},
		{"2027-01-01T00:00:00Z", "winter", "Winter 2026/27", "Sommer"},
	} {
		now, err := time.Parse(time.RFC3339, tc.stamp)
		if err != nil {
			t.Fatal(err)
		}
		season := CurrentSeason(now)
		if season.Kind != tc.kind || season.Label != tc.label || season.StoredType != tc.stored || season.Start.After(now) || !season.End.After(now) || !season.Active {
			t.Fatal(tc, season)
		}
		if !strings.HasPrefix(season.Key, season.Kind+":") {
			t.Fatalf("unstable season key: %#v", season)
		}
	}
}

func TestCurrentSeasonFixedRange(t *testing.T) {
	now := time.Date(2026, time.April, 15, 12, 0, 0, 0, workshopTimeZone)
	season, err := CurrentSeasonFor(now, true, "summer", "Sommer Test", "2026-04-01", "2026-04-30")
	if err != nil {
		t.Fatal(err)
	}
	if !season.Active || season.Key != "summer:2026-04-01" || season.Label != "Sommer Test" ||
		season.Kind != "summer" || season.MountedType != "Sommer" || season.StoredType != "Winter" {
		t.Fatalf("fixed summer: %#v", season)
	}
	wantStart := time.Date(2026, time.April, 1, 0, 0, 0, 0, workshopTimeZone)
	wantEnd := time.Date(2026, time.May, 1, 0, 0, 0, 0, workshopTimeZone)
	if !season.Start.Equal(wantStart) || !season.End.Equal(wantEnd) {
		t.Fatalf("inclusive end not converted: %#v", season)
	}
	// The UI end date itself is still inside the season.
	lastDay := time.Date(2026, time.April, 30, 23, 59, 0, 0, workshopTimeZone)
	if last, err := CurrentSeasonFor(lastDay, true, "summer", "Sommer Test", "2026-04-01", "2026-04-30"); err != nil || !last.Active {
		t.Fatalf("inclusive last day: %#v %v", last, err)
	}
	outside := time.Date(2026, time.May, 1, 0, 0, 0, 0, workshopTimeZone)
	inactive, err := CurrentSeasonFor(outside, true, "winter", "Winter Test", "2026-10-01", "2027-03-31")
	if err != nil {
		t.Fatal(err)
	}
	if inactive.Active || inactive.Label != SeasonInactiveLabel || inactive.Kind != "winter" ||
		inactive.MountedType != "Winter" || inactive.StoredType != "Sommer" {
		t.Fatalf("inactive fixed season: %#v", inactive)
	}
	fallback, err := CurrentSeasonFor(outside, false, "summer", "ignored", "2026-01-01", "2026-01-02")
	if err != nil || fallback.Kind != "summer" || fallback.Label != "Sommer 2026" || !fallback.Active {
		t.Fatalf("custom=false fallback: %#v %v", fallback, err)
	}
	for _, tc := range []struct {
		kind, label, start, end string
	}{
		{"spring", "Test", "2026-04-01", "2026-04-30"},
		{"summer", "", "2026-04-01", "2026-04-30"},
		{"summer", "Test", "2026-04-31", "2026-05-01"},
		{"summer", "Test", "2026-04-01", "2026-04-01"},
		{"summer", "Test", "2026-05-01", "2026-04-30"},
		{"summer", "Test", "2026-01-01", "2027-01-02"},
	} {
		if _, err = CurrentSeasonFor(now, true, tc.kind, tc.label, tc.start, tc.end); err == nil {
			t.Fatalf("invalid season accepted: %#v", tc)
		}
	}
}
