// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/karst3nl/reifenapp-2/internal/models"
)

var (
	ErrEmployeeInput      = errors.New("Mitarbeitername mit 1–100 Zeichen erforderlich.")
	ErrEmployeeChanged    = errors.New("Mitarbeiter wurde zwischenzeitlich geändert. Bitte neu laden.")
	ErrEmployeeName       = errors.New("Dieser Mitarbeitername ist bereits vergeben.")
	ErrEmployeeLast       = errors.New("Mindestens ein aktiver Mitarbeiter ist erforderlich.")
	ErrEmployeeChoice     = errors.New("Bitte einen aktiven Mitarbeiter auswählen.")
	ErrEmployeeColor      = errors.New("Mitarbeiterfarbe muss leer sein oder dem Format #RRGGBB entsprechen.")
	ErrEmployeeNotFound   = errors.New("Mitarbeiter wurde nicht gefunden.")
	ErrEmployeeAdjustment = errors.New("Vorgänge-Korrektur muss eine sichere Ganzzahl zwischen -9007199254740991 und 9007199254740991 sein.")
	ErrEmployeeConfirm    = errors.New("Die Löschung muss ausdrücklich bestätigt werden.")
	ErrEmployeeSeason     = errors.New("Saisonkennung ist ungültig.")
)

type Employee struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	Color      string `json:"color"`
	Adjustment int    `json:"adjustment"`
	Active     bool   `json:"active"`
	Revision   int    `json:"revision"`
	CreatedAt  string `json:"created_at"`
	UpdatedAt  string `json:"updated_at"`
	DeletedAt  string `json:"deleted_at"`
}

type EmployeeActivity struct {
	EmployeeID         int64                 `json:"employee_id"`
	Name               string                `json:"name"`
	Color              string                `json:"color"`
	Active             bool                  `json:"active"`
	Storage            int                   `json:"storage"`
	WheelChange        int                   `json:"wheel_change"`
	Reservation        int                   `json:"reservation"`
	Release            int                   `json:"release"`
	Relocation         int                   `json:"relocation"`
	Correction         int                   `json:"correction"`
	Adjustment         int                   `json:"adjustment"`
	SeasonAdjustment   int                   `json:"season_adjustment"`
	RecordedTotal      int                   `json:"recorded_total"`
	Total              int                   `json:"total"`
	AchievementResetAt string                `json:"achievement_reset_at,omitempty"`
	Achievements       []AchievementProgress `json:"achievements"`
	AchievementCount   int                   `json:"achievement_count"`
}

type EmployeeActivityReport struct {
	Scope      string             `json:"scope"`
	Season     *models.Season     `json:"season,omitempty"`
	Items      []EmployeeActivity `json:"items"`
	Total      int                `json:"total"`
	Unassigned int                `json:"unassigned"`
}

func employeeName(value string) (string, string, error) {
	name := strings.Join(strings.Fields(strings.TrimSpace(value)), " ")
	if utf8.RuneCountInString(name) < 1 || utf8.RuneCountInString(name) > 100 {
		return "", "", ErrEmployeeInput
	}
	for _, r := range name {
		if unicode.IsControl(r) {
			return "", "", ErrEmployeeInput
		}
	}
	return name, strings.ToLower(name), nil
}

func employeeColor(value string) (string, error) {
	color := strings.ToLower(strings.TrimSpace(value))
	if color == "" {
		return "", nil
	}
	if len(color) != 7 || color[0] != '#' {
		return "", ErrEmployeeColor
	}
	for _, r := range color[1:] {
		if (r < '0' || r > '9') && (r < 'a' || r > 'f') {
			return "", ErrEmployeeColor
		}
	}
	return color, nil
}

// ListEmployees excludes soft-deleted employees. IncludeInactive still controls
// whether merely deactivated employees are returned.
func ListEmployees(ctx context.Context, db *sql.DB, includeInactive bool) ([]Employee, error) {
	return ListEmployeesWithDeleted(ctx, db, includeInactive, false)
}

