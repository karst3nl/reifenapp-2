package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

func recordHistory(ctx context.Context, tx *sql.Tx, claimID int64, operation, stamp string) error {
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
