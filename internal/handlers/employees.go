// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package handlers

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/karst3nl/reifenapp-2/internal/database"
	"github.com/karst3nl/reifenapp-2/internal/models"
)

func requireEmployeeField(w http.ResponseWriter, r *http.Request, db *sql.DB, employeeID int64) bool {
	err := database.RequireEmployee(r.Context(), db, employeeID)
	if err == nil {
		return true
	}
	if errors.Is(err, database.ErrEmployeeChoice) {
		writeJSON(w, 422, map[string]any{"error": err.Error(), "fields": map[string]string{"employee_id": err.Error()}})
		return false
	}
	writeJSON(w, 500, map[string]string{"error": "Mitarbeiterauswahl derzeit nicht verfügbar."})
	return false
}

func ActiveEmployees(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		items, err := database.ListEmployees(r.Context(), db, false)
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": "Mitarbeiterliste derzeit nicht verfügbar."})
			return
		}
		writeJSON(w, 200, items)
	}
}

func EmployeeStats(db *sql.DB) http.HandlerFunc { return employeeStats(db, time.Now) }

func employeeStats(db *sql.DB, now func() time.Time) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var from, until time.Time
		var season *models.Season
		seasonKey := ""
		seasonActive := true
		switch r.URL.Query().Get("period") {
		case "", "all":
		case "season":
			moment := now()
			current, err := database.CurrentSeason(r.Context(), db, moment)
			if err != nil {
				writeJSON(w, 500, map[string]string{"error": "Mitarbeiterstatistik derzeit nicht verfügbar."})
				return
			}
			from = current.Start
			until = current.End
			if limit := moment.Add(time.Nanosecond); limit.Before(until) {
				until = limit
			}
			season = &current
			seasonKey = current.Key
			// An explicitly configured range outside today produces no season
			// rows. Active=false tells the client why the chart is empty.
			seasonActive = current.Active
		default:
			writeJSON(w, 400, map[string]string{"error": "Ungültiger Zeitraum."})
			return
		}
		report := database.EmployeeActivityReport{Scope: "all", Items: []database.EmployeeActivity{}}
		if season != nil {
			report = database.EmployeeActivityReport{Scope: "season", Items: []database.EmployeeActivity{}}
		}
		var err error
		if season == nil || seasonActive {
			report, err = database.EmployeeActivityStats(r.Context(), db, from, until, seasonKey)
			if err != nil {
				writeJSON(w, 500, map[string]string{"error": "Mitarbeiterstatistik derzeit nicht verfügbar."})
				return
			}
		}
		report.Season = season
		allTime := report
		allTimeAvailable := true
		if season != nil {
			if allTime, err = database.EmployeeActivityStats(r.Context(), db, time.Time{}, time.Time{}); err != nil {
				allTimeAvailable = false
			}
		}
		if definitions, definitionErr := database.ListAchievements(r.Context(), db, false); definitionErr == nil && allTimeAvailable {
			baselines, baselineErr := database.ListAchievementBaselines(r.Context(), db)
			if baselineErr != nil {
				baselines = nil
			}
			evaluated := database.EvaluateAchievementsWithBaselines(allTime.Items, definitions, baselines)
			for index := range report.Items {
				progress := evaluated[report.Items[index].EmployeeID]
				if progress.Achievements == nil {
					progress.Achievements = []database.AchievementProgress{}
				}
				report.Items[index].Achievements = progress.Achievements
				report.Items[index].AchievementCount = progress.AchievementCount
			}
		}
		writeJSON(w, 200, report)
	}
}

func (a *Admin) employeeList(w http.ResponseWriter, r *http.Request) {
	includeDeleted := r.URL.Query().Get("deleted") == "1"
	items, err := database.ListEmployeesWithDeleted(r.Context(), a.db, true, includeDeleted)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "Mitarbeiterliste derzeit nicht verfügbar."})
		return
	}
	writeJSON(w, 200, items)
}

func (a *Admin) employeeCreate(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name             string `json:"name"`
		Color            string `json:"color"`
		Adjustment       int    `json:"adjustment"`
		SeasonAdjustment *int   `json:"season_adjustment"`
	}
	if !readStorageJSON(w, r, &input) {
		return
	}
	seasonKey, ok := a.employeeSeasonKey(w, r, input.SeasonAdjustment)
	if !ok {
		return
	}
	item, err := database.SaveEmployee(r.Context(), a.db, 0, input.Name, input.Color, true, 0, input.Adjustment)
	if err != nil {
		employeeError(w, err, item)
		return
	}
	if input.SeasonAdjustment != nil {
		if err = database.UpsertEmployeeSeasonAdjustment(r.Context(), a.db, item.ID, seasonKey, *input.SeasonAdjustment); err != nil {
			employeeError(w, err, item)
			return
		}
	}
	employeeError(w, nil, item)
}

