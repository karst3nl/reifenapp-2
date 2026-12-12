// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"database/sql"
	"log"
	"os"
	"runtime"
)

// LogStartupDiagnostics writes one compact line that helps diagnose slow
// Raspberry Pi installations without exposing customer data.
func LogStartupDiagnostics(ctx context.Context, db *sql.DB, path string) {
	var journal, synchronous, tempStore string
	var cacheSize, mmapSize int64
	var events int
	_ = db.QueryRowContext(ctx, "PRAGMA journal_mode").Scan(&journal)
	_ = db.QueryRowContext(ctx, "PRAGMA synchronous").Scan(&synchronous)
	_ = db.QueryRowContext(ctx, "PRAGMA temp_store").Scan(&tempStore)
	_ = db.QueryRowContext(ctx, "PRAGMA cache_size").Scan(&cacheSize)
	_ = db.QueryRowContext(ctx, "PRAGMA mmap_size").Scan(&mmapSize)
	_ = db.QueryRowContext(ctx, "SELECT count(*) FROM history_events").Scan(&events)
	var size int64
	if info, err := os.Stat(path); err == nil {
		size = info.Size()
	}
	log.Printf("Laufzeit: GOMAXPROCS=%d CPUs=%d · SQLite: journal=%s synchronous=%s temp_store=%s cache=%d mmap=%d · Datenbank: %.1f MiB · Historieneinträge: %d",
		runtime.GOMAXPROCS(0), runtime.NumCPU(), journal, synchronous, tempStore, cacheSize, mmapSize, float64(size)/(1<<20), events)
}
