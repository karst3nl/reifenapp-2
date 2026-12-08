package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

var (
	ErrAchievementInput    = errors.New("Erfolg ist ungültig.")
	ErrAchievementName     = errors.New("Dieser Erfolgsname ist bereits vergeben.")
	ErrAchievementRevision = errors.New("Erfolg wurde zwischenzeitlich geändert. Bitte neu laden.")
	ErrAchievementNotFound = errors.New("Erfolg wurde nicht gefunden.")
	// ErrAchievementValidation is kept as a descriptive alias for callers.
	ErrAchievementValidation = ErrAchievementInput
)

var achievementIcons = map[string]bool{
	"star": true, "trophy": true, "medal": true, "wheel": true, "box": true,
	"calendar": true, "release": true, "bolt": true, "crown": true,
}

var achievementMetrics = map[string]bool{
	"total": true, "storage": true, "wheel_change": true,
	"reservation": true, "release": true, "relocation": true,
}

type EmployeeAchievement struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
	Metric      string `json:"metric"`
	Threshold   int    `json:"threshold"`
	SortOrder   int    `json:"sort_order"`
	Active      bool   `json:"active"`
	Revision    int    `json:"revision"`
}

type AchievementDefinitionInput struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
	Metric      string `json:"metric"`
	Threshold   int    `json:"threshold"`
	SortOrder   int    `json:"sort_order"`
	Active      bool   `json:"active"`
	Revision    int    `json:"revision"`
}

type AchievementProgress struct {
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Icon        string  `json:"icon"`
	Metric      string  `json:"metric"`
	Threshold   int     `json:"threshold"`
	Value       int     `json:"value"`
	Unlocked    bool    `json:"unlocked"`
	Progress    float64 `json:"progress"`
}

type EmployeeAchievementProgress struct {
	Achievements     []AchievementProgress `json:"achievements"`
	AchievementCount int                   `json:"achievement_count"`
}

func achievementKey(name string) string {
	return strings.Join(strings.Fields(strings.ToLower(name)), " ")
}

func achievementInputError(format string, args ...any) error {
	return fmt.Errorf("%w %s", ErrAchievementInput, fmt.Sprintf(format, args...))
}

func defaultAchievementDefinitions() []EmployeeAchievement {
	values := []struct {
		name, description, icon, metric string
		threshold, sortOrder            int
	}{
		{"Erster Vorgang", "Den ersten erfassten Vorgang abschließen.", "star", "total", 1, 10},
		{"Rädertauscher", "Zehn Radwechsel durchführen.", "wheel", "wheel_change", 10, 20},
		{"Saisonprofi", "Fünfzig Radwechsel durchführen.", "trophy", "wheel_change", 50, 30},
		{"Einlagerer", "Fünfundzwanzig Neueinlagerungen durchführen.", "box", "storage", 25, 40},
		{"Reservierungsprofi", "Zehn Reservierungen anlegen.", "calendar", "reservation", 10, 50},
		{"Auslagerungsprofi", "Fünfundzwanzig Auslagerungen durchführen.", "release", "release", 25, 60},
		{"Allrounder", "Einhundert Vorgänge insgesamt abschließen.", "medal", "total", 100, 70},
		{"Lagermeister", "Fünfhundert Vorgänge insgesamt abschließen.", "crown", "total", 500, 80},
	}
	result := make([]EmployeeAchievement, 0, len(values))
	for _, value := range values {
		result = append(result, EmployeeAchievement{
			Name: value.name, Description: value.description, Icon: value.icon,
			Metric: value.metric, Threshold: value.threshold, SortOrder: value.sortOrder,
			Active: true, Revision: 1,
		})
	}
	return result
}

