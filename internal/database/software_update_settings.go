// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"database/sql"
	"errors"
	"net/url"
	"regexp"
	"strings"
)

type SoftwareUpdateSettings struct {
	Revision   int    `json:"revision"`
	Repository string `json:"repository"`
}

var (
	ErrInvalidUpdateRepository  = errors.New("Bitte ein gültiges öffentliches GitHub-Repository im Format owner/repository angeben.")
	ErrUpdateRepositoryRevision = errors.New("Das GitHub-Repository wurde inzwischen geändert. Bitte neu laden.")
	repositoryPart              = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,99}$`)
)

func NormalizeGitHubRepository(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", ErrInvalidUpdateRepository
	}
	if strings.Contains(value, "://") {
		u, err := url.Parse(value)
		if err != nil || u.Scheme != "https" || u.Host != "github.com" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
			return "", ErrInvalidUpdateRepository
		}
		value = strings.Trim(u.Path, "/")
	}
	value = strings.TrimSuffix(value, ".git")
	parts := strings.Split(value, "/")
	if len(parts) != 2 || parts[0] == "." || parts[0] == ".." || parts[1] == "." || parts[1] == ".." ||
		!repositoryPart.MatchString(parts[0]) || !repositoryPart.MatchString(parts[1]) {
		return "", ErrInvalidUpdateRepository
	}
	return parts[0] + "/" + parts[1], nil
}

func ReadSoftwareUpdateSettings(ctx context.Context, db *sql.DB) (SoftwareUpdateSettings, error) {
	var settings SoftwareUpdateSettings
	err := db.QueryRowContext(ctx, "SELECT revision,repository FROM software_update_settings WHERE id=1").Scan(&settings.Revision, &settings.Repository)
	return settings, err
}

func SaveSoftwareUpdateSettings(ctx context.Context, db *sql.DB, settings SoftwareUpdateSettings) (SoftwareUpdateSettings, error) {
	repository, err := NormalizeGitHubRepository(settings.Repository)
	if err != nil {
		return SoftwareUpdateSettings{}, err
	}
	result, err := db.ExecContext(ctx, "UPDATE software_update_settings SET repository=?,revision=revision+1 WHERE id=1 AND revision=?", repository, settings.Revision)
	if err != nil {
		return SoftwareUpdateSettings{}, err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return SoftwareUpdateSettings{}, err
	}
	if rows != 1 {
		return SoftwareUpdateSettings{}, ErrUpdateRepositoryRevision
	}
	settings.Revision++
	settings.Repository = repository
	return settings, nil
}
