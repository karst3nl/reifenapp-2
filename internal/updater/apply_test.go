// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package updater

import (
	"archive/zip"
	"context"
	"encoding/json"
	"io"
	"os"
	"os/user"
	"path/filepath"
	"testing"

	"github.com/karst3nl/reifenapp-2/internal/database"
)

func TestRestoreDatabaseFromUpdateArchive(t *testing.T) {
	sourcePath := filepath.Join(t.TempDir(), "source.sqlite")
	source, err := database.Open(sourcePath)
	if err != nil {
		t.Fatal(err)
	}
	if err = source.Close(); err != nil {
		t.Fatal(err)
	}
	archivePath := filepath.Join(t.TempDir(), "backup.zip")
	archiveFile, err := os.Create(archivePath)
	if err != nil {
		t.Fatal(err)
	}
	archive := zip.NewWriter(archiveFile)
	entry, err := archive.Create("reifenapp-backup-fictional/datenbank.sqlite")
	if err != nil {
		t.Fatal(err)
	}
	sourceFile, err := os.Open(sourcePath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = io.Copy(entry, sourceFile); err != nil {
		t.Fatal(err)
	}
	sourceFile.Close()
	if err = archive.Close(); err != nil {
		t.Fatal(err)
	}
	if err = archiveFile.Close(); err != nil {
		t.Fatal(err)
	}

	serviceUser, err := user.Current()
	if err != nil {
		t.Fatal(err)
	}
	dataDir := t.TempDir()
	if err = os.Mkdir(filepath.Join(dataDir, "data"), 0700); err != nil {
		t.Fatal(err)
	}
	if err = restoreDatabase(archivePath, dataDir, serviceUser.Username); err != nil {
		t.Fatal(err)
	}
	restored, err := database.Open(filepath.Join(dataDir, "data", "reifenapp.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer restored.Close()
	var version int
	if err = restored.QueryRowContext(context.Background(), "SELECT MAX(version) FROM schema_migrations").Scan(&version); err != nil || version < 1 {
		t.Fatal("restored schema", version, err)
	}
}

func TestUpdateJournalConstrainsRecoveryPaths(t *testing.T) {
	root := t.TempDir()
	config := ApplyConfig{BackupDir: root}
	backupDir := filepath.Join(root, "update-fixture")
	if err := os.Mkdir(backupDir, 0700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"reifenapp-backup.zip", "reifenapp.previous"} {
		if err := os.WriteFile(filepath.Join(backupDir, name), []byte("fixture"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	journal := applyJournal{Version: "v1.2.3", Repository: DefaultRepository, BackupDir: backupDir}
	if err := writeJournal(config, journal); err != nil {
		t.Fatal(err)
	}
	loaded, err := readJournal(config)
	if err != nil || loaded.Version != journal.Version || loaded.BackupDir != journal.BackupDir {
		t.Fatal(loaded, err)
	}
	journal.BackupDir = filepath.Dir(root)
	data, _ := json.Marshal(journal)
	if err = os.WriteFile(journalPath(config), data, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = readJournal(config); err == nil {
		t.Fatal("journal path outside backup root accepted")
	}
}