func validateAchievement(input *AchievementDefinitionInput) error {
	input.Name = strings.Join(strings.Fields(strings.TrimSpace(input.Name)), " ")
	nameLength := utf8.RuneCountInString(input.Name)
	if nameLength < 1 || nameLength > 80 {
		return achievementInputError("Der Name muss zwischen 1 und 80 Zeichen lang sein.")
	}
	for _, r := range input.Name {
		if unicode.IsControl(r) {
			return achievementInputError("Der Name enthält unzulässige Zeichen.")
		}
	}
	input.Description = strings.TrimSpace(input.Description)
	if utf8.RuneCountInString(input.Description) > 500 {
		return achievementInputError("Die Beschreibung darf höchstens 500 Zeichen lang sein.")
	}
	input.Icon = strings.ToLower(strings.TrimSpace(input.Icon))
	if !achievementIcons[input.Icon] {
		return achievementInputError("Das Symbol ist nicht erlaubt.")
	}
	input.Metric = strings.ToLower(strings.TrimSpace(input.Metric))
	if !achievementMetrics[input.Metric] {
		return achievementInputError("Die Metrik ist nicht erlaubt.")
	}
	if input.Threshold < 1 || input.Threshold > 1000000 {
		return achievementInputError("Die Schwelle muss zwischen 1 und 1000000 liegen.")
	}
	if input.SortOrder < -1000000 || input.SortOrder > 1000000 {
		return achievementInputError("Die Reihenfolge muss zwischen -1000000 und 1000000 liegen.")
	}
	return nil
}

