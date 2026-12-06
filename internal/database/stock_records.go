package database

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/karst3nl/reifenapp-2/internal/models"
)

var (
	ErrStockRecordChanged   = errors.New("Der Bestand wurde zwischenzeitlich geändert. Bitte neu laden.")
	ErrStockRecordNotFound  = errors.New("Aktiver Bestand nicht gefunden.")
	ErrStockRecordUnchanged = errors.New("Es wurden keine Änderungen eingegeben.")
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

type stockScanner interface{ Scan(...any) error }

func scanStockRecord(scanner stockScanner) (stockRecordMeta, error) {
	var record stockRecordMeta
	var front, rear, accessories, operation string
	err := scanner.Scan(&record.ClaimID, &record.Revision, &record.Place, &record.Kind, &record.customerID, &record.vehicleID,
		&record.Input.Name, &record.Input.Plate, &record.Car, &record.Input.Brand, &record.Input.Model,
		&record.Input.TireType, &record.Input.RimType, &front, &rear, &record.Input.FrontDepth, &record.Input.RearDepth,
		&accessories, &record.Input.Mechanic, &record.Input.Notes, &operation, &record.Input.EmployeeID)
	if err != nil {
		return record, err
	}
	record.operation = operation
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
 COALESCE(d.tire_type,''),COALESCE(d.rim_type,''),COALESCE(d.front_size,'{}'),COALESCE(d.rear_size,'{}'),
 COALESCE(d.front_depth,''),COALESCE(d.rear_depth,''),COALESCE(d.accessories,'{}'),COALESCE(d.mechanic,''),
 COALESCE(d.notes,''),COALESCE(d.operation,'storage'),COALESCE(d.employee_id,0)
 FROM storage_claims s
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
	rows, err := db.QueryContext(ctx, stockRecordSelect+" WHERE s.status='active' ORDER BY s.place_id")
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
	add(before.TireType != after.TireType || before.RimType != after.RimType, "Reifen/Felgen")
	add(before.Front != after.Front || before.Rear != after.Rear, "Reifengrößen")
	add(before.FrontDepth != after.FrontDepth || before.RearDepth != after.RearDepth, "Profiltiefen")
	add(before.Hubcaps != after.Hubcaps || before.Bolts != after.Bolts || before.Lock != after.Lock, "Zubehör")
	add(before.Mechanic != after.Mechanic, "Monteur")
	add(before.EmployeeID != after.EmployeeID, "Mitarbeiter")
	add(before.Notes != after.Notes, "Hinweise")
	return strings.Join(labels, ", ")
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
	input.Area, input.Number = before.Input.Area, before.Input.Number
	if before.Kind == "reservation" {
		reservation := models.ReservationInput{Area: input.Area, Number: input.Number, Name: input.Name, Plate: input.Plate, Brand: input.Brand, Model: input.Model}
		if fields := reservation.Validate(); len(fields) > 0 {
			return empty, &StockValidationError{Fields: fields}
		}
		input.Name, input.Plate, input.Brand, input.Model = reservation.Name, reservation.Plate, reservation.Brand, reservation.Model
		input.TireType, input.RimType = "", ""
		input.Front, input.Rear = models.TireSize{}, models.TireSize{}
		input.FrontDepth, input.RearDepth = "", ""
		input.Hubcaps, input.Bolts, input.Lock = models.Accessory{}, models.Accessory{}, models.Accessory{}
		input.Mechanic, input.Notes = "", ""
	} else {
		fields := input.Validate()
		for _, key := range []string{"hubcaps", "bolts", "lock"} {
			if !answers[key] {
				fields[key+".present"] = "Bitte ausdrücklich vorhanden oder nicht vorhanden auswählen."
			}
		}
		if len(fields) > 0 {
			return empty, &StockValidationError{Fields: fields}
		}
		if err = validateAccessoryLocations(ctx, tx, input); err != nil {
			return empty, err
		}
	}
	if input.Brand != "" {
		if err = validateVehicleBrand(ctx, tx, input.Brand); err != nil {
			return empty, err
		}
	}
	summary := stockChangeSummary(before.Input, input)
	if summary == "" {
		return empty, ErrStockRecordUnchanged
	}
	stamp := time.Now().UTC().Format(time.RFC3339Nano)
	changed, err := tx.ExecContext(ctx, `UPDATE storage_claims SET revision=revision+1,updated_at=?
	 WHERE id=? AND revision=? AND status='active' AND kind=? AND place_id=?`, stamp, claimID, revision, before.Kind, before.Place)
	if err != nil {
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
		var employee any
		if input.EmployeeID > 0 {
			employee = input.EmployeeID
		}
		updated, updateErr := tx.ExecContext(ctx, `UPDATE storage_details SET tire_type=?,rim_type=?,front_size=?,rear_size=?,front_depth=?,rear_depth=?,accessories=?,mechanic=?,notes=?,employee_id=? WHERE claim_id=?`,
			input.TireType, input.RimType, string(front), string(rear), input.FrontDepth, input.RearDepth, string(accessories), input.Mechanic, input.Notes, employee, claimID)
		if updateErr != nil {
			return empty, updateErr
		}
		n, affectedErr := updated.RowsAffected()
		if affectedErr != nil {
			return empty, affectedErr
		}
		if n == 0 {
			if _, err = tx.ExecContext(ctx, `INSERT INTO storage_details(claim_id,tire_type,rim_type,front_size,rear_size,front_depth,rear_depth,accessories,mechanic,notes,operation,employee_id) VALUES(?,?,?,?,?,?,?,?,?,?,?,?)`,
				claimID, input.TireType, input.RimType, string(front), string(rear), input.FrontDepth, input.RearDepth, string(accessories), input.Mechanic, input.Notes, before.operation, employee); err != nil {
				return empty, err
			}
		}
	}
	after := before
	after.Revision++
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
