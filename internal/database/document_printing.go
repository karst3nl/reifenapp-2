// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/karst3nl/reifenapp-2/internal/models"
)

type DocumentPrintConfig struct {
	Settings models.DocumentPrintSettings `json:"settings"`
	Revision int                          `json:"revision"`
}

func documentPrintConfig(ctx context.Context, q batchQuerier) (DocumentPrintConfig, error) {
	var result DocumentPrintConfig
	var raw string
	err := q.QueryRowContext(ctx, "SELECT config,revision FROM document_printer_settings WHERE id=1").Scan(&raw, &result.Revision)
	if err != nil {
		return result, err
	}
	if err = json.Unmarshal([]byte(raw), &result.Settings); err != nil {
		return result, err
	}
	if result.Settings.Version == 0 {
		result.Settings = models.DefaultDocumentPrintSettings()
	}
	return result, nil
}

func DocumentPrintConfiguration(ctx context.Context, db *sql.DB) (DocumentPrintConfig, error) {
	return documentPrintConfig(ctx, db)
}

// LoadDocumentPrintConfiguration is a descriptive alias used by callers that
// want to make the read direction explicit.
func LoadDocumentPrintConfiguration(ctx context.Context, db *sql.DB) (DocumentPrintConfig, error) {
	return DocumentPrintConfiguration(ctx, db)
}

var ErrDocumentPrintRevision = errors.New("Belegdruck-Konfiguration wurde inzwischen geändert. Bitte neu laden.")

func SaveDocumentPrintConfiguration(ctx context.Context, db *sql.DB, c DocumentPrintConfig) error {
	if err := c.Settings.Validate(); err != nil {
		return err
	}
	raw, err := json.Marshal(c.Settings)
	if err != nil {
		return err
	}
	result, err := db.ExecContext(ctx, "UPDATE document_printer_settings SET config=?,revision=revision+1 WHERE id=1 AND revision=?", string(raw), c.Revision)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return ErrDocumentPrintRevision
	}
	return nil
}

func documentOperationEnabled(s models.DocumentPrintSettings, operation string) bool {
	switch operation {
	case "storage":
		return s.Storage
	case "wheel_change":
		return s.WheelChange
	case "reservation":
		return s.Reservation
	case "release":
		return s.Release
	}
	return false
}

// enqueueDocument snapshots the current A4 print configuration and the stored
// history event into the document outbox. Call it inside the same transaction
// that just wrote the history event, after recordHistory and before Commit.
func enqueueDocument(ctx context.Context, tx *sql.Tx, claim int64, operation string) error {
	c, err := documentPrintConfig(ctx, tx)
	if err != nil {
		return err
	}
	s := c.Settings
	if !s.Enabled || !documentOperationEnabled(s, operation) {
		return nil
	}
	var r models.Receipt
	var payload string
	err = tx.QueryRowContext(ctx, "SELECT id,claim_id,operation,occurred_at,place,name,plate,car,source,payload FROM history_events WHERE claim_id=? AND operation=?", claim, operation).Scan(&r.EventID, &r.ClaimID, &r.Operation, &r.Date, &r.Place, &r.Name, &r.Plate, &r.Car, &r.Source, &payload)
	if err != nil {
		return err
	}
	r.Payload = []byte(payload)
	_, err = insertDocumentJob(ctx, tx, s, r)
	return err
}