// ListEmployeesWithDeleted is the admin variant: includeDeleted=true returns
// soft-deleted employees as well so they can be restored.
func ListEmployeesWithDeleted(ctx context.Context, db *sql.DB, includeInactive, includeDeleted bool) ([]Employee, error) {
	query := "SELECT id,name,color,adjustment,active,revision,created_at,updated_at,deleted_at FROM employees"
	conditions := []string{}
	if !includeInactive {
		conditions = append(conditions, "active=1")
	}
	if !includeDeleted {
		conditions = append(conditions, "deleted_at=''")
	}
	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}
	query += " ORDER BY lower(name),id"
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []Employee{}
	for rows.Next() {
		var item Employee
		if err = rows.Scan(&item.ID, &item.Name, &item.Color, &item.Adjustment, &item.Active, &item.Revision, &item.CreatedAt, &item.UpdatedAt, &item.DeletedAt); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func EmployeeIsActive(ctx context.Context, q batchQuerier, employeeID int64) (bool, error) {
	if employeeID <= 0 {
		return false, nil
	}
	var active bool
	err := q.QueryRowContext(ctx, "SELECT active FROM employees WHERE id=? AND deleted_at=''", employeeID).Scan(&active)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return active, err
}

func RequireEmployee(ctx context.Context, q batchQuerier, employeeID int64) error {
	active, err := EmployeeIsActive(ctx, q, employeeID)
	if err != nil {
		return err
	}
	if !active {
		return ErrEmployeeChoice
	}
	return nil
}

func SaveEmployee(ctx context.Context, db *sql.DB, id int64, name, color string, active bool, revision int, adjustments ...int) (Employee, error) {
	var result Employee
	adjustment := 0
	if len(adjustments) > 1 {
		return result, ErrEmployeeInput
	}
	if len(adjustments) == 1 {
		adjustment = adjustments[0]
	}
	if int64(adjustment) < -9007199254740991 || int64(adjustment) > 9007199254740991 {
		return result, ErrEmployeeAdjustment
	}
	name, key, err := employeeName(name)
	if err != nil {
		return result, err
	}
	color, err = employeeColor(color)
	if err != nil {
		return result, err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return result, err
	}
	defer tx.Rollback()
	stamp := time.Now().UTC().Format(time.RFC3339Nano)
	if id == 0 {
		if !active {
			return result, ErrEmployeeInput
		}
		inserted, insertErr := tx.ExecContext(ctx, "INSERT INTO employees(name,name_key,color,adjustment,active,revision,created_at,updated_at) VALUES(?,?,?,?,1,1,?,?)", name, key, color, adjustment, stamp, stamp)
		if insertErr != nil {
			if strings.Contains(insertErr.Error(), "UNIQUE") {
				return result, ErrEmployeeName
			}
			return result, insertErr
		}
		id, err = inserted.LastInsertId()
		if err != nil {
			return result, err
		}
	} else {
		if !active {
			var count int
			if err = tx.QueryRowContext(ctx, "SELECT count(*) FROM employees WHERE active=1 AND id!=?", id).Scan(&count); err != nil {
				return result, err
			}
			if count == 0 {
				return result, ErrEmployeeLast
			}
		}
		updated, updateErr := tx.ExecContext(ctx, "UPDATE employees SET name=?,name_key=?,color=?,adjustment=?,active=?,revision=revision+1,updated_at=? WHERE id=? AND revision=?", name, key, color, adjustment, active, stamp, id, revision)
		if updateErr != nil {
			if strings.Contains(updateErr.Error(), "UNIQUE") {
				return result, ErrEmployeeName
			}
			return result, updateErr
		}
		n, affectedErr := updated.RowsAffected()
		if affectedErr != nil {
			return result, affectedErr
		}
		if n != 1 {
			return result, ErrEmployeeChanged
		}
	}
	if err = tx.QueryRowContext(ctx, "SELECT id,name,color,adjustment,active,revision,created_at,updated_at,deleted_at FROM employees WHERE id=?", id).Scan(&result.ID, &result.Name, &result.Color, &result.Adjustment, &result.Active, &result.Revision, &result.CreatedAt, &result.UpdatedAt, &result.DeletedAt); err != nil {
		return result, err
	}
	return result, tx.Commit()
}

func loadEmployee(ctx context.Context, q batchQuerier, id int64) (Employee, error) {
	var item Employee
	err := q.QueryRowContext(ctx, "SELECT id,name,color,adjustment,active,revision,created_at,updated_at,deleted_at FROM employees WHERE id=?", id).
		Scan(&item.ID, &item.Name, &item.Color, &item.Adjustment, &item.Active, &item.Revision, &item.CreatedAt, &item.UpdatedAt, &item.DeletedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Employee{}, ErrEmployeeNotFound
	}
	return item, err
}

// DeleteEmployee soft-deletes an employee. History and adjustments stay in the
// database, but the employee disappears from selection and named statistics.
func DeleteEmployee(ctx context.Context, db *sql.DB, id int64, revision int) (Employee, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return Employee{}, err
	}
	defer tx.Rollback()
	var active bool
	var deletedAt string
	var currentRevision int
	err = tx.QueryRowContext(ctx, "SELECT active,deleted_at,revision FROM employees WHERE id=?", id).Scan(&active, &deletedAt, &currentRevision)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && deletedAt != "") {
		return Employee{}, ErrEmployeeNotFound
	}
	if err != nil {
		return Employee{}, err
	}
	if currentRevision != revision {
		return Employee{}, ErrEmployeeChanged
	}
	if active {
		var count int
		if err = tx.QueryRowContext(ctx, "SELECT count(*) FROM employees WHERE active=1 AND deleted_at='' AND id!=?", id).Scan(&count); err != nil {
			return Employee{}, err
		}
		if count == 0 {
			return Employee{}, ErrEmployeeLast
		}
	}
	stamp := time.Now().UTC().Format(time.RFC3339Nano)
	result, err := tx.ExecContext(ctx, "UPDATE employees SET deleted_at=?,active=0,revision=revision+1,updated_at=? WHERE id=? AND revision=? AND deleted_at=''", stamp, stamp, id, revision)
	if err != nil {
		return Employee{}, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return Employee{}, err
	}
	if affected != 1 {
		return Employee{}, ErrEmployeeChanged
	}
	item, err := loadEmployee(ctx, tx, id)
	if err != nil {
		return Employee{}, err
	}
	return item, tx.Commit()
}

