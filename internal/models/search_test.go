// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package models

import (
	"encoding/json"
	"testing"
)

func TestSearchDetailsAcceptBooleanAndNumericWithoutRims(t *testing.T) {
	for _, tc := range []struct {
		payload string
		want    bool
	}{
		{`{"without_rims":true,"release_notes":"Auslagerung fiktiv"}`, true},
		{`{"without_rims":false}`, false},
		{`{"without_rims":1,"release_notes":"Auslagerung fiktiv"}`, true},
		{`{"without_rims":0}`, false},
		{`{}`, false},
	} {
		var details SearchDetails
		if err := json.Unmarshal([]byte(tc.payload), &details); err != nil {
			t.Fatal(err)
		}
		if details.WithoutRims != tc.want {
			t.Fatalf("%s: without_rims = %v", tc.payload, details.WithoutRims)
		}
		if tc.want && details.ReleaseNotes != "Auslagerung fiktiv" {
			t.Fatalf("release notes lost: %+v", details)
		}
	}
}
