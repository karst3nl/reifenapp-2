// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/karst3nl/reifenapp-2/internal/models"
)

const performanceEvents = 20000

func performanceDB(b *testing.B) *sql.DB {
	b.Helper()
	db := testDB(b)
	tx, err := db.Begin()
	if err != nil {
		b.Fatal(err)
	}
	statement, err := tx.Prepare(`INSERT INTO history_events(claim_id,operation,occurred_at,place,name,plate,car,payload,source,import_key)
		VALUES(NULL,'wheel_change',?,?,?,?,?,?,'csv',?)`)
	if err != nil {
		b.Fatal(err)
	}
	start := time.Date(2024, 1, 1, 8, 0, 0, 0, time.UTC)
	for i := 0; i < performanceEvents; i++ {
		payload, _ := json.Marshal(models.SearchDetails{
			TireType:   "Winter",
			FrontDepth: "6.5",
			RearDepth:  "7.0",
			Notes:      fmt.Sprintf("Performance Fiktiv %d", i),
		})
		name := fmt.Sprintf("Performance Kunde %05d", i)
		plate := fmt.Sprintf("MZ-PF %04d", i%10000)
		place := fmt.Sprintf("C1.%d", i%200+1)
		stamp := start.Add(time.Duration(i) * time.Minute).Format(time.RFC3339Nano)
		if _, err = statement.Exec(stamp, place, name, plate, "Testauto", string(payload), fmt.Sprintf("perf-%d", i)); err != nil {
			b.Fatal(err)
		}
	}
	if err = statement.Close(); err != nil {
		b.Fatal(err)
	}
	if err = tx.Commit(); err != nil {
		b.Fatal(err)
	}
	return db
}

func BenchmarkBrowseHistory(b *testing.B) {
	db := performanceDB(b)
	ctx := context.Background()
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		page, err := BrowseHistory(ctx, db, HistoryFilter{Query: "MZ-PF", Page: 1, PageSize: 20})
		if err != nil || page.Total != performanceEvents {
			b.Fatalf("total=%d err=%v", page.Total, err)
		}
	}
}

func BenchmarkSearchPage(b *testing.B) {
	db := performanceDB(b)
	ctx := context.Background()
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		page, err := SearchPage(ctx, db, "MZ-PF", "")
		if err != nil || len(page.Items) != ResultPageSize || !page.HasMore {
			b.Fatalf("items=%d more=%t err=%v", len(page.Items), page.HasMore, err)
		}
	}
}

// legacyScanAll is the previous behaviour: read and unmarshal every event
// before filtering in Go. It exists only to document the before/after delta.
func legacyScanAll(ctx context.Context, db *sql.DB, query string) (int, error) {
	query = normalize(strings.TrimSpace(query))
	rows, err := db.QueryContext(ctx, `SELECT h.name,h.plate,h.place,h.car,h.payload FROM history_events h`)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	count := 0
	for rows.Next() {
		var name, plate, place, car, payload string
		if err = rows.Scan(&name, &plate, &place, &car, &payload); err != nil {
			return 0, err
		}
		var details models.SearchDetails
		if err = json.Unmarshal([]byte(payload), &details); err != nil {
			return 0, err
		}
		for _, value := range []string{name, plate, place, car, details.Notes} {
			if strings.Contains(normalize(value), query) {
				count++
				break
			}
		}
	}
	return count, rows.Err()
}

func BenchmarkLegacyScanAll(b *testing.B) {
	db := performanceDB(b)
	ctx := context.Background()
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		count, err := legacyScanAll(ctx, db, "MZ-PF")
		if err != nil || count != performanceEvents {
			b.Fatalf("count=%d err=%v", count, err)
		}
	}
}
