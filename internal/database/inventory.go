// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

var (
	ErrInventoryInput       = errors.New("Inventurdaten sind ungültig.")
	ErrInventoryNoPlaces    = errors.New("Der ausgewählte Lagerort enthält keine aktiven Lagerplätze.")
	ErrInventoryNotFound    = errors.New("Inventurrunde oder Lagerplatz wurde nicht gefunden.")
	ErrInventoryClosed      = errors.New("Diese Inventurrunde ist bereits abgeschlossen.")
	ErrInventoryIncomplete  = errors.New("Es sind noch ungeprüfte Lagerplätze vorhanden.")
	ErrInventoryInvalidArea = errors.New("Der ausgewählte Lagerort wurde nicht gefunden.")
)

type InventorySnapshotRecord struct {
	ClaimID  int64  `json:"claim_id"`
	Revision int64  `json:"revision"`
	Kind     string `json:"kind"`
	Name     string `json:"name"`
	Plate    string `json:"plate"`
	Car      string `json:"car"`
	TireType string `json:"tire_type"`
}

type InventoryItem struct {
	ID           int64                     `json:"id"`
	Place        string                    `json:"place"`
	ExpectedKind string                    `json:"expected_kind"`
	Expected     []InventorySnapshotRecord `json:"expected"`
	Result       string                    `json:"result"`
	Notes        string                    `json:"notes"`
	CheckedAt    string                    `json:"checked_at"`
	Conflict     bool                      `json:"conflict"`
}

type InventoryRound struct {
	ID            int64           `json:"id"`
	Area          string          `json:"area"`
	Status        string          `json:"status"`
	EmployeeID    int64           `json:"employee_id"`
	EmployeeName  string          `json:"employee_name"`
	CreatedAt     string          `json:"created_at"`
	CompletedAt   string          `json:"completed_at"`
	Total         int             `json:"total"`
	Checked       int             `json:"checked"`
	Discrepancies int             `json:"discrepancies"`
	Conflicts     int             `json:"conflicts"`
	Items         []InventoryItem `json:"items,omitempty"`
}

type InventoryItemUpdate struct {
	Result string `json:"result"`
	Notes  string `json:"notes"`
}

func inventoryTimestamp() string {
	return time.Now().UTC().Format(time.RFC3339Nano)
}

func CreateInventoryRound(ctx context.Context, db *sql.DB, area string, employeeID int64) (InventoryRound, error) {
	area = strings.TrimSpace(area)
	if len(area) > 12 || employeeID <= 0 {
		return InventoryRound{}, ErrInventoryInput
	}
	if area != "" {
		var exists int
		if err := db.QueryRowContext(ctx, "SELECT count(*) FROM storage_areas WHERE code=?", area).Scan(&exists); err != nil {
			return InventoryRound{}, err
		}
		if exists == 0 {
			return InventoryRound{}, ErrInventoryInvalidArea
		}
	}
	if err := RequireEmployee(ctx, db, employeeID); err != nil {
		return InventoryRound{}, err
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return InventoryRound{}, err
	}
	defer tx.Rollback()

	var employeeName string
	if err = tx.QueryRowContext(ctx, "SELECT name FROM employees WHERE id=? AND active=1 AND deleted_at=''", employeeID).Scan(&employeeName); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return InventoryRound{}, ErrEmployeeChoice
		}
		return InventoryRound{}, err
	}
	createdAt := inventoryTimestamp()
	result, err := tx.ExecContext(ctx, `INSERT INTO inventory_rounds(area,status,employee_id,employee_name,created_at)
 VALUES(?,'in_progress',?,?,?)`, area, employeeID, employeeName, createdAt)
	if err != nil {
		return InventoryRound{}, err
	}
	roundID, err := result.LastInsertId()
	if err != nil {
		return InventoryRound{}, err
	}

	rows, err := tx.QueryContext(ctx, `SELECT p.id,c.id,COALESCE(c.revision,0),COALESCE(c.kind,''),COALESCE(cu.name,''),
 COALESCE(v.plate,''),COALESCE(v.car,''),COALESCE(d.tire_type,'')
 FROM storage_places p
 LEFT JOIN storage_claims c ON c.place_id=p.id AND c.status='active'
 LEFT JOIN tire_sets t ON t.id=c.tire_set_id
 LEFT JOIN vehicles v ON v.id=t.vehicle_id
 LEFT JOIN customers cu ON cu.id=v.customer_id
 LEFT JOIN storage_details d ON d.claim_id=c.id
 WHERE p.enabled=1 AND (?='' OR p.area=?)
 ORDER BY p.area COLLATE NOCASE,p.number,c.id`, area, area)
	if err != nil {
		return InventoryRound{}, err
	}

	type placeSnapshot struct {
		place    string
		expected []InventorySnapshotRecord
	}
	snapshots := make([]placeSnapshot, 0)
	for rows.Next() {
		var place string
		var claimID sql.NullInt64
		var record InventorySnapshotRecord
		if err = rows.Scan(&place, &claimID, &record.Revision, &record.Kind, &record.Name, &record.Plate, &record.Car, &record.TireType); err != nil {
			rows.Close()
			return InventoryRound{}, err
		}
		if len(snapshots) == 0 || snapshots[len(snapshots)-1].place != place {
			snapshots = append(snapshots, placeSnapshot{place: place, expected: []InventorySnapshotRecord{}})
		}
		if claimID.Valid {
			record.ClaimID = claimID.Int64
			snapshots[len(snapshots)-1].expected = append(snapshots[len(snapshots)-1].expected, record)
		}
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return InventoryRound{}, err
	}
	if len(snapshots) == 0 {
		return InventoryRound{}, ErrInventoryNoPlaces
	}

	insert, err := tx.PrepareContext(ctx, `INSERT INTO inventory_round_items(round_id,place_id,expected_kind,expected_json)
 VALUES(?,?,?,?)`)
	if err != nil {
		return InventoryRound{}, err
	}
	defer insert.Close()
	for _, snapshot := range snapshots {
		kind := "free"
		for _, record := range snapshot.expected {
			if record.Kind == "occupancy" {
				kind = "occupied"
				break
			}
			if record.Kind == "reservation" {
				kind = "reserved"
			}
		}
		expected, marshalErr := json.Marshal(snapshot.expected)
		if marshalErr != nil {
			return InventoryRound{}, marshalErr
		}
		if _, err = insert.ExecContext(ctx, roundID, snapshot.place, kind, string(expected)); err != nil {
			return InventoryRound{}, err
		}
	}
	if err = tx.Commit(); err != nil {
		return InventoryRound{}, err
	}
	return GetInventoryRound(ctx, db, roundID)
}