func insertDocumentJob(ctx context.Context, tx *sql.Tx, s models.DocumentPrintSettings, r models.Receipt) (int64, error) {
	config, err := json.Marshal(s)
	if err != nil {
		return 0, err
	}
	receipt, err := json.Marshal(r)
	if err != nil {
		return 0, err
	}
	var event any
	if r.EventID > 0 {
		event = r.EventID
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	result, err := tx.ExecContext(ctx, "INSERT INTO document_print_jobs(event_id,manual,receipt,config,status,created_at,updated_at) VALUES(?,?,?,?, 'pending',?,?)", event, false, string(receipt), string(config), now, now)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

// EnqueueManualDocumentJob requires the separate manual-print setting and
// snapshots both the selected queue and the exact historical event.
func EnqueueManualDocumentJob(ctx context.Context, db *sql.DB, eventID int64, expectedRevision int) (int64, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	config, err := documentPrintConfig(ctx, tx)
	if err != nil {
		return 0, err
	}
	if config.Revision != expectedRevision {
		return 0, ErrManualPrintConfig
	}
	if !config.Settings.ManualEnabled {
		return 0, ErrManualPrintDisabled
	}
	if !models.ValidPrinterQueue(config.Settings.Queue) {
		return 0, ErrManualPrintQueue
	}
	if err = config.Settings.Validate(); err != nil {
		return 0, err
	}
	receipt, err := receiptForEvent(ctx, tx, eventID)
	if err != nil {
		return 0, err
	}
	if receipt.Source == "csv" {
		return 0, ErrManualPrintSource
	}
	switch receipt.Operation {
	case "storage", "wheel_change", "reservation", "release":
	default:
		return 0, ErrUnsupportedManualPrint
	}
	id, err := insertManualDocumentJob(ctx, tx, config.Settings, receipt)
	if err != nil {
		return 0, err
	}
	return id, tx.Commit()
}

func insertManualDocumentJob(ctx context.Context, tx *sql.Tx, settings models.DocumentPrintSettings, receipt models.Receipt) (int64, error) {
	config, err := json.Marshal(settings)
	if err != nil {
		return 0, err
	}
	rawReceipt, err := json.Marshal(receipt)
	if err != nil {
		return 0, err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	result, err := tx.ExecContext(ctx, "INSERT INTO document_print_jobs(event_id,manual,receipt,config,status,created_at,updated_at) VALUES(?,?,?,?,'pending',?,?)", receipt.EventID, true, string(rawReceipt), string(config), now, now)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

// TestDocumentJob queues a fictional A4 receipt without a history event.
func TestDocumentJob(ctx context.Context, db *sql.DB, s models.DocumentPrintSettings, r models.Receipt) (int64, error) {
	r.EventID = 0
	r.ClaimID = 0
	if err := s.Validate(); err != nil {
		return 0, err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	id, err := insertDocumentJob(ctx, tx, s, r)
	if err != nil {
		return 0, err
	}
	return id, tx.Commit()
}

type DocumentJob struct {
	ID        int64                        `json:"id"`
	EventID   int64                        `json:"event_id"`
	Manual    bool                         `json:"manual"`
	Status    string                       `json:"status"`
	CreatedAt string                       `json:"created_at"`
	UpdatedAt string                       `json:"updated_at"`
	CUPSID    string                       `json:"cups_id"`
	Message   string                       `json:"message"`
	Attempts  int                          `json:"attempts"`
	Receipt   models.Receipt               `json:"-"`
	Settings  models.DocumentPrintSettings `json:"-"`
}

func scanDocumentJob(row interface{ Scan(...any) error }) (DocumentJob, error) {
	var j DocumentJob
	var receipt, config string
	err := row.Scan(&j.ID, &j.EventID, &j.Manual, &j.Status, &j.CreatedAt, &j.UpdatedAt, &j.CUPSID, &j.Message, &j.Attempts, &receipt, &config)
	if err != nil {
		return j, err
	}
	if err = json.Unmarshal([]byte(receipt), &j.Receipt); err != nil {
		return j, err
	}
	err = json.Unmarshal([]byte(config), &j.Settings)
	return j, err
}

const documentColumns = "id,COALESCE(event_id,0),manual,status,created_at,updated_at,cups_id,message,attempts,receipt,config"

func DocumentJobs(ctx context.Context, db *sql.DB) ([]DocumentJob, error) {
	rows, err := db.QueryContext(ctx, "SELECT "+documentColumns+" FROM document_print_jobs ORDER BY id DESC LIMIT 100")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []DocumentJob{}
	for rows.Next() {
		j, err := scanDocumentJob(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, j)
	}
	return result, rows.Err()
}

func DocumentJobStatus(ctx context.Context, db *sql.DB, id int64) (DocumentJob, error) {
	return scanDocumentJob(db.QueryRowContext(ctx, "SELECT "+documentColumns+" FROM document_print_jobs WHERE id=?", id))
}

func DocumentJobByID(ctx context.Context, db *sql.DB, id int64) (DocumentJob, error) {
	return DocumentJobStatus(ctx, db, id)
}

func DocumentJobForClaim(ctx context.Context, db *sql.DB, claim int64, operation string) (int64, error) {
	var id int64
	err := db.QueryRowContext(ctx, "SELECT j.id FROM document_print_jobs j JOIN history_events h ON h.id=j.event_id WHERE h.claim_id=? AND h.operation=? AND j.manual=0", claim, operation).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return id, err
}

func ClaimDocumentJob(ctx context.Context, db *sql.DB) (DocumentJob, error) {
	return scanDocumentJob(db.QueryRowContext(ctx, "UPDATE document_print_jobs SET status='processing',attempts=attempts+1,updated_at=? WHERE id=(SELECT id FROM document_print_jobs WHERE status='pending' ORDER BY id LIMIT 1) AND status='pending' RETURNING "+documentColumns, time.Now().UTC().Format(time.RFC3339Nano)))
}

func FinishDocumentJob(ctx context.Context, db *sql.DB, id int64, status, cupsID, message string) error {
	_, err := db.ExecContext(ctx, "UPDATE document_print_jobs SET status=?,cups_id=?,message=?,updated_at=? WHERE id=? AND status='processing'", status, cupsID, message, time.Now().UTC().Format(time.RFC3339Nano), id)
	return err
}

func RecoverDocumentJobs(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, "UPDATE document_print_jobs SET status='uncertain',message='Server während Druckübergabe beendet. Vor erneutem Druck CUPS und Drucker prüfen.' WHERE status='processing'")
	return err
}

// RecentDocumentPrintProblems returns failed or uncertain A4 jobs for the
// start page without exposing receipt payloads.
func RecentDocumentPrintProblems(ctx context.Context, db *sql.DB, limit int) ([]PrintAlert, error) {
	if limit < 1 {
		limit = 10
	}
	rows, err := db.QueryContext(ctx, "SELECT id,COALESCE(event_id,0),manual,status,message,created_at FROM document_print_jobs WHERE status IN ('failed','uncertain') ORDER BY created_at DESC,id DESC LIMIT ?", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []PrintAlert{}
	for rows.Next() {
		alert := PrintAlert{Kind: "document"}
		if err = rows.Scan(&alert.JobID, &alert.EventID, &alert.Manual, &alert.Status, &alert.Message, &alert.CreatedAt); err != nil {
			return nil, err
		}
		result = append(result, alert)
	}
	return result, rows.Err()
}

func UpdateDocumentJob(ctx context.Context, db *sql.DB, id int64, retry bool) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	query := "UPDATE document_print_jobs SET status='cancelled',message='Ausstehender Auftrag abgebrochen.',updated_at=? WHERE id=? AND status='pending'"
	args := []any{time.Now().UTC().Format(time.RFC3339Nano), id}
	if retry {
		c, err := documentPrintConfig(ctx, tx)
		if err != nil {
			return err
		}
		if err = c.Settings.Validate(); err != nil {
			return err
		}
		if c.Settings.Queue == "" {
			return errors.New("Drucker zuerst konfigurieren.")
		}
		config, err := json.Marshal(c.Settings)
		if err != nil {
			return err
		}
		query = "UPDATE document_print_jobs SET status='pending',message='',cups_id='',config=?,updated_at=? WHERE id=? AND status IN ('failed','uncertain')"
		args = []any{string(config), time.Now().UTC().Format(time.RFC3339Nano), id}
	}
	result, err := tx.ExecContext(ctx, query, args...)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return errors.New("Auftragsstatus hat sich geändert oder Aktion ist nicht zulässig.")
	}
	return tx.Commit()
}
