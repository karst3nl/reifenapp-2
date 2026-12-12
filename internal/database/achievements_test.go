// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"errors"
	"testing"
	"time"
)

func achievementByName(items []EmployeeAchievement, name string) (EmployeeAchievement, bool) {
	for _, item := range items {
		if item.Name == name {
			return item, true
		}
	}
	return EmployeeAchievement{}, false
}

func TestAchievementDefaultsAndEvaluation(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()

	items, err := ListAchievements(ctx, db, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 8 {
		t.Fatalf("default achievements = %d, want 8", len(items))
	}
	first, ok := achievementByName(items, "Erster Vorgang")
	if !ok || first.Icon != "star" || first.Metric != "total" || first.Threshold != 1 || !first.Active {
		t.Fatalf("first default: %#v", first)
	}
	if _, ok = achievementByName(items, "Lagermeister"); !ok {
		t.Fatal("Lagermeister missing")
	}

	anna, err := SaveEmployee(ctx, db, 0, "Anna Erfolg", "", true, 0, 500)
	if err != nil {
		t.Fatal(err)
	}
	stamp := "2026-11-01T12:00:00Z"
	employeeActivityEvent(t, db, 1, anna.ID, "storage", stamp, "recorded")
	employeeActivityEvent(t, db, 2, anna.ID, "storage", stamp, "recorded")
	employeeActivityEvent(t, db, 3, anna.ID, "wheel_change", stamp, "recorded")
	report, err := EmployeeActivityStats(ctx, db, time.Time{}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	activity := employeeActivityByID(report)[anna.ID]
	if activity.Total != 503 {
		t.Fatalf("employee total must include adjustment: %#v", activity)
	}
	active, err := ListAchievements(ctx, db, false)
	if err != nil {
		t.Fatal(err)
	}
	evaluated := EvaluateAchievements([]EmployeeActivity{activity}, active)
	progress := evaluated[anna.ID]
	if len(progress.Achievements) != 8 || progress.AchievementCount != 1 {
		t.Fatalf("evaluation: %#v", progress)
	}
	byName := map[string]AchievementProgress{}
	for _, item := range progress.Achievements {
		byName[item.Name] = item
	}
	if got := byName["Erster Vorgang"]; !got.Unlocked || got.Value != 3 || got.Progress != 1 {
		t.Fatalf("first progress: %#v", got)
	}
	if got := byName["Einlagerer"]; got.Unlocked || got.Value != 2 || got.Progress != 2.0/25.0 {
		t.Fatalf("storage progress: %#v", got)
	}
	if got := byName["Allrounder"]; got.Value != 3 || got.Unlocked {
		t.Fatalf("adjustment must be ignored: %#v", got)
	}
	if _, ok := evaluated[0]; ok {
		t.Fatal("unassigned pseudo employee must not receive achievements")
	}
}

func TestAchievementResetBaselines(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	anna, err := SaveEmployee(ctx, db, 0, "Anna Reset", "", true, 0, 500)
	if err != nil {
		t.Fatal(err)
	}
	bert, err := SaveEmployee(ctx, db, 0, "Bert Reset", "", true, 0)
	if err != nil {
		t.Fatal(err)
	}
	stamp := "2026-11-01T12:00:00Z"
	for number := 1; number <= 2; number++ {
		employeeActivityEvent(t, db, number, anna.ID, "storage", stamp, "recorded")
	}
	employeeActivityEvent(t, db, 3, anna.ID, "wheel_change", stamp, "recorded")
	employeeActivityEvent(t, db, 4, bert.ID, "storage", stamp, "recorded")

	definitions, err := ListAchievements(ctx, db, false)
	if err != nil {
		t.Fatal(err)
	}
	report, err := EmployeeActivityStats(ctx, db, time.Time{}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	activity := employeeActivityByID(report)[anna.ID]
	if activity.Total != 503 || activity.RecordedTotal != 3 || activity.AchievementResetAt != "" {
		t.Fatalf("initial activity: %#v", activity)
	}
	before := EvaluateAchievementsWithBaselines([]EmployeeActivity{activity}, definitions, nil)[anna.ID]
	if before.AchievementCount != 1 || before.Achievements[0].Value != 3 {
		t.Fatalf("initial progress: %#v", before)
	}

	reset, err := ResetEmployeeAchievements(ctx, db, anna.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reset.EmployeeID != anna.ID || reset.ResetAt == "" {
		t.Fatalf("reset result: %#v", reset)
	}
	if _, err = time.Parse(time.RFC3339Nano, reset.ResetAt); err != nil {
		t.Fatalf("reset timestamp: %v", err)
	}
	baselines, err := ListAchievementBaselines(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if got := baselines[anna.ID]; got.Storage != 2 || got.WheelChange != 1 || got.Reservation != 0 || got.Release != 0 || got.Relocation != 0 {
		t.Fatalf("baseline: %#v", got)
	}
	if _, ok := baselines[bert.ID]; ok {
		t.Fatal("untouched employee received a baseline")
	}
	if got := baselines[anna.ID].Value("total"); got != 3 {
		t.Fatalf("baseline total: %d", got)
	}

	afterResetReport, err := EmployeeActivityStats(ctx, db, time.Time{}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	afterReset := employeeActivityByID(afterResetReport)[anna.ID]
	if afterReset.Total != 503 || afterReset.RecordedTotal != 3 || afterReset.Adjustment != 500 {
		t.Fatalf("statistics must stay unchanged: %#v", afterReset)
	}
	if afterReset.AchievementResetAt != reset.ResetAt {
		t.Fatalf("reset timestamp missing in stats: %#v", afterReset)
	}
	evaluated := EvaluateAchievementsWithBaselines(afterResetReport.Items, definitions, baselines)
	if got := evaluated[anna.ID]; got.AchievementCount != 0 {
		t.Fatalf("progress not reset: %#v", got)
	}
	for _, item := range evaluated[anna.ID].Achievements {
		if item.Value != 0 || item.Unlocked {
			t.Fatalf("achievement not locked after reset: %#v", item)
		}
	}
	if got := evaluated[bert.ID]; got.AchievementCount != 1 || got.Achievements[0].Value != 1 {
		t.Fatalf("other employee changed: %#v", got)
	}

	for number := 5; number <= 14; number++ {
		employeeActivityEvent(t, db, number, anna.ID, "wheel_change", stamp, "recorded")
	}
	employeeActivityEvent(t, db, 15, anna.ID, "storage", stamp, "recorded")
	afterNewReport, err := EmployeeActivityStats(ctx, db, time.Time{}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	afterNew := employeeActivityByID(afterNewReport)[anna.ID]
	if afterNew.Total != 514 || afterNew.RecordedTotal != 14 {
		t.Fatalf("new operations not counted in statistics: %#v", afterNew)
	}
	evaluated = EvaluateAchievementsWithBaselines(afterNewReport.Items, definitions, baselines)
	newProgress := evaluated[anna.ID]
	if newProgress.AchievementCount != 2 {
		t.Fatalf("new operations after reset: %#v", newProgress)
	}
	byName := map[string]AchievementProgress{}
	for _, item := range newProgress.Achievements {
		byName[item.Name] = item
	}
	if got := byName["Erster Vorgang"]; !got.Unlocked || got.Value != 11 {
		t.Fatalf("total after reset must exclude adjustment and baseline: %#v", got)
	}
	if got := byName["Rädertauscher"]; !got.Unlocked || got.Value != 10 {
		t.Fatalf("wheel progress after reset: %#v", got)
	}

	var historyCount int
	if err = db.QueryRow("SELECT count(*) FROM history_events").Scan(&historyCount); err != nil {
		t.Fatal(err)
	}
	second, err := ResetEmployeeAchievements(ctx, db, anna.ID)
	if err != nil {
		t.Fatal(err)
	}
	if second.EmployeeID != anna.ID || second.ResetAt == "" {
		t.Fatalf("second reset: %#v", second)
	}
	baselines, err = ListAchievementBaselines(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if got := baselines[anna.ID]; got.Storage != 3 || got.WheelChange != 11 || got.Value("total") != 14 {
		t.Fatalf("second reset must overwrite baseline: %#v", got)
	}
	afterSecond, err := EmployeeActivityStats(ctx, db, time.Time{}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if got := employeeActivityByID(afterSecond)[anna.ID]; got.Total != 514 || got.RecordedTotal != 14 {
		t.Fatalf("second reset changed statistics: %#v", got)
	}
	if got := EvaluateAchievementsWithBaselines(afterSecond.Items, definitions, baselines)[anna.ID]; got.AchievementCount != 0 {
		t.Fatalf("second reset did not clear progress: %#v", got)
	}
	if got := EvaluateAchievementsWithBaselines(afterSecond.Items, definitions, baselines)[bert.ID]; got.AchievementCount != 1 {
		t.Fatalf("second reset touched other employee: %#v", got)
	}
	var historyAfter int
	if err = db.QueryRow("SELECT count(*) FROM history_events").Scan(&historyAfter); err != nil {
		t.Fatal(err)
	}
	if historyAfter != historyCount {
		t.Fatalf("history changed: %d -> %d", historyCount, historyAfter)
	}

	if _, err = ResetEmployeeAchievements(ctx, db, 9999); !errors.Is(err, ErrEmployeeNotFound) {
		t.Fatalf("missing employee accepted: %v", err)
	}
}

// TestAchievementCRUDAndRestore covers editing, revisions and default restore.
func TestAchievementCRUDAndRestore(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()

	input := AchievementDefinitionInput{
		Name: "Werkstattprofi", Description: "Fünf Relocationen.", Icon: "bolt",
		Metric: "relocation", Threshold: 5, SortOrder: 15, Active: true,
	}
	created, err := SaveAchievement(ctx, db, input)
	if err != nil {
		t.Fatal(err)
	}
	if created.ID == 0 || created.Revision != 1 || !created.Active {
		t.Fatalf("created: %#v", created)
	}
	if _, err = SaveAchievement(ctx, db, input); !errors.Is(err, ErrAchievementName) {
		t.Fatalf("duplicate name accepted: %v", err)
	}
	for _, invalid := range []AchievementDefinitionInput{
		{Name: "", Icon: "star", Metric: "total", Threshold: 1, Active: true},
		{Name: "Ungültig", Icon: "rocket", Metric: "total", Threshold: 1, Active: true},
		{Name: "Ungültig", Icon: "star", Metric: "unknown", Threshold: 1, Active: true},
		{Name: "Ungültig", Icon: "star", Metric: "total", Threshold: 0, Active: true},
		{Name: "Ungültig", Icon: "star", Metric: "total", Threshold: 1000001, Active: true},
	} {
		if _, err = SaveAchievement(ctx, db, invalid); !errors.Is(err, ErrAchievementInput) {
			t.Fatalf("invalid achievement %#v accepted: %v", invalid, err)
		}
	}

	input.ID, input.Revision = created.ID, created.Revision
	input.Name = "Werkstatt-Meister"
	input.Threshold = 7
	input.Active = false
	updated, err := SaveAchievement(ctx, db, input)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Name != "Werkstatt-Meister" || updated.Threshold != 7 || updated.Active || updated.Revision != 2 {
		t.Fatalf("updated: %#v", updated)
	}
	if _, err = SaveAchievement(ctx, db, input); !errors.Is(err, ErrAchievementRevision) {
		t.Fatalf("stale update accepted: %v", err)
	}
	active, err := ListAchievements(ctx, db, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := achievementByName(active, "Werkstatt-Meister"); ok {
		t.Fatal("inactive achievement listed as active")
	}
	all, err := ListAchievements(ctx, db, true)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := achievementByName(all, "Werkstatt-Meister"); !ok {
		t.Fatal("inactive achievement missing from full list")
	}
	if err = DeleteAchievement(ctx, db, updated.ID, updated.Revision-1); !errors.Is(err, ErrAchievementRevision) {
		t.Fatalf("stale delete accepted: %v", err)
	}
	if err = DeleteAchievement(ctx, db, updated.ID, updated.Revision); err != nil {
		t.Fatal(err)
	}
	if all, err = ListAchievements(ctx, db, true); err != nil || len(all) != 8 {
		t.Fatalf("after delete: %#v %v", all, err)
	}

	first, _ := achievementByName(all, "Erster Vorgang")
	if err = DeleteAchievement(ctx, db, first.ID, first.Revision); err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreDefaultAchievements(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if len(restored) != 8 {
		t.Fatalf("restored defaults: %d", len(restored))
	}
	if _, ok := achievementByName(restored, "Erster Vorgang"); !ok {
		t.Fatal("deleted default not restored")
	}

	season, _ := achievementByName(restored, "Saisonprofi")
	season.Name = "Saisonkenner"
	seasonInput := AchievementDefinitionInput{
		ID: season.ID, Name: season.Name, Description: season.Description,
		Icon: season.Icon, Metric: season.Metric, Threshold: season.Threshold,
		SortOrder: season.SortOrder, Active: season.Active, Revision: season.Revision,
	}
	if _, err = SaveAchievement(ctx, db, seasonInput); err != nil {
		t.Fatal(err)
	}
	restored, err = RestoreDefaultAchievements(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if len(restored) != 9 {
		t.Fatalf("rename should restore the default, got %d", len(restored))
	}
	if _, ok := achievementByName(restored, "Saisonprofi"); !ok {
		t.Fatal("renamed default not restored")
	}
	if _, ok := achievementByName(restored, "Saisonkenner"); !ok {
		t.Fatal("renamed achievement lost")
	}
	restored, err = RestoreDefaultAchievements(ctx, db)
	if err != nil || len(restored) != 9 {
		t.Fatalf("second restore must be idempotent: %d %v", len(restored), err)
	}
}
