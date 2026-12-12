// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package updater

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/karst3nl/reifenapp-2/internal/database"
)

const (
	DefaultRepository = "karst3nl/reifenapp-2"
	DefaultUpdateDir  = "/var/lib/reifenapp/update"
	AssetName         = "reifenapp-linux-arm64"
	maxReleaseJSON    = 2 << 20
	maxBinarySize     = 100 << 20
)

var stableTag = regexp.MustCompile(`^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)

var (
	ErrReleaseUnavailable = errors.New("Kein gültiges stabiles ARM64-Release gefunden.")
	ErrUpdateNotNewer     = errors.New("Es ist keine neuere stabile Version verfügbar.")
	ErrReleaseChanged     = errors.New("Das ausgewählte Release ist nicht mehr aktuell. Bitte erneut prüfen.")
	ErrUpdateInProgress   = errors.New("Ein Softwareupdate ist bereits angefordert oder läuft.")
	ErrUpdaterUnavailable = errors.New("Der geschützte systemd-Updater ist nicht installiert.")
	ErrInvalidRepository  = errors.New("Ungültiges öffentliches GitHub-Repository.")
)

type ReleaseInfo struct {
	CurrentVersion  string `json:"current_version"`
	Repository      string `json:"repository"`
	LatestVersion   string `json:"latest_version"`
	Name            string `json:"name"`
	Notes           string `json:"notes"`
	PublishedAt     string `json:"published_at"`
	UpdateAvailable bool   `json:"update_available"`
	UpdaterReady    bool   `json:"updater_ready"`
	AssetSize       int64  `json:"asset_size"`
}

type UpdateStatus struct {
	State     string `json:"state"`
	Version   string `json:"version,omitempty"`
	Message   string `json:"message,omitempty"`
	Backup    string `json:"backup,omitempty"`
	UpdatedAt string `json:"updated_at,omitempty"`
}

type release struct {
	TagName     string         `json:"tag_name"`
	Name        string         `json:"name"`
	Body        string         `json:"body"`
	PublishedAt string         `json:"published_at"`
	Draft       bool           `json:"draft"`
	Prerelease  bool           `json:"prerelease"`
	Assets      []releaseAsset `json:"assets"`
}

type releaseAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
	Size               int64  `json:"size"`
	Digest             string `json:"digest"`
}

type Client struct {
	Repository string
	APIBase    string
	HTTP       *http.Client
}

func NewClient(repository string) *Client {
	return &Client{
		Repository: repository,
		APIBase:    "https://api.github.com",
		HTTP:       &http.Client{Timeout: 8 * time.Second},
	}
}

type Manager struct {
	CurrentVersion string
	Repository     string
	UpdateDir      string
	UpdateUnitPath string
	opMu           sync.Mutex
	mu             sync.RWMutex
	client         *Client
}

func NewManager(currentVersion, repository, updateDir string) *Manager {
	return &Manager{CurrentVersion: currentVersion, Repository: repository, UpdateDir: updateDir, UpdateUnitPath: "/etc/systemd/system/reifenapp-update.path", client: NewClient(repository)}
}

func (m *Manager) SetRepository(repository string) error {
	if !validRepository(repository) {
		return ErrInvalidRepository
	}
	m.mu.Lock()
	m.Repository = repository
	m.client = NewClient(repository)
	m.mu.Unlock()
	return nil
}

func (m *Manager) SaveRepository(ctx context.Context, db *sql.DB, settings database.SoftwareUpdateSettings) (database.SoftwareUpdateSettings, error) {
	m.opMu.Lock()
	defer m.opMu.Unlock()
	if m.InProgress() {
		return database.SoftwareUpdateSettings{}, ErrUpdateInProgress
	}
	saved, err := database.SaveSoftwareUpdateSettings(ctx, db, settings)
	if err != nil {
		return database.SoftwareUpdateSettings{}, err
	}
	if err = m.SetRepository(saved.Repository); err != nil {
		return database.SoftwareUpdateSettings{}, err
	}
	return saved, nil
}

func (m *Manager) currentClient() *Client {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.client != nil {
		return m.client
	}
	return NewClient(m.Repository)
}

func validRepository(repository string) bool {
	parts := strings.Split(repository, "/")
	if len(parts) != 2 {
		return false
	}
	for _, part := range parts {
		if part == "" {
			return false
		}
		for _, r := range part {
			if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("-_.", r)) {
				return false
			}
		}
	}
	return true
}

func (c *Client) latest(ctx context.Context) (release, releaseAsset, error) {
	return c.getRelease(ctx, "/releases/latest")
}

func (c *Client) tagged(ctx context.Context, tag string) (release, releaseAsset, error) {
	if !stableTag.MatchString(tag) {
		return release{}, releaseAsset{}, ErrReleaseUnavailable
	}
	return c.getRelease(ctx, "/releases/tags/"+url.PathEscape(tag))
}

func (c *Client) getRelease(ctx context.Context, endpoint string) (release, releaseAsset, error) {
	var zero release
	if !validRepository(c.Repository) {
		return zero, releaseAsset{}, ErrReleaseUnavailable
	}
	base, err := url.Parse(c.APIBase)
	if err != nil || base.Scheme != "https" || base.Host != "api.github.com" {
		return zero, releaseAsset{}, ErrReleaseUnavailable
	}
	parts := strings.Split(c.Repository, "/")
	base.Path = "/repos/" + url.PathEscape(parts[0]) + "/" + url.PathEscape(parts[1]) + endpoint
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base.String(), nil)
	if err != nil {
		return zero, releaseAsset{}, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("User-Agent", "Reifenapp-Update")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return zero, releaseAsset{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return zero, releaseAsset{}, fmt.Errorf("GitHub-Release konnte nicht gelesen werden (HTTP %d).", resp.StatusCode)
	}
	var result release
	if err = json.NewDecoder(io.LimitReader(resp.Body, maxReleaseJSON)).Decode(&result); err != nil {
		return zero, releaseAsset{}, ErrReleaseUnavailable
	}
	if result.Draft || result.Prerelease || !stableTag.MatchString(result.TagName) {
		return zero, releaseAsset{}, ErrReleaseUnavailable
	}
	for _, asset := range result.Assets {
		if asset.Name == AssetName {
			if err = validateAsset(asset, c.Repository, result.TagName); err != nil {
				return zero, releaseAsset{}, err
			}
			return result, asset, nil
		}
	}
	return zero, releaseAsset{}, ErrReleaseUnavailable
}

func validateAsset(asset releaseAsset, repository, tag string) error {
	if asset.Size < 1 || asset.Size > maxBinarySize {
		return ErrReleaseUnavailable
	}
	u, err := url.Parse(asset.BrowserDownloadURL)
	if err != nil || u.Scheme != "https" || u.Host != "github.com" {
		return ErrReleaseUnavailable
	}
	wantPath := "/" + repository + "/releases/download/" + tag + "/" + AssetName
	if u.Path != wantPath {
		return ErrReleaseUnavailable
	}
	if !strings.HasPrefix(asset.Digest, "sha256:") || len(strings.TrimPrefix(asset.Digest, "sha256:")) != sha256.Size*2 {
		return ErrReleaseUnavailable
	}
	if _, err = hex.DecodeString(strings.TrimPrefix(asset.Digest, "sha256:")); err != nil {
		return ErrReleaseUnavailable
	}
	return nil
}

func (m *Manager) Check(ctx context.Context) (ReleaseInfo, error) {
	client := m.currentClient()
	r, asset, err := client.latest(ctx)
	if err != nil {
		return ReleaseInfo{}, err
	}
	return ReleaseInfo{
		CurrentVersion:  m.CurrentVersion,
		Repository:      client.Repository,
		LatestVersion:   r.TagName,
		Name:            r.Name,
		Notes:           limitText(r.Body, 8000),
		PublishedAt:     r.PublishedAt,
		UpdateAvailable: isNewerVersion(r.TagName, m.CurrentVersion),
		UpdaterReady:    m.Ready(),
		AssetSize:       asset.Size,
	}, nil
}

func (m *Manager) InProgress() bool {
	if m.UpdateDir == "" {
		return false
	}
	if _, err := os.Stat(filepath.Join(m.UpdateDir, "request.json")); err == nil {
		return true
	}
	status, err := m.Status()
	if err != nil {
		// Treat unreadable update state as busy: changing the source while the
		// privileged helper may be running is less safe than temporarily blocking it.
		return true
	}
	switch status.State {
	case "queued", "checking", "downloading", "stopping", "backup", "migration", "installing", "restarting":
		return true
	default:
		return false
	}
}

func (m *Manager) Ready() bool {
	if m.UpdateDir == "" {
		return false
	}
	dir, err := os.Stat(m.UpdateDir)
	if err != nil || !dir.IsDir() {
		return false
	}
	unitPath := m.UpdateUnitPath
	if unitPath == "" {
		return false
	}
	_, err = os.Stat(unitPath)
	return err == nil
}

func (c *Client) Download(ctx context.Context, asset releaseAsset, destination string) error {
	if err := validateAsset(asset, c.Repository, assetTagFromURL(asset.BrowserDownloadURL)); err != nil {
		return err
	}
	httpClient := &http.Client{Timeout: 10 * time.Minute}
	if c.HTTP != nil {
		*httpClient = *c.HTTP
		if httpClient.Timeout < 10*time.Minute {
			httpClient.Timeout = 10 * time.Minute
		}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, asset.BrowserDownloadURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "Reifenapp-Update")
	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Release-Datei konnte nicht geladen werden (HTTP %d).", resp.StatusCode)
	}
	file, err := os.OpenFile(destination, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	hash := sha256.New()
	n, copyErr := io.Copy(io.MultiWriter(file, hash), io.LimitReader(resp.Body, maxBinarySize+1))
	if copyErr == nil && (n != asset.Size || n > maxBinarySize) {
		copyErr = ErrReleaseUnavailable
	}
	if copyErr == nil && "sha256:"+hex.EncodeToString(hash.Sum(nil)) != asset.Digest {
		copyErr = errors.New("SHA-256-Prüfung der Release-Datei fehlgeschlagen.")
	}
	if copyErr == nil {
		copyErr = file.Sync()
	}
	closeErr := file.Close()
	if copyErr == nil {
		copyErr = closeErr
	}
	if copyErr != nil {
		_ = os.Remove(destination)
		return copyErr
	}
	return os.Chmod(destination, 0755)
}

func assetTagFromURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) < 6 {
		return ""
	}
	return parts[len(parts)-2]
}

func isNewerVersion(latest, current string) bool {
	if !stableTag.MatchString(latest) {
		return false
	}
	if !stableTag.MatchString(current) {
		return current != latest
	}
	latestParts, currentParts := strings.Split(strings.TrimPrefix(latest, "v"), "."), strings.Split(strings.TrimPrefix(current, "v"), ".")
	for i := range latestParts {
		a, _ := strconv.Atoi(latestParts[i])
		b, _ := strconv.Atoi(currentParts[i])
		if a != b {
			return a > b
		}
	}
	return false
}

func limitText(s string, max int) string {
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	runes := []rune(s)
	return string(runes[:max]) + "\n…"
}
