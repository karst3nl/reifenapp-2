// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"database/sql"

	"github.com/karst3nl/reifenapp-2/internal/models"
)

func Receipt(ctx context.Context, db *sql.DB, claimID int64, operation string) (models.Receipt, error) {
	var r models.Receipt
	var payload string
	err := db.QueryRowContext(ctx, `SELECT h.id,h.claim_id,h.operation,h.occurred_at,h.place,h.name,h.plate,h.car,h.source,COALESCE(e.name,''),h.payload
 FROM history_events h LEFT JOIN employees e ON e.id=h.employee_id WHERE h.claim_id=? AND h.operation=?`, claimID, operation).Scan(&r.EventID, &r.ClaimID, &r.Operation, &r.Date, &r.Place, &r.Name, &r.Plate, &r.Car, &r.Source, &r.Employee, &payload)
	r.Payload = []byte(payload)
	return r, err
}