func (a *Admin) employeeUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, 400, map[string]string{"error": "Ungültige Mitarbeiternummer."})
		return
	}
	var input struct {
		Name             string `json:"name"`
		Color            string `json:"color"`
		Adjustment       int    `json:"adjustment"`
		SeasonAdjustment *int   `json:"season_adjustment"`
		Active           bool   `json:"active"`
		Revision         int    `json:"revision"`
	}
	if !readStorageJSON(w, r, &input) {
		return
	}
	seasonKey, ok := a.employeeSeasonKey(w, r, input.SeasonAdjustment)
	if !ok {
		return
	}
	item, err := database.SaveEmployee(r.Context(), a.db, id, input.Name, input.Color, input.Active, input.Revision, input.Adjustment)
	if err != nil {
		employeeError(w, err, item)
		return
	}
	if input.SeasonAdjustment != nil {
		if err = database.UpsertEmployeeSeasonAdjustment(r.Context(), a.db, item.ID, seasonKey, *input.SeasonAdjustment); err != nil {
			employeeError(w, err, item)
			return
		}
	}
	employeeError(w, nil, item)
}

// employeeSeasonKey validates the optional season correction before the
// employee row is written, so an invalid value cannot leave a half-saved edit.
func (a *Admin) employeeSeasonKey(w http.ResponseWriter, r *http.Request, adjustment *int) (string, bool) {
	if adjustment == nil {
		return "", true
	}
	if !database.ValidEmployeeAdjustment(*adjustment) {
		employeeError(w, database.ErrEmployeeAdjustment, database.Employee{})
		return "", false
	}
	current, err := database.CurrentSeason(r.Context(), a.db, a.now())
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "Mitarbeiter konnte nicht gespeichert werden."})
		return "", false
	}
	return current.Key, true
}

func (a *Admin) employeeDelete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, 400, map[string]string{"error": "Ungültige Mitarbeiternummer."})
		return
	}
	var input struct {
		Revision  int  `json:"revision"`
		Confirmed bool `json:"confirmed"`
	}
	if !readStorageJSON(w, r, &input) {
		return
	}
	if !input.Confirmed {
		employeeError(w, database.ErrEmployeeConfirm, database.Employee{})
		return
	}
	item, err := database.DeleteEmployee(r.Context(), a.db, id, input.Revision)
	employeeError(w, err, item)
}

func (a *Admin) employeeRestore(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, 400, map[string]string{"error": "Ungültige Mitarbeiternummer."})
		return
	}
	var input struct {
		Revision  int  `json:"revision"`
		Confirmed bool `json:"confirmed"`
	}
	if !readStorageJSON(w, r, &input) {
		return
	}
	if !input.Confirmed {
		employeeError(w, database.ErrEmployeeConfirm, database.Employee{})
		return
	}
	item, err := database.RestoreEmployee(r.Context(), a.db, id, input.Revision)
	employeeError(w, err, item)
}

func (a *Admin) employeeAchievementReset(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, 400, map[string]string{"error": "Ungültige Mitarbeiternummer."})
		return
	}
	reset, err := database.ResetEmployeeAchievements(r.Context(), a.db, id)
	if errors.Is(err, database.ErrEmployeeNotFound) {
		writeJSON(w, 404, map[string]string{"error": err.Error()})
		return
	}
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "Erfolgsfortschritt konnte nicht zurückgesetzt werden."})
		return
	}
	writeJSON(w, 200, map[string]any{
		"employee_id": reset.EmployeeID,
		"reset_at":    reset.ResetAt,
		"message":     "Erfolgsfortschritt wurde zurückgesetzt.",
	})
}

func employeeError(w http.ResponseWriter, err error, item database.Employee) {
	switch {
	case errors.Is(err, database.ErrEmployeeNotFound):
		writeJSON(w, 404, map[string]string{"error": err.Error()})
	case errors.Is(err, database.ErrEmployeeInput), errors.Is(err, database.ErrEmployeeName), errors.Is(err, database.ErrEmployeeLast), errors.Is(err, database.ErrEmployeeColor), errors.Is(err, database.ErrEmployeeAdjustment), errors.Is(err, database.ErrEmployeeConfirm), errors.Is(err, database.ErrEmployeeSeason):
		writeJSON(w, 422, map[string]string{"error": err.Error()})
	case errors.Is(err, database.ErrEmployeeChanged):
		writeJSON(w, 409, map[string]string{"error": err.Error()})
	case err != nil:
		writeJSON(w, 500, map[string]string{"error": "Mitarbeiter konnte nicht gespeichert werden."})
	default:
		writeJSON(w, 200, item)
	}
}
