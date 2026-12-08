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
