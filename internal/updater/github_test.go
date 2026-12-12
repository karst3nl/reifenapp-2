// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package updater

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/karst3nl/reifenapp-2/internal/database"
)

func TestLatestReleaseCheckUsesStableARM64Asset(t *testing.T) {
	releaseJSON, _ := json.Marshal(release{
		TagName:     "v1.2.3",
		Name:        "Stable release",
		Body:        "Pi 3 fixes",
		PublishedAt: "2026-12-01T10:00:00Z",
		Assets:      []releaseAsset{{Name: AssetName, Size: 128, Digest: "sha256:" + strings.Repeat("a", 64), BrowserDownloadURL: "https://github.com/example/tires/releases/download/v1.2.3/" + AssetName}},
	})
	client := NewClient("example/tires")
	client.HTTP = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host != "api.github.com" || r.URL.Path != "/repos/example/tires/releases/latest" {
			t.Errorf("unexpected URL %s", r.URL)
		}
		return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(string(releaseJSON))), Request: r}, nil
	})}
	manager := NewManager("v1.2.2", "example/tires", t.TempDir())
	manager.client = client
	info, err := manager.Check(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if info.CurrentVersion != "v1.2.2" || info.Repository != "example/tires" || info.LatestVersion != "v1.2.3" || !info.UpdateAvailable || info.AssetSize != 128 || info.Notes != "Pi 3 fixes" {
		t.Fatalf("unexpected release info: %+v", info)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestManagerRequestIsAtomicAndRejectsDuplicateOrOldVersion(t *testing.T) {
	directory := t.TempDir()
	manager := NewManager("v1.2.2", DefaultRepository, directory)
	manager.UpdateUnitPath = filepath.Join(directory, "reifenapp-update.path")
	if err := os.WriteFile(manager.UpdateUnitPath, []byte("test"), 0600); err != nil {
		t.Fatal(err)
	}
	latestJSON, _ := json.Marshal(release{
		TagName: "v1.2.3",
		Assets: []releaseAsset{{
			Name: AssetName, Size: 128, Digest: "sha256:" + strings.Repeat("a", 64),
			BrowserDownloadURL: "https://github.com/" + DefaultRepository + "/releases/download/v1.2.3/" + AssetName,
		}},
	})
	manager.client = &Client{
		Repository: DefaultRepository,
		APIBase:    "https://api.github.com",
		HTTP: &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(string(latestJSON))), Request: r}, nil
		})},
	}
	if err := manager.Request(context.Background(), "v1.2.3"); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(directory, "request.json"))
	if err != nil || !strings.Contains(string(data), `"version":"v1.2.3"`) {
		t.Fatal(string(data), err)
	}
	if err = manager.Request(context.Background(), "v1.2.3"); !errors.Is(err, ErrUpdateInProgress) {
		t.Fatal("duplicate request accepted:", err)
	}
	if err = os.Remove(filepath.Join(directory, "request.json")); err != nil {
		t.Fatal(err)
	}
	if err = manager.Request(context.Background(), "v1.2.1"); !errors.Is(err, ErrReleaseChanged) {
		t.Fatal("older release accepted:", err)
	}
}

func TestManagerStatusAndStableTagValidation(t *testing.T) {
	updateDir := t.TempDir()
	manager := NewManager("v1.0.0", DefaultRepository, updateDir)
	status, err := manager.Status()
	if err != nil || status.State != "idle" {
		t.Fatal(status, err)
	}
	if err = os.WriteFile(filepath.Join(updateDir, "status.json"), []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if !manager.InProgress() {
		t.Fatal("unreadable update status did not fail closed")
	}
	for _, tag := range []string{"main", "v1.2.3-rc.1", "v01.2.3"} {
		if stableTag.MatchString(tag) {
			t.Fatal("unstable tag accepted:", tag)
		}
	}
	if !isNewerVersion("v1.10.0", "v1.9.9") || isNewerVersion("v1.2.3", "v1.2.3") {
		t.Fatal("semantic version comparison is incorrect")
	}
}

func TestSaveRepositoryRevisionAndRejectsActiveUpdate(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "updates.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	manager := NewManager("v1.0.0", DefaultRepository, t.TempDir())
	settings, err := database.ReadSoftwareUpdateSettings(context.Background(), db)
	if err != nil {
		t.Fatal(err)
	}
	settings.Repository = "https://github.com/example/workshop.git"
	saved, err := manager.SaveRepository(context.Background(), db, settings)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Repository != "example/workshop" || saved.Revision != settings.Revision+1 || manager.currentClient().Repository != saved.Repository {
		t.Fatalf("repository setting was not applied: saved=%+v manager=%q", saved, manager.currentClient().Repository)
	}
	if _, err = manager.SaveRepository(context.Background(), db, settings); !errors.Is(err, database.ErrUpdateRepositoryRevision) {
		t.Fatalf("stale repository revision accepted: %v", err)
	}

	if err = os.WriteFile(filepath.Join(manager.UpdateDir, "request.json"), []byte(`{"version":"v1.2.3","repository":"example/workshop"}`), 0600); err != nil {
		t.Fatal(err)
	}
	saved.Repository = "other/workshop"
	if _, err = manager.SaveRepository(context.Background(), db, saved); !errors.Is(err, ErrUpdateInProgress) {
		t.Fatalf("repository changed during update: %v", err)
	}
	unchanged, err := database.ReadSoftwareUpdateSettings(context.Background(), db)
	if err != nil || unchanged.Repository != "example/workshop" || unchanged.Revision != saved.Revision {
		t.Fatalf("repository changed while update was queued: %+v, %v", unchanged, err)
	}
}

func TestDownloadVerifiesReleaseDigestBeforeKeepingFile(t *testing.T) {
	payload := []byte("fictitious ARM64 release payload")
	sum := sha256.Sum256(payload)
	client := NewClient("example/tires")
	client.HTTP = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host != "github.com" {
			t.Errorf("unexpected download host %s", r.URL.Host)
		}
		return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(string(payload))), Request: r}, nil
	})}
	asset := releaseAsset{
		Name: AssetName, Size: int64(len(payload)),
		Digest:             "sha256:" + hex.EncodeToString(sum[:]),
		BrowserDownloadURL: "https://github.com/example/tires/releases/download/v1.2.3/" + AssetName,
	}
	destination := filepath.Join(t.TempDir(), AssetName)
	if err := client.Download(context.Background(), asset, destination); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(destination)
	if err != nil || string(got) != string(payload) {
		t.Fatal(string(got), err)
	}
	asset.Digest = "sha256:" + strings.Repeat("0", sha256.Size*2)
	badPath := filepath.Join(t.TempDir(), AssetName)
	if err = client.Download(context.Background(), asset, badPath); err == nil {
		t.Fatal("wrong checksum accepted")
	}
	if _, err = os.Stat(badPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("invalid binary left in staging path:", err)
	}
}
