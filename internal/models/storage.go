// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package models

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

var storageAreaCode = regexp.MustCompile(`^[A-Z0-9_-]{1,12}$`)

type TireSize struct {
	Width  string `json:"width"`
	Ratio  string `json:"ratio"`
	Inches string `json:"inches"`
	Load   string `json:"load"`
	Speed  string `json:"speed"`
}
type Accessory struct {
	Present  bool   `json:"present"`
	Location string `json:"location"`
}
type StorageInput struct {
	Area        string    `json:"area"`
	Number      int       `json:"number"`
	Name        string    `json:"name"`
	Plate       string    `json:"plate"`
	Brand       string    `json:"brand"`
	Model       string    `json:"model"`
	TireType    string    `json:"tire_type"`
	RimType     string    `json:"rim_type"`
	WithoutRims bool      `json:"without_rims"`
	Front       TireSize  `json:"front"`
	Rear        TireSize  `json:"rear"`
	FrontDepth  string    `json:"front_depth"`
	RearDepth   string    `json:"rear_depth"`
	Hubcaps     Accessory `json:"hubcaps"`
	Bolts       Accessory `json:"bolts"`
	Lock        Accessory `json:"lock"`
	Mechanic    string    `json:"mechanic"`
	EmployeeID  int64     `json:"employee_id"`
	Notes       string    `json:"notes"`
}

// Initial dropdown choices, not a technical compatibility catalogue.
func StorageOptions() map[string][]string {
	ranges := func(lo, hi, step int) []string {
		var r []string
		for n := lo; n <= hi; n += step {
			r = append(r, strconv.Itoa(n))
		}
		return r
	}
	depths := []string{}
	for n := 0; n <= 20; n++ {
		depths = append(depths, strconv.FormatFloat(float64(n)/2, 'f', 1, 64))
	}
	return map[string][]string{
		"plate_district": strings.Fields(plateDistricts),
		"tire_type":      {"Sommer", "Winter", "Ganzjahr"}, "rim_type": {"Aluminium", "Stahl", "Sonstige"},
		"width": ranges(125, 355, 10), "ratio": ranges(20, 85, 5), "inches": ranges(10, 24, 1), "load": ranges(82, 110, 1),
		"speed": {"T", "U", "H", "V", "W", "Y", "(Y)"}, "depth": depths,
	}
}

// NormalizeDepth converts a tread depth such as "7", "7,0" or "7.5" into the
// canonical form used by the form catalogue. Whole millimetre values imported
// from the legacy application therefore match the "7.0" dropdown entry.
func NormalizeDepth(value string) (string, bool) {
	raw := strings.ReplaceAll(strings.TrimSpace(value), ",", ".")
	number, err := strconv.ParseFloat(raw, 64)
	if err != nil || math.IsNaN(number) || math.IsInf(number, 0) || number < 0 || number > 10 {
		return "", false
	}
	if math.Abs(number*2-math.Round(number*2)) > 1e-9 {
		return "", false
	}
	return strconv.FormatFloat(number, 'f', 1, 64), true
}

func (s StorageInput) Place() string                { return fmt.Sprintf("%s.%d", s.Area, s.Number) }
func (s *StorageInput) Validate() map[string]string { return s.validate(true, true) }

// ValidateWheelChange keeps the strict field validation for a wheel change but
// allows an existing, legacy plate that predates the current district list.
// Ownership is still enforced against the stored claim in the database layer.
func (s *StorageInput) ValidateWheelChange() map[string]string { return s.validate(true, false) }

func (s *StorageInput) validate(details, requireValidPlate bool) map[string]string {
	e := map[string]string{}
	opts := StorageOptions()
	text := func(key string, p *string, required bool, max int) {
		*p = strings.TrimSpace(*p)
		if required && *p == "" {
			e[key] = "Pflichtfeld bitte ausfüllen."
		} else if utf8.RuneCountInString(*p) > max {
			e[key] = fmt.Sprintf("Höchstens %d Zeichen erlaubt.", max)
		}
	}
	choice := func(key, value, option string, required bool) {
		if value == "" && !required {
			return
		}
		for _, v := range opts[option] {
			if v == value {
				return
			}
		}
		e[key] = "Bitte einen gültigen Wert auswählen."
	}
	depth := func(key string, value *string) {
		*value = strings.TrimSpace(*value)
		if *value == "" {
			e[key] = "Pflichtfeld bitte ausfüllen."
			return
		}
		normalized, ok := NormalizeDepth(*value)
		if !ok {
			e[key] = "Bitte einen gültigen Wert auswählen."
			return
		}
		*value = normalized
	}
	text("name", &s.Name, true, 200)
	text("plate", &s.Plate, true, 30)
	s.Plate = strings.ToUpper(s.Plate)
	if requireValidPlate && !validPlate(s.Plate) {
		e["plate"] = "Bitte gültiges Landkreiskürzel, 1–2 Buchstaben und 1–4 Ziffern eingeben (optional E/H)."
	}
	text("model", &s.Model, details, 100)
	text("brand", &s.Brand, details, 80)
	text("mechanic", &s.Mechanic, false, 100)
	text("notes", &s.Notes, false, 2000)
	if details {
		choice("tire_type", s.TireType, "tire_type", true)
		choice("rim_type", s.RimType, "rim_type", !s.WithoutRims)
	}
	// Configured ranges are checked against SQLite inside the write transaction.
	if !storageAreaCode.MatchString(s.Area) {
		e["area"] = "Ungültiger Lagerbereich."
	}
	if s.Number < 1 || s.Number > 100000 {
		e["number"] = "Bitte eine gültige Lagernummer eingeben."
	}
	if !details {
		return e
	}
	for _, axle := range []struct {
		key  string
		size TireSize
	}{{"front", s.Front}, {"rear", s.Rear}} {
		for key, v := range map[string]string{"width": axle.size.Width, "ratio": axle.size.Ratio, "inches": axle.size.Inches, "load": axle.size.Load, "speed": axle.size.Speed} {
			choice(axle.key+"."+key, v, key, true)
		}
	}
	depth("front_depth", &s.FrontDepth)
	depth("rear_depth", &s.RearDepth)
	if s.WithoutRims {
		// Loose tires have no rims and therefore never carry rim accessories.
		s.Hubcaps, s.Bolts, s.Lock = Accessory{}, Accessory{}, Accessory{}
		return e
	}
	for _, a := range []struct {
		key string
		v   *Accessory
	}{{"hubcaps", &s.Hubcaps}, {"bolts", &s.Bolts}, {"lock", &s.Lock}} {
		text(a.key+".location", &a.v.Location, a.v.Present, 200)
		if !a.v.Present {
			a.v.Location = ""
		}
	}
	return e
}
