// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package handlers

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/karst3nl/reifenapp-2/internal/database"
	"github.com/karst3nl/reifenapp-2/internal/printing"
	"github.com/karst3nl/reifenapp-2/internal/system"
)

const printerStatusTTL = 12 * time.Second

var startPageSystemSampler = system.NewSampler()

var printerStatusCache struct {
	sync.Mutex
	checked time.Time
	value   printerStatusSummary
	valid   bool
}

type printerStatusSummary struct {
	Available bool         `json:"available"`
	Label     printerEntry `json:"label"`
	Document  printerEntry `json:"document"`
	Message   string       `json:"message"`
	CheckedAt string       `json:"checked_at,omitempty"`
}

type printerEntry struct {
	Configured    bool   `json:"configured"`
	Enabled       bool   `json:"enabled"`
	Available     bool   `json:"available"`
	Queue         string `json:"queue,omitempty"`
	State         string `json:"state,omitempty"`
	Message       string `json:"message"`
	ManualEnabled bool   `json:"manual_enabled,omitempty"`
}

type systemStatusResponse struct {
	system.Status
	Printers printerStatusSummary `json:"printers"`
}

type systemStatusSampler interface {
	Sample() system.Status
}

// SystemStatus serves the compact start-page system tile. It exposes only
// machine metrics and printer queue state, never workshop or customer data.
func (a *Admin) SystemStatus() http.HandlerFunc {
	return a.systemStatus(startPageSystemSampler)
}

func (a *Admin) systemStatus(sampler systemStatusSampler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		status := sampler.Sample()
		printers := a.printerStatus(r.Context())
		if !printers.Available {
			if status.Errors == nil {
				status.Errors = map[string]string{}
			}
			status.Errors["printers"] = printers.Message
		}
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusOK, systemStatusResponse{Status: status, Printers: printers})
	}
}

// WarmTaskbarStatus fills the sampler and printer cache after startup so the
// first server-rendered page already has comparable values.
func (a *Admin) WarmTaskbarStatus(ctx context.Context) {
	startPageSystemSampler.Sample()
	a.printerStatus(ctx)
}

// cachedPrinterStatus returns the last known printer summary without invoking
// CUPS during HTML rendering. The system-status script refreshes it shortly
// after the page has loaded.
func (a *Admin) cachedPrinterStatus() (printerStatusSummary, bool) {
	printerStatusCache.Lock()
	defer printerStatusCache.Unlock()
	if !printerStatusCache.valid {
		return printerStatusSummary{}, false
	}
	return printerStatusCache.value, true
}

// taskbarSystemStatus builds the same snapshot as the public API for the
// server-rendered taskbar. Printer state comes from the cache so page delivery
// never waits for a slow CUPS query.
func (a *Admin) taskbarSystemStatus() systemStatusResponse {
	status := startPageSystemSampler.Sample()
	printers, cached := a.cachedPrinterStatus()
	if !cached {
		printers = printerStatusSummary{
			Available: true,
			Label:     printerEntry{Message: "Druckerstatus wird geprüft."},
			Document:  printerEntry{Message: "Druckerstatus wird geprüft."},
			Message:   "Druckerstatus wird geprüft.",
		}
	}
	if !printers.Available {
		if status.Errors == nil {
			status.Errors = map[string]string{}
		}
		status.Errors["printers"] = printers.Message
	}
	return systemStatusResponse{Status: status, Printers: printers}
}

func (a *Admin) printerStatus(ctx context.Context) printerStatusSummary {
	now := time.Now()
	printerStatusCache.Lock()
	if printerStatusCache.valid && now.Sub(printerStatusCache.checked) < printerStatusTTL {
		cached := printerStatusCache.value
		printerStatusCache.Unlock()
		return cached
	}
	printerStatusCache.Unlock()

	result := a.collectPrinterStatus(ctx)

	printerStatusCache.Lock()
	printerStatusCache.checked = now
	printerStatusCache.value = result
	printerStatusCache.valid = true
	printerStatusCache.Unlock()
	return result
}

