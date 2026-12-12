// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package updater

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAskInstallDataDirDefaultAndCustom(t *testing.T) {
	var output bytes.Buffer
	got, err := askInstallDataDir(strings.NewReader("\n"), &output, defaultInstallDataDir)
	if err != nil || got != defaultInstallDataDir {
		t.Fatalf("default=%q err=%v", got, err)
	}
	custom := "/mnt/other-ssd/reifenapp"
	got, err = askInstallDataDir(strings.NewReader(custom+"\n"), &output, defaultInstallDataDir)
	if err != nil || got != custom {
		t.Fatalf("custom=%q err=%v", got, err)
	}
	if _, err = askInstallDataDir(strings.NewReader(""), &output, defaultInstallDataDir); err == nil {
		t.Fatal("missing input accepted")
	}
}

func TestParseMountInfo(t *testing.T) {
	mount, err := parseMountInfo("/mnt/reifenapp-ssd /dev/sda1 ext4\n")
	if err != nil || mount.Target != "/mnt/reifenapp-ssd" || mount.Source != "/dev/sda1" || mount.FileSystem != "ext4" {
		t.Fatalf("mount=%+v err=%v", mount, err)
	}
	if _, err = parseMountInfo("invalid"); err == nil {
		t.Fatal("invalid findmnt output accepted")
	}
}

func TestValidateExternalMount(t *testing.T) {
	valid := mountInfo{Target: "/mnt/reifenapp-ssd", Source: "/dev/sda1", FileSystem: "ext4"}
	if err := validateExternalMount(valid); err != nil {
		t.Fatal(err)
	}
	for _, invalid := range []mountInfo{
		{Target: "/", Source: "/dev/mmcblk0p2", FileSystem: "ext4"},
		{Target: "/mnt/reifenapp-ssd", Source: "/dev/mmcblk0p1", FileSystem: "ext4"},
		{Target: "/mnt/reifenapp-ssd", Source: "tmpfs", FileSystem: "tmpfs"},
		{Target: "/mnt/reifenapp-ssd", Source: "/dev/sda1", FileSystem: "vfat"},
		{Target: "/var", Source: "/dev/sda3", FileSystem: "ext4"},
		{Target: "/mnt/reifenapp-ssd", Source: "/dev/sda1[/@data]", FileSystem: "btrfs"},
	} {
		if err := validateExternalMount(invalid); err == nil {
			t.Fatalf("invalid mount accepted: %+v", invalid)
		}
	}
}

func TestPathWithin(t *testing.T) {
	if !pathWithin("/mnt/ssd", "/mnt/ssd/reifenapp/data") || !pathWithin("/mnt/ssd", "/mnt/ssd") {
		t.Fatal("valid child rejected")
	}
	if pathWithin("/mnt/ssd", "/mnt/other/reifenapp") || pathWithin("/mnt/ssd", "/mnt/ssd-other") {
		t.Fatal("outside path accepted")
	}
}

func TestBackupDirForDataDirNeverEqualsDataDir(t *testing.T) {
	for _, dataDir := range []string{"/mnt/ssd/reifenapp", "/mnt/ssd/reifenapp-backups", "/mnt/ssd/custom"} {
		if backupDirForDataDir(dataDir) == dataDir {
			t.Fatal("data and backup directory are identical:", dataDir)
		}
	}
	if got := backupDirForDataDir(defaultInstallDataDir); got != "/mnt/reifenapp-ssd/reifenapp-backups" {
		t.Fatal("unexpected default backup directory:", got)
	}
}

func TestUpsertFstabEntriesIsStableAndPreservesOtherMountsOfSameDevice(t *testing.T) {
	content := "# local comment\nUUID=root / ext4 defaults 0 1\nUUID=ssd-uuid /srv/archive ext4 defaults 0 2\n/old/data /var/lib/reifenapp none bind 0 0\n"
	storage := installStorage{DataDir: "/mnt/reifenapp-ssd/reifenapp", BackupDir: "/mnt/reifenapp-ssd/reifenapp-backups", MountPoint: "/mnt/reifenapp-ssd", UUID: "ssd-uuid", FileSystem: "ext4"}
	entries := []fstabEntry{
		{Spec: "UUID=" + storage.UUID, MountPoint: storage.MountPoint, FileSystem: storage.FileSystem, Options: "defaults,nofail", Pass: 2},
		{Spec: storage.DataDir, MountPoint: stateDir, FileSystem: "none", Options: "bind,nofail"},
		{Spec: storage.BackupDir, MountPoint: backupDir, FileSystem: "none", Options: "bind,nofail"},
	}
	updated := upsertFstabEntries(content, entries)
	if !strings.Contains(updated, "UUID=root / ext4 defaults 0 1") || !strings.Contains(updated, "# local comment") {
		t.Fatal("unrelated fstab entry changed", updated)
	}
	if !strings.Contains(updated, "UUID=ssd-uuid /srv/archive ext4 defaults 0 2") {
		t.Fatal("second mount of the same device was removed", updated)
	}
	if strings.Contains(updated, "/old/data") {
		t.Fatal("old managed bind entry retained", updated)
	}
	for _, wanted := range []string{"UUID=ssd-uuid /mnt/reifenapp-ssd", "/mnt/reifenapp-ssd/reifenapp /var/lib/reifenapp", "/mnt/reifenapp-ssd/reifenapp-backups /var/backups/reifenapp"} {
		if strings.Count(updated, wanted) != 1 {
			t.Fatalf("entry %q missing or duplicated:\n%s", wanted, updated)
		}
	}
	if again := upsertFstabEntries(updated, entries); again != updated {
		t.Fatal("fstab update is not stable", again)
	}
}

