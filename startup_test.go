// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func startupTestEnvironment(t *testing.T) (home, configPath string) {
	t.Helper()
	root := t.TempDir()
	home = filepath.Join(root, "home")
	if err := os.Mkdir(home, 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(root, "config"))
	path, err := startupConfigPath()
	if err != nil {
		t.Fatal(err)
	}
	return home, path
}

func TestPrepareDataDirInteractiveFirstStartSavesAndReusesSelection(t *testing.T) {
	_, configPath := startupTestEnvironment(t)
	selected := filepath.Join(t.TempDir(), "ssd", "reifenapp")
	var output bytes.Buffer
	got, err := prepareDataDir("", false, true, strings.NewReader(selected+"\n"), &output)
	if err != nil {
		t.Fatal(err)
	}
	if got != selected {
		t.Fatalf("selected directory=%q, want %q", got, selected)
	}
	for _, name := range []string{"data", "local", "update"} {
		if info, err := os.Stat(filepath.Join(selected, name)); err != nil || !info.IsDir() {
			t.Fatalf("missing %s directory: %v", name, err)
		}
	}
	info, err := os.Stat(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("config permissions=%v", info.Mode().Perm())
	}

	// A later non-interactive start reuses the selection without reading stdin.
	got, err = prepareDataDir("", false, false, nil, nil)
	if err != nil || got != selected {
		t.Fatalf("remembered directory=%q err=%v", got, err)
	}
}

func TestPrepareDataDirAcceptsDefaultAndSetupCanChangeIt(t *testing.T) {
	home, configPath := startupTestEnvironment(t)
	got, err := prepareDataDir("", false, true, strings.NewReader("\n"), &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(home, "reifenapp-data")
	if got != want {
		t.Fatalf("default directory=%q, want %q", got, want)
	}
	replacement := filepath.Join(t.TempDir(), "new-location")
	got, err = prepareDataDir("", true, true, strings.NewReader(replacement+"\n"), &bytes.Buffer{})
	if err != nil || got != replacement {
		t.Fatalf("replacement directory=%q err=%v", got, err)
	}
	configured, found, err := loadStartupConfig(configPath)
	if err != nil || !found || configured != replacement {
		t.Fatalf("saved replacement=%q found=%t err=%v", configured, found, err)
	}
}

func TestPrepareDataDirNonInteractiveDefaultDoesNotCreateConfig(t *testing.T) {
	_, configPath := startupTestEnvironment(t)
	got, err := prepareDataDir("", false, false, nil, nil)
	if err != nil || got != "" {
		t.Fatalf("default directory=%q err=%v", got, err)
	}
	if _, err = os.Stat(configPath); !os.IsNotExist(err) {
		t.Fatalf("unexpected config file: %v", err)
	}
}

func TestPrepareDataDirExplicitSelectionDoesNotOverwriteRememberedChoice(t *testing.T) {
	_, configPath := startupTestEnvironment(t)
	remembered := filepath.Join(t.TempDir(), "remembered")
	if err := saveStartupConfig(configPath, remembered); err != nil {
		t.Fatal(err)
	}
	requested := filepath.Join(t.TempDir(), "requested")
	got, err := prepareDataDir(requested, false, false, nil, nil)
	if err != nil || got != requested {
		t.Fatalf("requested directory=%q err=%v", got, err)
	}
	configured, found, err := loadStartupConfig(configPath)
	if err != nil || !found || configured != remembered {
		t.Fatalf("remembered directory changed=%q found=%t err=%v", configured, found, err)
	}
}

func TestPrepareDataDirMissingRememberedDirectoryFailsInsteadOfRecreatingIt(t *testing.T) {
	_, configPath := startupTestEnvironment(t)
	selected := filepath.Join(t.TempDir(), "removed-ssd-directory")
	if err := saveStartupConfig(configPath, selected); err != nil {
		t.Fatal(err)
	}
	if _, err := prepareDataDir("", false, false, nil, nil); err == nil {
		t.Fatal("missing saved data directory was accepted")
	}
	if _, err := os.Stat(selected); !os.IsNotExist(err) {
		t.Fatalf("missing directory was silently recreated: %v", err)
	}
}

func TestPrepareDataDirExistingDirectoryWithoutMarkerFails(t *testing.T) {
	_, configPath := startupTestEnvironment(t)
	selected := t.TempDir()
	if err := saveStartupConfig(configPath, selected); err != nil {
		t.Fatal(err)
	}
	if _, err := prepareDataDir("", false, false, nil, nil); err == nil {
		t.Fatal("directory without its data marker was accepted")
	}
	if _, err := os.Stat(filepath.Join(selected, "data", "reifenapp.sqlite")); !os.IsNotExist(err) {
		t.Fatalf("database was created despite missing marker: %v", err)
	}
}

func TestPrepareDataDirRejectsSetupWithoutTerminal(t *testing.T) {
	startupTestEnvironment(t)
	if _, err := prepareDataDir("", true, false, nil, nil); err == nil {
		t.Fatal("non-interactive setup was accepted")
	}
}

func TestInteractiveStdinRejectsDeviceNull(t *testing.T) {
	original := os.Stdin
	null, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer null.Close()
	os.Stdin = null
	defer func() { os.Stdin = original }()
	if interactiveStdin() {
		t.Fatal(os.DevNull + " must not trigger interactive setup")
	}
}

func TestCreateDataDirExpandsHomeAndRejectsFiles(t *testing.T) {
	home, _ := startupTestEnvironment(t)
	got, err := createDataDir("~/chosen-data")
	if err != nil || got != filepath.Join(home, "chosen-data") {
		t.Fatalf("expanded directory=%q err=%v", got, err)
	}
	file := filepath.Join(t.TempDir(), "not-a-directory")
	if err = os.WriteFile(file, []byte("test"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = createDataDir(file); err == nil {
		t.Fatal("regular file accepted as data directory")
	}
}
