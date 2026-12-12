// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package handlers

import (
	"errors"
	"net/http"

	"github.com/karst3nl/reifenapp-2/internal/updater"
)

func (a *Admin) softwareUpdateInfo(w http.ResponseWriter, r *http.Request) {
	if a.updates == nil {
		writeJSON(w, 503, map[string]string{"error": "Softwareupdates sind auf dieser Installation nicht eingerichtet."})
		return
	}
	info, err := a.updates.Check(r.Context())
	if err != nil {
		writeJSON(w, 502, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, info)
}

func (a *Admin) softwareUpdateStatus(w http.ResponseWriter, r *http.Request) {
	if a.updates == nil {
		writeJSON(w, 503, map[string]string{"error": "Softwareupdates sind auf dieser Installation nicht eingerichtet."})
		return
	}
	status, err := a.updates.Status()
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "Update-Status derzeit nicht verfügbar."})
		return
	}
	writeJSON(w, 200, status)
}

func (a *Admin) requestSoftwareUpdate(w http.ResponseWriter, r *http.Request) {
	if a.updates == nil {
		writeJSON(w, 503, map[string]string{"error": "Softwareupdates sind auf dieser Installation nicht eingerichtet."})
		return
	}
	var request struct {
		Version string `json:"version"`
	}
	if !readStorageJSON(w, r, &request) {
		return
	}
	err := a.updates.Request(r.Context(), request.Version)
	if errors.Is(err, updater.ErrUpdateInProgress) {
		writeJSON(w, 409, map[string]string{"error": err.Error()})
		return
	}
	if errors.Is(err, updater.ErrReleaseChanged) || errors.Is(err, updater.ErrUpdateNotNewer) {
		writeJSON(w, 409, map[string]string{"error": err.Error()})
		return
	}
	if errors.Is(err, updater.ErrUpdaterUnavailable) {
		writeJSON(w, 503, map[string]string{"error": err.Error()})
		return
	}
	if err != nil {
		writeJSON(w, 502, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 202, map[string]string{"state": "queued", "version": request.Version, "message": "Update angefordert. Das Backup wird vor der Installation erstellt."})
}
