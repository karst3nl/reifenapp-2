// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"testing"
)

func TestTreadWarningOverviewLifecycle(t *testing.T) {
	ctx := context.Background()
	db := testDB(t)
	low := storageExample()
	low.Notes = "" // isolate profile warnings from note warnings
	low.FrontDepth = "4.0"
	low.RearDepth = "3.5"
	claim, err := CreateStorage(ctx, db, low)
	if err != nil {
		t.Fatal(err)
	}
	healthy := storageExample()
	healthy.Number = 3
	healthy.Notes = ""
	if _, err = CreateStorage(ctx, db, healthy); err != nil {
		t.Fatal(err)
	}
	reserved := reservationInput()
	reserved.Number = 4
	if _, err = CreateReservation(ctx, db, reserved); err != nil {
		t.Fatal(err)
	}
	rows, err := TreadWarnings(ctx, db, true)
	if err != nil || len(rows) != 1 || len(rows[0].TreadWarnings) != 2 || rows[0].Place != low.Place() {
		t.Fatal(rows, err)
	}
	found, err := Search(ctx, db, low.Place())
	if err != nil || len(found) != 1 || len(found[0].TreadWarnings) != 2 {
		t.Fatal("search differs", found, err)
	}
	if err = ReleaseStorage(ctx, db, low.Area, low.Number, claim, ""); err != nil {
		t.Fatal(err)
	}
	rows, err = TreadWarnings(ctx, db, true)
	if err != nil || len(rows) != 0 {
		t.Fatal("released still counted", rows, err)
	}
	rows, err = TreadWarnings(ctx, db, false)
	if err != nil || len(rows) != 2 || rows[0].Operation != "release" {
		t.Fatal("history omitted", rows, err)
	}
	healthy.Number = low.Number
	if _, err = CreateWheelChange(ctx, db, healthy); err != nil {
		t.Fatal(err)
	}
	rows, err = TreadWarnings(ctx, db, true)
	if err != nil || len(rows) != 0 {
		t.Fatal("history leaks into healthy replacement", rows, err)
	}
	low.Number = 5
	if _, err = CreateWheelChange(ctx, db, low); err != nil {
		t.Fatal(err)
	}
	rows, err = TreadWarnings(ctx, db, true)
	if err != nil || len(rows) != 1 || rows[0].Operation != "wheel_change" {
		t.Fatal(rows, err)
	}
}

func TestActiveWarningsFollowCurrentStockEdits(t *testing.T) {
	ctx := context.Background()
	db := testDB(t)
	employee, err := SaveEmployee(ctx, db, 0, "Fiktiv Warnung", "", true, 0)
	if err != nil {
		t.Fatal(err)
	}
	input := storageExample()
	input.Notes = "Alter Warnhinweis"
	input.FrontDepth = "3.0"
	input.RearDepth = "3.5"
	claim, err := CreateStorage(ctx, db, input)
	if err != nil {
		t.Fatal(err)
	}
	count, axles, err := TreadWarningSummary(ctx, db)
	if err != nil || count != 1 || axles != 2 {
		t.Fatalf("initial warning: count=%d axles=%d err=%v", count, axles, err)
	}
	record, err := GetStockRecord(ctx, db, claim)
	if err != nil {
		t.Fatal(err)
	}
	updated := record.Input
	updated.Notes = ""
	updated.FrontDepth = "6.5"
	updated.RearDepth = "7.0"
	updated.EmployeeID = employee.ID
	if _, err = UpdateStockRecord(ctx, db, claim, record.Revision, updated, map[string]bool{"hubcaps": true, "bolts": true, "lock": true}); err != nil {
		t.Fatal(err)
	}
	count, axles, err = TreadWarningSummary(ctx, db)
	if err != nil || count != 0 || axles != 0 {
		t.Fatalf("edited stock still warns: count=%d axles=%d err=%v", count, axles, err)
	}
	page, err := TreadWarningPage(ctx, db, true, "")
	if err != nil || len(page.Items) != 0 {
		t.Fatalf("active warning page still contains the edited set: %+v %v", page.Items, err)
	}
	history, err := TreadWarningPage(ctx, db, false, "")
	if err != nil || len(history.Items) != 1 || history.Items[0].Operation != "storage" {
		t.Fatalf("historical warning must remain available: %+v %v", history.Items, err)
	}
}

func TestNoteWarningsCountOnceAndStayProfileAxles(t *testing.T) {
	ctx := context.Background()
	db := testDB(t)
	noteOnly := storageExample() // healthy depths plus the default note
	noteOnly.FrontDepth = "6.5"
	noteOnly.RearDepth = "7.0"
	claim, err := CreateStorage(ctx, db, noteOnly)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := TreadWarnings(ctx, db, true)
	if err != nil || len(rows) != 1 || rows[0].Place != noteOnly.Place() || len(rows[0].TreadWarnings) != 0 {
		t.Fatalf("note-only warning: %+v %v", rows, err)
	}
	count, axles, err := TreadWarningSummary(ctx, db)
	if err != nil || count != 1 || axles != 0 {
		t.Fatalf("note-only summary: count=%d axles=%d err=%v", count, axles, err)
	}

	both := storageExample()
	both.Number = 3
	both.FrontDepth = "3.0"
	both.RearDepth = "6.0"
	if _, err = CreateStorage(ctx, db, both); err != nil {
		t.Fatal(err)
	}
	rows, err = TreadWarnings(ctx, db, true)
	if err != nil || len(rows) != 2 {
		t.Fatalf("profile plus note rows: %+v %v", rows, err)
	}
	for _, row := range rows {
		if row.Place == both.Place() && len(row.TreadWarnings) != 1 {
			t.Fatalf("profile plus note tread warnings: %+v", row)
		}
	}
	count, axles, err = TreadWarningSummary(ctx, db)
	if err != nil || count != 2 || axles != 1 {
		t.Fatalf("profile plus note summary: count=%d axles=%d err=%v", count, axles, err)
	}

	if err = ReleaseStorage(ctx, db, noteOnly.Area, noteOnly.Number, claim, ""); err != nil {
		t.Fatal(err)
	}
	count, axles, err = TreadWarningSummary(ctx, db)
	if err != nil || count != 1 || axles != 1 {
		t.Fatalf("released note summary: count=%d axles=%d err=%v", count, axles, err)
	}
	rows, err = TreadWarnings(ctx, db, true)
	if err != nil || len(rows) != 1 || rows[0].Place != both.Place() {
		t.Fatalf("released note still active: %+v %v", rows, err)
	}
	rows, err = TreadWarnings(ctx, db, false)
	if err != nil {
		t.Fatal(err)
	}
	var storageSeen, releaseSeen bool
	for _, row := range rows {
		if row.Place == noteOnly.Place() && row.Operation == "storage" {
			storageSeen = true
		}
		if row.Place == noteOnly.Place() && row.Operation == "release" {
			releaseSeen = true
		}
	}
	if !storageSeen || !releaseSeen {
		t.Fatalf("released note missing from history: %+v", rows)
	}
}
