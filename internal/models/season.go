// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package models

import (
	"fmt"
	"strings"
	"time"
	_ "time/tzdata"
)

// Embedded time-zone data also supports minimal Linux/Raspberry Pi installations.
var workshopTimeZone = func() *time.Location {
	location, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		panic(err)
	}
	return location
}()

// SeasonInactiveLabel is shown when a configured fixed season does not contain
// the current day. The database layer deliberately does not fall back to the
// automatic April/October range in that case: silently showing a different
// season would make the dashboard numbers look valid while they are not.
const SeasonInactiveLabel = "Kein aktiver Saisonbereich"

const SeasonDateLayout = "2006-01-02"

type Season struct {
	Key         string    `json:"key"`
	Kind        string    `json:"kind"`
	Label       string    `json:"label"`
	MountedType string    `json:"mounted_type"`
	StoredType  string    `json:"stored_type"`
	Start       time.Time `json:"start"`
	End         time.Time `json:"end"`
	// Active is false only for a fixed season range that does not cover today.
	// Callers can still show Start/End and the configured label without using
	// the season for statistics.
	Active bool `json:"active"`
}

func seasonKey(kind string, start time.Time) string {
	return kind + ":" + start.In(workshopTimeZone).Format(SeasonDateLayout)
}

// CurrentSeason returns the historical automatic April/October season. It stays
// the fallback whenever season_settings.custom is false.
func CurrentSeason(now time.Time) Season {
	now = now.In(workshopTimeZone)
	year := now.Year()
	if now.Month() >= time.April && now.Month() < time.October {
		start := time.Date(year, time.April, 1, 0, 0, 0, 0, workshopTimeZone)
		end := time.Date(year, time.October, 1, 0, 0, 0, 0, workshopTimeZone)
		return Season{Key: seasonKey("summer", start), Kind: "summer", Label: fmt.Sprintf("Sommer %d", year), MountedType: "Sommer", StoredType: "Winter", Start: start, End: end, Active: true}
	}
	if now.Month() < time.April {
		year--
	}
	start := time.Date(year, time.October, 1, 0, 0, 0, 0, workshopTimeZone)
	end := time.Date(year+1, time.April, 1, 0, 0, 0, 0, workshopTimeZone)
	return Season{Key: seasonKey("winter", start), Kind: "winter", Label: fmt.Sprintf("Winter %d/%02d", year, (year+1)%100), MountedType: "Winter", StoredType: "Sommer", Start: start, End: end, Active: true}
}

// CurrentSeasonFor resolves the effective season from the administrator's
// settings. startsOn and endsOn are inclusive UI dates (YYYY-MM-DD); the
// returned End is exclusive (end date + one day) to match all existing season
// calculations. With custom=false the automatic season is returned unchanged.
func CurrentSeasonFor(now time.Time, custom bool, kind, label, startsOn, endsOn string) (Season, error) {
	if !custom {
		return CurrentSeason(now), nil
	}
	kind = strings.ToLower(strings.TrimSpace(kind))
	if kind != "summer" && kind != "winter" {
		return Season{}, fmt.Errorf("Saisonart muss summer oder winter sein.")
	}
	label = strings.TrimSpace(label)
	if label == "" {
		return Season{}, fmt.Errorf("Eine Saisonbezeichnung ist erforderlich.")
	}
	start, err := parseSeasonDate(startsOn)
	if err != nil {
		return Season{}, fmt.Errorf("Startdatum der Saison ist ungültig.")
	}
	end, err := parseSeasonDate(endsOn)
	if err != nil {
		return Season{}, fmt.Errorf("Enddatum der Saison ist ungültig.")
	}
	if !end.After(start) {
		return Season{}, fmt.Errorf("Das Saisonende muss nach dem Startdatum liegen.")
	}
	// Keep a fixed range to at most one year. This catches accidental century
	// typos without imposing a business rule on normal summer/winter ranges.
	if end.After(start.AddDate(0, 0, 365)) {
		return Season{}, fmt.Errorf("Der Saisonbereich darf höchstens 366 Tage umfassen.")
	}
	endExclusive := end.AddDate(0, 0, 1)
	now = now.In(workshopTimeZone)
	season := Season{
		Key:    seasonKey(kind, start),
		Kind:   kind,
		Label:  strings.TrimSpace(label),
		Start:  start,
		End:    endExclusive,
		Active: !now.Before(start) && now.Before(endExclusive),
	}
	if kind == "summer" {
		season.MountedType, season.StoredType = "Sommer", "Winter"
	} else {
		season.MountedType, season.StoredType = "Winter", "Sommer"
	}
	if !season.Active {
		season.Label = SeasonInactiveLabel
	}
	return season, nil
}

func parseSeasonDate(value string) (time.Time, error) {
	return time.ParseInLocation(SeasonDateLayout, strings.TrimSpace(value), workshopTimeZone)
}