// RestoreEmployee clears deleted_at. The employee intentionally comes back
// inactive so the administrator can review it before enabling it again.
func RestoreEmployee(ctx context.Context, db *sql.DB, id int64, revision int) (Employee, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return Employee{}, err
	}
	defer tx.Rollback()
	var deletedAt string
	var currentRevision int
	err = tx.QueryRowContext(ctx, "SELECT deleted_at,revision FROM employees WHERE id=?", id).Scan(&deletedAt, &currentRevision)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && deletedAt == "") {
		return Employee{}, ErrEmployeeNotFound
	}
	if err != nil {
		return Employee{}, err
	}
	if currentRevision != revision {
		return Employee{}, ErrEmployeeChanged
	}
	stamp := time.Now().UTC().Format(time.RFC3339Nano)
	result, err := tx.ExecContext(ctx, "UPDATE employees SET deleted_at='',active=0,revision=revision+1,updated_at=? WHERE id=? AND revision=? AND deleted_at<>''", stamp, id, revision)
	if err != nil {
		return Employee{}, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return Employee{}, err
	}
	if affected != 1 {
		return Employee{}, ErrEmployeeChanged
	}
	item, err := loadEmployee(ctx, tx, id)
	if err != nil {
		return Employee{}, err
	}
	return item, tx.Commit()
}

func validEmployeeAdjustment(adjustment int) bool {
	return int64(adjustment) >= -9007199254740991 && int64(adjustment) <= 9007199254740991
}

// ValidEmployeeAdjustment exposes the safe-integer check for HTTP payloads
// before any database write happens.
func ValidEmployeeAdjustment(adjustment int) bool { return validEmployeeAdjustment(adjustment) }

// LoadEmployeeSeasonAdjustments returns all per-season corrections keyed by
// employee ID. Missing employees simply have no entry.
func LoadEmployeeSeasonAdjustments(ctx context.Context, db *sql.DB, seasonKey string) (map[int64]int, error) {
	result := map[int64]int{}
	if strings.TrimSpace(seasonKey) == "" {
		return result, nil
	}
	rows, err := db.QueryContext(ctx, "SELECT employee_id,adjustment FROM employee_season_adjustments WHERE season_key=?", strings.TrimSpace(seasonKey))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var employeeID int64
		var adjustment int
		if err = rows.Scan(&employeeID, &adjustment); err != nil {
			return nil, err
		}
		result[employeeID] = adjustment
	}
	return result, rows.Err()
}

