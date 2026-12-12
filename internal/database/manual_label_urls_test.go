// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"testing"
	"time"

	"github.com/karst3nl/reifenapp-2/internal/models"
)

func TestPopulateResultDocumentURLEligibility(t *testing.T) {
	for _, test := range []struct {
		name        string
		claimID     int64
		source      string
		operation   string
		wantReceipt bool
		wantLabel   bool
	}{
		{"storage", 12, "recorded", "storage", true, true},
		{"wheel change from legacy event", 13, "legacy", "wheel_change", true, true},
		{"reservation", 14, "recorded", "reservation", true, false},
		{"release", 15, "recorded", "release", true, false},
		{"relocation", 16, "recorded", "relocation", false, false},
		{"CSV wheel change with claim", 17, "csv", "wheel_change", false, false},
		{"missing claim", 0, "recorded", "storage", false, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			item := models.SearchResult{Source: test.source, Operation: test.operation}
			populateResultDocumentURLs(&item, test.claimID)
			wantReceipt := ""
			if test.wantReceipt {
				wantReceipt = models.ReceiptPath(test.claimID, test.operation)
			}
			wantLabel := ""
			if test.wantLabel {
				wantLabel = models.LabelPath(test.claimID, test.operation)
			}
			if item.ReceiptURL != wantReceipt || item.LabelURL != wantLabel {
				t.Fatalf("receipt=%q, want %q; label=%q, want %q", item.ReceiptURL, wantReceipt, item.LabelURL, wantLabel)
			}
		})
	}
}

