package database

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
)

func TestEmployeeLifecycleAndValidation(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "employees.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()

	anna, err := SaveEmployee(ctx, db, 0, "  Anna   Beispiel  ", true, 0)
	if err != nil {
		t.Fatal(err)
	}
	if anna.Name != "Anna Beispiel" || !anna.Active || anna.Revision != 1 {
		t.Fatalf("unexpected employee: %#v", anna)
	}
	if _, err = SaveEmployee(ctx, db, 0, "anna beispiel", true, 0); !errors.Is(err, ErrEmployeeName) {
		t.Fatalf("duplicate name accepted: %v", err)
	}
	if _, err = SaveEmployee(ctx, db, 0, "   ", true, 0); !errors.Is(err, ErrEmployeeInput) {
		t.Fatalf("empty name accepted: %v", err)
	}

	active, err := ListEmployees(ctx, db, false)
	if err != nil || len(active) != 1 || active[0].ID != anna.ID {
		t.Fatalf("active list: %#v %v", active, err)
	}
	if err = RequireEmployee(ctx, db, anna.ID); err != nil {
		t.Fatal(err)
	}
	if err = RequireEmployee(ctx, db, 9999); !errors.Is(err, ErrEmployeeChoice) {
		t.Fatalf("missing employee accepted: %v", err)
	}

	renamed, err := SaveEmployee(ctx, db, anna.ID, "Anna Muster", true, anna.Revision)
	if err != nil {
		t.Fatal(err)
	}
	if renamed.Revision != 2 || renamed.Name != "Anna Muster" {
		t.Fatalf("unexpected rename: %#v", renamed)
	}
	if _, err = SaveEmployee(ctx, db, anna.ID, "Anna Muster", true, anna.Revision); !errors.Is(err, ErrEmployeeChanged) {
		t.Fatalf("stale revision accepted: %v", err)
	}

	if _, err = SaveEmployee(ctx, db, renamed.ID, renamed.Name, false, renamed.Revision); !errors.Is(err, ErrEmployeeLast) {
		t.Fatalf("last active employee deactivated: %v", err)
	}
	bert, err := SaveEmployee(ctx, db, 0, "Bert Beispiel", true, 0)
	if err != nil {
		t.Fatal(err)
	}
	deactivated, err := SaveEmployee(ctx, db, renamed.ID, renamed.Name, false, renamed.Revision)
	if err != nil || deactivated.Active {
		t.Fatalf("deactivate: %#v %v", deactivated, err)
	}
	if err = RequireEmployee(ctx, db, deactivated.ID); !errors.Is(err, ErrEmployeeChoice) {
		t.Fatalf("inactive employee accepted: %v", err)
	}
	all, err := ListEmployees(ctx, db, true)
	if err != nil || len(all) != 2 {
		t.Fatalf("all list: %#v %v", all, err)
	}
	active, err = ListEmployees(ctx, db, false)
	if err != nil || len(active) != 1 || active[0].ID != bert.ID {
		t.Fatalf("active after deactivate: %#v %v", active, err)
	}
}

func TestEmployeeActivityStats(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "employee-stats.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()

	anna, err := SaveEmployee(ctx, db, 0, "Anna Statistik", true, 0)
	if err != nil {
		t.Fatal(err)
	}
	bert, err := SaveEmployee(ctx, db, 0, "Bert Statistik", true, 0)
	if err != nil {
		t.Fatal(err)
	}

	annaInput := storageExample()
	annaInput.Name = "Fiktiv Anna Kunde"
	annaInput.EmployeeID = anna.ID
	annaClaim, err := CreateStorage(ctx, db, annaInput)
	if err != nil {
		t.Fatal(err)
	}
	bertInput := storageExample()
	bertInput.Number = 3
	bertInput.EmployeeID = bert.ID
	if _, err = CreateStorage(ctx, db, bertInput); err != nil {
		t.Fatal(err)
	}
	unassigned := storageExample()
	unassigned.Number = 4
	if _, err = CreateStorage(ctx, db, unassigned); err != nil {
		t.Fatal(err)
	}
	if err = ReleaseStorage(ctx, db, annaInput.Area, annaInput.Number, annaClaim, anna.ID); err != nil {
		t.Fatal(err)
	}

	report, err := EmployeeActivityStats(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	byID := map[int64]EmployeeActivity{}
	for _, item := range report.Items {
		byID[item.EmployeeID] = item
	}
	if got := byID[anna.ID]; got.Storage != 1 || got.Release != 1 || got.Total != 2 || got.Name != "Anna Statistik" {
		t.Fatalf("anna stats: %#v", got)
	}
	if got := byID[bert.ID]; got.Storage != 1 || got.Total != 1 {
		t.Fatalf("bert stats: %#v", got)
	}
	if got := byID[0]; got.Storage != 1 || got.Total != 1 || got.Name != "Nicht zugeordnet" {
		t.Fatalf("unassigned stats: %#v", got)
	}

	results, err := Search(ctx, db, annaInput.Name)
	if err != nil || len(results) != 2 {
		t.Fatalf("unexpected search results: %#v %v", results, err)
	}
	for _, result := range results {
		if result.Employee != "Anna Statistik" {
			t.Fatalf("employee not joined in search: %#v", result)
		}
	}
}
