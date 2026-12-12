// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package handlers

import (
	"bytes"
	"database/sql"
	_ "embed"
	"encoding/json"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/karst3nl/reifenapp-2/internal/database"
)

//go:embed taskbar.html
var taskbarHTML string

var taskbarTemplate = template.Must(template.New("taskbar").Parse(taskbarHTML))

var taskbarPageFiles = map[string]string{
	"/":                  "index.html",
	"/index.html":        "index.html",
	"/admin.html":        "admin.html",
	"/history.html":      "history.html",
	"/lizenz.html":       "lizenz.html",
	"/ranking.html":      "ranking.html",
	"/release.html":      "release.html",
	"/relocation.html":   "relocation.html",
	"/reservation.html":  "reservation.html",
	"/storage.html":      "storage.html",
	"/wheel-change.html": "wheel-change.html",
}

// StaticSite serves the embedded workshop pages with a server-rendered
// taskbar. The bar therefore exists in the first paint, keeps identical
// dimensions and values across page changes, and does not need to be built by
// JavaScript.
func StaticSite(web fs.FS, db *sql.DB, admin *Admin) http.Handler {
	files := http.FileServer(http.FS(web))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pageFile, ok := taskbarPageFiles[r.URL.Path]
		if !ok {
			files.ServeHTTP(w, r)
			return
		}
		source, err := fs.ReadFile(web, pageFile)
		if err != nil {
			files.ServeHTTP(w, r)
			return
		}
		dashboard := database.LoadDashboard(r.Context(), db, time.Now())
		view := newTaskbarView(dashboard, pageFile == "index.html")
		pageSettings, settingsErr := database.ReadStartPageSettings(r.Context(), db)
		if settingsErr != nil {
			pageSettings = database.DefaultStartPageSettings()
		}
		view.applySystemMetrics(pageSettings.SystemMetrics)
		if encoded, marshalErr := json.Marshal(dashboard); marshalErr == nil {
			view.DashboardJSON = string(encoded)
		} else {
			view.DashboardJSON = "{}"
		}
		systemStatus := admin.taskbarSystemStatus()
		view.applySystemStatus(systemStatus)
		if encoded, marshalErr := json.Marshal(systemStatus); marshalErr == nil {
			view.SystemJSON = string(encoded)
		} else {
			view.SystemJSON = "{}"
		}
		var partial bytes.Buffer
		if err = taskbarTemplate.Execute(&partial, view); err != nil {
			files.ServeHTTP(w, r)
			return
		}
		rendered := strings.Replace(string(source), `<div id="app-taskbar"></div>`, `<div id="app-taskbar">`+partial.String()+`</div>`, 1)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if r.Method == http.MethodHead {
			return
		}
		_, _ = w.Write([]byte(rendered))
	})
}

type taskbarView struct {
	StartPage     bool
	DashboardJSON string
	SystemJSON    string

	ShowUptime       bool
	ShowRAM          bool
	ShowCPU          bool
	ShowPrinters     bool
	SystemMetricsCSV string

	SystemState      string
	SystemStateClass string
	SystemUptime     string
	SystemRAM        string
	SystemCPU        string
	SystemPrinters   string
	SystemHint       string
	SystemAria       string

	CapacityTotal         string
	CapacityOccupied      string
	CapacityFree          string
	CapacityReserved      string
	CapacityError         bool
	CapacityStatusTitle   string
	CapacityStatusAria    string
	CapacityFreeTitle     string
	CapacityFreeAria      string
	CapacityReservedTitle string
	CapacityReservedAria  string

	SeasonLabel          string
	SeasonCount          string
	SeasonDetails        string
	SeasonTitle          string
	SeasonAria           string
	SeasonError          bool
	SeasonProgressMax    int
	SeasonProgressValue  int
	SeasonProgressText   string
	SeasonProgressHidden bool
	SeasonUnknown        int
	SeasonAllSeason      int

	WarningsCount string
	WarningsTitle string
	WarningsAria  string
	WarningsError bool

	InactivityCount   string
	InactivityTitle   string
	InactivityAria    string
	InactivityError   bool
	InactivityNotices bool
}

