// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"testing"

	"github.com/karst3nl/reifenapp-2/internal/models"
	"github.com/karst3nl/reifenapp-2/internal/receipts"
)

func TestDocumentPrintConfigurationAndOutbox(t *testing.T) {
	ctx := context.Background()
	db := testDB(t)
	c, err := DocumentPrintConfiguration(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if c.Revision != 1 || c.Settings.Version != 1 || c.Settings.Enabled {
		t.Fatalf("unexpected defaults: %+v", c)
	}
	c.Settings.Enabled = true
	c.Settings.Queue = "A4_Buero"
	c.Settings.Copies = 3
	if err = SaveDocumentPrintConfiguration(ctx, db, c); err != nil {
		t.Fatal(err)
	}
	if err = SaveDocumentPrintConfiguration(ctx, db, c); err != ErrDocumentPrintRevision {
		t.Fatal("revision bypass", err)
	}
	c, err = LoadDocumentPrintConfiguration(ctx, db)
	if err != nil || c.Revision != 2 || c.Settings.Copies != 3 || c.Settings.Queue != "A4_Buero" {
		t.Fatal(c, err)
	}

	input := storageExample()
	input.Number = 30
	claim, err := CreateStorage(ctx, db, input)
	if err != nil {
		t.Fatal(err)
	}
	id, err := DocumentJobForClaim(ctx, db, claim, "storage")
	if err != nil || id < 1 {
		t.Fatal("storage operation did not enqueue", id, err)
	}
	j, err := DocumentJobStatus(ctx, db, id)
	if err != nil || j.Status != "pending" || j.Settings.Copies != 3 || j.Receipt.Name != input.Name || j.EventID == 0 {
		t.Fatal(j, err)
	}

	// Configuration is snapshotted; later edits must not alter queued jobs.
	c, err = LoadDocumentPrintConfiguration(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	c.Settings.Copies = 5
	if err = SaveDocumentPrintConfiguration(ctx, db, c); err != nil {
		t.Fatal(err)
	}
	j, err = DocumentJobStatus(ctx, db, id)
	if err != nil || j.Settings.Copies != 3 {
		t.Fatal("snapshot changed", j, err)
	}

	reservation := reservationInput()
	reservation.Number = 31
	reservationClaim, err := CreateReservation(ctx, db, reservation)
	if err != nil {
		t.Fatal(err)
	}
	if rid, err := DocumentJobForClaim(ctx, db, reservationClaim, "reservation"); err != nil || rid < 1 {
		t.Fatal("reservation missing", rid, err)
	}

	c, err = LoadDocumentPrintConfiguration(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	c.Settings.Storage = false
	if err = SaveDocumentPrintConfiguration(ctx, db, c); err != nil {
		t.Fatal(err)
	}
	input.Number = 32
	disabledClaim, err := CreateStorage(ctx, db, input)
	if err != nil {
		t.Fatal(err)
	}
	if did, err := DocumentJobForClaim(ctx, db, disabledClaim, "storage"); err != nil || did != 0 {
		t.Fatal("disabled operation enqueued", did, err)
	}

	claimed, err := ClaimDocumentJob(ctx, db)
	if err != nil || claimed.ID != id || claimed.Attempts != 1 {
		t.Fatal(claimed, err)
	}
	if err = RecoverDocumentJobs(ctx, db); err != nil {
		t.Fatal(err)
	}
	j, err = DocumentJobStatus(ctx, db, id)
	if err != nil || j.Status != "uncertain" {
		t.Fatal(j, err)
	}
	if err = UpdateDocumentJob(ctx, db, id, true); err != nil {
		t.Fatal(err)
	}
	j, err = DocumentJobStatus(ctx, db, id)
	if err != nil || j.Status != "pending" || j.Settings.Copies != 5 {
		t.Fatal("retry must use current config", j, err)
	}
	if err = UpdateDocumentJob(ctx, db, id, false); err != nil {
		t.Fatal(err)
	}

	testSettings := models.DefaultDocumentPrintSettings()
	testSettings.Queue = "A4_Buero"
	testID, err := TestDocumentJob(ctx, db, testSettings, receipts.ExampleReceipt("storage"))
	if err != nil {
		t.Fatal(err)
	}
	testJob, err := DocumentJobStatus(ctx, db, testID)
	if err != nil || testJob.EventID != 0 || testJob.Status != "pending" {
		t.Fatal(testJob, err)
	}
}

func TestDocumentPrintAlertQuery(t *testing.T) {
	ctx := context.Background()
	db := testDB(t)
	settings := models.DefaultDocumentPrintSettings()
	settings.Queue = "A4_Buero"
	id, err := TestDocumentJob(ctx, db, settings, receipts.ExampleReceipt("storage"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.ExecContext(ctx, "UPDATE document_print_jobs SET status='failed',message='Testfehler' WHERE id=?", id); err != nil {
		t.Fatal(err)
	}
	alerts, err := RecentDocumentPrintProblems(ctx, db, 10)
	if err != nil || len(alerts) != 1 || alerts[0].Kind != "document" || alerts[0].Status != "failed" || alerts[0].Message != "Testfehler" {
		t.Fatal(alerts, err)
	}

	labelSettings := models.DefaultLabelSettings()
	labelSettings.Queue = "Argox_USB"
	labelID, err := TestLabelJob(ctx, db, labelSettings, receipts.ExampleReceipt("storage"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.ExecContext(ctx, "UPDATE label_print_jobs SET status='uncertain',message='Etikett prüfen' WHERE id=?", labelID); err != nil {
		t.Fatal(err)
	}
	alerts, err = RecentPrintAlerts(ctx, db, 10)
	if err != nil || len(alerts) != 2 {
		t.Fatal(alerts, err)
	}
	kinds := map[string]bool{}
	for _, alert := range alerts {
		kinds[alert.Kind] = true
	}
	if !kinds["label"] || !kinds["document"] {
		t.Fatal(alerts)
	}
}
