// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package models

import (
	"strings"
	"testing"
)

func TestStorageValidation(t *testing.T) {
	valid := func() StorageInput {
		return StorageInput{Area: "C2", Number: 201, Name: "Fiktiver Test", Plate: "MZ-AA 1", Brand: "VW", Model: "Golf", TireType: "Sommer", RimType: "Stahl", Front: TireSize{Width: "205", Ratio: "55", Inches: "16", Load: "91", Speed: "H"}, Rear: TireSize{Width: "205", Ratio: "55", Inches: "16", Load: "91", Speed: "H"}, FrontDepth: "6.5", RearDepth: "6.0"}
	}
	tests := []struct {
		name, key string
		change    func(*StorageInput)
	}{
		{"missing name", "name", func(s *StorageInput) { s.Name = "  " }},
		{"missing plate", "plate", func(s *StorageInput) { s.Plate = "" }},
		{"missing model", "model", func(s *StorageInput) { s.Model = "" }},
		{"invalid area", "area", func(s *StorageInput) { s.Area = "C.5" }},
		{"invalid number", "number", func(s *StorageInput) { s.Number = 0 }},
		{"brand", "brand", func(s *StorageInput) { s.Brand = "  " }},
		{"tire type", "tire_type", func(s *StorageInput) { s.TireType = "" }},
		{"rim type", "rim_type", func(s *StorageInput) { s.RimType = "" }},
		{"depth step", "front_depth", func(s *StorageInput) { s.FrontDepth = "6.2" }},
		{"width", "front.width", func(s *StorageInput) { s.Front.Width = "999" }},
		{"accessory location", "hubcaps.location", func(s *StorageInput) { s.Hubcaps.Present = true }},
	}
	s := valid()
	if e := s.Validate(); len(e) != 0 {
		t.Fatal(e)
	}
	s.Brand = "Freie Marke"
	if e := s.Validate(); len(e) != 0 {
		t.Fatal("configured manufacturer should not be hard-coded in model validation:", e)
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := valid()
			tc.change(&s)
			if s.Validate()[tc.key] == "" {
				t.Fatal("expected field error")
			}
		})
	}
	for _, tc := range []struct {
		area   string
		lo, hi int
	}{{"C1", 1, 200}, {"C2", 201, 400}, {"C3", 1, 60}, {"C4", 1, 60}, {"OL", 1, 60}, {"OR", 1, 60}} {
		for _, n := range []int{tc.lo, tc.hi} {
			s := valid()
			s.Area = tc.area
			s.Number = n
			if len(s.Validate()) > 0 {
				t.Fatalf("boundary %s.%d", tc.area, n)
			}
		}
	}
}

func TestRequiredAxlesAndDepthRange(t *testing.T) {
	s := StorageInput{Area: "C1", Number: 2, Name: "Fiktiv", Plate: "MZ-AB 123", Brand: "VW", Model: "Golf", TireType: "Winter", RimType: "Stahl"}
	fields := s.Validate()
	for _, key := range []string{"front.width", "front.ratio", "front.inches", "front.load", "front.speed", "rear.width", "rear.ratio", "rear.inches", "rear.load", "rear.speed", "front_depth", "rear_depth"} {
		if fields[key] == "" {
			t.Fatalf("missing required error %s", key)
		}
	}
	s.Front = TireSize{Width: "205", Ratio: "55", Inches: "16", Load: "91", Speed: "H"}
	s.Rear = s.Front
	for _, depth := range []string{"0.0", "0.5", "9.5", "10.0"} {
		s.FrontDepth = depth
		s.RearDepth = depth
		if len(s.Validate()) != 0 {
			t.Fatal(depth, s.Validate())
		}
	}
	for _, depth := range []string{"10.5", "20.0", "-0.5", "6.2", ""} {
		s.RearDepth = depth
		if s.Validate()["rear_depth"] == "" {
			t.Fatal("invalid depth accepted", depth)
		}
	}
}
func TestNormalizeDepth(t *testing.T) {
	for _, tc := range []struct{ raw, want string }{
		{"7", "7.0"}, {"7,0", "7.0"}, {"07", "7.0"}, {"6,5", "6.5"}, {"0", "0.0"}, {"10", "10.0"}, {"10.0", "10.0"},
	} {
		if got, ok := NormalizeDepth(tc.raw); !ok || got != tc.want {
			t.Fatalf("NormalizeDepth(%q) = %q, %v; want %q", tc.raw, got, ok, tc.want)
		}
	}
	for _, raw := range []string{"", "6.2", "-0.5", "10.5", "abc", "NaN", "Inf"} {
		if got, ok := NormalizeDepth(raw); ok {
			t.Fatalf("NormalizeDepth(%q) accepted as %q", raw, got)
		}
	}
	input := StorageInput{Area: "C1", Number: 2, Name: "Fiktiv", Plate: "MZ-AB 123", Brand: "VW", Model: "Golf", TireType: "Winter", RimType: "Stahl", Front: TireSize{Width: "205", Ratio: "55", Inches: "16", Load: "91", Speed: "H"}, Rear: TireSize{Width: "205", Ratio: "55", Inches: "16", Load: "91", Speed: "H"}, FrontDepth: "7", RearDepth: "6,5"}
	if fields := input.Validate(); len(fields) != 0 {
		t.Fatalf("legacy depth rejected: %v", fields)
	}
	if input.FrontDepth != "7.0" || input.RearDepth != "6.5" {
		t.Fatalf("depth not normalized: %q %q", input.FrontDepth, input.RearDepth)
	}
}

