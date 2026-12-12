// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"errors"
	"testing"
)

func TestSoftwareUpdateRepositoryCanBeChangedAndValidated(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	settings, err := ReadSoftwareUpdateSettings(ctx, db)
	if err != nil || settings.Repository != "karst3nl/reifenapp-2" || settings.Revision < 1 {
		t.Fatal(settings, err)
	}
	settings.Repository = "https://github.com/example/workshop.git"
	saved, err := SaveSoftwareUpdateSettings(ctx, db, settings)
	if err != nil || saved.Repository != "example/workshop" || saved.Revision != settings.Revision+1 {
		t.Fatal(saved, err)
	}
	for _, invalid := range []string{"http://github.com/example/workshop", "https://example.com/owner/repo", "owner", "../repo", "owner/repo/path", "owner/repo?x=1"} {
		if _, err = NormalizeGitHubRepository(invalid); !errors.Is(err, ErrInvalidUpdateRepository) {
			t.Fatalf("invalid repository accepted: %q, err=%v", invalid, err)
		}
	}
	if _, err = SaveSoftwareUpdateSettings(ctx, db, settings); !errors.Is(err, ErrUpdateRepositoryRevision) {
		t.Fatal("stale revision accepted:", err)
	}
}
