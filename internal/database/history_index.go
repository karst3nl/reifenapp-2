// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"database/sql"
	"strings"
	"time"
)

type historyExecer interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}

// unixNano converts a stored RFC3339 timestamp to a comparable integer.
// Invalid or empty timestamps sort before all real events.
func unixNano(value string) int64 {
	if value == "" {
		return -1
	}
	stamp, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return -1
	}
	return timeToNano(stamp)
}

func timeToNano(stamp time.Time) int64 {
	return stamp.Unix()*int64(time.Second) + int64(stamp.Nanosecond())
}

// setHistoryEventTime replaces the trigger's approximate value with the exact
// nanosecond timestamp. The trigger remains the safety net for direct SQL
// inserts, while all normal write paths call this helper.
func setHistoryEventTime(ctx context.Context, q historyExecer, eventID int64, stamp string) error {
	_, err := q.ExecContext(ctx, "UPDATE history_index SET occurred_ns=? WHERE event_id=?", unixNano(stamp), eventID)
	// Seeding an intentionally old schema (migration tests) has no index yet.
	if err != nil && strings.Contains(err.Error(), "no such table: history_index") {
		return nil
	}
	return err
}

// backfillHistoryIndexTimes runs once after the index migration. It keeps the
// exact instant for existing databases, including timestamps that SQLite's
// julianday conversion would round.
func backfillHistoryIndexTimes(ctx context.Context, db *sql.DB) error {
	rows, err := db.QueryContext(ctx, "SELECT id,occurred_at FROM history_events ORDER BY id")
	if err != nil {
		return err
	}
	type eventTime struct {
		id int64
		ns int64
	}
	events := []eventTime{}
	for rows.Next() {
		var event eventTime
		var stamp string
		if err = rows.Scan(&event.id, &stamp); err != nil {
			rows.Close()
			return err
		}
		event.ns = unixNano(stamp)
		events = append(events, event)
	}
	if err = rows.Err(); err != nil {
		rows.Close()
		return err
	}
	if err = rows.Close(); err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, event := range events {
		if _, err = tx.Exec("UPDATE history_index SET occurred_ns=? WHERE event_id=?", event.ns, event.id); err != nil {
			return err
		}
	}
	return tx.Commit()
}
