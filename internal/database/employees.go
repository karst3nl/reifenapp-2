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

func ListEmployees(ctx context.Context, db *sql.DB, includeInactive bool) ([]Employee, error) {
	query := "SELECT id,name,color,adjustment,active,revision,created_at,updated_at FROM employees"
	if !includeInactive {
		query += " WHERE active=1"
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
		if err = rows.Scan(&item.ID, &item.Name, &item.Color, &item.Adjustment, &item.Active, &item.Revision, &item.CreatedAt, &item.UpdatedAt); err != nil {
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
	err := q.QueryRowContext(ctx, "SELECT active FROM employees WHERE id=?", employeeID).Scan(&active)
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
	if err = tx.QueryRowContext(ctx, "SELECT id,name,color,adjustment,active,revision,created_at,updated_at FROM employees WHERE id=?", id).Scan(&result.ID, &result.Name, &result.Color, &result.Adjustment, &result.Active, &result.Revision, &result.CreatedAt, &result.UpdatedAt); err != nil {
		return result, err
	}
	return result, tx.Commit()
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
 WHERE e.active=1 OR c.employee_id IS NOT NULL
  OR EXISTS(SELECT 1 FROM admin_stock_corrections ac WHERE ac.employee_id=e.id)
 ORDER BY lower(e.name),e.id`
	return query, args
}

func employeeUnassignedSelect(from, until time.Time) (string, []any) {
	filter, args := employeePeriodFilter(from, until)
	query := `WITH filtered AS (
 SELECT h.operation
 FROM history_events h JOIN history_index i ON i.event_id=h.id
 WHERE h.source='recorded' AND h.employee_id IS NULL
   AND h.operation IN (` + employeeActivityOperations + `)` + filter + `
)
SELECT 0,'Nicht zugeordnet','',0,0,
 COALESCE(SUM(operation='storage'),0),
 COALESCE(SUM(operation='wheel_change'),0),
 COALESCE(SUM(operation='reservation'),0),
 COALESCE(SUM(operation='release'),0),
 COALESCE(SUM(operation='relocation'),0),
 (SELECT count(*) FROM admin_stock_corrections ac WHERE ac.employee_id IS NULL),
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
// correlated subquery per operation.
func EmployeeActivityStats(ctx context.Context, db *sql.DB, from, until time.Time) (EmployeeActivityReport, error) {
	result := EmployeeActivityReport{Scope: "all", Items: []EmployeeActivity{}}
	if !from.IsZero() || !until.IsZero() {
		result.Scope = "season"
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
	return result, nil
}
