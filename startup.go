// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/term"
)

const (
	dataDirEnvironment = "REIFENAPP_DATA_DIR"
	dataDirMarkerName  = ".reifenapp-data-directory"
	dataDirMarker      = "reifenapp-data-v1\n"
)

type startupConfig struct {
	DataDir string `json:"data_dir"`
}

// prepareDataDir returns an empty string for the historical working-directory
// layout. An interactive first start asks once and remembers the selection.
func prepareDataDir(requested string, setup, interactive bool, input io.Reader, output io.Writer) (string, error) {
	if requested != "" {
		if setup {
			return "", errors.New("--setup und --data-dir nicht gemeinsam verwenden")
		}
		return createDataDir(requested)
	}
	configPath, err := startupConfigPath()
	if err != nil {
		return "", err
	}
	if !setup {
		configured, found, err := loadStartupConfig(configPath)
		if err != nil {
			return "", err
		}
		if found {
			info, err := os.Stat(configured)
			if err != nil {
				return "", fmt.Errorf("gespeichertes Datenverzeichnis ist nicht verfügbar: %s; Datenträger prüfen oder mit --setup neu auswählen: %w", configured, err)
			}
			if !info.IsDir() {
				return "", fmt.Errorf("gespeichertes Datenverzeichnis ist kein Ordner: %s", configured)
			}
			if err = verifyDataDirMarker(configured); err != nil {
				return "", fmt.Errorf("gespeichertes Datenverzeichnis ist nicht vollständig verfügbar (SSD/Mount prüfen): %w", err)
			}
			return configured, nil
		}
	}
	if !interactive {
		if setup {
			return "", errors.New("--setup benötigt ein interaktives Terminal; alternativ --data-dir PFAD verwenden")
		}
		return "", nil
	}
	selected, err := askDataDir(input, output)
	if err != nil {
		return "", err
	}
	if err = saveStartupConfig(configPath, selected); err != nil {
		return "", fmt.Errorf("Datenverzeichnis konnte nicht gespeichert werden: %w", err)
	}
	fmt.Fprintf(output, "Datenverzeichnis gespeichert. Später mit --setup ändern.\n\n")
	return selected, nil
}

func askDataDir(input io.Reader, output io.Writer) (string, error) {
	defaultDir, err := defaultDataDir()
	if err != nil {
		return "", err
	}
	fmt.Fprintln(output, "Reifenapp – Ersteinrichtung")
	fmt.Fprintln(output, "Wähle einen Ordner für Datenbank, lokale Einstellungen und Update-Dateien.")
	fmt.Fprintln(output, "Für eine externe SSD z. B. /mnt/reifenapp-ssd/reifenapp eingeben.")
	fmt.Fprintf(output, "Datenverzeichnis [%s]: ", defaultDir)
	scanner := bufio.NewScanner(input)
	if !scanner.Scan() {
		if err = scanner.Err(); err != nil {
			return "", fmt.Errorf("Datenverzeichnis konnte nicht gelesen werden: %w", err)
		}
		return "", errors.New("Einrichtung abgebrochen: kein Datenverzeichnis eingegeben")
	}
	selected := strings.TrimSpace(scanner.Text())
	if selected == "" {
		selected = defaultDir
	}
	return createDataDir(selected)
}

func defaultDataDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("Heimatverzeichnis für die Ersteinrichtung konnte nicht ermittelt werden: %w", err)
	}
	return filepath.Join(home, "reifenapp-data"), nil
}

func createDataDir(path string) (string, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return "", errors.New("Datenverzeichnis darf nicht leer sein")
	}
	if path == "~" || strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		if path == "~" {
			path = home
		} else {
			path = filepath.Join(home, strings.TrimPrefix(path, "~/"))
		}
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("Datenverzeichnis ist ungültig: %w", err)
	}
	absolute = filepath.Clean(absolute)
	if info, statErr := os.Stat(absolute); statErr == nil && !info.IsDir() {
		return "", fmt.Errorf("Datenverzeichnis ist eine Datei: %s", absolute)
	} else if statErr != nil && !errors.Is(statErr, os.ErrNotExist) {
		return "", statErr
	}
	for _, directory := range []struct {
		path string
		mode os.FileMode
	}{
		{absolute, 0700},
		{filepath.Join(absolute, "data"), 0700},
		{filepath.Join(absolute, "local"), 0700},
		{filepath.Join(absolute, "update"), 0750},
	} {
		if err = os.MkdirAll(directory.path, directory.mode); err != nil {
			return "", fmt.Errorf("Datenverzeichnis konnte nicht angelegt werden: %w", err)
		}
	}
	if err = ensureDataDirMarker(absolute); err != nil {
		return "", fmt.Errorf("Datenverzeichnis konnte nicht gekennzeichnet werden: %w", err)
	}
	return absolute, nil
}

func ensureDataDirMarker(directory string) error {
	path := filepath.Join(directory, dataDirMarkerName)
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if errors.Is(err, os.ErrExist) {
		return verifyDataDirMarker(directory)
	}
	if err != nil {
		return err
	}
	_, writeErr := io.WriteString(file, dataDirMarker)
	if writeErr == nil {
		writeErr = file.Sync()
	}
	closeErr := file.Close()
	if writeErr == nil {
		writeErr = closeErr
	}
	if writeErr != nil {
		_ = os.Remove(path)
		return writeErr
	}
	return nil
}

func verifyDataDirMarker(directory string) error {
	data, err := os.ReadFile(filepath.Join(directory, dataDirMarkerName))
	if err != nil {
		return err
	}
	if string(data) != dataDirMarker {
		return errors.New("Kennzeichnung des Datenverzeichnisses ist ungültig")
	}
	return nil
}

func startupConfigPath() (string, error) {
	directory, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("Konfigurationsverzeichnis konnte nicht ermittelt werden: %w", err)
	}
	return filepath.Join(directory, "reifenapp", "config.json"), nil
}

func loadStartupConfig(path string) (string, bool, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("Startkonfiguration konnte nicht gelesen werden: %w", err)
	}
	var config startupConfig
	if err = json.Unmarshal(data, &config); err != nil || config.DataDir == "" || !filepath.IsAbs(config.DataDir) {
		return "", false, errors.New("Startkonfiguration ist ungültig; mit --setup neu einrichten")
	}
	return filepath.Clean(config.DataDir), true, nil
}

func saveStartupConfig(path, dataDir string) error {
	if !filepath.IsAbs(dataDir) {
		return errors.New("Datenverzeichnis muss absolut sein")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(startupConfig{DataDir: dataDir}, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	file, err := os.CreateTemp(filepath.Dir(path), ".config-")
	if err != nil {
		return err
	}
	temporary := file.Name()
	defer os.Remove(temporary)
	if err = file.Chmod(0600); err == nil {
		_, err = file.Write(data)
	}
	if err == nil {
		err = file.Sync()
	}
	closeErr := file.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(temporary, path)
}

func interactiveStdin() bool {
	return term.IsTerminal(int(os.Stdin.Fd()))
}