func ListInventoryRounds(ctx context.Context, db *sql.DB) ([]InventoryRound, error) {
	rows, err := db.QueryContext(ctx, `SELECT r.id,r.area,r.status,r.employee_id,r.employee_name,r.created_at,r.completed_at,
 COUNT(i.id),COALESCE(SUM(CASE WHEN i.result<>'' THEN 1 ELSE 0 END),0),
 COALESCE(SUM(CASE WHEN i.result NOT IN ('','matches') THEN 1 ELSE 0 END),0)
 FROM inventory_rounds r LEFT JOIN inventory_round_items i ON i.round_id=r.id
 GROUP BY r.id ORDER BY r.id DESC LIMIT 50`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []InventoryRound{}
	for rows.Next() {
		var round InventoryRound
		if err = rows.Scan(&round.ID, &round.Area, &round.Status, &round.EmployeeID, &round.EmployeeName,
			&round.CreatedAt, &round.CompletedAt, &round.Total, &round.Checked, &round.Discrepancies); err != nil {
			return nil, err
		}
		result = append(result, round)
	}
	return result, rows.Err()
}

func GetInventoryRound(ctx context.Context, db *sql.DB, roundID int64) (InventoryRound, error) {
	var round InventoryRound
	err := db.QueryRowContext(ctx, `SELECT id,area,status,employee_id,employee_name,created_at,completed_at
 FROM inventory_rounds WHERE id=?`, roundID).Scan(
		&round.ID, &round.Area, &round.Status, &round.EmployeeID, &round.EmployeeName, &round.CreatedAt, &round.CompletedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return InventoryRound{}, ErrInventoryNotFound
	}
	if err != nil {
		return InventoryRound{}, err
	}
	rows, err := db.QueryContext(ctx, `SELECT i.id,i.place_id,i.expected_kind,i.expected_json,i.result,i.notes,i.checked_at,i.conflict
 FROM inventory_round_items i JOIN storage_places p ON p.id=i.place_id
 WHERE i.round_id=? ORDER BY p.area COLLATE NOCASE,p.number,i.id`, roundID)
	if err != nil {
		return InventoryRound{}, err
	}
	defer rows.Close()
	round.Items = []InventoryItem{}
	for rows.Next() {
		var item InventoryItem
		var expectedJSON string
		if err = rows.Scan(&item.ID, &item.Place, &item.ExpectedKind, &expectedJSON, &item.Result, &item.Notes, &item.CheckedAt, &item.Conflict); err != nil {
			return InventoryRound{}, err
		}
		item.Expected = []InventorySnapshotRecord{}
		if err = json.Unmarshal([]byte(expectedJSON), &item.Expected); err != nil {
			return InventoryRound{}, err
		}
		round.Total++
		if item.Result != "" {
			round.Checked++
		}
		if item.Result != "" && item.Result != "matches" {
			round.Discrepancies++
		}
		round.Items = append(round.Items, item)
	}
	if err = rows.Err(); err != nil {
		return InventoryRound{}, err
	}
	if err = markInventoryConflicts(ctx, db, roundID, round.Items, round.Status == "in_progress"); err != nil {
		return InventoryRound{}, err
	}
	for _, item := range round.Items {
		if item.Conflict {
			round.Conflicts++
		}
	}
	return round, nil
}

type inventoryClaimVersion struct {
	id       int64
	revision int64
	kind     string
}

func markInventoryConflicts(ctx context.Context, db *sql.DB, roundID int64, items []InventoryItem, compareLive bool) error {
	if !compareLive {
		return nil
	}
	current := make(map[string][]inventoryClaimVersion, len(items))
	rows, err := db.QueryContext(ctx, `SELECT i.place_id,c.id,COALESCE(c.revision,0),COALESCE(c.kind,'')
 FROM inventory_round_items i
 LEFT JOIN storage_claims c ON c.place_id=i.place_id AND c.status='active'
 WHERE i.round_id=? ORDER BY i.place_id,c.id`, roundID)
	if err != nil {
		return err
	}
	for rows.Next() {
		var place string
		var id sql.NullInt64
		var version inventoryClaimVersion
		if err = rows.Scan(&place, &id, &version.revision, &version.kind); err != nil {
			rows.Close()
			return err
		}
		if id.Valid {
			version.id = id.Int64
			current[place] = append(current[place], version)
		}
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	for index := range items {
		expected := make(map[int64]InventorySnapshotRecord, len(items[index].Expected))
		for _, record := range items[index].Expected {
			expected[record.ClaimID] = record
		}
		actual := current[items[index].Place]
		if len(expected) != len(actual) {
			items[index].Conflict = true
			continue
		}
		for _, claim := range actual {
			record, ok := expected[claim.id]
			if !ok || record.Revision != claim.revision || record.Kind != claim.kind {
				items[index].Conflict = true
				break
			}
		}
	}
	return nil
}

func validInventoryResult(kind, result string) bool {
	switch kind {
	case "occupied":
		return result == "matches" || result == "missing" || result == "wrong_set" ||
			result == "damaged" || result == "other"
	case "reserved":
		return result == "matches" || result == "unexpected" || result == "reservation_issue" || result == "other"
	case "free":
		return result == "matches" || result == "unexpected" || result == "blocked" || result == "other"
	default:
		return false
	}
}

func cleanInventoryNote(value string) (string, bool) {
	value = strings.TrimSpace(strings.ReplaceAll(value, "\r\n", "\n"))
	if utf8.RuneCountInString(value) > 2000 {
		return "", false
	}
	for _, r := range value {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return "", false
		}
	}
	return value, true
}

func UpdateInventoryItem(ctx context.Context, db *sql.DB, roundID, itemID int64, update InventoryItemUpdate) (InventoryItem, error) {
	note, ok := cleanInventoryNote(update.Notes)
	if !ok {
		return InventoryItem{}, ErrInventoryInput
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return InventoryItem{}, err
	}
	defer tx.Rollback()
	var status, expectedKind, expectedJSON, place string
	var alreadyConflicted bool
	err = tx.QueryRowContext(ctx, `SELECT r.status,i.expected_kind,i.expected_json,i.place_id,i.conflict FROM inventory_rounds r
 JOIN inventory_round_items i ON i.round_id=r.id WHERE r.id=? AND i.id=?`, roundID, itemID).Scan(
		&status, &expectedKind, &expectedJSON, &place, &alreadyConflicted)
	if errors.Is(err, sql.ErrNoRows) {
		return InventoryItem{}, ErrInventoryNotFound
	}
	if err != nil {
		return InventoryItem{}, err
	}
	if status != "in_progress" {
		return InventoryItem{}, ErrInventoryClosed
	}
	if !validInventoryResult(expectedKind, update.Result) {
		return InventoryItem{}, ErrInventoryInput
	}
	expected := []InventorySnapshotRecord{}
	if err = json.Unmarshal([]byte(expectedJSON), &expected); err != nil {
		return InventoryItem{}, err
	}
	liveConflict, err := inventoryPlaceConflict(ctx, tx, place, expected)
	if err != nil {
		return InventoryItem{}, err
	}
	alreadyConflicted = alreadyConflicted || liveConflict
	checkedAt := inventoryTimestamp()
	if _, err = tx.ExecContext(ctx, `UPDATE inventory_round_items SET result=?,notes=?,checked_at=?,conflict=?
 WHERE round_id=? AND id=?`, update.Result, note, checkedAt, alreadyConflicted, roundID, itemID); err != nil {
		return InventoryItem{}, err
	}
	if err = tx.Commit(); err != nil {
		return InventoryItem{}, err
	}
	var item InventoryItem
	err = db.QueryRowContext(ctx, `SELECT i.id,i.place_id,i.expected_kind,i.expected_json,i.result,i.notes,i.checked_at,i.conflict
 FROM inventory_round_items i WHERE i.round_id=? AND i.id=?`, roundID, itemID).Scan(
		&item.ID, &item.Place, &item.ExpectedKind, &expectedJSON, &item.Result, &item.Notes, &item.CheckedAt, &item.Conflict)
	if err != nil {
		return InventoryItem{}, err
	}
	item.Expected = []InventorySnapshotRecord{}
	if err = json.Unmarshal([]byte(expectedJSON), &item.Expected); err != nil {
		return InventoryItem{}, err
	}
	return item, nil
}

type inventoryQueryer interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

func inventoryPlaceConflict(ctx context.Context, q inventoryQueryer, place string, expected []InventorySnapshotRecord) (bool, error) {
	rows, err := q.QueryContext(ctx, `SELECT id,revision,kind FROM storage_claims WHERE place_id=? AND status='active' ORDER BY id`, place)
	if err != nil {
		return false, err
	}
	actual := []inventoryClaimVersion{}
	for rows.Next() {
		var claim inventoryClaimVersion
		if err = rows.Scan(&claim.id, &claim.revision, &claim.kind); err != nil {
			rows.Close()
			return false, err
		}
		actual = append(actual, claim)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return false, err
	}
	expectedByID := make(map[int64]InventorySnapshotRecord, len(expected))
	for _, record := range expected {
		expectedByID[record.ClaimID] = record
	}
	if len(expectedByID) != len(actual) {
		return true, nil
	}
	for _, claim := range actual {
		record, ok := expectedByID[claim.id]
		if !ok || record.Revision != claim.revision || record.Kind != claim.kind {
			return true, nil
		}
	}
	return false, nil
}

func CompleteInventoryRound(ctx context.Context, db *sql.DB, roundID int64) (InventoryRound, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return InventoryRound{}, err
	}
	defer tx.Rollback()
	var status string
	err = tx.QueryRowContext(ctx, "SELECT status FROM inventory_rounds WHERE id=?", roundID).Scan(&status)
	if errors.Is(err, sql.ErrNoRows) {
		return InventoryRound{}, ErrInventoryNotFound
	}
	if err != nil {
		return InventoryRound{}, err
	}
	if status != "in_progress" {
		return InventoryRound{}, ErrInventoryClosed
	}
	var pending int
	if err = tx.QueryRowContext(ctx, "SELECT count(*) FROM inventory_round_items WHERE round_id=? AND result=''", roundID).Scan(&pending); err != nil {
		return InventoryRound{}, err
	}
	if pending != 0 {
		return InventoryRound{}, ErrInventoryIncomplete
	}
	itemRows, err := tx.QueryContext(ctx, `SELECT id,place_id,expected_json,conflict
 FROM inventory_round_items WHERE round_id=?`, roundID)
	if err != nil {
		return InventoryRound{}, err
	}
	type itemState struct {
		id       int64
		place    string
		expected []InventorySnapshotRecord
		conflict bool
	}
	items := []itemState{}
	for itemRows.Next() {
		var item itemState
		var expectedJSON string
		if err = itemRows.Scan(&item.id, &item.place, &expectedJSON, &item.conflict); err != nil {
			itemRows.Close()
			return InventoryRound{}, err
		}
		if err = json.Unmarshal([]byte(expectedJSON), &item.expected); err != nil {
			itemRows.Close()
			return InventoryRound{}, err
		}
		items = append(items, item)
	}
	err = itemRows.Err()
	itemRows.Close()
	if err != nil {
		return InventoryRound{}, err
	}
	for _, item := range items {
		if item.conflict {
			continue
		}
		changed, checkErr := inventoryPlaceConflict(ctx, tx, item.place, item.expected)
		if checkErr != nil {
			return InventoryRound{}, checkErr
		}
		if changed {
			if _, err = tx.ExecContext(ctx, "UPDATE inventory_round_items SET conflict=1 WHERE round_id=? AND id=?", roundID, item.id); err != nil {
				return InventoryRound{}, err
			}
		}
	}
	if _, err = tx.ExecContext(ctx, `UPDATE inventory_rounds SET status='completed',completed_at=? WHERE id=?`, inventoryTimestamp(), roundID); err != nil {
		return InventoryRound{}, err
	}
	if err = tx.Commit(); err != nil {
		return InventoryRound{}, err
	}
	return GetInventoryRound(ctx, db, roundID)
}
