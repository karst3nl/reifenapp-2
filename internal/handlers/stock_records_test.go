// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/karst3nl/reifenapp-2/internal/database"
	"github.com/karst3nl/reifenapp-2/internal/models"
)

func TestStockRecordPlaceChangeErrors(t *testing.T) {
	ctx := context.Background()
	db, err := database.Open(filepath.Join(t.TempDir(), "stock-records.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	employee, err := database.SaveEmployee(ctx, db, 0, "Fiktiv Handler", "", true, 0)
	if err != nil {
		t.Fatal(err)
	}
	input := models.StorageInput{Area: "C1", Number: 2, Name: "Fiktiv Handler", Plate: "MZ-HF 123", Brand: "VW", Model: "Golf",
		TireType: "Winter", RimType: "Stahl",
		Front:      models.TireSize{Width: "205", Ratio: "55", Inches: "16", Load: "91", Speed: "H"},
		Rear:       models.TireSize{Width: "205", Ratio: "55", Inches: "16", Load: "91", Speed: "H"},
		FrontDepth: "6.0", RearDepth: "6.0", Notes: "Fiktiver Hinweis"}
	claim, err := database.CreateStorage(ctx, db, input)
	if err != nil {
		t.Fatal(err)
	}
	second := input
	second.Number = 3
	second.Plate = "MZ-HF 124"
	if _, err = database.CreateStorage(ctx, db, second); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec("UPDATE storage_places SET enabled=0 WHERE id='C1.5'"); err != nil {
		t.Fatal(err)
	}
	admin := &Admin{db: db}
	record, err := database.GetStockRecord(ctx, db, claim)
	if err != nil {
		t.Fatal(err)
	}
	call := func(area string, number int) *httptest.ResponseRecorder {
		t.Helper()
		updated := record.Input
		updated.Area, updated.Number = area, number
		updated.EmployeeID = employee.ID
		body, marshalErr := json.Marshal(map[string]any{
			"revision": record.Revision,
			"input":    updated,
			"answers":  map[string]bool{"hubcaps": true, "bolts": true, "lock": true},
		})
		if marshalErr != nil {
			t.Fatal(marshalErr)
		}
		request := httptest.NewRequest("POST", "/api/admin/stock-records/"+strconv.FormatInt(claim, 10), bytes.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		request.SetPathValue("id", strconv.FormatInt(claim, 10))
		response := httptest.NewRecorder()
		admin.stockRecordUpdate(response, request)
		return response
	}
	if response := call("C1", 3); response.Code != 409 {
		t.Fatalf("occupied target: %d %s", response.Code, response.Body)
	}
	if response := call("C1", 5); response.Code != 422 {
		t.Fatalf("disabled target: %d %s", response.Code, response.Body)
	}
	if response := call("C9", 1); response.Code != 422 {
		t.Fatalf("unknown target: %d %s", response.Code, response.Body)
	}
}

func TestStockRecordNotesUpdate(t *testing.T) {
	ctx := context.Background()
	db, err := database.Open(filepath.Join(t.TempDir(), "stock-notes.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	employee, err := database.SaveEmployee(ctx, db, 0, "Fiktiv Hinweise", "", true, 0)
	if err != nil {
		t.Fatal(err)
	}
	storage := models.StorageInput{Area: "C1", Number: 2, Name: "Hinweis Belegung", Plate: "MZ-HN 123", Brand: "VW", Model: "Golf",
		TireType: "Winter", RimType: "Stahl",
		Front:      models.TireSize{Width: "205", Ratio: "55", Inches: "16", Load: "91", Speed: "H"},
		Rear:       models.TireSize{Width: "205", Ratio: "55", Inches: "16", Load: "91", Speed: "H"},
		FrontDepth: "6.0", RearDepth: "6.0", Notes: "Alter Hinweis", EmployeeID: employee.ID}
	storageClaim, err := database.CreateStorage(ctx, db, storage)
	if err != nil {
		t.Fatal(err)
	}
	reservation := models.ReservationInput{Area: "C1", Number: 3, Name: "Hinweis Reservierung", Plate: "MZ-HN 124", Brand: "VW", Model: "Golf", Notes: "Alte Reservierung", EmployeeID: employee.ID}
	reservationClaim, err := database.CreateReservation(ctx, db, reservation)
	if err != nil {
		t.Fatal(err)
	}
	admin := &Admin{db: db}
	update := func(claimID int64, notes string) {
		t.Helper()
		record, loadErr := database.GetStockRecord(ctx, db, claimID)
		if loadErr != nil {
			t.Fatal(loadErr)
		}
		input := record.Input
		input.Notes = notes
		input.EmployeeID = employee.ID
		body, marshalErr := json.Marshal(map[string]any{
			"revision": record.Revision,
			"input":    input,
			"answers":  map[string]bool{"hubcaps": true, "bolts": true, "lock": true},
		})
		if marshalErr != nil {
			t.Fatal(marshalErr)
		}
		request := httptest.NewRequest("POST", "/api/admin/stock-records/"+strconv.FormatInt(claimID, 10), bytes.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		request.SetPathValue("id", strconv.FormatInt(claimID, 10))
		response := httptest.NewRecorder()
		admin.stockRecordUpdate(response, request)
		if response.Code != 200 {
			t.Fatalf("update notes: %d %s", response.Code, response.Body)
		}
		fresh, loadErr := database.GetStockRecord(ctx, db, claimID)
		if loadErr != nil {
			t.Fatal(loadErr)
		}
		if fresh.Input.Notes != notes {
			t.Fatalf("claim %d notes=%q want %q", claimID, fresh.Input.Notes, notes)
		}
	}
	update(storageClaim, "Neuer Belegungshinweis")
	update(reservationClaim, "Neuer Reservierungshinweis")
	update(storageClaim, "")
}

func TestStockRecordDeleteHandler(t *testing.T) {
	ctx := context.Background()
	db, err := database.Open(filepath.Join(t.TempDir(), "stock-delete.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	input := models.StorageInput{Area: "C1", Number: 2, Name: "Fiktiv Löschung", Plate: "MZ-HF 123", Brand: "VW", Model: "Golf",
		TireType: "Winter", RimType: "Stahl",
		Front:      models.TireSize{Width: "205", Ratio: "55", Inches: "16", Load: "91", Speed: "H"},
		Rear:       models.TireSize{Width: "205", Ratio: "55", Inches: "16", Load: "91", Speed: "H"},
		FrontDepth: "6.0", RearDepth: "6.0"}
	claim, err := database.CreateStorage(ctx, db, input)
	if err != nil {
		t.Fatal(err)
	}
	admin := &Admin{db: db}
	record, err := database.GetStockRecord(ctx, db, claim)
	if err != nil {
		t.Fatal(err)
	}
	call := func(revision int, reason string) *httptest.ResponseRecorder {
		t.Helper()
		body, marshalErr := json.Marshal(map[string]any{"revision": revision, "reason": reason})
		if marshalErr != nil {
			t.Fatal(marshalErr)
		}
		request := httptest.NewRequest("POST", "/api/admin/stock-records/"+strconv.FormatInt(claim, 10)+"/delete", bytes.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		request.SetPathValue("id", strconv.FormatInt(claim, 10))
		response := httptest.NewRecorder()
		admin.stockRecordDelete(response, request)
		return response
	}
	if response := call(record.Revision+1, "Falsche Revision"); response.Code != 409 {
		t.Fatalf("stale revision: %d %s", response.Code, response.Body)
	}
	if response := call(record.Revision, strings.Repeat("x", 501)); response.Code != 422 {
		t.Fatalf("oversized reason: %d %s", response.Code, response.Body)
	}
	if response := call(record.Revision, "Fiktiv abgeholt"); response.Code != 200 {
		t.Fatalf("delete: %d %s", response.Code, response.Body)
	}
	if response := call(record.Revision, "Erneut"); response.Code != 404 {
		t.Fatalf("already deleted: %d %s", response.Code, response.Body)
	}
	response := httptest.NewRecorder()
	admin.stockDeletionList(response, httptest.NewRequest("GET", "/api/admin/stock-deletions", nil))
	if response.Code != 200 {
		t.Fatalf("deletions list: %d %s", response.Code, response.Body)
	}
	var deletions []database.StockDeletion
	if err = json.Unmarshal(response.Body.Bytes(), &deletions); err != nil {
		t.Fatal(err)
	}
	if len(deletions) != 1 || deletions[0].Place != "C1.2" || deletions[0].Name != input.Name ||
		deletions[0].Plate != input.Plate || deletions[0].Reason != "Fiktiv abgeholt" {
		t.Fatalf("deletions: %+v", deletions)
	}
}

func TestStockDeletionRestoreHandler(t *testing.T) {
	ctx := context.Background()
	db, err := database.Open(filepath.Join(t.TempDir(), "stock-restore.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	input := models.StorageInput{Area: "C1", Number: 2, Name: "Fiktiv Wiederherstellung", Plate: "MZ-HF 125", Brand: "VW", Model: "Golf",
		TireType: "Winter", RimType: "Stahl",
		Front:      models.TireSize{Width: "205", Ratio: "55", Inches: "16", Load: "91", Speed: "H"},
		Rear:       models.TireSize{Width: "205", Ratio: "55", Inches: "16", Load: "91", Speed: "H"},
		FrontDepth: "6.0", RearDepth: "6.0"}
	claim, err := database.CreateStorage(ctx, db, input)
	if err != nil {
		t.Fatal(err)
	}
	record, err := database.GetStockRecord(ctx, db, claim)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = database.DeleteStockRecord(ctx, db, claim, record.Revision, "Fiktiv abgeholt"); err != nil {
		t.Fatal(err)
	}
	deletions, err := database.ListStockDeletions(ctx, db)
	if err != nil || len(deletions) != 1 {
		t.Fatalf("deletions: %+v %v", deletions, err)
	}
	deletionID := deletions[0].ID
	admin := &Admin{db: db}
	call := func(id int64) *httptest.ResponseRecorder {
		t.Helper()
		path := "/api/admin/stock-deletions/" + strconv.FormatInt(id, 10) + "/restore"
		request := httptest.NewRequest("POST", path, nil)
		request.SetPathValue("id", strconv.FormatInt(id, 10))
		response := httptest.NewRecorder()
		admin.stockDeletionRestore(response, request)
		return response
	}
	response := call(deletionID)
	if response.Code != 200 {
		t.Fatalf("restore: %d %s", response.Code, response.Body)
	}
	var body struct {
		Restored database.StockRecord `json:"restored"`
	}
	if err = json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Restored.ClaimID != claim || body.Restored.Place != "C1.2" {
		t.Fatalf("restored record: %+v", body.Restored)
	}
	if response = call(deletionID); response.Code != 409 {
		t.Fatalf("already restored: %d %s", response.Code, response.Body)
	}
	if response = call(deletionID + 1000); response.Code != 404 {
		t.Fatalf("unknown deletion: %d %s", response.Code, response.Body)
	}
}
