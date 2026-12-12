// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package updater

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

type request struct {
	Version    string `json:"version"`
	Repository string `json:"repository"`
}

func (m *Manager) Request(ctx context.Context, requestedVersion string) error {
	m.opMu.Lock()
	defer m.opMu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	if !stableTag.MatchString(requestedVersion) {
		return ErrReleaseChanged
	}
	if m.UpdateDir == "" {
		return ErrUpdaterUnavailable
	}
	if !m.Ready() {
		return ErrUpdaterUnavailable
	}
	status, err := m.Status()
	if err != nil {
		return err
	}
	switch status.State {
	case "queued", "checking", "downloading", "stopping", "backup", "migration", "installing", "restarting":
		return ErrUpdateInProgress
	}
	requestPath := filepath.Join(m.UpdateDir, "request.json")
	if _, statErr := os.Stat(requestPath); statErr == nil {
		return ErrUpdateInProgress
	} else if !errors.Is(statErr, os.ErrNotExist) {
		return statErr
	}
	info, err := m.Check(ctx)
	if err != nil {
		return err
	}
	if info.LatestVersion != requestedVersion {
		return ErrReleaseChanged
	}
	if !info.UpdateAvailable {
		return ErrUpdateNotNewer
	}
	data, err := json.Marshal(request{Version: requestedVersion, Repository: info.Repository})
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(m.UpdateDir, ".request-")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if err = tmp.Chmod(0600); err == nil {
		_, err = tmp.Write(data)
	}
	if err == nil {
		err = tmp.Sync()
	}
	closeErr := tmp.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	// Link publishes the complete request atomically and refuses to replace a
	// concurrent request already waiting for the privileged systemd helper.
	if err = os.Link(tmpName, requestPath); errors.Is(err, os.ErrExist) {
		return ErrUpdateInProgress
	}
	return err
}

func (m *Manager) Status() (UpdateStatus, error) {
	if m.UpdateDir == "" {
		return UpdateStatus{State: "unavailable"}, nil
	}
	data, err := os.ReadFile(filepath.Join(m.UpdateDir, "status.json"))
	if errors.Is(err, os.ErrNotExist) {
		return UpdateStatus{State: "idle"}, nil
	}
	if err != nil {
		return UpdateStatus{}, err
	}
	var status UpdateStatus
	if err = json.Unmarshal(data, &status); err != nil {
		return UpdateStatus{}, err
	}
	return status, nil
}

func writeStatus(directory string, status UpdateStatus) error {
	status.UpdatedAt = time.Now().UTC().Format(time.RFC3339Nano)
	data, err := json.Marshal(status)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(directory, 0750); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(directory, ".status-")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)
	if _, err = tmp.Write(data); err == nil {
		err = tmp.Sync()
	}
	closeErr := tmp.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if info, statErr := os.Stat(directory); statErr == nil {
		if stat, ok := info.Sys().(*syscall.Stat_t); ok {
			_ = os.Chown(tmpPath, 0, int(stat.Gid))
		}
	}
	if err = os.Chmod(tmpPath, 0640); err != nil {
		return err
	}
	return os.Rename(tmpPath, filepath.Join(directory, "status.json"))
}
