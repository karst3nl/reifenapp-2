// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package printing

import (
	"bytes"
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/karst3nl/reifenapp-2/internal/database"
	"github.com/karst3nl/reifenapp-2/internal/models"
	"github.com/karst3nl/reifenapp-2/internal/receipts"
)

func TestDocumentCUPSWorkerAndUncertainSubmission(t *testing.T) {
	for _, failed := range []bool{false, true} {
		t.Run(map[bool]string{true: "uncertain", false: "submitted"}[failed], func(t *testing.T) {
			ctx := context.Background()
			db, err := database.Open(filepath.Join(t.TempDir(), "document.sqlite"))
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			settings := models.DefaultDocumentPrintSettings()
			settings.Queue = "A4_USB"
			settings.Copies = 3
			id, err := database.TestDocumentJob(ctx, db, settings, receipts.ExampleReceipt("storage"))
			if err != nil {
				t.Fatal(err)
			}
			calls := 0
			run := func(ctx context.Context, name string, input []byte, args ...string) ([]byte, error) {
				joined := strings.Join(args, " ")
				if !strings.Contains(joined, "-h localhost") {
					t.Fatal("nonlocal cups")
				}
				if name == "lpstat" {
					if strings.Contains(joined, "-v") {
						return []byte("device for A4_Buero: ipp://printer.example/a4\ndevice for A4_USB: usb://Example/A4\ndevice for Argox_USB: usb://Argox/Test\n"), nil
					}
					return []byte("printer A4_USB is idle. enabled since today"), nil
				}
				if name != "lp" {
					t.Fatal(name)
				}
				calls++
				if !bytes.HasPrefix(input, []byte("%PDF-")) || !strings.Contains(joined, "media=A4") || !strings.Contains(joined, "-n 3") || !strings.Contains(joined, "sides=one-sided") || !strings.Contains(joined, "job-sheets=none") || !strings.Contains(joined, "Reifenapp-Beleg-") {
					t.Fatal("wrong document print job", joined)
				}
				if failed {
					return nil, errors.New("simulated timeout")
				}
				return []byte("request id is A4_USB-42 (1 file(s))"), nil
			}
			service := &Service{DB: db, Run: run, Header: receipts.Header{Company: "Werkstatt Fiktiv"}}
			if err = service.ProcessOne(ctx); err != nil {
				t.Fatal(err)
			}
			j, err := database.DocumentJobStatus(ctx, db, id)
			expected := "submitted"
			if failed {
				expected = "uncertain"
			}
			if err != nil || j.Status != expected {
				t.Fatal(j, err)
			}
			if err = service.ProcessOne(ctx); err != nil {
				t.Fatal(err)
			}
			if calls != 1 {
				t.Fatal("unexpected automatic duplicate")
			}
		})
	}
}

func TestDocumentPrintersOnlyIncludeUSBQueues(t *testing.T) {
	service := &Service{Run: func(_ context.Context, name string, _ []byte, args ...string) ([]byte, error) {
		if name != "lpstat" {
			t.Fatal(name)
		}
		if strings.Contains(strings.Join(args, " "), "-v") {
			return []byte("device for Network_A4: ipp://printer.example/a4\ndevice for A4_USB: usb://Example/A4\ndevice for Argox_USB: usb://Argox/Test\n"), nil
		}
		return []byte("printer is idle"), nil
	}}
	usb, err := service.Printers(context.Background())
	if err != nil || len(usb) != 2 || usb[0].Name != "A4_USB" || usb[1].Name != "Argox_USB" {
		t.Fatal(usb, err)
	}
	documents, err := service.DocumentPrinters(context.Background())
	if err != nil || len(documents) != 2 || documents[0].Name != "A4_USB" || documents[1].Name != "Argox_USB" {
		t.Fatal(documents, err)
	}
	if err = service.CheckDocument(context.Background(), "Network_A4"); err == nil {
		t.Fatal("document network queue was accepted")
	}
	if err = service.CheckDocument(context.Background(), "A4_USB"); err != nil {
		t.Fatal(err)
	}
}
