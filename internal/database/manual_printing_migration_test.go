// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"path/filepath"
	"testing"
)

func TestManualPrintMigrationPreservesJobsAndAllowsReprints(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "manual-print-migration.sqlite")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}

	labelConfig, err := LabelConfiguration(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	labelConfig.Settings.Enabled = true
	labelConfig.Settings.Queue = "Argox_USB"
	if err = SaveLabelConfiguration(ctx, db, labelConfig); err != nil {
		t.Fatal(err)
	}
	documentConfig, err := DocumentPrintConfiguration(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	documentConfig.Settings.Enabled = true
	documentConfig.Settings.Queue = "A4_USB"
	if err = SaveDocumentPrintConfiguration(ctx, db, documentConfig); err != nil {
		t.Fatal(err)
	}

	input := storageExample()
	input.Number = 76
	claim, err := CreateStorage(ctx, db, input)
	if err != nil {
		t.Fatal(err)
	}
	labelJobID, err := LabelJobForClaim(ctx, db, claim, "storage")
	if err != nil || labelJobID < 1 {
		t.Fatalf("label job id=%d err=%v", labelJobID, err)
	}
	documentJobID, err := DocumentJobForClaim(ctx, db, claim, "storage")
	if err != nil || documentJobID < 1 {
		t.Fatalf("document job id=%d err=%v", documentJobID, err)
	}
	var eventID int64
	if err = db.QueryRowContext(ctx, "SELECT id FROM history_events WHERE claim_id=? AND operation='storage'", claim).Scan(&eventID); err != nil {
		t.Fatal(err)
	}
	if _, err = db.ExecContext(ctx, "UPDATE label_print_jobs SET status='failed',message='Vorhandener Etikettenfehler' WHERE id=?", labelJobID); err != nil {
		t.Fatal(err)
	}
	if _, err = db.ExecContext(ctx, "UPDATE document_print_jobs SET status='uncertain',message='Vorhandene Belegmeldung' WHERE id=?", documentJobID); err != nil {
		t.Fatal(err)
	}
	if _, err = db.ExecContext(ctx, "DROP TABLE tire_run_scores"); err != nil {
		t.Fatal(err)
	}
	if _, err = db.ExecContext(ctx, "DELETE FROM schema_migrations WHERE version>=38"); err != nil {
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

	labelJob, err := LabelJobStatus(ctx, db, labelJobID)
	if err != nil || labelJob.Manual || labelJob.Status != "failed" || labelJob.Message != "Vorhandener Etikettenfehler" {
		t.Fatalf("migrated label job: %+v err=%v", labelJob, err)
	}
	documentJob, err := DocumentJobStatus(ctx, db, documentJobID)
	if err != nil || documentJob.Manual || documentJob.Status != "uncertain" || documentJob.Message != "Vorhandene Belegmeldung" {
		t.Fatalf("migrated document job: %+v err=%v", documentJob, err)
	}

	labelConfig, err = LabelConfiguration(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	labelManualID, err := EnqueueManualLabelJob(ctx, db, eventID, labelConfig.Revision)
	if err != nil {
		t.Fatal(err)
	}
	documentConfig, err = DocumentPrintConfiguration(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	documentConfig.Settings.ManualEnabled = true
	if err = SaveDocumentPrintConfiguration(ctx, db, documentConfig); err != nil {
		t.Fatal(err)
	}
	documentConfig, err = DocumentPrintConfiguration(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	documentManualID, err := EnqueueManualDocumentJob(ctx, db, eventID, documentConfig.Revision)
	if err != nil {
		t.Fatal(err)
	}
	manualLabel, err := LabelJobStatus(ctx, db, labelManualID)
	if err != nil || !manualLabel.Manual || manualLabel.EventID != eventID {
		t.Fatalf("manual label after migration: %+v err=%v", manualLabel, err)
	}
	manualDocument, err := DocumentJobStatus(ctx, db, documentManualID)
	if err != nil || !manualDocument.Manual || manualDocument.EventID != eventID {
		t.Fatalf("manual document after migration: %+v err=%v", manualDocument, err)
	}
	if id, lookupErr := LabelJobForClaim(ctx, db, claim, "storage"); lookupErr != nil || id != labelJobID {
		t.Fatalf("automatic label lookup: id=%d want=%d err=%v", id, labelJobID, lookupErr)
	}
	if id, lookupErr := DocumentJobForClaim(ctx, db, claim, "storage"); lookupErr != nil || id != documentJobID {
		t.Fatalf("automatic document lookup: id=%d want=%d err=%v", id, documentJobID, lookupErr)
	}
}
