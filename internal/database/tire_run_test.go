// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
)

func TestTireRunLeaderboardKeepsPersonalBest(t *testing.T) {
	ctx := context.Background()
	db, err := Open(filepath.Join(t.TempDir(), "tire-run.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	first, err := SaveEmployee(ctx, db, 0, "Alex Beispiel", "#a84308", true, 0)
	if err != nil {
		t.Fatal(err)
	}
	second, err := SaveEmployee(ctx, db, 0, "Berta Beispiel", "#2266aa", true, 0)
	if err != nil {
		t.Fatal(err)
	}
	items, err := ListTireRunLeaderboard(ctx, db)
	if err != nil || len(items) != 2 || items[0].Score != 0 || items[1].Score != 0 {
		t.Fatalf("initial leaderboard: %+v err=%v", items, err)
	}
	result, err := SaveTireRunScore(ctx, db, first.ID, 120)
	if err != nil || !result.Improved || result.Best.Score != 120 || result.Best.Name != first.Name || result.Best.AchievedAt == "" {
		t.Fatalf("first score: %+v err=%v", result, err)
	}
	previousStamp := result.Best.AchievedAt
	result, err = SaveTireRunScore(ctx, db, first.ID, 80)
	if err != nil || result.Improved || result.Best.Score != 120 || result.Best.AchievedAt != previousStamp {
		t.Fatalf("lower score replaced best: %+v err=%v", result, err)
	}
	if _, err = SaveTireRunScore(ctx, db, second.ID, 250); err != nil {
		t.Fatal(err)
	}
	result, err = SaveTireRunScore(ctx, db, first.ID, 300)
	if err != nil || !result.Improved || result.Best.Score != 300 {
		t.Fatalf("improved score: %+v err=%v", result, err)
	}
	items, err = ListTireRunLeaderboard(ctx, db)
	if err != nil || len(items) != 2 || items[0].EmployeeID != first.ID || items[0].Score != 300 || items[1].EmployeeID != second.ID || items[1].Score != 250 {
		t.Fatalf("ranked leaderboard: %+v err=%v", items, err)
	}
	for _, score := range []int64{0, -1, 1000001} {
		if _, err = SaveTireRunScore(ctx, db, first.ID, score); !errors.Is(err, ErrTireRunScore) {
			t.Fatalf("score %d accepted: %v", score, err)
		}
	}
	if _, err = SaveTireRunScore(ctx, db, 99999, 10); !errors.Is(err, ErrEmployeeChoice) {
		t.Fatalf("unknown employee accepted: %v", err)
	}
	second, err = SaveEmployee(ctx, db, second.ID, second.Name, second.Color, false, second.Revision)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = SaveTireRunScore(ctx, db, second.ID, 400); !errors.Is(err, ErrEmployeeChoice) {
		t.Fatalf("inactive employee accepted: %v", err)
	}
}

func TestTireRunMigrationCreatesLeaderboard(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "tire-run-migration.sqlite")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.ExecContext(ctx, "DROP TABLE tire_run_scores"); err != nil {
		t.Fatal(err)
	}
	if _, err = db.ExecContext(ctx, "DELETE FROM schema_migrations WHERE version=?", currentSchema); err != nil {
		t.Fatal(err)
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = OpenWithMigration(path, true)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var table string
	if err = db.QueryRowContext(ctx, "SELECT name FROM sqlite_master WHERE type='table' AND name='tire_run_scores'").Scan(&table); err != nil || table != "tire_run_scores" {
		t.Fatalf("leaderboard table: %q err=%v", table, err)
	}
}