func TestPhysicalMountConfiguredPreservesExistingEntryAndRejectsWrongDevice(t *testing.T) {
	storage := installStorage{MountPoint: "/mnt/reifenapp-ssd", Source: "/dev/sda1", UUID: "ssd-uuid"}
	configured := "UUID=ssd-uuid /mnt/reifenapp-ssd ext4 noatime,nofail 0 2\n"
	found, err := physicalMountConfigured(configured, storage)
	if err != nil || !found {
		t.Fatalf("existing mount not recognized: found=%t err=%v", found, err)
	}
	if _, err = physicalMountConfigured("UUID=other /mnt/reifenapp-ssd ext4 defaults 0 2\n", storage); err == nil {
		t.Fatal("conflicting device entry accepted")
	}
	found, err = physicalMountConfigured("UUID=ssd-uuid /srv/archive ext4 defaults 0 2\n", storage)
	if err != nil || found {
		t.Fatalf("other mountpoint misclassified: found=%t err=%v", found, err)
	}
}

func TestCopyStateIfDestinationEmptyPreservesExistingDestination(t *testing.T) {
	source := t.TempDir()
	if err := os.WriteFile(filepath.Join(source, "source.txt"), []byte("source"), 0600); err != nil {
		t.Fatal(err)
	}
	destination := t.TempDir()
	if err := copyStateIfDestinationEmpty(source, destination); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(filepath.Join(destination, "source.txt")); err != nil || string(data) != "source" {
		t.Fatalf("copied data=%q err=%v", data, err)
	}
	if err := os.WriteFile(filepath.Join(source, "new.txt"), []byte("new"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := copyStateIfDestinationEmpty(source, destination); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(destination, "new.txt")); !os.IsNotExist(err) {
		t.Fatal("non-empty destination was changed", err)
	}
}

func TestCopyStateFailureDoesNotActivatePartialData(t *testing.T) {
	root := t.TempDir()
	sourceFile := filepath.Join(root, "not-a-directory")
	if err := os.WriteFile(sourceFile, []byte("invalid source"), 0600); err != nil {
		t.Fatal(err)
	}
	destination := filepath.Join(root, "destination")
	if err := os.Mkdir(destination, 0700); err != nil {
		t.Fatal(err)
	}
	if err := copyStateIfDestinationEmpty(sourceFile, destination); err == nil {
		t.Fatal("invalid copy source accepted")
	}
	entries, err := os.ReadDir(destination)
	if err != nil || len(entries) != 0 {
		t.Fatalf("partial destination activated: entries=%v err=%v", entries, err)
	}
	matches, err := filepath.Glob(filepath.Join(root, ".reifenapp-copy-*"))
	if err != nil || len(matches) != 0 {
		t.Fatalf("staging directory retained: %v err=%v", matches, err)
	}
}

func TestSameDirectory(t *testing.T) {
	directory := t.TempDir()
	if !sameDirectory(directory, directory) {
		t.Fatal("identical directory not detected")
	}
	if sameDirectory(directory, t.TempDir()) {
		t.Fatal("different directories considered equal")
	}
}

func TestReifenappProcessDetectionIncludesDirectAndDeletedBinaries(t *testing.T) {
	for _, path := range []string{"/home/user/reifenapp", "/opt/reifenapp/bin/reifenapp (deleted)", "/tmp/go-build/exe/reifenapp", "/home/user/reifenapp-linux-arm64"} {
		if !isReifenappExecutable(path) {
			t.Fatal("running app binary not detected:", path)
		}
	}
	if isReifenappExecutable("/usr/bin/other-server") {
		t.Fatal("unrelated process detected as Reifenapp")
	}
}

func TestInstalledAddressAndHealthURL(t *testing.T) {
	if got := parseEnvironmentAddress("# test\n REIFENAPP_ADDR = \"0.0.0.0:8090\"\n"); got != "0.0.0.0:8090" {
		t.Fatal("quoted address not parsed:", got)
	}
	if got := parseEnvironmentAddress("REIFENAPP_ADDR='127.0.0.1:8081'\n"); got != "127.0.0.1:8081" {
		t.Fatal("single-quoted address not parsed:", got)
	}
	for address, expected := range map[string]string{
		"0.0.0.0:8080":      "http://127.0.0.1:8080/api/health",
		"192.168.1.50:8080": "http://192.168.1.50:8080/api/health",
		"[::1]:8080":        "http://[::1]:8080/api/health",
		"[::]:8080":         "http://127.0.0.1:8080/api/health",
	} {
		if got := updateHealthURL(address); got != expected {
			t.Fatalf("health URL for %s=%q, want %q", address, got, expected)
		}
	}
}
