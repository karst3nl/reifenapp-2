// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package printing

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"time"

	"github.com/karst3nl/reifenapp-2/internal/database"
	"github.com/karst3nl/reifenapp-2/internal/labels"
	"github.com/karst3nl/reifenapp-2/internal/receipts"
)

type Service struct {
	DB     *sql.DB
	Run    Command
	Header receipts.Header
}

func New(db *sql.DB) *Service { return &Service{DB: db, Run: systemCommand} }

// SetHeader configures the workshop header used for A4 receipt PDFs.
func (s *Service) SetHeader(header receipts.Header) { s.Header = header }

// Printers lists the locally attached USB CUPS queues for both label and A4
// printing. Network queues are deliberately not exposed by the app.
func (s *Service) Printers(ctx context.Context) ([]Printer, error) { return USBPrinters(ctx, s.Run) }

func (s *Service) DocumentPrinters(ctx context.Context) ([]Printer, error) {
	return USBPrinters(ctx, s.Run)
}

func (s *Service) Check(ctx context.Context, queue string) error {
	return checkQueue(ctx, s.Run, queue)
}

func (s *Service) CheckDocument(ctx context.Context, queue string) error {
	return checkQueue(ctx, s.Run, queue)
}

func (s *Service) Start(ctx context.Context) (func(), error) {
	if err := database.RecoverLabelJobs(ctx, s.DB); err != nil {
		return nil, err
	}
	if err := database.RecoverDocumentJobs(ctx, s.DB); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if err := s.ProcessOne(ctx); err != nil && !errors.Is(err, context.Canceled) {
					log.Print("Druck: Auftragsstatus konnte nicht aktualisiert werden; Administration prüfen.")
				}
			}
		}
	}()
	return func() { cancel(); <-done }, nil
}

// ProcessOne processes at most one pending label job and one pending A4 job.
// The shared worker keeps both printers independent without blocking each other.
func (s *Service) ProcessOne(ctx context.Context) error {
	if err := s.processLabelOne(ctx); err != nil {
		return err
	}
	return s.ProcessDocumentOne(ctx)
}

func (s *Service) processLabelOne(ctx context.Context) error {
	j, err := database.ClaimLabelJob(ctx, s.DB)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	status, cupsID, message := "failed", "", ""
	pdf, err := labels.PDF(j.Settings, j.Receipt)
	if err != nil {
		message = "Etikett konnte nicht erstellt werden. Vorlage und Feldgrößen prüfen."
	} else if err = s.Check(ctx, j.Settings.Queue); err != nil {
		message = err.Error()
	} else {
		cupsID, err = submit(ctx, s.Run, j.Settings, j.ID, pdf)
		if err != nil {
			status = "uncertain"
			message = err.Error()
		} else {
			status = "submitted"
			message = "An CUPS übergeben. Dies bestätigt noch nicht den physischen Ausdruck."
		}
	}
	// Persist even when a browser disconnects or shutdown cancels the command.
	finishCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return database.FinishLabelJob(finishCtx, s.DB, j.ID, status, cupsID, message)
}

// ProcessDocumentOne claims and prints one pending A4 receipt job.
func (s *Service) ProcessDocumentOne(ctx context.Context) error {
	j, err := database.ClaimDocumentJob(ctx, s.DB)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	status, cupsID, message := "failed", "", ""
	layout, err := database.LoadPDFLayout(ctx, s.DB, j.Receipt.Operation)
	if err != nil {
		message = "Druckvorlage konnte nicht geladen werden. Bitte Administration prüfen."
	} else {
		var pdf []byte
		if layout.Enabled {
			pdf, _, err = receipts.GenerateWithFallback(j.Receipt, s.Header, layout.Template)
		} else {
			pdf, err = receipts.GenerateWithHeader(j.Receipt, s.Header)
		}
		if err != nil {
			message = "Beleg konnte nicht erstellt werden. Vorlage und Feldgrößen prüfen."
		} else if err = s.CheckDocument(ctx, j.Settings.Queue); err != nil {
			message = err.Error()
		} else {
			cupsID, err = submitDocument(ctx, s.Run, j.Settings, j.ID, pdf)
			if err != nil {
				status = "uncertain"
				message = err.Error()
			} else {
				status = "submitted"
				message = "An CUPS übergeben. Dies bestätigt noch nicht den physischen Ausdruck."
			}
		}
	}
	finishCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return database.FinishDocumentJob(finishCtx, s.DB, j.ID, status, cupsID, message)
}