func (a *Admin) collectPrinterStatus(ctx context.Context) printerStatusSummary {
	summary := printerStatusSummary{
		Available: true,
		Label:     printerEntry{Message: "Etikettendrucker nicht konfiguriert."},
		Document:  printerEntry{Message: "Dokumentdrucker nicht konfiguriert."},
	}
	if a == nil || a.db == nil {
		summary.Available = false
		summary.Message = "Druckerkonfiguration derzeit nicht verfügbar."
		summary.Label.Message = summary.Message
		summary.Document.Message = summary.Message
		return summary
	}

	failures := []string{}
	if config, err := database.LabelConfiguration(ctx, a.db); err != nil {
		summary.Label.Message = "Etikettendrucker-Konfiguration nicht verfügbar."
		failures = append(failures, summary.Label.Message)
	} else {
		summary.Label.Queue = config.Settings.Queue
		summary.Label.Enabled = config.Settings.Enabled
		summary.Label.Configured = config.Settings.Queue != ""
		if summary.Label.Configured {
			if config.Settings.Enabled {
				summary.Label.Message = "Etikettendruck-Warteschlange wird geprüft."
			} else {
				summary.Label.Message = "Manueller Etikettendruck: Warteschlange wird geprüft."
			}
		} else if config.Settings.Enabled {
			summary.Label.Message = "Etikettendruck ist aktiviert, aber keine Warteschlange gewählt."
		} else {
			summary.Label.Message = "Etikettendruck ist nicht aktiviert."
		}
	}

	document, documentErr := database.DocumentPrintConfiguration(ctx, a.db)
	if documentErr != nil {
		summary.Document.Message = "Dokumentdrucker-Konfiguration nicht verfügbar."
		failures = append(failures, summary.Document.Message)
	} else {
		summary.Document.Queue = document.Settings.Queue
		summary.Document.Enabled = document.Settings.Enabled
		summary.Document.ManualEnabled = document.Settings.ManualEnabled
		summary.Document.Configured = document.Settings.Queue != "" && (document.Settings.Enabled || document.Settings.ManualEnabled)
		if summary.Document.Configured {
			if document.Settings.ManualEnabled && !document.Settings.Enabled {
				summary.Document.Message = "Manueller Belegdruck: Warteschlange wird geprüft."
			} else {
				summary.Document.Message = "Belegdruck-Warteschlange wird geprüft."
			}
		} else if document.Settings.Enabled {
			summary.Document.Message = "Dokumentdruck ist aktiviert, aber keine Warteschlange gewählt."
		} else {
			summary.Document.Message = "Dokumentdruck ist nicht aktiviert."
		}
	}

	targets := []*printerEntry{}
	if summary.Label.Configured {
		targets = append(targets, &summary.Label)
	}
	if summary.Document.Configured {
		targets = append(targets, &summary.Document)
	}
	if len(targets) == 0 {
		summary.Available = len(failures) == 0
		if summary.Available {
			summary.Message = "Keine Drucker konfiguriert."
		} else {
			summary.Message = strings.Join(failures, " ")
		}
		summary.CheckedAt = time.Now().Format(time.RFC3339)
		return summary
	}
	if a.printer == nil {
		summary.Available = false
		summary.Message = "Druckdienst derzeit nicht verfügbar."
		for _, target := range targets {
			target.Available = false
			target.Message = summary.Message
		}
		summary.CheckedAt = time.Now().Format(time.RFC3339)
		return summary
	}

	checkCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	readiness := map[*printerEntry]bool{}
	if summary.Label.Configured {
		queues, err := a.printer.Printers(checkCtx)
		if err != nil {
			failures = append(failures, err.Error())
			summary.Label.Available = false
			summary.Label.Message = err.Error()
		} else {
			state, ok := printerQueueState(queues, summary.Label.Queue)
			summary.Label.State = state
			summary.Label.Available = ok
			readiness[&summary.Label] = ok
			summary.Label.Message = printerStateMessage(ok, state, false)
		}
	}
	if summary.Document.Configured {
		queues, err := a.printer.DocumentPrinters(checkCtx)
		if err != nil {
			failures = append(failures, err.Error())
			summary.Document.Available = false
			summary.Document.Message = err.Error()
		} else {
			state, ok := printerQueueState(queues, summary.Document.Queue)
			summary.Document.State = state
			summary.Document.Available = ok
			readiness[&summary.Document] = ok
			summary.Document.Message = printerStateMessage(ok, state, true)
		}
	}

	ready := 0
	for _, target := range targets {
		if readiness[target] {
			ready++
		}
	}
	summary.Available = len(failures) == 0 && ready == len(targets)
	if len(failures) > 0 {
		summary.Message = strings.Join(failures, " ")
	} else if summary.Available {
		summary.Message = fmt.Sprintf("%d von %d Druckern bereit.", ready, len(targets))
	} else {
		summary.Message = fmt.Sprintf("Nur %d von %d Druckern bereit.", ready, len(targets))
	}
	summary.CheckedAt = time.Now().Format(time.RFC3339)
	return summary
}

func printerStateMessage(ok bool, state string, document bool) string {
	if ok {
		return "Druckerwarteschlange bereit."
	}
	if state == "" {
		return "Warteschlange ist in lokalem CUPS nicht vorhanden."
	}
	if document {
		return "Belegdrucker angehalten oder Status nicht verfügbar. CUPS prüfen."
	}
	return "USB-Drucker angehalten oder Status nicht verfügbar. CUPS prüfen."
}

func printerQueueState(queues []printing.Printer, queue string) (string, bool) {
	for _, printer := range queues {
		if printer.Name != queue {
			continue
		}
		state := strings.TrimSpace(printer.State)
		if strings.Contains(state, " disabled ") || strings.Contains(state, "Status derzeit") {
			return state, false
		}
		return state, true
	}
	return "", false
}