func ListAchievements(ctx context.Context, db *sql.DB, includeInactive bool) ([]EmployeeAchievement, error) {
	query := "SELECT id,name,description,icon,metric,threshold,sort_order,active,revision FROM employee_achievements"
	if !includeInactive {
		query += " WHERE active=1"
	}
	query += " ORDER BY sort_order,lower(name),id"
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []EmployeeAchievement{}
	for rows.Next() {
		var item EmployeeAchievement
		if err = rows.Scan(&item.ID, &item.Name, &item.Description, &item.Icon, &item.Metric, &item.Threshold, &item.SortOrder, &item.Active, &item.Revision); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func SaveAchievement(ctx context.Context, db *sql.DB, input AchievementDefinitionInput) (EmployeeAchievement, error) {
	var result EmployeeAchievement
	if err := validateAchievement(&input); err != nil {
		return result, err
	}
	key := achievementKey(input.Name)
	stamp := time.Now().UTC().Format(time.RFC3339Nano)
	if input.ID == 0 {
		inserted, err := db.ExecContext(ctx, `INSERT INTO employee_achievements(name,name_key,description,icon,metric,threshold,sort_order,active,revision,created_at,updated_at)
 VALUES(?,?,?,?,?,?,?,?,1,?,?)`, input.Name, key, input.Description, input.Icon, input.Metric, input.Threshold, input.SortOrder, input.Active, stamp, stamp)
		if err != nil {
			if strings.Contains(err.Error(), "UNIQUE") {
				return result, ErrAchievementName
			}
			return result, err
		}
		input.ID, err = inserted.LastInsertId()
		if err != nil {
			return result, err
		}
	} else {
		if input.Revision < 1 {
			return result, ErrAchievementRevision
		}
		updated, err := db.ExecContext(ctx, `UPDATE employee_achievements
 SET name=?,name_key=?,description=?,icon=?,metric=?,threshold=?,sort_order=?,active=?,revision=revision+1,updated_at=?
 WHERE id=? AND revision=?`, input.Name, key, input.Description, input.Icon, input.Metric, input.Threshold, input.SortOrder, input.Active, stamp, input.ID, input.Revision)
		if err != nil {
			if strings.Contains(err.Error(), "UNIQUE") {
				return result, ErrAchievementName
			}
			return result, err
		}
		affected, err := updated.RowsAffected()
		if err != nil {
			return result, err
		}
		if affected != 1 {
			return result, ErrAchievementRevision
		}
	}
	err := db.QueryRowContext(ctx, "SELECT id,name,description,icon,metric,threshold,sort_order,active,revision FROM employee_achievements WHERE id=?", input.ID).Scan(&result.ID, &result.Name, &result.Description, &result.Icon, &result.Metric, &result.Threshold, &result.SortOrder, &result.Active, &result.Revision)
	return result, err
}

func DeleteAchievement(ctx context.Context, db *sql.DB, id int64, revision int) error {
	if id <= 0 || revision < 1 {
		return ErrAchievementRevision
	}
	result, err := db.ExecContext(ctx, "DELETE FROM employee_achievements WHERE id=? AND revision=?", id, revision)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected != 1 {
		return ErrAchievementRevision
	}
	return nil
}

func RestoreDefaultAchievements(ctx context.Context, db *sql.DB) ([]EmployeeAchievement, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	stamp := time.Now().UTC().Format(time.RFC3339Nano)
	for _, item := range defaultAchievementDefinitions() {
		key := achievementKey(item.Name)
		if _, err = tx.ExecContext(ctx, `INSERT INTO employee_achievements(name,name_key,description,icon,metric,threshold,sort_order,active,revision,created_at,updated_at)
 SELECT ?,?,?,?,?,?,?,1,1,?,?
 WHERE NOT EXISTS (SELECT 1 FROM employee_achievements WHERE name_key=?)`, item.Name, key, item.Description, item.Icon, item.Metric, item.Threshold, item.SortOrder, stamp, stamp, key); err != nil {
			return nil, err
		}
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return ListAchievements(ctx, db, true)
}

// AchievementBaseline stores the all-time operation counts at the moment an
// employee's achievement progress was reset. Progress is evaluated against the
// current counts minus this baseline without changing statistics or history.
type AchievementBaseline struct {
	Storage     int `json:"storage"`
	WheelChange int `json:"wheel_change"`
	Reservation int `json:"reservation"`
	Release     int `json:"release"`
	Relocation  int `json:"relocation"`
}

// Value returns the baseline for a single achievement metric. The total is the
// sum of all five underlying operation counts.
func (b AchievementBaseline) Value(metric string) int {
	switch metric {
	case "storage":
		return b.Storage
	case "wheel_change":
		return b.WheelChange
	case "reservation":
		return b.Reservation
	case "release":
		return b.Release
	case "relocation":
		return b.Relocation
	default:
		return b.Storage + b.WheelChange + b.Reservation + b.Release + b.Relocation
	}
}

type AchievementReset struct {
	EmployeeID int64  `json:"employee_id"`
	ResetAt    string `json:"reset_at"`
}

// ListAchievementBaselines loads all stored baselines in a single query.
func ListAchievementBaselines(ctx context.Context, db *sql.DB) (map[int64]AchievementBaseline, error) {
	rows, err := db.QueryContext(ctx, `SELECT employee_id,storage,wheel_change,reservation,release,relocation
 FROM employee_achievement_resets`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := map[int64]AchievementBaseline{}
	for rows.Next() {
		var employeeID int64
		var baseline AchievementBaseline
		if err = rows.Scan(&employeeID, &baseline.Storage, &baseline.WheelChange, &baseline.Reservation, &baseline.Release, &baseline.Relocation); err != nil {
			return nil, err
		}
		result[employeeID] = baseline
	}
	return result, rows.Err()
}

// ResetEmployeeAchievements stores the current all-time recorded counts as a
// new baseline. Later achievement progress only counts operations after this
// reset; statistics, history and adjustments remain untouched.
func ResetEmployeeAchievements(ctx context.Context, db *sql.DB, employeeID int64) (AchievementReset, error) {
	var result AchievementReset
	var exists int
	err := db.QueryRowContext(ctx, "SELECT 1 FROM employees WHERE id=?", employeeID).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return result, ErrEmployeeNotFound
	}
	if err != nil {
		return result, err
	}
	var baseline AchievementBaseline
	err = db.QueryRowContext(ctx, `SELECT
 COALESCE(SUM(operation='storage'),0),
 COALESCE(SUM(operation='wheel_change'),0),
 COALESCE(SUM(operation='reservation'),0),
 COALESCE(SUM(operation='release'),0),
 COALESCE(SUM(operation='relocation'),0)
 FROM history_events
 WHERE source='recorded' AND employee_id=?
  AND operation IN (`+employeeActivityOperations+`)`, employeeID).Scan(
		&baseline.Storage, &baseline.WheelChange, &baseline.Reservation, &baseline.Release, &baseline.Relocation)
	if err != nil {
		return result, err
	}
	stamp := time.Now().UTC().Format(time.RFC3339Nano)
	_, err = db.ExecContext(ctx, `INSERT INTO employee_achievement_resets(employee_id,storage,wheel_change,reservation,release,relocation,reset_at)
 VALUES(?,?,?,?,?,?,?)
 ON CONFLICT(employee_id) DO UPDATE SET
  storage=excluded.storage,wheel_change=excluded.wheel_change,reservation=excluded.reservation,
  release=excluded.release,relocation=excluded.relocation,reset_at=excluded.reset_at`,
		employeeID, baseline.Storage, baseline.WheelChange, baseline.Reservation, baseline.Release, baseline.Relocation, stamp)
	if err != nil {
		return result, err
	}
	result.EmployeeID = employeeID
	result.ResetAt = stamp
	return result, nil
}

func achievementMetricValue(item EmployeeActivity, metric string) int {
	total := item.Storage + item.WheelChange + item.Reservation + item.Release + item.Relocation
	switch metric {
	case "storage":
		return item.Storage
	case "wheel_change":
		return item.WheelChange
	case "reservation":
		return item.Reservation
	case "release":
		return item.Release
	case "relocation":
		return item.Relocation
	default:
		return total
	}
}

// EvaluateAchievements computes live progress per employee from real recorded
// operations without an achievement reset baseline.
func EvaluateAchievements(activities []EmployeeActivity, definitions []EmployeeAchievement) map[int64]EmployeeAchievementProgress {
	return EvaluateAchievementsWithBaselines(activities, definitions, nil)
}

func achievementAdjustedValue(activity EmployeeActivity, metric string, baseline AchievementBaseline) int {
	positive := func(value int) int {
		if value < 0 {
			return 0
		}
		return value
	}
	total := positive(activity.Storage-baseline.Storage) +
		positive(activity.WheelChange-baseline.WheelChange) +
		positive(activity.Reservation-baseline.Reservation) +
		positive(activity.Release-baseline.Release) +
		positive(activity.Relocation-baseline.Relocation)
	switch metric {
	case "storage":
		return positive(activity.Storage - baseline.Storage)
	case "wheel_change":
		return positive(activity.WheelChange - baseline.WheelChange)
	case "reservation":
		return positive(activity.Reservation - baseline.Reservation)
	case "release":
		return positive(activity.Release - baseline.Release)
	case "relocation":
		return positive(activity.Relocation - baseline.Relocation)
	default:
		return total
	}
}

// EvaluateAchievementsWithBaselines computes live progress per employee from
// real recorded operations, subtracting any stored reset baseline. Manual
// employee adjustments are deliberately not part of the underlying counts.
func EvaluateAchievementsWithBaselines(activities []EmployeeActivity, definitions []EmployeeAchievement, baselines map[int64]AchievementBaseline) map[int64]EmployeeAchievementProgress {
	result := map[int64]EmployeeAchievementProgress{}
	for _, activity := range activities {
		if activity.EmployeeID <= 0 {
			continue
		}
		baseline := baselines[activity.EmployeeID]
		entry := EmployeeAchievementProgress{Achievements: []AchievementProgress{}}
		for _, definition := range definitions {
			if !definition.Active || definition.Threshold < 1 {
				continue
			}
			value := achievementAdjustedValue(activity, definition.Metric, baseline)
			progress := math.Min(float64(value)/float64(definition.Threshold), 1)
			if progress < 0 {
				progress = 0
			}
			unlocked := value >= definition.Threshold
			if unlocked {
				entry.AchievementCount++
			}
			entry.Achievements = append(entry.Achievements, AchievementProgress{
				ID: definition.ID, Name: definition.Name, Description: definition.Description,
				Icon: definition.Icon, Metric: definition.Metric, Threshold: definition.Threshold,
				Value: value, Unlocked: unlocked, Progress: progress,
			})
		}
		result[activity.EmployeeID] = entry
	}
	return result
}
