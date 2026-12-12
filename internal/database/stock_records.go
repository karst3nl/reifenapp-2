// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/karst3nl/reifenapp-2/internal/models"
	"github.com/mattn/go-sqlite3"
)

var (
	ErrStockRecordChanged        = errors.New("Der Bestand wurde zwischenzeitlich geändert. Bitte neu laden.")
	ErrStockRecordNotFound       = errors.New("Aktiver Bestand nicht gefunden.")
	ErrStockRecordUnchanged      = errors.New("Es wurden keine Änderungen eingegeben.")
	ErrStockPlaceUnavailable     = errors.New("Der Ziellagerplatz ist bereits belegt oder reserviert. Bitte einen freien Platz wählen.")
	ErrStockDeletionRestored     = errors.New("Diese Löschung wurde bereits rückgängig gemacht.")
	ErrStockRestorePlaceOccupied = errors.New("Der Lagerplatz ist inzwischen belegt. Wiederherstellen nicht möglich.")
	ErrStockRestoreTireSetActive = errors.New("Der Reifensatz ist bereits anderweitig aktiv. Wiederherstellen nicht möglich.")
	ErrStockRestoreState         = errors.New("Der Bestand ist nicht im gelöschten Zustand. Wiederherstellen nicht möglich.")
)

type StockValidationError struct{ Fields map[string]string }

func (e *StockValidationError) Error() string { return "Bitte die markierten Felder prüfen." }

type StockRecord struct {
	ClaimID  int64               `json:"claim_id"`
	Revision int                 `json:"revision"`
	Place    string              `json:"place"`
	Kind     string              `json:"kind"`
	Car      string              `json:"car"`
	Input    models.StorageInput `json:"input"`
}

type stockRecordMeta struct {
	StockRecord
	customerID int64
	vehicleID  int64
	operation  string
}

type StockCorrection struct {
	ID        int64  `json:"id"`
	ClaimID   int64  `json:"claim_id"`
	Place     string `json:"place"`
	Name      string `json:"name"`
	Plate     string `json:"plate"`
	Corrected string `json:"corrected_at"`
	Summary   string `json:"summary"`
}

type StockDeletion struct {
	ID         int64  `json:"id"`
	ClaimID    int64  `json:"claim_id"`
	Place      string `json:"place"`
	Name       string `json:"name"`
	Plate      string `json:"plate"`
	Deleted    string `json:"deleted_at"`
	Reason     string `json:"reason"`
	Restored   string `json:"restored_at"`
	Restorable bool   `json:"restorable"`
}

const stockDeleteReasonMax = 500

type stockScanner interface{ Scan(...any) error }

func scanStockRecord(scanner stockScanner) (stockRecordMeta, error) {
	var record stockRecordMeta
	var front, rear, accessories, operation string
	var withoutRims int
	err := scanner.Scan(&record.ClaimID, &record.Revision, &record.Place, &record.Kind, &record.customerID, &record.vehicleID,
		&record.Input.Name, &record.Input.Plate, &record.Car, &record.Input.Brand, &record.Input.Model,
		&record.Input.TireType, &record.Input.RimType, &withoutRims, &front, &rear, &record.Input.FrontDepth, &record.Input.RearDepth,
		&accessories, &record.Input.Mechanic, &record.Input.Notes, &operation, &record.Input.EmployeeID)
	if err != nil {
		return record, err
	}
	record.operation = operation
	record.Input.WithoutRims = withoutRims != 0
	_ = json.Unmarshal([]byte(front), &record.Input.Front)
	_ = json.Unmarshal([]byte(rear), &record.Input.Rear)
	values := map[string]models.Accessory{}
	_ = json.Unmarshal([]byte(accessories), &values)
	record.Input.Hubcaps = values["hubcaps"]
	record.Input.Bolts = values["bolts"]
	record.Input.Lock = values["lock"]
	split := strings.LastIndex(record.Place, ".")
	if split > 0 {
		record.Input.Area = record.Place[:split]
		record.Input.Number, _ = strconv.Atoi(record.Place[split+1:])
	}
	return record, nil
}

