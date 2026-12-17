// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

var ErrTireRunScore = errors.New("Punktzahl muss zwischen 1 und 1000000 liegen.")

type TireRunLeaderboardEntry struct {
	EmployeeID int64  `json:"employee_id"`
	Name       string `json:"name"`
	Color      string `json:"color"`
	Active     bool   `json:"active"`
	Score      int64  `json:"score"`
	AchievedAt string `json:"achieved_at,omitempty"`
}

type TireRunScoreResult struct {
	Best     TireRunLeaderboardEntry `json:"best"`
	Improved bool                    `json:"improved"`
}

// ListTireRunLeaderboard includes current employees without a run as zero-score
// entries. Soft-deleted employees and their scores stay out of the public list.
func ListTireRunLeaderboard(ctx context.Context, db *sql.DB) ([]TireRunLeaderboardEntry, error) {
	rows, err := db.QueryContext(ctx, `SELECT e.id,e.name,e.color,e.active,COALESCE(s.score,0),COALESCE(s.achieved_at,'')
	 FROM employees e LEFT JOIN tire_run_scores s ON s.employee_id=e.id
	 WHERE e.deleted_at=''
	 ORDER BY CASE WHEN s.employee_id IS NULL THEN 1 ELSE 0 END,s.score DESC,e.active DESC,e.name COLLATE NOCASE,e.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []TireRunLeaderboardEntry{}
	for rows.Next() {
		var item TireRunLeaderboardEntry
		var active int
		if err = rows.Scan(&item.EmployeeID, &item.Name, &item.Color, &active, &item.Score, &item.AchievedAt); err != nil {
			return nil, err
		}
		item.Active = active != 0
		items = append(items, item)
	}
	return items, rows.Err()
}

// SaveTireRunScore records only an improvement. The transaction makes
// concurrent submissions safe: an older or lower score can never replace a
// newer personal best.
func SaveTireRunScore(ctx context.Context, db *sql.DB, employeeID, score int64) (TireRunScoreResult, error) {
	result := TireRunScoreResult{}
	if employeeID < 1 || score < 1 || score > 1000000 {
		return result, ErrTireRunScore
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return result, err
	}
	defer tx.Rollback()
	var current int64
	var achievedAt string
	err = tx.QueryRowContext(ctx, `SELECT COALESCE(s.score,0),COALESCE(s.achieved_at,'')
	 FROM employees e LEFT JOIN tire_run_scores s ON s.employee_id=e.id
	 WHERE e.id=? AND e.active=1 AND e.deleted_at=''`, employeeID).Scan(&current, &achievedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return result, ErrEmployeeChoice
	}
	if err != nil {
		return result, err
	}
	improved := score > current
	if improved {
		achievedAt = time.Now().UTC().Format(time.RFC3339Nano)
		if _, err = tx.ExecContext(ctx, `INSERT INTO tire_run_scores(employee_id,score,achieved_at) VALUES(?,?,?)
		 ON CONFLICT(employee_id) DO UPDATE SET score=excluded.score,achieved_at=excluded.achieved_at`, employeeID, score, achievedAt); err != nil {
			return result, err
		}
		current = score
	}
	result.Best, err = tireRunLeaderboardEntry(ctx, tx, employeeID)
	if err != nil {
		return result, err
	}
	result.Improved = improved
	if err = tx.Commit(); err != nil {
		return TireRunScoreResult{}, err
	}
	return result, nil
}

func tireRunLeaderboardEntry(ctx context.Context, tx *sql.Tx, employeeID int64) (TireRunLeaderboardEntry, error) {
	var item TireRunLeaderboardEntry
	var active int
	err := tx.QueryRowContext(ctx, `SELECT e.id,e.name,e.color,e.active,COALESCE(s.score,0),COALESCE(s.achieved_at,'')
	 FROM employees e LEFT JOIN tire_run_scores s ON s.employee_id=e.id WHERE e.id=?`, employeeID).
		Scan(&item.EmployeeID, &item.Name, &item.Color, &active, &item.Score, &item.AchievedAt)
	item.Active = active != 0
	return item, err
}
