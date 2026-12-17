// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"database/sql"
	"errors"

	"github.com/karst3nl/reifenapp-2/internal/models"
)

var (
	ErrUnsupportedManualPrint = errors.New("Dieser Vorgang kann nicht manuell gedruckt werden.")
	ErrManualPrintSource      = errors.New("Importierte CSV-Vorgänge können nicht manuell gedruckt werden.")
	ErrManualPrintDisabled    = errors.New("Manueller Belegdruck ist in der Administration nicht freigegeben.")
	ErrManualPrintQueue       = errors.New("Druckerwarteschlange zuerst konfigurieren.")
	ErrManualPrintConfig      = errors.New("Druckerkonfiguration wurde inzwischen geändert. Bitte erneut versuchen.")
)

func Receipt(ctx context.Context, db *sql.DB, claimID int64, operation string) (models.Receipt, error) {
	return scanReceipt(db.QueryRowContext(ctx, `SELECT h.id,h.claim_id,h.operation,h.occurred_at,h.place,h.name,h.plate,h.car,h.source,COALESCE(e.name,''),h.payload
 FROM history_events h LEFT JOIN employees e ON e.id=h.employee_id WHERE h.claim_id=? AND h.operation=?`, claimID, operation))
}

func ReceiptForEvent(ctx context.Context, db *sql.DB, eventID int64) (models.Receipt, error) {
	return receiptForEvent(ctx, db, eventID)
}

func receiptForEvent(ctx context.Context, q batchQuerier, eventID int64) (models.Receipt, error) {
	return scanReceipt(q.QueryRowContext(ctx, `SELECT h.id,h.claim_id,h.operation,h.occurred_at,h.place,h.name,h.plate,h.car,h.source,COALESCE(e.name,''),h.payload
 FROM history_events h LEFT JOIN employees e ON e.id=h.employee_id WHERE h.id=?`, eventID))
}

func scanReceipt(row interface{ Scan(...any) error }) (models.Receipt, error) {
	var r models.Receipt
	var payload string
	err := row.Scan(&r.EventID, &r.ClaimID, &r.Operation, &r.Date, &r.Place, &r.Name, &r.Plate, &r.Car, &r.Source, &r.Employee, &payload)
	r.Payload = []byte(payload)
	return r, err
}
