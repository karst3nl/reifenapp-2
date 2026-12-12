// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/karst3nl/reifenapp-2/internal/models"
)

func TestAccessoryOptionsValidationRevisionAndHistory(t *testing.T) {
	ctx := context.Background()
	db := testDB(t)
	options, err := LoadAccessoryOptions(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	original := storageExample()
	id, err := CreateStorage(ctx, db, original)
	if err != nil {
		t.Fatal(err)
	}
	options.Locations["hubcaps"] = []string{"Neue Testbox (fiktiv)"}
	if err = SaveAccessoryOptions(ctx, db, options); err != nil {
		t.Fatal(err)
	}
	if err = SaveAccessoryOptions(ctx, db, options); !errors.Is(err, ErrAccessoryRevision) {
		t.Fatal("stale options accepted", err)
	}
	historical, err := Receipt(ctx, db, id, "storage")
	if err != nil || string(historical.Payload) == "" {
		t.Fatal(err)
	}
	rows, err := Search(ctx, db, original.Name)
	if err != nil || rows[0].Details.Accessories["hubcaps"].Location != "Am Radsatz" {
		t.Fatal("history rewritten", rows, err)
	}
	next := storageExample()
	next.Number = 3
	_, err = CreateStorage(ctx, db, next)
	var fields *AccessoryFieldsError
	if !errors.As(err, &fields) || fields.Fields["hubcaps.location"] == "" {
		t.Fatal("removed dropdown value accepted", err)
	}
	var count int
	db.QueryRow("SELECT count(*) FROM storage_claims").Scan(&count)
	if count != 1 {
		t.Fatal("invalid input changed database")
	}
	next.Hubcaps.Location = "Neue Testbox (fiktiv)"
	if _, err = CreateStorage(ctx, db, next); err != nil {
		t.Fatal(err)
	}
	for _, values := range [][]string{nil, {" "}, {"Box", "box"}, {"Box\nOrt"}} {
		c, err := LoadAccessoryOptions(ctx, db)
		if err != nil {
			t.Fatal(err)
		}
		c.Locations["bolts"] = values
		if err = SaveAccessoryOptions(ctx, db, c); !errors.Is(err, ErrAccessoryOptions) {
			t.Fatal("invalid options accepted", values, err)
		}
	}
	backup, err := CreateBackup(ctx, db, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer backup.Close()
	verifyBackupExports(t, backup)
}

func TestEnsureAccessoryLocationsAppendsMissingOnly(t *testing.T) {
	ctx := context.Background()
	db := testDB(t)
	same := func(a, b []string) bool {
		if len(a) != len(b) {
			return false
		}
		for i := range a {
			if a[i] != b[i] {
				return false
			}
		}
		return true
	}
	ensure := func(accessories map[string]models.Accessory) {
		t.Helper()
		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		if err = ensureAccessoryLocations(ctx, tx, accessories); err != nil {
			tx.Rollback()
			t.Fatal(err)
		}
		if err = tx.Commit(); err != nil {
			t.Fatal(err)
		}
	}
	before, err := LoadAccessoryOptions(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	ensure(map[string]models.Accessory{
		"bolts":   {Present: true, Location: "Beifahrerseite"},
		"lock":    {Present: true, Location: "Auf montiertem Radsatz"},
		"hubcaps": {Present: false, Location: "Wird ignoriert"},
	})
	after, err := LoadAccessoryOptions(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if after.Revision != before.Revision+1 {
		t.Fatalf("revision %d want %d", after.Revision, before.Revision+1)
	}
	if want := append(append([]string{}, before.Locations["bolts"]...), "Beifahrerseite"); !same(after.Locations["bolts"], want) {
		t.Fatalf("bolts list changed non-append-only: %v want %v", after.Locations["bolts"], want)
	}
	if want := append(append([]string{}, before.Locations["lock"]...), "Auf montiertem Radsatz"); !same(after.Locations["lock"], want) {
		t.Fatalf("lock list changed non-append-only: %v want %v", after.Locations["lock"], want)
	}
	if !same(after.Locations["hubcaps"], before.Locations["hubcaps"]) {
		t.Fatalf("absent accessory changed list: %v", after.Locations["hubcaps"])
	}
	// Existing entries keep their order and a repeated import is idempotent.
	ensure(map[string]models.Accessory{
		"bolts":   {Present: true, Location: " Beifahrerseite "},
		"lock":    {Present: true, Location: "Auf montiertem Radsatz"},
		"hubcaps": {Present: true, Location: "Kofferraum"},
	})
	again, err := LoadAccessoryOptions(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if again.Revision != after.Revision || !same(again.Locations["bolts"], after.Locations["bolts"]) || !same(again.Locations["lock"], after.Locations["lock"]) || !same(again.Locations["hubcaps"], after.Locations["hubcaps"]) {
		t.Fatalf("idempotent call changed options: %+v -> %+v", after, again)
	}
	// A full list stays at the documented maximum of 50 entries.
	full := again
	for _, key := range []string{"hubcaps", "bolts", "lock"} {
		values := make([]string, 50)
		for i := range values {
			values[i] = fmt.Sprintf("Testort %d (fiktiv)", i+1)
		}
		full.Locations[key] = values
	}
	if err = SaveAccessoryOptions(ctx, db, full); err != nil {
		t.Fatal(err)
	}
	full, err = LoadAccessoryOptions(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	ensure(map[string]models.Accessory{"bolts": {Present: true, Location: "Überzähliger Ort"}})
	capped, err := LoadAccessoryOptions(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if capped.Revision != full.Revision || len(capped.Locations["bolts"]) != 50 || !same(capped.Locations["bolts"], full.Locations["bolts"]) || strings.Contains(strings.Join(capped.Locations["bolts"], "|"), "Überzähliger Ort") {
		t.Fatalf("full list was changed: %+v", capped)
	}
}
