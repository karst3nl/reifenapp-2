// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/karst3nl/reifenapp-2/internal/models"
)

func TestSearchAndWarningsUseBoundedCursorPages(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	const total = ResultPageSize + 2
	for i := 0; i < total; i++ {
		input := storageExample()
		input.Number = i + 1
		input.Name = fmt.Sprintf("Page Sample %02d", i)
		input.Plate = "MZ-PS 123"
		input.FrontDepth = "3.0"
		input.Notes = "" // keep this test profile-only
		if _, err := CreateStorage(ctx, db, input); err != nil {
			t.Fatal(err)
		}
	}

	first, err := SearchPage(ctx, db, "Page Sample", "")
	if err != nil || len(first.Items) != ResultPageSize || !first.HasMore || first.NextCursor == "" {
		t.Fatalf("first search page: %d, more=%t, cursor=%q, err=%v", len(first.Items), first.HasMore, first.NextCursor, err)
	}
	second, err := SearchPage(ctx, db, "Page Sample", first.NextCursor)
	if err != nil || len(second.Items) != 2 || second.HasMore {
		t.Fatalf("second search page: %d, more=%t, err=%v", len(second.Items), second.HasMore, err)
	}
	seen := map[int64]bool{}
	for _, item := range append(first.Items, second.Items...) {
		if seen[item.EventID] {
			t.Fatal("search cursor repeated event", item.EventID)
		}
		seen[item.EventID] = true
	}
	if len(seen) != total {
		t.Fatalf("search pages returned %d of %d events", len(seen), total)
	}

	warnings, err := TreadWarningPage(ctx, db, true, "")
	if err != nil || len(warnings.Items) != ResultPageSize || !warnings.HasMore {
		t.Fatalf("first warning page: %d, more=%t, err=%v", len(warnings.Items), warnings.HasMore, err)
	}
	warningTail, err := TreadWarningPage(ctx, db, true, warnings.NextCursor)
	if err != nil || len(warningTail.Items) != 2 || warningTail.HasMore {
		t.Fatalf("second warning page: %d, more=%t, err=%v", len(warningTail.Items), warningTail.HasMore, err)
	}
	count, axles, err := TreadWarningSummary(ctx, db)
	if err != nil || count != total || axles != total {
		t.Fatalf("warning summary: count=%d axles=%d err=%v", count, axles, err)
	}

	note := storageExample()
	note.Number = total + 1
	note.Name = "Note Only Sample"
	note.FrontDepth = "6.5"
	note.RearDepth = "7.0"
	if _, err = CreateStorage(ctx, db, note); err != nil {
		t.Fatal(err)
	}
	count, axles, err = TreadWarningSummary(ctx, db)
	if err != nil || count != total+1 || axles != total {
		t.Fatalf("note warning summary: count=%d axles=%d err=%v", count, axles, err)
	}
	firstNote, err := TreadWarningPage(ctx, db, true, "")
	if err != nil || len(firstNote.Items) != ResultPageSize || !firstNote.HasMore {
		t.Fatalf("note warning first page: %d, more=%t, err=%v", len(firstNote.Items), firstNote.HasMore, err)
	}
	warningTail, err = TreadWarningPage(ctx, db, true, firstNote.NextCursor)
	if err != nil || len(warningTail.Items) != 3 || warningTail.HasMore {
		t.Fatalf("note warning page: %d, more=%t, err=%v", len(warningTail.Items), warningTail.HasMore, err)
	}
}

func TestResultPageRejectsMalformedCursorAndSupportsUnknownDates(t *testing.T) {
	if _, err := SearchPage(context.Background(), testDB(t), "query", "not-a-cursor"); !errors.Is(err, ErrInvalidResultCursor) {
		t.Fatal("malformed cursor accepted:", err)
	}
	cursor := encodeResultCursor(structSearchResult("", 1))
	decoded, err := decodeResultCursor(cursor)
	if err != nil || decoded.date != "" || decoded.id != 1 {
		t.Fatal(decoded, err)
	}
}

func structSearchResult(date string, id int64) models.SearchResult {
	return models.SearchResult{Date: date, EventID: id}
}