func TestPlateDistrictsAndFormat(t *testing.T) {
	for _, plate := range []string{"MZ-AB 123", "BIN-X 1", "RÜD-AB 1234H", "WI-E 123E"} {
		if !validPlate(plate) {
			t.Fatal(plate)
		}
	}
	for _, plate := range []string{"XYZ-AB 123", "MZ-ABC 123", "MZ-AB 0123", "MZ-AB 12345", "MZ", ""} {
		if validPlate(plate) {
			t.Fatal(plate)
		}
	}
	opts := StorageOptions()
	if opts["plate_district"][0] != "MZ" || opts["plate_district"][1] != "BIN" {
		t.Fatal("regional order")
	}
	seen := map[string]bool{}
	for _, d := range opts["plate_district"] {
		if seen[d] {
			t.Fatal("duplicate", d)
		}
		seen[d] = true
	}
	if len(opts["depth"]) != 21 || opts["depth"][20] != "10.0" {
		t.Fatal("depth options")
	}
	if len(opts["load"]) != 29 || opts["load"][0] != "82" || opts["load"][28] != "110" {
		t.Fatalf("passenger car load options: %v", opts["load"])
	}
	for _, speed := range []string{"A1", "B", "R", "S"} {
		for _, option := range opts["speed"] {
			if option == speed {
				t.Fatalf("unsuitable passenger car speed option %q in %v", speed, opts["speed"])
			}
		}
	}
	if opts["speed"][0] != "T" || opts["speed"][len(opts["speed"])-1] != "(Y)" {
		t.Fatalf("passenger car speed options: %v", opts["speed"])
	}
}

func TestWheelChangeValidationAllowsLegacyPlate(t *testing.T) {
	input := StorageInput{Area: "C1", Number: 2, Name: "Fiktiver Altbestand", Plate: "TEST-MM 123", Brand: "VW", Model: "Golf", TireType: "Sommer", RimType: "Stahl", Front: TireSize{Width: "205", Ratio: "55", Inches: "16", Load: "91", Speed: "H"}, Rear: TireSize{Width: "205", Ratio: "55", Inches: "16", Load: "91", Speed: "H"}, FrontDepth: "6.5", RearDepth: "6.0"}
	if input.Validate()["plate"] == "" {
		t.Fatal("strict validation must reject the legacy plate")
	}
	if fields := input.ValidateWheelChange(); len(fields) != 0 {
		t.Fatalf("wheel change should defer legacy plate ownership to the database: %v", fields)
	}
}

func TestRimlessStorageValidation(t *testing.T) {
	input := StorageInput{Area: "C1", Number: 2, Name: "Fiktive lose Reifen", Plate: "MZ-LR 123", Brand: "VW", Model: "Golf", TireType: "Sommer", WithoutRims: true, Front: TireSize{Width: "205", Ratio: "55", Inches: "16", Load: "91", Speed: "H"}, Rear: TireSize{Width: "205", Ratio: "55", Inches: "16", Load: "91", Speed: "H"}, FrontDepth: "6.5", RearDepth: "6.0", Hubcaps: Accessory{Present: true, Location: "Kofferraum"}, Bolts: Accessory{Present: true, Location: "Kiste"}, Lock: Accessory{Present: true, Location: "Schrank"}}
	if fields := input.Validate(); len(fields) != 0 {
		t.Fatalf("rimless set rejected: %v", fields)
	}
	if input.RimType != "" {
		t.Fatal("rim type should remain optional")
	}
	if input.Hubcaps.Present || input.Hubcaps.Location != "" || input.Bolts.Present || input.Bolts.Location != "" || input.Lock.Present || input.Lock.Location != "" {
		t.Fatalf("rimless set must not keep accessories: %+v %+v %+v", input.Hubcaps, input.Bolts, input.Lock)
	}
	input.WithoutRims = false
	if input.Validate()["rim_type"] == "" {
		t.Fatal("rim type must stay required for wheel sets with rims")
	}
}

func TestReservationNotesValidation(t *testing.T) {
	input := ReservationInput{Area: "C1", Number: 2, Name: "Fiktive Reservierung", Plate: "MZ-RN 123", Notes: "  Kunde ruft vorher an.  "}
	if fields := input.Validate(); len(fields) != 0 {
		t.Fatalf("reservation notes rejected: %v", fields)
	}
	if input.Notes != "Kunde ruft vorher an." {
		t.Fatalf("reservation notes not trimmed: %q", input.Notes)
	}
	input.Notes = strings.Repeat("x", 2001)
	if input.Validate()["notes"] == "" {
		t.Fatal("oversized reservation notes accepted")
	}
}
