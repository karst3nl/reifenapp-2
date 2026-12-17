// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package models

import "errors"

// DocumentPrintSettings configures the A4 receipt printer. It is deliberately
// separate from the 78 x 51 mm label printer so both devices can be enabled
// independently.
type DocumentPrintSettings struct {
	Version       int    `json:"version"`
	Enabled       bool   `json:"enabled"`
	ManualEnabled bool   `json:"manual_enabled"`
	Queue         string `json:"queue"`
	Copies        int    `json:"copies"`
	Storage       bool   `json:"storage"`
	WheelChange   bool   `json:"wheel_change"`
	Reservation   bool   `json:"reservation"`
	Release       bool   `json:"release"`
}

func DefaultDocumentPrintSettings() DocumentPrintSettings {
	return DocumentPrintSettings{
		Version:     1,
		Copies:      1,
		Storage:     true,
		WheelChange: true,
		Reservation: true,
		Release:     true,
	}
}

func (s DocumentPrintSettings) Validate() error {
	bad := errors.New("Belegdruck prüfen: DIN A4, 1–5 Exemplare und gültige USB-Druckerwarteschlange erforderlich.")
	if s.Version != 1 || s.Copies < 1 || s.Copies > 5 || (s.Queue != "" && !ValidPrinterQueue(s.Queue)) || ((s.Enabled || s.ManualEnabled) && s.Queue == "") {
		return bad
	}
	return nil
}
