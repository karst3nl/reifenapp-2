// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"errors"
	"testing"

	"github.com/karst3nl/reifenapp-2/internal/models"
)

func TestManualReprintsAreIndependentAndRepeatable(t *testing.T) {
	ctx := context.Background()
	db := testDB(t)

	labelConfig, err := LabelConfiguration(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	labelConfig.Settings.Enabled = true
	labelConfig.Settings.Queue = "Argox_USB"
	if err = SaveLabelConfiguration(ctx, db, labelConfig); err != nil {
		t.Fatal(err)
	}
	input := storageExample()
	input.Number = 72
	claim, err := CreateStorage(ctx, db, input)
	if err != nil {
		t.Fatal(err)
	}
	autoLabelID, err := LabelJobForClaim(ctx, db, claim, "storage")
	if err != nil || autoLabelID < 1 {
		t.Fatalf("automatic label job: id=%d err=%v", autoLabelID, err)
	}
	var eventID int64
	if err = db.QueryRowContext(ctx, "SELECT id FROM history_events WHERE claim_id=? AND operation='storage'", claim).Scan(&eventID); err != nil {
		t.Fatal(err)
	}

	labelConfig, err = LabelConfiguration(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	labelConfig.Settings.Enabled = false
	if err = SaveLabelConfiguration(ctx, db, labelConfig); err != nil {
		t.Fatal(err)
	}
	labelConfig, err = LabelConfiguration(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	manualLabelIDs := make([]int64, 0, 3)
	for range 3 {
		id, queueErr := EnqueueManualLabelJob(ctx, db, eventID, labelConfig.Revision)
		if queueErr != nil {
			t.Fatal(queueErr)
		}
		manualLabelIDs = append(manualLabelIDs, id)
	}
	labelJobs, err := LabelJobs(ctx, db)
	if err != nil || len(labelJobs) != 4 {
		t.Fatalf("label jobs=%d err=%v", len(labelJobs), err)
	}
	manualLabelCount := 0
	for _, job := range labelJobs {
		if job.Manual {
			manualLabelCount++
			if job.EventID != eventID || job.Settings.Enabled {
				t.Fatalf("manual label snapshot: %+v", job)
			}
		}
	}
	if manualLabelCount != 3 {
		t.Fatalf("manual label jobs=%d, want 3", manualLabelCount)
	}
	if id, queryErr := LabelJobForClaim(ctx, db, claim, "storage"); queryErr != nil || id != autoLabelID {
		t.Fatalf("automatic label lookup included manual reprints: id=%d want=%d err=%v", id, autoLabelID, queryErr)
	}
	if _, err = db.ExecContext(ctx, "UPDATE label_print_jobs SET status='submitted' WHERE id=?", autoLabelID); err != nil {
		t.Fatal(err)
	}
	if _, err = db.ExecContext(ctx, "UPDATE label_print_jobs SET status='failed' WHERE id=?", manualLabelIDs[0]); err != nil {
		t.Fatal(err)
	}
	if _, err = db.ExecContext(ctx, "UPDATE label_print_jobs SET status='uncertain' WHERE id=?", manualLabelIDs[1]); err != nil {
		t.Fatal(err)
	}

	documentConfig, err := DocumentPrintConfiguration(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	documentConfig.Settings.Queue = "A4_USB"
	documentConfig.Settings.Copies = 2
	if err = SaveDocumentPrintConfiguration(ctx, db, documentConfig); err != nil {
		t.Fatal(err)
	}
	documentConfig, err = DocumentPrintConfiguration(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	documentInput := storageExample()
	documentInput.Number = 73
	documentClaim, err := CreateStorage(ctx, db, documentInput)
	if err != nil {
		t.Fatal(err)
	}
	if err = db.QueryRowContext(ctx, "SELECT id FROM history_events WHERE claim_id=? AND operation='storage'", documentClaim).Scan(&eventID); err != nil {
		t.Fatal(err)
	}
	if _, err = EnqueueManualDocumentJob(ctx, db, eventID, documentConfig.Revision); !errors.Is(err, ErrManualPrintDisabled) {
		t.Fatalf("manual document print should default to disabled: %v", err)
	}

	documentConfig.Settings.ManualEnabled = true
	if err = SaveDocumentPrintConfiguration(ctx, db, documentConfig); err != nil {
		t.Fatal(err)
	}
	documentConfig, err = DocumentPrintConfiguration(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	manualDocumentIDs := make([]int64, 0, 2)
	for range 2 {
		id, queueErr := EnqueueManualDocumentJob(ctx, db, eventID, documentConfig.Revision)
		if queueErr != nil {
			t.Fatal(queueErr)
		}
		manualDocumentIDs = append(manualDocumentIDs, id)
	}
	documentJobs, err := DocumentJobs(ctx, db)
	if err != nil || len(documentJobs) != 2 {
		t.Fatalf("document jobs=%d err=%v", len(documentJobs), err)
	}
	for _, job := range documentJobs {
		if !job.Manual || job.EventID != eventID || job.Settings.Enabled || !job.Settings.ManualEnabled || job.Settings.Copies != 2 {
			t.Fatalf("manual document snapshot: %+v", job)
		}
	}
	if id, queryErr := DocumentJobForClaim(ctx, db, documentClaim, "storage"); queryErr != nil || id != 0 {
		t.Fatalf("manual document job appeared as automatic: id=%d err=%v", id, queryErr)
	}
	if _, err = db.ExecContext(ctx, "UPDATE document_print_jobs SET status='processing' WHERE id=?", manualDocumentIDs[0]); err != nil {
		t.Fatal(err)
	}

	queues, err := PrintQueueStatus(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if queues.Labels.Pending != 1 || queues.Labels.Failed != 1 || queues.Labels.Uncertain != 1 || queues.Labels.Processing != 0 {
		t.Fatalf("label queue summary: %+v", queues.Labels)
	}
	if queues.Documents.Pending != 1 || queues.Documents.Processing != 1 || queues.Documents.Failed != 0 || queues.Documents.Uncertain != 0 {
		t.Fatalf("document queue summary: %+v", queues.Documents)
	}

	manualDisabled := models.DefaultDocumentPrintSettings()
	if manualDisabled.ManualEnabled {
		t.Fatal("manual document printing must default to disabled")
	}
	manualDisabled.ManualEnabled = true
	if err = manualDisabled.Validate(); err == nil {
		t.Fatal("manual document printing must require a configured printer queue")
	}
}
