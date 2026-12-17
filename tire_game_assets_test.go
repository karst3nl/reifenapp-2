// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package main

import (
	"strings"
	"testing"
)

func TestTireGameAssets(t *testing.T) {
	read := func(path string) string {
		t.Helper()
		data, err := assets.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	home := read("web/index.html")
	for _, want := range []string{
		`id="tire-game-dialog"`,
		`id="tire-game-backdrop"`,
		`data-capital="mainz"`,
		`id="tire-game-location"`,
		`id="tire-game-canvas"`,
		`id="tire-game-employee"`,
		`id="tire-game-leaderboard-list"`,
		`/css/tire-game.css?v=`,
		`/js/tire-game.js?v=`,
	} {
		if !strings.Contains(home, want) {
			t.Fatalf("start page missing %q", want)
		}
	}
	startPage := read("web/js/start-page.js")
	if !strings.Contains(startPage, "case 'tire_run'") || !strings.Contains(startPage, "tire-game-open") {
		t.Fatal("start-page action does not open the game")
	}
	game := read("web/js/tire-game.js")
	for _, slide := range []string{
		"mainz-dom.webp", "mainz-schloss.webp", "mainz-altstadt.webp", "mainz-rhein.webp",
		"mainz-marktbrunnen.webp", "mainz-dom-nacht.webp", "mainz-marktplatz.webp", "mainz-bruecke.webp",
	} {
		if !strings.Contains(game, slide) {
			t.Fatalf("game slideshow missing %s", slide)
		}
		data, err := assets.ReadFile("web/images/tire-game/" + slide)
		if err != nil || len(data) < 1000 {
			t.Fatalf("slide %s missing or empty: bytes=%d err=%v", slide, len(data), err)
		}
	}
	if !strings.Contains(read("web/js/admin.js"), "['tire_run','Reifenlauf (Mini-Spiel)']") {
		t.Fatal("overlay manager does not offer the game action")
	}
	for _, page := range []string{
		"web/history.html", "web/ranking.html", "web/release.html", "web/reservation.html",
		"web/storage.html", "web/wheel-change.html", "web/relocation.html", "web/lizenz.html",
	} {
		if strings.Contains(read(page), "tire-game.js") {
			t.Fatalf("%s must not load the start-page game", page)
		}
	}
}
