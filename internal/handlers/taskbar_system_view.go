// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package handlers

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

func (view *taskbarView) applySystemStatus(response systemStatusResponse) {
	status := response.Status
	view.SystemUptime = taskbarUptime(status.UptimeSeconds)

	if status.Errors["ram"] == "" && status.RAM.TotalBytes > 0 {
		view.SystemRAM = taskbarBytes(float64(status.RAM.UsedBytes), 1) + " / " + taskbarBytes(float64(status.RAM.TotalBytes), 1) + " (" + taskbarFixed(status.RAM.Percent, 0) + " %)"
	} else {
		view.SystemRAM = "–"
	}
	if status.Errors["cpu"] == "" && !math.IsNaN(status.CPU.Percent) && !math.IsInf(status.CPU.Percent, 0) {
		view.SystemCPU = taskbarFixed(status.CPU.Percent, 0) + " %"
	} else {
		view.SystemCPU = "–"
	}
	printersText, printersState := taskbarPrinters(response.Printers)
	view.SystemPrinters = printersText

	visibleErrors := map[string]bool{"uptime": view.ShowUptime, "ram": view.ShowRAM, "cpu": view.ShowCPU, "printers": view.ShowPrinters}
	errors := make([]string, 0, len(status.Errors))
	warning := view.ShowPrinters && printersState == "warn"
	for key, message := range status.Errors {
		// Hidden metrics and the removed network probe must not mark the tile
		// as warning.
		if key == "network" || !visibleErrors[key] {
			continue
		}
		warning = true
		if message != "" {
			errors = append(errors, message)
		}
	}
	sort.Strings(errors)
	view.SystemState = "Aktuell"
	view.SystemStateClass = "ok"
	if warning {
		view.SystemState = "Prüfen"
		view.SystemStateClass = "warn"
	}

	parts := []string{}
	if view.ShowUptime {
		parts = append(parts, "Uptime "+view.SystemUptime)
	}
	if view.ShowRAM {
		parts = append(parts, "RAM "+view.SystemRAM)
	}
	if view.ShowCPU {
		parts = append(parts, "CPU "+view.SystemCPU)
	}
	if view.ShowPrinters {
		parts = append(parts, "Drucker "+view.SystemPrinters)
	}
	if len(errors) > 0 {
		parts = append(parts, "Hinweise: "+strings.Join(errors, " "))
	}
	view.SystemHint = strings.Join(parts, ". ") + "."
	view.SystemAria = "Systemstatus – Administration öffnen: " + view.SystemHint
}

func taskbarPrinters(printers printerStatusSummary) (string, string) {
	entries := []printerEntry{}
	if printers.Label.Configured {
		entries = append(entries, printers.Label)
	}
	if printers.Document.Configured {
		entries = append(entries, printers.Document)
	}
	if len(entries) == 0 {
		if !printers.Available {
			return "Warnung", "warn"
		}
		return "–", "ok"
	}
	ready := 0
	for _, entry := range entries {
		if entry.Available {
			ready++
		}
	}
	if ready == len(entries) {
		return fmt.Sprintf("%d/%d", ready, len(entries)), "ok"
	}
	return fmt.Sprintf("%d/%d", ready, len(entries)), "warn"
}

func taskbarUptime(seconds int64) string {
	total := seconds
	if total < 0 {
		total = 0
	}
	days := total / 86400
	hours := total % 86400 / 3600
	minutes := total % 3600 / 60
	rest := total % 60
	prefix := ""
	if days > 0 {
		prefix = strconv.FormatInt(days, 10) + " T "
	}
	return fmt.Sprintf("%s%02d:%02d:%02d", prefix, hours, minutes, rest)
}

func taskbarBytes(value float64, decimals int) string {
	if math.IsNaN(value) || math.IsInf(value, 0) || value < 0 {
		return "–"
	}
	units := []string{"B", "KB", "MB", "GB", "TB"}
	scaled := value
	index := 0
	for scaled >= 1024 && index < len(units)-1 {
		scaled /= 1024
		index++
	}
	digits := decimals
	if index == 0 {
		digits = 0
	}
	return taskbarFixed(scaled, digits) + " " + units[index]
}

func taskbarFixed(value float64, decimals int) string {
	return strings.ReplaceAll(strconv.FormatFloat(value, 'f', decimals, 64), ".", ",")
}