// UpsertEmployeeSeasonAdjustment stores the correction for one employee and
// season. Re-saving bumps the adjustment revision without touching the employee
// row itself, so the all-time revision contract stays unchanged.
func UpsertEmployeeSeasonAdjustment(ctx context.Context, db *sql.DB, employeeID int64, seasonKey string, adjustment int) error {
	seasonKey = strings.TrimSpace(seasonKey)
	if employeeID <= 0 || seasonKey == "" {
		return ErrEmployeeSeason
	}
	if !validEmployeeAdjustment(adjustment) {
		return ErrEmployeeAdjustment
	}
	_, err := db.ExecContext(ctx, `INSERT INTO employee_season_adjustments(employee_id,season_key,adjustment,revision,updated_at)
 VALUES(?,?,?,1,?)
 ON CONFLICT(employee_id,season_key) DO UPDATE SET
  adjustment=excluded.adjustment,
  revision=employee_season_adjustments.revision+1,
  updated_at=excluded.updated_at`,
		employeeID, seasonKey, adjustment, time.Now().UTC().Format(time.RFC3339Nano))
	return err
}

const employeeActivityOperations = "'storage','wheel_change','reservation','release','relocation'"

// employeePeriodFilter builds the indexed time-range filter and its arguments.
// A zero bound means "open" in that direction, so both zero values select all
// history. occurred_ns is backed by history_index_time and avoids parsing the
// immutable text timestamps.
func employeePeriodFilter(from, until time.Time) (string, []any) {
	conditions := []string{}
	args := []any{}
	if !from.IsZero() {
		conditions = append(conditions, "i.occurred_ns>=?")
		args = append(args, timeToNano(from))
	}
	if !until.IsZero() {
		conditions = append(conditions, "i.occurred_ns<?")
		args = append(args, timeToNano(until))
	}
	if len(conditions) == 0 {
		return "", args
	}
	return " AND " + strings.Join(conditions, " AND "), args
}

func employeeActivitySelect(from, until time.Time) (string, []any) {
	filter, args := employeePeriodFilter(from, until)
	query := `WITH filtered AS (
 SELECT h.employee_id,h.operation
 FROM history_events h JOIN history_index i ON i.event_id=h.id
 WHERE h.source='recorded' AND h.employee_id IS NOT NULL
   AND NOT EXISTS(SELECT 1 FROM employees de WHERE de.id=h.employee_id AND de.deleted_at<>'')
   AND h.operation IN (` + employeeActivityOperations + `)` + filter + `
), counts AS (
 SELECT employee_id,
  SUM(operation='storage') AS storage,
  SUM(operation='wheel_change') AS wheel_change,
  SUM(operation='reservation') AS reservation,
  SUM(operation='release') AS release,
  SUM(operation='relocation') AS relocation
 FROM filtered GROUP BY employee_id
)
SELECT e.id,e.name,e.color,e.adjustment,e.active,
 COALESCE(c.storage,0),COALESCE(c.wheel_change,0),COALESCE(c.reservation,0),
 COALESCE(c.release,0),COALESCE(c.relocation,0),
 (SELECT count(*) FROM admin_stock_corrections ac WHERE ac.employee_id=e.id),
 COALESCE(r.reset_at,'')
 FROM employees e LEFT JOIN counts c ON c.employee_id=e.id
 LEFT JOIN employee_achievement_resets r ON r.employee_id=e.id
 WHERE e.deleted_at=''
  AND (e.active=1 OR c.employee_id IS NOT NULL
   OR EXISTS(SELECT 1 FROM admin_stock_corrections ac WHERE ac.employee_id=e.id))
 ORDER BY lower(e.name),e.id`
	return query, args
}

