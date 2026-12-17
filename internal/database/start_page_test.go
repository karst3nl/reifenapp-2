// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"errors"
	"testing"
)

func startPageButtonByKey(settings StartPageSettings, key string) (StartPageButton, bool) {
	for _, button := range settings.Buttons {
		if button.Key == key {
			return button, true
		}
	}
	return StartPageButton{}, false
}

func TestStartPageDefaultsReadAndSave(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()

	settings, err := ReadStartPageSettings(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if settings.Revision != 3 || len(settings.Buttons) != 6 {
		t.Fatalf("unexpected defaults: %#v", settings)
	}
	wantOrder := []string{"wheel_change", "storage", "release", "reservation", "history", "relocation"}
	for index, key := range wantOrder {
		if settings.Buttons[index].Key != key || !settings.Buttons[index].Visible || settings.Buttons[index].Kind != "builtin" {
			t.Fatalf("button %d: %#v", index, settings.Buttons[index])
		}
	}

	settings.Buttons[0].Label = "  Radwechsel neu  "
	settings.Buttons = append(settings.Buttons, StartPageButton{
		Key: "workshop", Label: "Werkstatt", Icon: "crown", Kind: "custom",
		URL: "https://example.invalid/werkstatt", Visible: true,
	})
	saved, err := SaveStartPageSettings(ctx, db, settings)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Revision != 4 || saved.Buttons[0].Label != "Radwechsel neu" {
		t.Fatalf("unexpected saved settings: %#v", saved)
	}
	readBack, err := ReadStartPageSettings(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if readBack.Revision != 4 || len(readBack.Buttons) != 7 {
		t.Fatalf("read back: %#v", readBack)
	}
	if _, ok := startPageButtonByKey(readBack, "admin"); ok {
		t.Fatal("built-in admin button must not exist")
	}
	if _, err = SaveStartPageSettings(ctx, db, settings); !errors.Is(err, ErrStartPageRevision) {
		t.Fatalf("stale revision accepted: %v", err)
	}
}

func TestStartPageValidation(t *testing.T) {
	valid := StartPageButton{Key: "storage", Label: "Neueinlagerung", Icon: "box", Kind: "builtin", Action: "storage", Visible: true}
	tests := []struct {
		name    string
		buttons []StartPageButton
	}{
		{"leer", []StartPageButton{}},
		{"nicht sichtbar", []StartPageButton{{Key: "storage", Label: "Lager", Icon: "box", Kind: "builtin", Action: "storage", Visible: false}}},
		{"leeres Label", []StartPageButton{{Key: "a", Label: "   ", Icon: "box", Kind: "builtin", Action: "storage", Visible: true}}},
		{"Label zu lang", []StartPageButton{{Key: "a", Label: "12345678901234567890123456789012345678901", Icon: "box", Kind: "builtin", Action: "storage", Visible: true}}},
		{"doppelte Aktion", []StartPageButton{valid, valid}},
		{"unbekanntes Icon", []StartPageButton{{Key: "a", Label: "Test", Icon: "rocket", Kind: "builtin", Action: "storage", Visible: true}}},
		{"unbekannte Aktion", []StartPageButton{{Key: "a", Label: "Test", Icon: "box", Kind: "builtin", Action: "delete_all", Visible: true}}},
		{"unbekannte Zielart", []StartPageButton{{Key: "a", Label: "Test", Icon: "box", Kind: "external", Action: "storage", Visible: true}}},
		{"custom ohne URL", []StartPageButton{{Key: "a", Label: "Test", Icon: "link", Kind: "custom", Visible: true}}},
		{"javascript", []StartPageButton{{Key: "a", Label: "Test", Icon: "link", Kind: "custom", URL: "javascript:alert(1)", Visible: true}}},
		{"data", []StartPageButton{{Key: "a", Label: "Test", Icon: "link", Kind: "custom", URL: "data:text/html,<h1>x</h1>", Visible: true}}},
		{"ftp", []StartPageButton{{Key: "a", Label: "Test", Icon: "link", Kind: "custom", URL: "ftp://example.invalid/x", Visible: true}}},
		{"protokollrelativ", []StartPageButton{{Key: "a", Label: "Test", Icon: "link", Kind: "custom", URL: "//example.invalid/x", Visible: true}}},
	}
	for _, test := range tests {
		if _, err := validateStartPageButtons(test.buttons); !errors.Is(err, ErrStartPageInput) {
			t.Fatalf("%s accepted: %v", test.name, err)
		}
	}

	tooMany := make([]StartPageButton, 0, startPageMaxButtons+1)
	for index := 0; index <= startPageMaxButtons; index++ {
		button := valid
		button.Key = "button-" + string(rune('a'+index))
		tooMany = append(tooMany, button)
	}
	tooMany[1].Action = "release"
	tooMany[1].Key = "release"
	tooMany[1].Label = "Auslagerung"
	tooMany[1].Icon = "release"
	tooMany[2].Action = "reservation"
	tooMany[2].Key = "reservation"
	tooMany[2].Label = "Reservierung"
	tooMany[2].Icon = "calendar"
	for index := 3; index < len(tooMany); index++ {
		tooMany[index].Action = "history"
		tooMany[index].Key = "history-" + string(rune('a'+index))
		tooMany[index].Label = "Historie"
		tooMany[index].Icon = "history"
	}
	if _, err := validateStartPageButtons(tooMany); !errors.Is(err, ErrStartPageInput) {
		t.Fatalf("too many buttons accepted: %v", err)
	}

	validCustom := []StartPageButton{{Key: "a", Label: "Werkstatt", Icon: "crown", Kind: "custom", URL: "/history.html", Visible: true}}
	if _, err := validateStartPageButtons(validCustom); err != nil {
		t.Fatalf("valid custom button rejected: %v", err)
	}
	validGame := []StartPageButton{{Key: "tire_run", Label: "Reifenlauf", Icon: "wheel", Kind: "builtin", Action: "tire_run", Visible: true}}
	if _, err := validateStartPageButtons(validGame); err != nil {
		t.Fatalf("valid game button rejected: %v", err)
	}
}

func TestStartPageLegacyInteractiveButtonNormalized(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()

	layout := `{"buttons":[
		{"key":"wheel_change","label":"Radwechsel","icon":"wheel","kind":"builtin","action":"wheel_change","url":"","visible":true},
		{"key":"interactive_wheel_change","label":"Interaktive Radwechsel","icon":"interactive","kind":"builtin","action":"interactive_wheel_change","url":"","visible":true},
		{"key":"storage","label":"Neueinlagerung","icon":"box","kind":"builtin","action":"storage","url":"","visible":true}
	]}`
	if _, err := db.Exec("UPDATE start_page_settings SET layout=?,revision=2 WHERE id=1", layout); err != nil {
		t.Fatal(err)
	}
	settings, err := ReadStartPageSettings(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if len(settings.Buttons) != 2 {
		t.Fatalf("legacy duplicate not removed: %#v", settings.Buttons)
	}
	if settings.Buttons[0].Action != "wheel_change" || settings.Buttons[0].Key != "wheel_change" {
		t.Fatalf("standard wheel change lost: %#v", settings.Buttons[0])
	}
	for _, button := range settings.Buttons {
		if button.Action == "interactive_wheel_change" || button.Key == "interactive_wheel_change" {
			t.Fatalf("legacy test button still present: %#v", button)
		}
	}

	onlyLegacy := `{"buttons":[{"key":"interactive_wheel_change","label":"Interaktive Radwechsel","icon":"interactive","kind":"builtin","action":"interactive_wheel_change","url":"","visible":true}]}`
	if _, err = db.Exec("UPDATE start_page_settings SET layout=?,revision=3 WHERE id=1", onlyLegacy); err != nil {
		t.Fatal(err)
	}
	settings, err = ReadStartPageSettings(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if len(settings.Buttons) != 1 {
		t.Fatalf("legacy layout: %#v", settings.Buttons)
	}
	button := settings.Buttons[0]
	if button.Key != "wheel_change" || button.Action != "wheel_change" || button.Label != "Radwechsel" || button.Icon != "wheel" {
		t.Fatalf("legacy button not normalized: %#v", button)
	}
}
