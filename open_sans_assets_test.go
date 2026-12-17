// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package main

import (
	"bytes"
	"testing"
)

func TestOpenSansAssetsEmbedded(t *testing.T) {
	for _, path := range []string{
		"web/fonts/OpenSans-Regular.ttf",
		"web/fonts/OpenSans-SemiBold.ttf",
		"web/fonts/OpenSans-Bold.ttf",
		"web/fonts/OpenSans-Italic.ttf",
		"web/fonts/OpenSans-BoldItalic.ttf",
	} {
		data, err := assets.ReadFile(path)
		if err != nil {
			t.Fatalf("%s not embedded: %v", path, err)
		}
		if len(data) < 100_000 || !bytes.Equal(data[:4], []byte{0, 1, 0, 0}) {
			t.Fatalf("%s does not look like a TrueType font", path)
		}
	}
	license, err := assets.ReadFile("web/fonts/OFL.txt")
	if err != nil || !bytes.Contains(license, []byte("SIL OPEN FONT LICENSE")) {
		t.Fatalf("Open Sans license missing or invalid: %v", err)
	}
}

func TestDocumentPrintAdminControlsAreEmbedded(t *testing.T) {
	admin, err := assets.ReadFile("web/admin.html")
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{
		"document-print-form", "document-print-enabled", "document-print-queue",
		"document-print-copies", "document-print-storage", "document-print-wheel-change",
		"document-print-reservation", "document-print-release",
	} {
		if !bytes.Contains(admin, []byte(`id="`+id+`"`)) {
			t.Errorf("admin.html is missing Belegdruck control %q", id)
		}
	}
	script, err := assets.ReadFile("web/js/admin.js")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(script, []byte("id:'document-print-wheel-change'")) {
		t.Fatal("Belegdruck JavaScript must map the wheel_change setting to the hyphenated HTML ID")
	}
}