func TestManualLabelURLPropagationAcrossResultViews(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	base := storageExample()
	base.FrontDepth = "3.0"
	base.Name = "Etikettensuche Fiktiv"
	base.Plate = "MZ-EL 200"
	base.Number = 21
	storageClaim, err := CreateStorage(ctx, db, base)
	if err != nil {
		t.Fatal(err)
	}
	if err = ReleaseStorage(ctx, db, base.Area, base.Number, storageClaim, "Fiktive Auslagerung"); err != nil {
		t.Fatal(err)
	}

	wheelInput := base
	wheelInput.Number = 22
	wheelClaim, err := CreateWheelChange(ctx, db, wheelInput)
	if err != nil {
		t.Fatal(err)
	}
	reservation := reservationInput()
	reservation.Name = base.Name
	reservation.Plate = "MZ-EL 201"
	reservation.Number = 23
	if _, err = CreateReservation(ctx, db, reservation); err != nil {
		t.Fatal(err)
	}

	relocationInput := base
	relocationInput.Number = 24
	relocationClaim, err := CreateStorage(ctx, db, relocationInput)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(`INSERT INTO history_events(claim_id,operation,occurred_at,place,name,plate,car,payload,source)
		VALUES(?,'relocation',?,'C1.24',?,?,'VW Golf','{"relocation":{"from_place":"C1.20","to_place":"C1.24"}}','recorded')`,
		relocationClaim, time.Now().UTC().Format(time.RFC3339Nano), base.Name, base.Plate); err != nil {
		t.Fatal(err)
	}
	// A linked current CSV row proves that a positive claim ID alone is insufficient.
	seasonCSVEvent(t, db, wheelClaim, "wheel_change", "C1.22", base.Name, base.Plate,
		time.Now().UTC().Format(time.RFC3339Nano), "manual-label-csv-fiktiv")

	inactiveInput := base
	inactiveInput.Number = 25
	inactiveStorageClaim, err := CreateStorage(ctx, db, inactiveInput)
	if err != nil {
		t.Fatal(err)
	}

	checkItems := func(t *testing.T, items []models.SearchResult) {
		t.Helper()
		if len(items) != 8 {
			t.Fatalf("result count=%d, want 8: %+v", len(items), items)
		}
		eligible := 0
		for _, item := range items {
			want := ""
			switch {
			case item.Source == "csv":
			case item.Operation == "storage" && item.Place == "C1.21":
				want = models.LabelPath(storageClaim, "storage")
			case item.Operation == "wheel_change" && item.Place == "C1.22":
				want = models.LabelPath(wheelClaim, "wheel_change")
			case item.Operation == "storage" && item.Place == "C1.24":
				want = models.LabelPath(relocationClaim, "storage")
			case item.Operation == "storage" && item.Place == "C1.25":
				want = models.LabelPath(inactiveStorageClaim, "storage")
			}
			if item.LabelURL != want {
				t.Fatalf("operation=%s source=%s place=%s: label_url=%q, want %q", item.Operation, item.Source, item.Place, item.LabelURL, want)
			}
			if want != "" {
				eligible++
			}
			if (item.Operation == "reservation" || item.Operation == "release" || item.Operation == "relocation") && item.LabelURL != "" {
				t.Fatalf("ineligible operation received label: %+v", item)
			}
		}
		if eligible != 4 {
			t.Fatalf("eligible labels=%d, want 4", eligible)
		}
	}

	legacySearch, err := Search(ctx, db, base.Name)
	if err != nil {
		t.Fatal(err)
	}
	checkItems(t, legacySearch)
	page, err := SearchPage(ctx, db, base.Name, "")
	if err != nil {
		t.Fatal(err)
	}
	checkItems(t, page.Items)
	history, err := BrowseHistory(ctx, db, HistoryFilter{Query: base.Name, Page: 1, PageSize: 20})
	if err != nil {
		t.Fatal(err)
	}
	checkItems(t, history.Items)

	warnings, err := TreadWarnings(ctx, db, false)
	if err != nil {
		t.Fatal(err)
	}
	warningPage, err := TreadWarningPage(ctx, db, false, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, items := range [][]models.SearchResult{warnings, warningPage.Items} {
		if len(items) != 5 {
			t.Fatalf("warning result count=%d, want 5: %+v", len(items), items)
		}
		eligible := 0
		for _, item := range items {
			want := ""
			switch {
			case item.Operation == "storage" && item.Place == "C1.21":
				want = models.LabelPath(storageClaim, "storage")
			case item.Operation == "wheel_change" && item.Place == "C1.22":
				want = models.LabelPath(wheelClaim, "wheel_change")
			case item.Operation == "storage" && item.Place == "C1.24":
				want = models.LabelPath(relocationClaim, "storage")
			case item.Operation == "storage" && item.Place == "C1.25":
				want = models.LabelPath(inactiveStorageClaim, "storage")
			}
			if item.LabelURL != want {
				t.Fatalf("warning operation=%s place=%s: label_url=%q, want %q", item.Operation, item.Place, item.LabelURL, want)
			}
			if want != "" {
				eligible++
			}
		}
		if eligible != 4 {
			t.Fatalf("eligible warning labels=%d, want 4", eligible)
		}
	}

	now := time.Now().AddDate(0, 13, 0)
	inactive, err := InactivePlaces(ctx, db, now)
	if err != nil {
		t.Fatal(err)
	}
	inactivePage, err := InactivePlacesPage(ctx, db, now, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, report := range []InactivityReport{inactive, inactivePage} {
		if report.Count != 3 || len(report.Items) != 3 {
			t.Fatalf("inactivity report: %+v", report)
		}
		for _, item := range report.Items {
			want := ""
			switch item.Place {
			case "C1.22":
				want = models.LabelPath(wheelClaim, "wheel_change")
			case "C1.24":
				if item.Operation != "relocation" {
					t.Fatalf("latest movement is not relocation: %+v", item)
				}
			case "C1.25":
				want = models.LabelPath(inactiveStorageClaim, "storage")
			default:
				t.Fatalf("unexpected inactive place: %+v", item)
			}
			if item.LabelURL != want {
				t.Fatalf("inactive place=%s operation=%s: label_url=%q, want %q", item.Place, item.Operation, item.LabelURL, want)
			}
		}
	}

	var jobs int
	if err = db.QueryRow("SELECT count(*) FROM label_print_jobs").Scan(&jobs); err != nil || jobs != 0 {
		t.Fatalf("URL population created print jobs: %d, err=%v", jobs, err)
	}
}