func newTaskbarView(dashboard database.Dashboard, startPage bool) taskbarView {
	view := taskbarView{StartPage: startPage, ShowUptime: true, ShowRAM: true, ShowCPU: true, ShowPrinters: true}
	if dashboard.Capacity != nil {
		view.CapacityTotal = taskbarNumber(dashboard.Capacity.Total)
		view.CapacityOccupied = taskbarNumber(dashboard.Capacity.Occupied)
		view.CapacityFree = taskbarNumber(dashboard.Capacity.Free)
		view.CapacityReserved = taskbarNumber(dashboard.Capacity.Reserved)
		view.CapacityStatusTitle = fmt.Sprintf("%d aktive Lagerplätze · %d belegt · %d reserviert · %d frei", dashboard.Capacity.Total, dashboard.Capacity.Occupied, dashboard.Capacity.Reserved, dashboard.Capacity.Free)
		view.CapacityStatusAria = fmt.Sprintf("%d reservierte und %d freie Lagerplätze. Zähler öffnen die gruppierte Liste.", dashboard.Capacity.Reserved, dashboard.Capacity.Free)
		view.CapacityFreeTitle = fmt.Sprintf("%d freie Lagerplätze · Liste öffnen", dashboard.Capacity.Free)
		view.CapacityFreeAria = fmt.Sprintf("Freie Lagerplätze: %d. Liste öffnen.", dashboard.Capacity.Free)
		view.CapacityReservedTitle = fmt.Sprintf("%d reservierte Lagerplätze · Liste öffnen", dashboard.Capacity.Reserved)
		view.CapacityReservedAria = fmt.Sprintf("Reservierte Lagerplätze: %d. Liste öffnen.", dashboard.Capacity.Reserved)
	} else {
		view.CapacityTotal = "?"
		view.CapacityOccupied = "?"
		view.CapacityFree = "?"
		view.CapacityReserved = "?"
		view.CapacityError = true
		view.CapacityStatusTitle = "Lagerdaten derzeit nicht verfügbar"
		view.CapacityStatusAria = "Lagerdaten derzeit nicht verfügbar."
		view.CapacityFreeTitle = "Freie Lagerplätze anzeigen"
		view.CapacityFreeAria = "Freie Lagerplätze derzeit nicht verfügbar."
		view.CapacityReservedTitle = "Reservierte Lagerplätze anzeigen"
		view.CapacityReservedAria = "Reservierte Lagerplätze derzeit nicht verfügbar."
	}

	view.SeasonProgressMax = 1
	if dashboard.Season == nil {
		view.SeasonLabel = "Saisonstand"
		view.SeasonCount = "Nicht verfügbar"
		view.SeasonDetails = "Wird erneut geladen"
		view.SeasonTitle = "Saisonstand konnte nicht geladen werden. Bitte Verbindung prüfen oder Seite neu laden."
		view.SeasonAria = "Saisonstand derzeit nicht verfügbar."
		view.SeasonError = true
		view.SeasonProgressHidden = true
	} else {
		progress := dashboard.Season
		view.SeasonLabel = progress.Season.Label
		if view.SeasonLabel == "" {
			view.SeasonLabel = "Saisonstand"
		}
		switch {
		case !progress.Season.Active:
			view.SeasonCount = "Kein aktiver Zeitraum"
			view.SeasonDetails = "Bitte im Adminbereich unter Saison einen Zeitraum eintragen."
			view.SeasonTitle = progress.Season.Label + ": Der konfigurierte Saisonbereich enthält das heutige Datum nicht."
			view.SeasonAria = "Kein aktiver Saisonbereich. Bitte im Adminbereich unter Saison einen Zeitraum eintragen."
			view.SeasonProgressHidden = true
		default:
			view.SeasonCount = fmt.Sprintf("%d / %d gewechselt", progress.Completed, progress.Total)
			view.SeasonDetails = fmt.Sprintf("%d offen", progress.Open)
			view.SeasonUnknown = progress.Unknown
			view.SeasonAllSeason = progress.AllSeason
			view.SeasonTitle = fmt.Sprintf("%s: %d von %d gewechselt.", view.SeasonLabel, progress.Completed, progress.Total)
			view.SeasonAria = fmt.Sprintf("%s: %d von %d gewechselt. %d offen.", view.SeasonLabel, progress.Completed, progress.Total, progress.Open)
			if progress.Total > 0 {
				view.SeasonProgressHidden = false
				view.SeasonProgressMax = progress.Total
				view.SeasonProgressValue = clampTaskbarValue(progress.Completed, progress.Total)
				view.SeasonProgressText = fmt.Sprintf("%d von %d gewechselt", progress.Completed, progress.Total)
			} else {
				view.SeasonProgressHidden = true
			}
		}
	}

	if dashboard.Warnings != nil {
		view.WarningsCount = taskbarNumber(dashboard.Warnings.Count)
		view.WarningsTitle = "Aktuell eingelagerte Radsätze mit niedriger Profiltiefe oder erfasstem Hinweis"
		view.WarningsAria = fmt.Sprintf("Reifenwarnungen: %d aktuell eingelagerte Radsätze. Übersicht öffnen.", dashboard.Warnings.Count)
	} else {
		view.WarningsCount = "?"
		view.WarningsTitle = "Warnungszähler derzeit nicht verfügbar"
		view.WarningsAria = "Reifenwarnungen derzeit nicht abrufbar. Übersicht öffnen und erneut versuchen."
		view.WarningsError = true
	}

	if dashboard.Inactivity != nil {
		view.InactivityCount = taskbarNumber(dashboard.Inactivity.Count)
		view.InactivityNotices = dashboard.Inactivity.Count > 0
		view.InactivityTitle = fmt.Sprintf("Belegte Plätze seit mindestens %d Monaten ohne erfasste Bewegung", dashboard.Inactivity.Months)
		if dashboard.Inactivity.Unknown > 0 {
			view.InactivityTitle += fmt.Sprintf(" · %d ohne verlässlichen Zeitpunkt", dashboard.Inactivity.Unknown)
		}
		view.InactivityAria = fmt.Sprintf("%d Lagerplätze seit mindestens %d Monaten ohne Bewegung. %d ohne verlässlichen Zeitpunkt. Übersicht öffnen.", dashboard.Inactivity.Count, dashboard.Inactivity.Months, dashboard.Inactivity.Unknown)
	} else {
		view.InactivityCount = "?"
		view.InactivityTitle = "Lagerbewegungen derzeit nicht verfügbar"
		view.InactivityAria = "Lagerbewegungen derzeit nicht verfügbar. Übersicht öffnen und erneut versuchen."
		view.InactivityError = true
	}
	return view
}

