package database

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

var (
	ErrEmployeeInput   = errors.New("Mitarbeitername mit 1–100 Zeichen erforderlich.")
	ErrEmployeeChanged = errors.New("Mitarbeiter wurde zwischenzeitlich geändert. Bitte neu laden.")
	ErrEmployeeName    = errors.New("Dieser Mitarbeitername ist bereits vergeben.")
	ErrEmployeeLast    = errors.New("Mindestens ein aktiver Mitarbeiter ist erforderlich.")
	ErrEmployeeChoice  = errors.New("Bitte einen aktiven Mitarbeiter auswählen.")
)

type Employee struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Active    bool   `json:"active"`
	Revision  int    `json:"revision"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type EmployeeActivity struct {
	EmployeeID  int64  `json:"employee_id"`
	Name        string `json:"name"`
	Active      bool   `json:"active"`
	Storage     int    `json:"storage"`
	WheelChange int    `json:"wheel_change"`
	Reservation int    `json:"reservation"`
	Release     int    `json:"release"`
	Relocation  int    `json:"relocation"`
	Correction  int    `json:"correction"`
	Total       int    `json:"total"`
}

type EmployeeActivityReport struct {
	Items []EmployeeActivity `json:"items"`
	Total int                `json:"total"`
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

func ListEmployees(ctx context.Context, db *sql.DB, includeInactive bool) ([]Employee, error) {
	query := "SELECT id,name,active,revision,created_at,updated_at FROM employees"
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
		if err = rows.Scan(&item.ID, &item.Name, &item.Active, &item.Revision, &item.CreatedAt, &item.UpdatedAt); err != nil {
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

func SaveEmployee(ctx context.Context, db *sql.DB, id int64, name string, active bool, revision int) (Employee, error) {
	var result Employee
	name, key, err := employeeName(name)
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
		inserted, insertErr := tx.ExecContext(ctx, "INSERT INTO employees(name,name_key,active,revision,created_at,updated_at) VALUES(?,?,1,1,?,?)", name, key, stamp, stamp)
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
		updated, updateErr := tx.ExecContext(ctx, "UPDATE employees SET name=?,name_key=?,active=?,revision=revision+1,updated_at=? WHERE id=? AND revision=?", name, key, active, stamp, id, revision)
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
	if err = tx.QueryRowContext(ctx, "SELECT id,name,active,revision,created_at,updated_at FROM employees WHERE id=?", id).Scan(&result.ID, &result.Name, &result.Active, &result.Revision, &result.CreatedAt, &result.UpdatedAt); err != nil {
		return result, err
	}
	return result, tx.Commit()
}

func employeeActivitySelect() string {
	return `SELECT e.id,e.name,e.active,
	 (SELECT count(*) FROM history_events h WHERE h.employee_id=e.id AND h.source='recorded' AND h.operation='storage'),
	 (SELECT count(*) FROM history_events h WHERE h.employee_id=e.id AND h.source='recorded' AND h.operation='wheel_change'),
	 (SELECT count(*) FROM history_events h WHERE h.employee_id=e.id AND h.source='recorded' AND h.operation='reservation'),
	 (SELECT count(*) FROM history_events h WHERE h.employee_id=e.id AND h.source='recorded' AND h.operation='release'),
	 (SELECT count(*) FROM history_events h WHERE h.employee_id=e.id AND h.source='recorded' AND h.operation='relocation'),
	 (SELECT count(*) FROM admin_stock_corrections c WHERE c.employee_id=e.id)
	 FROM employees e`
}

func scanEmployeeActivity(scanner stockScanner) (EmployeeActivity, error) {
	var item EmployeeActivity
	err := scanner.Scan(&item.EmployeeID, &item.Name, &item.Active, &item.Storage, &item.WheelChange, &item.Reservation, &item.Release, &item.Relocation, &item.Correction)
	item.Total = item.Storage + item.WheelChange + item.Reservation + item.Release + item.Relocation + item.Correction
	return item, err
}

func EmployeeActivityStats(ctx context.Context, db *sql.DB) (EmployeeActivityReport, error) {
	result := EmployeeActivityReport{Items: []EmployeeActivity{}}
	rows, err := db.QueryContext(ctx, employeeActivitySelect()+` WHERE e.active=1 OR EXISTS(SELECT 1 FROM history_events h WHERE h.employee_id=e.id)
	 OR EXISTS(SELECT 1 FROM admin_stock_corrections c WHERE c.employee_id=e.id) ORDER BY lower(e.name),e.id`)
	if err != nil {
		return result, err
	}
	defer rows.Close()
	for rows.Next() {
		item, scanErr := scanEmployeeActivity(rows)
		if scanErr != nil {
			return result, scanErr
		}
		result.Items = append(result.Items, item)
		result.Total += item.Total
	}
	unassigned := db.QueryRowContext(ctx, `SELECT 0,'Nicht zugeordnet',0,
	 (SELECT count(*) FROM history_events h WHERE h.employee_id IS NULL AND h.source='recorded' AND h.operation='storage'),
	 (SELECT count(*) FROM history_events h WHERE h.employee_id IS NULL AND h.source='recorded' AND h.operation='wheel_change'),
	 (SELECT count(*) FROM history_events h WHERE h.employee_id IS NULL AND h.source='recorded' AND h.operation='reservation'),
	 (SELECT count(*) FROM history_events h WHERE h.employee_id IS NULL AND h.source='recorded' AND h.operation='release'),
	 (SELECT count(*) FROM history_events h WHERE h.employee_id IS NULL AND h.source='recorded' AND h.operation='relocation'),
	 (SELECT count(*) FROM admin_stock_corrections c WHERE c.employee_id IS NULL)`)
	item, err := scanEmployeeActivity(unassigned)
	if err != nil {
		return result, err
	}
	if item.Total > 0 {
		result.Items = append(result.Items, item)
		result.Total += item.Total
	}
	return result, nil
}