func employeeUnassignedSelect(from, until time.Time) (string, []any) {
	filter, args := employeePeriodFilter(from, until)
	query := `WITH filtered AS (
 SELECT h.operation
 FROM history_events h JOIN history_index i ON i.event_id=h.id
 WHERE h.source='recorded'
   AND (h.employee_id IS NULL
    OR EXISTS(SELECT 1 FROM employees de WHERE de.id=h.employee_id AND de.deleted_at<>''))
   AND h.operation IN (` + employeeActivityOperations + `)` + filter + `
)
SELECT 0,'Nicht zugeordnet','',0,0,
 COALESCE(SUM(operation='storage'),0),
 COALESCE(SUM(operation='wheel_change'),0),
 COALESCE(SUM(operation='reservation'),0),
 COALESCE(SUM(operation='release'),0),
 COALESCE(SUM(operation='relocation'),0),
 (SELECT count(*) FROM admin_stock_corrections ac WHERE ac.employee_id IS NULL
   OR ac.employee_id IN (SELECT id FROM employees WHERE deleted_at<>'')),
 ''
 FROM filtered`
	return query, args
}

func scanEmployeeActivity(scanner stockScanner) (EmployeeActivity, error) {
	item := EmployeeActivity{Achievements: []AchievementProgress{}}
	err := scanner.Scan(&item.EmployeeID, &item.Name, &item.Color, &item.Adjustment, &item.Active, &item.Storage, &item.WheelChange, &item.Reservation, &item.Release, &item.Relocation, &item.Correction, &item.AchievementResetAt)
	item.RecordedTotal = item.Storage + item.WheelChange + item.Reservation + item.Release + item.Relocation
	item.Total = item.RecordedTotal + item.Adjustment
	return item, err
}

// EmployeeActivityStats groups recorded operations per employee. The optional
// period is filtered through the indexed history time, so no payload text is
// parsed and each employee needs only one grouped pass instead of one
// correlated subquery per operation. For season reports the optional seasonKey
// loads per-season corrections, which only change Total, never RecordedTotal.
func EmployeeActivityStats(ctx context.Context, db *sql.DB, from, until time.Time, seasonKeys ...string) (EmployeeActivityReport, error) {
	result := EmployeeActivityReport{Scope: "all", Items: []EmployeeActivity{}}
	if !from.IsZero() || !until.IsZero() {
		result.Scope = "season"
	}
	seasonKey := ""
	if len(seasonKeys) > 0 {
		seasonKey = strings.TrimSpace(seasonKeys[0])
	}
	query, args := employeeActivitySelect(from, until)
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return result, err
	}
	defer rows.Close()
	for rows.Next() {
		item, scanErr := scanEmployeeActivity(rows)
		if scanErr != nil {
			return result, scanErr
		}
		// The manual correction only applies to the all-time admin total;
		// season statistics always show the real recorded operations.
		if result.Scope == "season" {
			item.Adjustment = 0
			item.Total = item.RecordedTotal
		}
		result.Items = append(result.Items, item)
		result.Total += item.Total
	}
	if err = rows.Err(); err != nil {
		return result, err
	}
	unassignedQuery, unassignedArgs := employeeUnassignedSelect(from, until)
	unassigned, err := scanEmployeeActivity(db.QueryRowContext(ctx, unassignedQuery, unassignedArgs...))
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return result, err
	}
	// "Nicht zugeordnet" is reported separately and must not inflate the
	// employee total shown in the chart.
	result.Unassigned = unassigned.Total
	if unassigned.Total > 0 {
		result.Items = append(result.Items, unassigned)
	}
	if result.Scope == "season" && seasonKey != "" {
		adjustments, loadErr := LoadEmployeeSeasonAdjustments(ctx, db, seasonKey)
		if loadErr != nil {
			return result, loadErr
		}
		total := 0
		for index := range result.Items {
			// The unassigned pseudo-employee has no adjustment and stays out of
			// the named employee total.
			if result.Items[index].EmployeeID == 0 {
				continue
			}
			result.Items[index].SeasonAdjustment = adjustments[result.Items[index].EmployeeID]
			result.Items[index].Total = result.Items[index].RecordedTotal + result.Items[index].SeasonAdjustment
			total += result.Items[index].Total
		}
		result.Total = total
	}
	return result, nil
}
