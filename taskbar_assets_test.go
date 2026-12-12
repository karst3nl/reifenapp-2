// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package main

import (
	"regexp"
	"strings"
	"testing"
)

func TestTaskbarAssetsConsistentAcrossPages(t *testing.T) {
	pages := []string{
		"index.html",
		"admin.html",
		"history.html",
		"ranking.html",
		"release.html",
		"reservation.html",
		"storage.html",
		"wheel-change.html",
		"relocation.html",
		"lizenz.html",
	}
	checks := []struct {
		name string
		re   *regexp.Regexp
	}{
		{"Taskleisten-CSS", regexp.MustCompile(`/css/taskbar\.css\?v=([A-Za-z0-9._-]+)`)},
		{"Taskleisten-JavaScript", regexp.MustCompile(`/js/taskbar\.js\?v=([A-Za-z0-9._-]+)`)},
		{"Systemstatus-JavaScript", regexp.MustCompile(`/js/system-status\.js\?v=([A-Za-z0-9._-]+)`)},
	}
	versions := make(map[string]string, len(checks))
	for _, page := range pages {
		contentBytes, err := assets.ReadFile("web/" + page)
		if err != nil {
			t.Fatalf("%s lesen: %v", page, err)
		}
		content := string(contentBytes)
		if count := strings.Count(content, `id="app-taskbar"`); count != 1 {
			t.Errorf("%s enthält %d Taskleisten-Container statt eines", page, count)
		}
		if !strings.Contains(content, `class="legal-footer"`) {
			t.Errorf("%s enthält keinen Lizenzhinweis (legal-footer)", page)
		}
		for _, check := range checks {
			matches := check.re.FindAllStringSubmatch(content, -1)
			if len(matches) != 1 {
				t.Errorf("%s enthält %d Verweise auf %s statt eines", page, len(matches), check.name)
				continue
			}
			version := matches[0][1]
			if expected, ok := versions[check.name]; ok && version != expected {
				t.Errorf("%s verwendet %s-Version %q statt %q", page, check.name, version, expected)
				continue
			}
			versions[check.name] = version
		}
	}
}
