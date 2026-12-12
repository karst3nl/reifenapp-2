// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"time"
)

var ErrOverlayColor = errors.New("Ungültiger Farbwert. Bitte einen Hex-Wert wie #a84308 eingeben.")
var ErrOverlayRevision = errors.New("Die Overlay-Einstellungen wurden inzwischen geändert. Bitte neu laden.")

var overlayColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

type OverlaySettings struct {
	SearchLatestBorder     string `json:"search_latest_border"`
	SearchLatestBackground string `json:"search_latest_background"`
	PlaceText              string `json:"place_text"`
	PlaceBackground        string `json:"place_background"`
	Revision               int    `json:"revision"`
}

// DefaultOverlaySettings mirrors the CSS fallbacks of the start page.
func DefaultOverlaySettings() OverlaySettings {
	return OverlaySettings{
		SearchLatestBorder:     "#a84308",
		SearchLatestBackground: "#fff7ef",
		PlaceText:              "#a84308",
		PlaceBackground:        "#fff0e3",
		Revision:               1,
	}
}

func ReadOverlaySettings(ctx context.Context, db *sql.DB) (OverlaySettings, error) {
	var settings OverlaySettings
	err := db.QueryRowContext(ctx, `SELECT search_latest_border,search_latest_background,place_text,place_background,revision
 FROM overlay_settings WHERE id=1`).Scan(&settings.SearchLatestBorder, &settings.SearchLatestBackground, &settings.PlaceText, &settings.PlaceBackground, &settings.Revision)
	return settings, err
}

func SaveOverlaySettings(ctx context.Context, db *sql.DB, settings OverlaySettings) (OverlaySettings, error) {
	for _, color := range []string{settings.SearchLatestBorder, settings.SearchLatestBackground, settings.PlaceText, settings.PlaceBackground} {
		if !overlayColor.MatchString(color) {
			return OverlaySettings{}, ErrOverlayColor
		}
	}
	if settings.Revision < 1 {
		return OverlaySettings{}, ErrOverlayRevision
	}
	result, err := db.ExecContext(ctx, `UPDATE overlay_settings
 SET search_latest_border=?,search_latest_background=?,place_text=?,place_background=?,revision=revision+1,updated_at=?
 WHERE id=1 AND revision=?`, settings.SearchLatestBorder, settings.SearchLatestBackground, settings.PlaceText, settings.PlaceBackground, time.Now().UTC().Format(time.RFC3339Nano), settings.Revision)
	if err != nil {
		return OverlaySettings{}, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return OverlaySettings{}, err
	}
	if affected != 1 {
		return OverlaySettings{}, ErrOverlayRevision
	}
	settings.Revision++
	return settings, nil
}
