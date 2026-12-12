// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package handlers

import (
	"context"
	"database/sql"
	"testing"

	"github.com/karst3nl/reifenapp-2/internal/database"
)

func testEmployee(t *testing.T, db *sql.DB) int64 {
	t.Helper()
	employee, err := database.SaveEmployee(context.Background(), db, 0, "Testmitarbeiter", "", true, 0)
	if err != nil {
		t.Fatal(err)
	}
	return employee.ID
}
