// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

func recordHistory(ctx context.Context, tx *sql.Tx, claimID int64, operation, stamp string, employeeIDs ...int64) error {
	var hasEmployee int
	if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM pragma_table_info('history_events') WHERE name='employee_id'").Scan(&hasEmployee); err != nil {
		return err
	}
	if hasEmployee == 0 {
		return recordHistoryBeforeEmployees(ctx, tx, claimID, operation, stamp)
	}
	var employee any
	if len(employeeIDs) > 0 && employeeIDs[0] > 0 {
		employee = employeeIDs[0]
	}
	var eventID int64
	err := tx.QueryRowContext(ctx, `INSERT INTO history_events(claim_id,operation,occurred_at,place,name,plate,car,payload,source,employee_id)
 SELECT claim_id,?,?,place,name,plate,car,payload,'recorded',? FROM claim_history_snapshot WHERE claim_id=? RETURNING id`, operation, stamp, employee, claimID).Scan(&eventID)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("history snapshot missing for claim %d", claimID)
	}
	if err != nil {
		return err
	}
	return setHistoryEventTime(ctx, tx, eventID, stamp)
}

func recordHistoryBeforeEmployees(ctx context.Context, tx *sql.Tx, claimID int64, operation, stamp string) error {
	var eventID int64
	err := tx.QueryRowContext(ctx, `INSERT INTO history_events(claim_id,operation,occurred_at,place,name,plate,car,payload,source)
 SELECT claim_id,?,?,place,name,plate,car,payload,'recorded' FROM claim_history_snapshot WHERE claim_id=? RETURNING id`, operation, stamp, claimID).Scan(&eventID)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("history snapshot missing for claim %d", claimID)
	}
	if err != nil {
		return err
	}
	return setHistoryEventTime(ctx, tx, eventID, stamp)
}
