package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

var (
	ErrRelocationInput   = errors.New("Bitte eine Belegung und einen gültigen Ziellagerplatz auswählen.")
	ErrRelocationChanged = errors.New("Die ausgewählte Belegung hat sich geändert. Bitte neu laden.")
	ErrRelocationTarget  = errors.New("Der Ziellagerplatz ist reserviert oder nicht aktiv.")
)

type RelocationCandidate struct {
	ClaimID int64  `json:"claim_id"`
	Place   string `json:"place"`
	Name    string `json:"name"`
	Plate   string `json:"plate"`
	Car     string `json:"car"`
}

func RelocationCandidates(ctx context.Context, db *sql.DB) ([]RelocationCandidate, error) {
	rows, err := db.QueryContext(ctx, `SELECT s.id,p.id,COALESCE(c.name,''),COALESCE(v.plate,''),COALESCE(v.car,'')
		FROM storage_claims s
		JOIN storage_places p ON p.id=s.place_id
		LEFT JOIN tire_sets t ON t.id=s.tire_set_id
		LEFT JOIN vehicles v ON v.id=t.vehicle_id
		LEFT JOIN customers c ON c.id=v.customer_id
		WHERE s.status='active' AND s.kind='occupancy'
		ORDER BY p.area,p.number`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []RelocationCandidate{}
	for rows.Next() {
		var item RelocationCandidate
		if err = rows.Scan(&item.ClaimID, &item.Place, &item.Name, &item.Plate, &item.Car); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func RelocateStorage(ctx context.Context, db *sql.DB, claimID int64, fromPlace, targetArea string, targetNumber int, employeeIDs ...int64) error {
	if claimID <= 0 || fromPlace == "" || !areaCode.MatchString(targetArea) || targetNumber < 1 || targetNumber > 100000 {
		return ErrRelocationInput
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var currentPlace string
	err = tx.QueryRowContext(ctx, `SELECT place_id FROM storage_claims
		WHERE id=? AND status='active' AND kind='occupancy'`, claimID).Scan(&currentPlace)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrRelocationChanged
	}
	if err != nil {
		return err
	}
	if currentPlace != fromPlace {
		return ErrRelocationChanged
	}

	targetPlace := fmt.Sprintf("%s.%d", targetArea, targetNumber)
	if targetPlace == currentPlace {
		return ErrRelocationInput
	}
	var enabled int
	err = tx.QueryRowContext(ctx, `SELECT enabled FROM storage_places WHERE id=? AND area=? AND number=?`, targetPlace, targetArea, targetNumber).Scan(&enabled)
	if errors.Is(err, sql.ErrNoRows) || enabled != 1 {
		return ErrRelocationTarget
	}
	if err != nil {
		return err
	}
	var targetClaimID int64
	var targetKind string
	err = tx.QueryRowContext(ctx, `SELECT id,kind FROM storage_claims
		WHERE place_id=? AND status='active'`, targetPlace).Scan(&targetClaimID, &targetKind)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if errors.Is(err, sql.ErrNoRows) {
		targetClaimID = 0
	} else if targetKind != "occupancy" {
		return ErrRelocationTarget
	}

	stamp := time.Now().UTC().Format(time.RFC3339Nano)
	// Temporarily release an occupied target so the unique active-place index
	// allows both claims to exchange places within this transaction.
	if targetClaimID != 0 {
		result, updateErr := tx.ExecContext(ctx, `UPDATE storage_claims SET status='released',updated_at=?
			WHERE id=? AND status='active' AND kind='occupancy'`, stamp, targetClaimID)
		if updateErr != nil {
			return updateErr
		}
		changed, updateErr := result.RowsAffected()
		if updateErr != nil {
			return updateErr
		}
		if changed != 1 {
			return ErrRelocationTarget
		}
	}
	result, err := tx.ExecContext(ctx, `UPDATE storage_claims SET place_id=?,updated_at=?
		WHERE id=? AND place_id=? AND status='active' AND kind='occupancy'`, targetPlace, stamp, claimID, fromPlace)
	if err != nil {
		return err
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if changed != 1 {
		return ErrRelocationChanged
	}

	if targetClaimID != 0 {
		if _, err = tx.ExecContext(ctx, `UPDATE storage_claims SET place_id=?,status='active',updated_at=?
			WHERE id=? AND place_id=? AND status='released' AND kind='occupancy'`, currentPlace, stamp, targetClaimID, targetPlace); err != nil {
			return err
		}
	}
	recordRelocation := func(id int64, from, to string) error {
		var employee any
		if len(employeeIDs) > 0 && employeeIDs[0] > 0 {
			employee = employeeIDs[0]
		}
		var eventID int64
		insertErr := tx.QueryRowContext(ctx, `INSERT INTO history_events(claim_id,operation,occurred_at,place,name,plate,car,payload,source,employee_id)
			SELECT claim_id,'relocation',?,place,name,plate,car,
				json_set(payload,'$.relocation',json_object('from_place',?,'to_place',?)),'recorded',?
			FROM claim_history_snapshot WHERE claim_id=? RETURNING id`, stamp, from, to, employee, id).Scan(&eventID)
		if insertErr != nil {
			return insertErr
		}
		return setHistoryEventTime(ctx, tx, eventID, stamp)
	}
	if err = recordRelocation(claimID, currentPlace, targetPlace); err != nil {
		return err
	}
	if targetClaimID != 0 {
		if err = recordRelocation(targetClaimID, targetPlace, currentPlace); err != nil {
			return err
		}
	}
	return tx.Commit()
}