const stockRecordSelect = `SELECT s.id,s.revision,s.place_id,s.kind,COALESCE(c.id,0),COALESCE(v.id,0),COALESCE(c.name,''),COALESCE(v.plate,''),COALESCE(v.car,''),COALESCE(v.brand,''),COALESCE(v.model,''),
 COALESCE(d.tire_type,''),COALESCE(d.rim_type,''),COALESCE(d.without_rims,0),COALESCE(d.front_size,'{}'),COALESCE(d.rear_size,'{}'),
 COALESCE(d.front_depth,''),COALESCE(d.rear_depth,''),COALESCE(d.accessories,'{}'),COALESCE(d.mechanic,''),
 COALESCE(CASE WHEN d.claim_id IS NULL THEN s.notes ELSE d.notes END,''),COALESCE(d.operation,'storage'),COALESCE(d.employee_id,0)
 FROM storage_claims s
 JOIN storage_places sp ON sp.id=s.place_id
 LEFT JOIN tire_sets t ON t.id=s.tire_set_id
 LEFT JOIN vehicles v ON v.id=t.vehicle_id
 LEFT JOIN customers c ON c.id=v.customer_id
 LEFT JOIN storage_details d ON d.claim_id=s.id`

func loadStockRecord(ctx context.Context, q batchQuerier, claimID int64) (stockRecordMeta, error) {
	return scanStockRecord(q.QueryRowContext(ctx, stockRecordSelect+" WHERE s.id=? AND s.status='active'", claimID))
}

func GetStockRecord(ctx context.Context, db *sql.DB, claimID int64) (StockRecord, error) {
	record, err := loadStockRecord(ctx, db, claimID)
	return record.StockRecord, err
}

