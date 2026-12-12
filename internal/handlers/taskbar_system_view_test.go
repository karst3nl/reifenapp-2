// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package handlers

import (
	"strings"
	"testing"

	"github.com/karst3nl/reifenapp-2/internal/system"
)

func TestTaskbarSystemIgnoresNetworkErrors(t *testing.T) {
	view := taskbarView{ShowUptime: true, ShowRAM: true, ShowCPU: true, ShowPrinters: true}
	view.applySystemStatus(systemStatusResponse{
		Status: system.Status{
			UptimeSeconds: 61,
			RAM:           system.RAM{UsedBytes: 1024, TotalBytes: 2048, Percent: 50},
			CPU:           system.CPU{Percent: 10, Load1: 0.5},
			Errors:        map[string]string{"network": "Netzwerkstatistik derzeit nicht verfügbar."},
		},
		Printers: printerStatusSummary{Available: true},
	})
	if view.SystemStateClass != "ok" || view.SystemState != "Aktuell" {
		t.Fatalf("network error changed system state: %q %q", view.SystemState, view.SystemStateClass)
	}
	if strings.Contains(strings.ToLower(view.SystemHint), "netzwerk") || strings.Contains(view.SystemHint, "RX") || strings.Contains(view.SystemHint, "TX") {
		t.Fatalf("system hint mentions network: %q", view.SystemHint)
	}

	view = taskbarView{ShowUptime: true, ShowRAM: true, ShowCPU: true, ShowPrinters: true}
	view.applySystemStatus(systemStatusResponse{
		Status: system.Status{Errors: map[string]string{"ram": "Arbeitsspeicher derzeit nicht verfügbar."}},
	})
	if view.SystemStateClass != "warn" || !strings.Contains(view.SystemHint, "Arbeitsspeicher") {
		t.Fatalf("visible error was not reported: %q %q", view.SystemState, view.SystemHint)
	}
}