func (view *taskbarView) applySystemMetrics(metrics *database.SystemMetrics) {
	if metrics == nil {
		fallback := database.DefaultSystemMetrics()
		metrics = &fallback
	}
	if !metrics.Uptime && !metrics.RAM && !metrics.CPU && !metrics.Printers {
		fallback := database.DefaultSystemMetrics()
		metrics = &fallback
	}
	view.ShowUptime, view.ShowRAM, view.ShowCPU, view.ShowPrinters = metrics.Uptime, metrics.RAM, metrics.CPU, metrics.Printers
	visible := []string{}
	for _, metric := range []struct {
		key   string
		shown bool
	}{{"uptime", view.ShowUptime}, {"ram", view.ShowRAM}, {"cpu", view.ShowCPU}, {"printers", view.ShowPrinters}} {
		if metric.shown {
			visible = append(visible, metric.key)
		}
	}
	view.SystemMetricsCSV = strings.Join(visible, ",")
}

func taskbarNumber(value int) string {
	sign := ""
	if value < 0 {
		sign = "-"
		value = -value
	}
	digits := strconv.Itoa(value)
	for index := len(digits) - 3; index > 0; index -= 3 {
		digits = digits[:index] + "." + digits[index:]
	}
	return sign + digits
}

func clampTaskbarValue(value, maximum int) int {
	if value < 0 {
		return 0
	}
	if value > maximum {
		return maximum
	}
	return value
}
