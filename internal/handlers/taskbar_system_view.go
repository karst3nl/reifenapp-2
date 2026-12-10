package handlers

import (
	"fmt"
	"math"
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
		if status.CPU.Load1 > 0 {
			view.SystemCPU += " · Last " + taskbarDecimal(status.CPU.Load1, 2)
		}
	} else {
		view.SystemCPU = "–"
	}
	if status.Errors["network"] == "" {
		view.SystemRX = taskbarBytes(status.Network.RXRate, 1) + "/s"
		view.SystemTX = taskbarBytes(status.Network.TXRate, 1) + "/s"
	} else {
		view.SystemRX = "–"
		view.SystemTX = "–"
	}

	printersText, printersState := taskbarPrinters(response.Printers)
	view.SystemPrinters = printersText

	warning := len(status.Errors) > 0 || printersState == "warn"
	view.SystemState = "Aktuell"
	view.SystemStateClass = "ok"
	if warning {
		view.SystemState = "Prüfen"
		view.SystemStateClass = "warn"
	}

	parts := []string{
		"Uptime " + view.SystemUptime,
		"RAM " + view.SystemRAM,
		"CPU " + view.SystemCPU,
		"Netzwerk RX " + view.SystemRX + " TX " + view.SystemTX,
		"Drucker " + view.SystemPrinters,
	}
	if len(status.Errors) > 0 {
		errors := make([]string, 0, len(status.Errors))
		for _, message := range status.Errors {
			errors = append(errors, message)
		}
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

func taskbarDecimal(value float64, decimals int) string {
	text := strings.TrimRight(strconv.FormatFloat(value, 'f', decimals, 64), "0")
	text = strings.TrimRight(text, ".")
	if text == "" || text == "-0" {
		text = "0"
	}
	return strings.ReplaceAll(text, ".", ",")
}
