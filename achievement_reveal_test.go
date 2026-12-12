// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package main

import (
	"strings"
	"testing"
)

func TestAchievementRevealAssets(t *testing.T) {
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
		`id="achievement-reveal"`,
		`/css/achievement-reveal.css?v=`,
		`/js/achievement-reveal.js?v=`,
	} {
		if !strings.Contains(home, want) {
			t.Fatalf("start page missing %q", want)
		}
	}
	if !strings.Contains(read("web/js/employee-chart.js"), "AchievementReveal?.observe") {
		t.Fatal("employee chart does not feed the reveal queue")
	}
	admin := read("web/admin.html")
	for _, want := range []string{
		`id="achievement-reveal"`,
		`/css/achievement-reveal.css?v=`,
		`/js/achievement-reveal.js?v=`,
		`id="achievement-preview-reveal"`,
		`Animation testen`,
	} {
		if !strings.Contains(admin, want) {
			t.Fatalf("admin page missing %q", want)
		}
	}
	if !strings.Contains(read("web/js/admin.js"), "AchievementReveal.preview") {
		t.Fatal("admin preview button is not wired")
	}
	for _, page := range []string{
		"web/history.html",
		"web/ranking.html",
		"web/release.html",
		"web/reservation.html",
		"web/storage.html",
		"web/wheel-change.html",
	} {
		if strings.Contains(read(page), "achievement-reveal.js") {
			t.Fatalf("%s must not load the start-page achievement reveal", page)
		}
	}
}
