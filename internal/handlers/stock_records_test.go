package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"path/filepath"
	"strconv"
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
	employee, err := database.SaveEmployee(ctx, db, 0, "Fiktiv Handler", true, 0)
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
