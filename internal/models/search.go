// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package models

import "encoding/json"

type CSVField struct {
	Column  string `json:"column"`
	Value   string `json:"value"`
	Missing bool   `json:"missing,omitempty"`
}
type CSVOrigin struct {
	Filename   string     `json:"filename"`
	Line       int        `json:"line"`
	ImportedAt string     `json:"imported_at"`
	Operation  string     `json:"operation"`
	Fields     []CSVField `json:"fields"`
	Warnings   []string   `json:"warnings"`
}

// SearchDetails contains the immutable data captured for this particular event.
type SearchDetails struct {
	Relocation   *RelocationDetails   `json:"relocation,omitempty"`
	Import       *CSVOrigin           `json:"import,omitempty"`
	Brand        string               `json:"brand"`
	Model        string               `json:"model"`
	TireType     string               `json:"tire_type"`
	RimType      string               `json:"rim_type"`
	WithoutRims  bool                 `json:"without_rims"`
	Front        TireSize             `json:"front"`
	Rear         TireSize             `json:"rear"`
	FrontDepth   string               `json:"front_depth"`
	RearDepth    string               `json:"rear_depth"`
	Accessories  map[string]Accessory `json:"accessories"`
	Mechanic     string               `json:"mechanic"`
	Notes        string               `json:"notes"`
	ReleaseNotes string               `json:"release_notes"`
}

type RelocationDetails struct {
	FromPlace string `json:"from_place"`
	ToPlace   string `json:"to_place"`
}

// UnmarshalJSON accepts both JSON booleans and SQLite's historical 0/1
// representation for without_rims, so old and new snapshots stay readable.
func (d *SearchDetails) UnmarshalJSON(data []byte) error {
	type AliasSearchDetails SearchDetails
	var raw struct {
		*AliasSearchDetails
		WithoutRims json.RawMessage `json:"without_rims"`
	}
	raw.AliasSearchDetails = (*AliasSearchDetails)(d)
	d.WithoutRims = false
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	if len(raw.WithoutRims) == 0 || string(raw.WithoutRims) == "null" {
		return nil
	}
	var flag bool
	if err := json.Unmarshal(raw.WithoutRims, &flag); err == nil {
		d.WithoutRims = flag
		return nil
	}
	var number float64
	if err := json.Unmarshal(raw.WithoutRims, &number); err == nil {
		d.WithoutRims = number != 0
	}
	return nil
}

type SearchResult struct {
	Details       SearchDetails  `json:"details"`
	TreadWarnings []TreadWarning `json:"tread_warnings"`

	Employee   string `json:"employee"`
	ReceiptURL string `json:"pdf_url"`
	LabelURL   string `json:"label_url"`
	EventID    int64  `json:"event_id"`
	ClaimID    int64  `json:"claim_id,omitempty"`
	Status     string `json:"status"`
	Active     bool   `json:"active"`
	Source     string `json:"source"`
	Operation  string `json:"operation"`
	Kind       string `json:"kind"`
	Place      string `json:"place"`
	Name       string `json:"name"`
	Plate      string `json:"plate"`
	Car        string `json:"car"`
	Date       string `json:"date"`
}