func ListStockRecords(ctx context.Context, db *sql.DB) ([]StockRecord, error) {
	rows, err := db.QueryContext(ctx, stockRecordSelect+" WHERE s.status='active' ORDER BY sp.area COLLATE NOCASE,sp.number,s.id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []StockRecord{}
	for rows.Next() {
		record, scanErr := scanStockRecord(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		result = append(result, record.StockRecord)
	}
	return result, rows.Err()
}

// stockComparableValue returns the normalized value of a validation field so
// legacy stored values can be compared with the submitted form values.
func stockComparableValue(input models.StorageInput, key string) (string, bool) {
	switch key {
	case "name":
		return strings.TrimSpace(input.Name), true
	case "plate":
		return strings.ToUpper(strings.TrimSpace(input.Plate)), true
	case "brand":
		return strings.TrimSpace(input.Brand), true
	case "model":
		return strings.TrimSpace(input.Model), true
	case "tire_type":
		return strings.TrimSpace(input.TireType), true
	case "rim_type":
		return strings.TrimSpace(input.RimType), true
	case "notes":
		return strings.TrimSpace(input.Notes), true
	case "front_depth", "rear_depth":
		value := input.FrontDepth
		if key == "rear_depth" {
			value = input.RearDepth
		}
		if normalized, ok := models.NormalizeDepth(value); ok {
			return normalized, true
		}
		return strings.TrimSpace(value), true
	case "hubcaps.present":
		return strconv.FormatBool(input.Hubcaps.Present), true
	case "hubcaps.location":
		return strings.TrimSpace(input.Hubcaps.Location), true
	case "bolts.present":
		return strconv.FormatBool(input.Bolts.Present), true
	case "bolts.location":
		return strings.TrimSpace(input.Bolts.Location), true
	case "lock.present":
		return strconv.FormatBool(input.Lock.Present), true
	case "lock.location":
		return strings.TrimSpace(input.Lock.Location), true
	}
	axle, part, found := strings.Cut(key, ".")
	if !found || (axle != "front" && axle != "rear") {
		return "", false
	}
	size := input.Front
	if axle == "rear" {
		size = input.Rear
	}
	switch part {
	case "width":
		return size.Width, true
	case "ratio":
		return size.Ratio, true
	case "inches":
		return size.Inches, true
	case "load":
		return size.Load, true
	case "speed":
		return size.Speed, true
	}
	return "", false
}

// legacyStockFields keeps administrator corrections possible for records
// imported from the legacy application whose stored values no longer match
// today's catalogues (for example compact plates or "lose Reifen" rim types).
// Only untouched, non-empty values are exempt; any changed value is validated.
func legacyStockFields(fields map[string]string, before, after models.StorageInput) {
	for key := range fields {
		current, ok := stockComparableValue(after, key)
		if !ok || current == "" {
			continue
		}
		previous, ok := stockComparableValue(before, key)
		if ok && current == previous {
			delete(fields, key)
		}
	}
}

func stockChangeSummary(before, after models.StorageInput) string {
	labels := []string{}
	add := func(changed bool, label string) {
		if changed {
			labels = append(labels, label)
		}
	}
	add(before.Name != after.Name, "Kunde")
	add(before.Plate != after.Plate, "Kennzeichen")
	add(before.Brand != after.Brand || before.Model != after.Model, "Fahrzeug")
	add(before.TireType != after.TireType || before.RimType != after.RimType || before.WithoutRims != after.WithoutRims, "Reifen/Felgen")
	add(before.Front != after.Front || before.Rear != after.Rear, "Reifengrößen")
	add(before.FrontDepth != after.FrontDepth || before.RearDepth != after.RearDepth, "Profiltiefen")
	add(before.Hubcaps != after.Hubcaps || before.Bolts != after.Bolts || before.Lock != after.Lock, "Zubehör")
	add(before.Mechanic != after.Mechanic, "Monteur")
	add(before.EmployeeID != after.EmployeeID, "Mitarbeiter")
	add(before.Notes != after.Notes, "Hinweise")
	add(before.Place() != after.Place(), "Lagerplatz")
	return strings.Join(labels, ", ")
}

// validateStockPlaceChange ensures the target place exists, is enabled and has
// no other active claim (occupancy or reservation). A change of place is never
// a swap: an occupied or reserved target is rejected.
func validateStockPlaceChange(ctx context.Context, q rowQuerier, currentPlace, targetPlace string) error {
	if targetPlace == "" || targetPlace == currentPlace {
		return nil
	}
	var enabled int
	err := q.QueryRowContext(ctx, "SELECT enabled FROM storage_places WHERE id=?", targetPlace).Scan(&enabled)
	if errors.Is(err, sql.ErrNoRows) {
		return stockPlaceFieldError()
	}
	if err != nil {
		return err
	}
	if enabled != 1 {
		return stockPlaceFieldError()
	}
	var claimed int
	err = q.QueryRowContext(ctx, "SELECT 1 FROM storage_claims WHERE place_id=? AND status='active' LIMIT 1", targetPlace).Scan(&claimed)
	if err == nil {
		return ErrStockPlaceUnavailable
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	return nil
}

func stockPlaceFieldError() error {
	message := "Lagerplatz existiert nicht oder ist deaktiviert."
	return &StockValidationError{Fields: map[string]string{"area": message, "number": message}}
}

// recordStockRelocation appends a relocation history event for a place change.
// The immutable snapshot of the original event stays untouched.
func recordStockRelocation(ctx context.Context, tx *sql.Tx, claimID int64, fromPlace, toPlace, stamp string, employeeID int64) error {
	var employee any
	if employeeID > 0 {
		employee = employeeID
	}
	var eventID int64
	err := tx.QueryRowContext(ctx, `INSERT INTO history_events(claim_id,operation,occurred_at,place,name,plate,car,payload,source,employee_id)
		SELECT claim_id,'relocation',?,?,name,plate,car,
			json_set(payload,'$.relocation',json_object('from_place',?,'to_place',?)),'recorded',?
		FROM claim_history_snapshot WHERE claim_id=? RETURNING id`, stamp, toPlace, fromPlace, toPlace, employee, claimID).Scan(&eventID)
	if errors.Is(err, sql.ErrNoRows) {
		return errors.New("Historien-Snapshot für den Bestand fehlt.")
	}
	if err != nil {
		return err
	}
	return setHistoryEventTime(ctx, tx, eventID, stamp)
}

func UpdateStockRecord(ctx context.Context, db *sql.DB, claimID int64, revision int, input models.StorageInput, answers map[string]bool) (StockRecord, error) {
	empty := StockRecord{}
	if claimID <= 0 || revision < 1 {
		return empty, ErrStockRecordNotFound
	}
	if err := EnsureAdminAccount(ctx, db); err != nil {
		return empty, err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return empty, err
	}
	defer tx.Rollback()
	before, err := loadStockRecord(ctx, tx, claimID)
	if errors.Is(err, sql.ErrNoRows) {
		return empty, ErrStockRecordNotFound
	}
	if err != nil {
		return empty, err
	}
	if before.Revision != revision {
		return empty, ErrStockRecordChanged
	}
	if before.Kind == "reservation" {
		reservation := models.ReservationInput{Area: input.Area, Number: input.Number, Name: input.Name, Plate: input.Plate, Brand: input.Brand, Model: input.Model, Notes: input.Notes}
		fields := reservation.Validate()
		input.Name, input.Plate, input.Brand, input.Model = reservation.Name, reservation.Plate, reservation.Brand, reservation.Model
		input.Notes = reservation.Notes
		input.TireType, input.RimType = "", ""
		input.Front, input.Rear = models.TireSize{}, models.TireSize{}
		input.FrontDepth, input.RearDepth = "", ""
		input.Hubcaps, input.Bolts, input.Lock = models.Accessory{}, models.Accessory{}, models.Accessory{}
		input.Mechanic = ""
		input.WithoutRims = false
		legacyStockFields(fields, before.Input, input)
		if len(fields) > 0 {
			return empty, &StockValidationError{Fields: fields}
		}
	} else {
		fields := input.Validate()
		legacyStockFields(fields, before.Input, input)
		if !input.WithoutRims {
			for _, key := range []string{"hubcaps", "bolts", "lock"} {
				if !answers[key] {
					fields[key+".present"] = "Bitte ausdrücklich vorhanden oder nicht vorhanden auswählen."
				}
			}
		}
		if len(fields) > 0 {
			return empty, &StockValidationError{Fields: fields}
		}
		if err = validateAccessoryLocations(ctx, tx, input); err != nil {
			return empty, err
		}
	}
	place := input.Place()
	if input.Brand != "" && !strings.EqualFold(strings.TrimSpace(input.Brand), strings.TrimSpace(before.Input.Brand)) {
		if err = validateVehicleBrand(ctx, tx, input.Brand); err != nil {
			return empty, err
		}
	}
	if err = validateStockPlaceChange(ctx, tx, before.Place, place); err != nil {
		return empty, err
	}
	summary := stockChangeSummary(before.Input, input)
	if summary == "" {
		return empty, ErrStockRecordUnchanged
	}
	stamp := time.Now().UTC().Format(time.RFC3339Nano)
	changed, err := tx.ExecContext(ctx, `UPDATE storage_claims SET revision=revision+1,place_id=?,updated_at=?,
	 notes=CASE WHEN kind='reservation' THEN ? ELSE notes END
	 WHERE id=? AND revision=? AND status='active' AND kind=? AND place_id=?`, place, stamp, input.Notes, claimID, revision, before.Kind, before.Place)
	if err != nil {
		var se sqlite3.Error
		if errors.As(err, &se) && se.ExtendedCode == sqlite3.ErrConstraintUnique {
			return empty, ErrStockPlaceUnavailable
		}
		return empty, err
	}
	if n, affectedErr := changed.RowsAffected(); affectedErr != nil || n != 1 {
		return empty, ErrStockRecordChanged
	}
	car := strings.TrimSpace(input.Brand + " " + input.Model)
	if _, err = tx.ExecContext(ctx, "UPDATE customers SET name=? WHERE id=?", input.Name, before.customerID); err != nil {
		return empty, err
	}
	if _, err = tx.ExecContext(ctx, "UPDATE vehicles SET plate=?,car=?,brand=?,model=? WHERE id=?", input.Plate, car, input.Brand, input.Model, before.vehicleID); err != nil {
		return empty, err
	}
	if before.Kind == "occupancy" {
		front, _ := json.Marshal(input.Front)
		rear, _ := json.Marshal(input.Rear)
		accessories, _ := json.Marshal(map[string]models.Accessory{"hubcaps": input.Hubcaps, "bolts": input.Bolts, "lock": input.Lock})
		withoutRims := 0
		if input.WithoutRims {
			withoutRims = 1
		}
		var employee any
		if input.EmployeeID > 0 {
			employee = input.EmployeeID
		}
		updated, updateErr := tx.ExecContext(ctx, `UPDATE storage_details SET tire_type=?,rim_type=?,without_rims=?,front_size=?,rear_size=?,front_depth=?,rear_depth=?,accessories=?,mechanic=?,notes=?,employee_id=? WHERE claim_id=?`,
			input.TireType, input.RimType, withoutRims, string(front), string(rear), input.FrontDepth, input.RearDepth, string(accessories), input.Mechanic, input.Notes, employee, claimID)
		if updateErr != nil {
			return empty, updateErr
		}
		n, affectedErr := updated.RowsAffected()
		if affectedErr != nil {
			return empty, affectedErr
		}
		if n == 0 {
			if _, err = tx.ExecContext(ctx, `INSERT INTO storage_details(claim_id,tire_type,rim_type,without_rims,front_size,rear_size,front_depth,rear_depth,accessories,mechanic,notes,operation,employee_id) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)`,
				claimID, input.TireType, input.RimType, withoutRims, string(front), string(rear), input.FrontDepth, input.RearDepth, string(accessories), input.Mechanic, input.Notes, before.operation, employee); err != nil {
				return empty, err
			}
		}
	}
	if place != before.Place {
		if err = recordStockRelocation(ctx, tx, claimID, before.Place, place, stamp, input.EmployeeID); err != nil {
			return empty, err
		}
	}
	after := before
	after.Revision++
	after.Place = place
	after.Car = car
	after.Input = input
	beforeJSON, _ := json.Marshal(before.StockRecord)
	afterJSON, _ := json.Marshal(after.StockRecord)
	var correctionEmployee any
	if input.EmployeeID > 0 {
		correctionEmployee = input.EmployeeID
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO admin_stock_corrections(claim_id,admin_account_id,corrected_at,summary,before_json,after_json,employee_id) VALUES(?,1,?,?,?,?,?)`, claimID, stamp, summary, string(beforeJSON), string(afterJSON), correctionEmployee); err != nil {
		return empty, err
	}
	if err = tx.Commit(); err != nil {
		return empty, err
	}
	return after.StockRecord, nil
}

func ListStockCorrections(ctx context.Context, db *sql.DB) ([]StockCorrection, error) {
	rows, err := db.QueryContext(ctx, `SELECT c.id,c.claim_id,s.place_id,c.corrected_at,c.summary,
	 COALESCE(json_extract(c.after_json,'$.input.name'),''),COALESCE(json_extract(c.after_json,'$.input.plate'),'')
	 FROM admin_stock_corrections c JOIN storage_claims s ON s.id=c.claim_id
	 ORDER BY c.id DESC LIMIT 20`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []StockCorrection{}
	for rows.Next() {
		var item StockCorrection
		if err = rows.Scan(&item.ID, &item.ClaimID, &item.Place, &item.Corrected, &item.Summary, &item.Name, &item.Plate); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

// DeleteStockRecord removes an active stock record from the current stock by
// switching its status. Occupancies become "released", reservations
// "cancelled", which frees the place. History, customers, vehicles and tire
// data stay untouched; the complete record is kept in the audit table.
func DeleteStockRecord(ctx context.Context, db *sql.DB, claimID int64, revision int, reason string) (StockRecord, error) {
	empty := StockRecord{}
	if claimID <= 0 || revision < 1 {
		return empty, ErrStockRecordNotFound
	}
	reason = strings.TrimSpace(reason)
	if utf8.RuneCountInString(reason) > stockDeleteReasonMax {
		return empty, &StockValidationError{Fields: map[string]string{"reason": fmt.Sprintf("Höchstens %d Zeichen erlaubt.", stockDeleteReasonMax)}}
	}
	if err := EnsureAdminAccount(ctx, db); err != nil {
		return empty, err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return empty, err
	}
	defer tx.Rollback()
	before, err := loadStockRecord(ctx, tx, claimID)
	if errors.Is(err, sql.ErrNoRows) {
		return empty, ErrStockRecordNotFound
	}
	if err != nil {
		return empty, err
	}
	if before.Revision != revision {
		return empty, ErrStockRecordChanged
	}
	var status string
	switch before.Kind {
	case "occupancy":
		status = "released"
	case "reservation":
		status = "cancelled"
	default:
		return empty, ErrStockRecordNotFound
	}
	stamp := time.Now().UTC().Format(time.RFC3339Nano)
	changed, err := tx.ExecContext(ctx, `UPDATE storage_claims SET status=?,updated_at=?
	 WHERE id=? AND revision=? AND status='active' AND kind=?`, status, stamp, claimID, revision, before.Kind)
	if err != nil {
		return empty, err
	}
	if n, affectedErr := changed.RowsAffected(); affectedErr != nil || n != 1 {
		return empty, ErrStockRecordChanged
	}
	snapshot, _ := json.Marshal(before.StockRecord)
	if _, err = tx.ExecContext(ctx, `INSERT INTO admin_stock_deletions(claim_id,admin_account_id,deleted_at,reason,snapshot_json) VALUES(?,1,?,?,?)`,
		claimID, stamp, reason, string(snapshot)); err != nil {
		return empty, err
	}
	if err = tx.Commit(); err != nil {
		return empty, err
	}
	return before.StockRecord, nil
}

func ListStockDeletions(ctx context.Context, db *sql.DB) ([]StockDeletion, error) {
	rows, err := db.QueryContext(ctx, `SELECT d.id,d.claim_id,s.place_id,d.deleted_at,d.reason,
	 COALESCE(json_extract(d.snapshot_json,'$.input.name'),''),COALESCE(json_extract(d.snapshot_json,'$.input.plate'),''),
	 COALESCE(d.restored_at,'')
	 FROM admin_stock_deletions d JOIN storage_claims s ON s.id=d.claim_id
	 ORDER BY d.id DESC LIMIT 20`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []StockDeletion{}
	for rows.Next() {
		var item StockDeletion
		if err = rows.Scan(&item.ID, &item.ClaimID, &item.Place, &item.Deleted, &item.Reason, &item.Name, &item.Plate, &item.Restored); err != nil {
			return nil, err
		}
		item.Restorable = item.Restored == ""
		result = append(result, item)
	}
	return result, rows.Err()
}

// RestoreStockDeletion reverses an administrator deletion. Only the claim
// status and the audit marker change: the original snapshot, history,
// customers, vehicles and tire data stay untouched.
func RestoreStockDeletion(ctx context.Context, db *sql.DB, deletionID int64) (StockRecord, error) {
	empty := StockRecord{}
	if deletionID <= 0 {
		return empty, ErrStockRecordNotFound
	}
	if err := EnsureAdminAccount(ctx, db); err != nil {
		return empty, err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return empty, err
	}
	defer tx.Rollback()
	var claimID int64
	var restored, snapshot string
	err = tx.QueryRowContext(ctx, `SELECT claim_id,COALESCE(restored_at,''),snapshot_json FROM admin_stock_deletions WHERE id=?`, deletionID).
		Scan(&claimID, &restored, &snapshot)
	if errors.Is(err, sql.ErrNoRows) {
		return empty, ErrStockRecordNotFound
	}
	if err != nil {
		return empty, err
	}
	if restored != "" {
		return empty, ErrStockDeletionRestored
	}
	var kind, status, place string
	var tireSet sql.NullInt64
	err = tx.QueryRowContext(ctx, `SELECT kind,status,place_id,tire_set_id FROM storage_claims WHERE id=?`, claimID).
		Scan(&kind, &status, &place, &tireSet)
	if errors.Is(err, sql.ErrNoRows) {
		return empty, ErrStockRecordNotFound
	}
	if err != nil {
		return empty, err
	}
	var expected string
	switch kind {
	case "occupancy":
		expected = "released"
	case "reservation":
		expected = "cancelled"
	default:
		return empty, ErrStockRestoreState
	}
	if status != expected {
		return empty, ErrStockRestoreState
	}
	var occupied int
	err = tx.QueryRowContext(ctx, `SELECT 1 FROM storage_claims WHERE place_id=? AND status='active' LIMIT 1`, place).Scan(&occupied)
	if err == nil {
		return empty, ErrStockRestorePlaceOccupied
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return empty, err
	}
	if tireSet.Valid && tireSet.Int64 > 0 {
		var active int
		err = tx.QueryRowContext(ctx, `SELECT 1 FROM storage_claims WHERE tire_set_id=? AND status='active' LIMIT 1`, tireSet.Int64).Scan(&active)
		if err == nil {
			return empty, ErrStockRestoreTireSetActive
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return empty, err
		}
	}
	stamp := time.Now().UTC().Format(time.RFC3339Nano)
	changed, err := tx.ExecContext(ctx, `UPDATE storage_claims SET status='active',revision=revision+1,updated_at=?
	 WHERE id=? AND status=? AND kind=?`, stamp, claimID, expected, kind)
	if err != nil {
		var se sqlite3.Error
		if errors.As(err, &se) && se.ExtendedCode == sqlite3.ErrConstraintUnique {
			if strings.Contains(se.Error(), "tire_set_id") {
				return empty, ErrStockRestoreTireSetActive
			}
			return empty, ErrStockRestorePlaceOccupied
		}
		return empty, err
	}
	if n, affectedErr := changed.RowsAffected(); affectedErr != nil || n != 1 {
		return empty, ErrStockRestoreState
	}
	marker, err := tx.ExecContext(ctx, `UPDATE admin_stock_deletions SET restored_at=?,restored_by_admin_account_id=1
	 WHERE id=? AND restored_at IS NULL`, stamp, deletionID)
	if err != nil {
		return empty, err
	}
	if n, affectedErr := marker.RowsAffected(); affectedErr != nil || n != 1 {
		return empty, ErrStockDeletionRestored
	}
	record, err := loadStockRecord(ctx, tx, claimID)
	if errors.Is(err, sql.ErrNoRows) {
		return empty, ErrStockRecordNotFound
	}
	if err != nil {
		return empty, err
	}
	if err = tx.Commit(); err != nil {
		return empty, err
	}
	return record.StockRecord, nil
}
