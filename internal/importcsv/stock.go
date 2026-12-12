// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package importcsv

import (
	"sort"
	"strings"
)

// StockCandidate marks the last explicit operation for one storage place.
// RowIndex refers to Document.Rows, not to the original CSV line number.
type StockCandidate struct {
	RowIndex  int
	Place     string
	Operation string
}

// DeriveStock reduces the append-only old CSV to its current state. Empty
// TÄTIGKEIT values are not operations and leave the previous state untouched.
// An unknown non-empty operation invalidates the previous state instead of
// accidentally keeping an old occupancy alive.
func DeriveStock(rows []Row) []StockCandidate {
	latest := map[string]int{}
	for index, row := range rows {
		original := ""
		for _, field := range row.Fields {
			if canonicalHeader(field.Column) == "TÄTIGKEIT" {
				original = strings.TrimSpace(field.Value)
				break
			}
		}
		if original == "" {
			continue
		}
		switch row.Operation {
		case "storage", "wheel_change", "reservation":
			latest[row.Place] = index
		default:
			delete(latest, row.Place)
		}
	}
	candidates := make([]StockCandidate, 0, len(latest))
	for place, index := range latest {
		candidates = append(candidates, StockCandidate{RowIndex: index, Place: place, Operation: rows[index].Operation})
	}
	sort.Slice(candidates, func(i, j int) bool { return candidates[i].RowIndex < candidates[j].RowIndex })
	return candidates
}
