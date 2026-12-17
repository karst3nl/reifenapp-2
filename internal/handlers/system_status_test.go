// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/karst3nl/reifenapp-2/internal/database"
	"github.com/karst3nl/reifenapp-2/internal/models"
	"github.com/karst3nl/reifenapp-2/internal/receipts"
	"github.com/karst3nl/reifenapp-2/internal/system"
)

type fixedSystemSampler struct {
	status system.Status
}

func (f fixedSystemSampler) Sample() system.Status { return f.status }

func TestSystemStatusHTTP(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "system-status.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	admin, err := NewAdmin(db, receipts.Header{})
	if err != nil {
		t.Fatal(err)
	}
	printerStatusCache.Lock()
	printerStatusCache.valid = false
	printerStatusCache.Unlock()

	sampler := fixedSystemSampler{status: system.Status{
		UptimeSeconds: 123,
		RAM:           system.RAM{UsedBytes: 1024 * 1024, TotalBytes: 4 * 1024 * 1024, Percent: 25},
		CPU:           system.CPU{Percent: 12.5, Load1: 0.42},
		Network:       system.Network{RXBytes: 1000, TXBytes: 2000, RXRate: 100, TXRate: 200},
		Errors:        map[string]string{},
	}}
	w := httptest.NewRecorder()
	admin.systemStatus(sampler)(w, httptest.NewRequest(http.MethodGet, "/api/system-status", nil))

	if w.Code != http.StatusOK {
		t.Fatal(w.Code, w.Body)
	}
	if w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal(w.Header().Get("Cache-Control"))
	}
	var response struct {
		UptimeSeconds int64 `json:"uptime_seconds"`
		RAM           struct {
			UsedBytes  uint64  `json:"used_bytes"`
			TotalBytes uint64  `json:"total_bytes"`
			Percent    float64 `json:"percent"`
		} `json:"ram"`
		CPU struct {
			Percent float64 `json:"percent"`
			Load1   float64 `json:"load1"`
		} `json:"cpu"`
		Network struct {
			RXBytes uint64  `json:"rx_bytes"`
			TXBytes uint64  `json:"tx_bytes"`
			RXRate  float64 `json:"rx_rate"`
			TXRate  float64 `json:"tx_rate"`
		} `json:"network"`
		Printers struct {
			Available bool `json:"available"`
			Label     struct {
				Configured bool   `json:"configured"`
				Message    string `json:"message"`
			} `json:"label"`
			Document struct {
				Configured bool   `json:"configured"`
				Message    string `json:"message"`
			} `json:"document"`
			Message string `json:"message"`
		} `json:"printers"`
		Errors map[string]string `json:"errors"`
	}
	if err = json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatal(err, w.Body)
	}
	if response.UptimeSeconds != 123 || response.RAM.Percent != 25 || response.CPU.Load1 != 0.42 || response.Network.RXRate != 100 || response.Network.TXRate != 200 {
		t.Fatal(w.Body)
	}
	if !response.Printers.Available || response.Printers.Label.Configured || response.Printers.Document.Configured || response.Printers.Message != "Keine Drucker konfiguriert." {
		t.Fatal(w.Body)
	}
	if len(response.Errors) != 0 {
		t.Fatal(response.Errors)
	}
}

func TestSystemStatusIncludesPrintersUsedOnlyForManualPrint(t *testing.T) {
	ctx := context.Background()
	db, err := database.Open(filepath.Join(t.TempDir(), "manual-printers-status.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	label, err := database.LabelConfiguration(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	label.Settings.Queue = "Argox_USB"
	label.Settings.Enabled = false
	if err = database.SaveLabelConfiguration(ctx, db, label); err != nil {
		t.Fatal(err)
	}
	document, err := database.DocumentPrintConfiguration(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	document.Settings.Queue = "A4_USB"
	document.Settings.ManualEnabled = true
	if err = database.SaveDocumentPrintConfiguration(ctx, db, document); err != nil {
		t.Fatal(err)
	}

	admin, err := NewAdmin(db, receipts.Header{})
	if err != nil {
		t.Fatal(err)
	}
	admin.printer.Run = func(_ context.Context, name string, _ []byte, args ...string) ([]byte, error) {
		if name != "lpstat" {
			t.Fatalf("unexpected printer command %q", name)
		}
		if strings.Contains(strings.Join(args, " "), "-v") {
			return []byte("device for Argox_USB: usb://Example/Label\ndevice for A4_USB: usb://Example/A4\n"), nil
		}
		queue := "Argox_USB"
		if strings.Contains(strings.Join(args, " "), "A4_USB") {
			queue = "A4_USB"
		}
		return []byte("printer " + queue + " is idle. enabled since today"), nil
	}
	status := admin.collectPrinterStatus(ctx)
	if !status.Available || !status.Label.Configured || status.Label.Enabled || !status.Label.Available {
		t.Fatalf("manual-only label queue missing: %+v", status)
	}
	if !status.Document.Configured || status.Document.Enabled || !status.Document.ManualEnabled || !status.Document.Available {
		t.Fatalf("manual-only document queue missing: %+v", status)
	}

	if err = models.DefaultDocumentPrintSettings().Validate(); err != nil {
		t.Fatal(err)
	}
}
