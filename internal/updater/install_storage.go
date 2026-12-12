// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package updater

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	defaultInstallDataDir = "/mnt/reifenapp-ssd/reifenapp"
	defaultInstallMount   = "/mnt/reifenapp-ssd"
	backupDir             = "/var/backups/reifenapp"
	installConfigPath     = "/etc/reifenapp/storage.json"
)

// InstallOptions controls the guided server installation. Empty DataDir keeps
// the legacy standard paths for non-interactive installations.
type InstallOptions struct {
	DataDir     string
	DataDevice  string
	Interactive bool
	Input       io.Reader
	Output      io.Writer
}

type installStorage struct {
	DataDir    string `json:"data_dir"`
	BackupDir  string `json:"backup_dir"`
	MountPoint string `json:"mount_point"`
	Source     string `json:"-"`
	FileSystem string `json:"-"`
	UUID       string `json:"-"`
	External   bool   `json:"external"`
}

type mountInfo struct {
	Target     string
	Source     string
	FileSystem string
}

func standardInstallStorage() installStorage {
	return installStorage{DataDir: stateDir, BackupDir: backupDir}
}

func resolveInstallStorage(options InstallOptions) (installStorage, error) {
	if options.Input == nil {
		options.Input = os.Stdin
	}
	if options.Output == nil {
		options.Output = os.Stdout
	}
	requested := strings.TrimSpace(options.DataDir)
	saved, found, err := loadInstallStorage()
	if err != nil {
		return installStorage{}, err
	}
	if requested != "" && found && saved.External {
		if filepath.Clean(requested) != saved.DataDir {
			return installStorage{}, fmt.Errorf("bereits eingerichtetes Datenverzeichnis ist %s; ein Wechsel wird nicht automatisch durchgeführt", saved.DataDir)
		}
	}
	if requested == "" && found {
		if !saved.External {
			return standardInstallStorage(), nil
		}
		requested = saved.DataDir
		fmt.Fprintf(options.Output, "Gespeicherter SSD-Datenordner: %s\n", requested)
	}
	if requested == "" && (options.Interactive || options.DataDevice != "") {
		defaultDir := defaultInstallDataDir
		if _, statErr := os.Stat(filepath.Join(stateDir, "data", "reifenapp.sqlite")); statErr == nil && options.DataDevice == "" {
			defaultDir = stateDir
		}
		if options.Interactive {
			fmt.Fprintln(options.Output, "Reifenapp – Servereinrichtung")
			fmt.Fprintln(options.Output, "Der Server wird als systemd-Dienst eingerichtet und startet automatisch.")
			requested, err = askInstallDataDir(options.Input, options.Output, defaultDir)
			if err != nil {
				return installStorage{}, err
			}
		} else {
			requested = defaultDir
		}
	}
	if requested == "" || filepath.Clean(requested) == stateDir {
		return standardInstallStorage(), nil
	}
	if !filepath.IsAbs(requested) {
		return installStorage{}, errors.New("Der Datenordner muss als absoluter Pfad angegeben werden")
	}
	if strings.ContainsAny(requested, " \t\r\n") {
		return installStorage{}, errors.New("Der Datenordner darf keine Leerzeichen enthalten")
	}
	storage := installStorage{DataDir: filepath.Clean(requested), External: true}
	storage.BackupDir = backupDirForDataDir(storage.DataDir)
	if storage.BackupDir == storage.DataDir {
		return installStorage{}, errors.New("Daten- und Backupordner müssen verschieden sein")
	}
	if options.DataDevice != "" {
		if !pathWithin(defaultInstallMount, storage.DataDir) {
			return installStorage{}, fmt.Errorf("Bei --data-device muss der Datenordner unter %s liegen", defaultInstallMount)
		}
		if err = mountInstallDevice(options.DataDevice, defaultInstallMount); err != nil {
			return installStorage{}, err
		}
	}
	mount, err := findMountForPath(storage.DataDir)
	if err != nil {
		return installStorage{}, fmt.Errorf("SSD-Mount konnte nicht geprüft werden: %w", err)
	}
	if err = validateExternalMount(mount); err != nil {
		return installStorage{}, fmt.Errorf("Datenordner %s ist nicht auf einer externen SSD: %w; SSD mounten oder --data-device /dev/sdX1 verwenden", storage.DataDir, err)
	}
	storage.MountPoint = mount.Target
	storage.Source = mount.Source
	storage.FileSystem = mount.FileSystem
	if !pathWithin(storage.MountPoint, storage.BackupDir) {
		return installStorage{}, errors.New("Daten- und Backupordner müssen auf derselben SSD liegen")
	}
	if options.DataDevice != "" {
		storage.Source = options.DataDevice
	}
	storage.UUID, err = deviceUUID(storage.Source)
	if err != nil {
		return installStorage{}, err
	}
	return storage, nil
}

func askInstallDataDir(input io.Reader, output io.Writer, defaultDir string) (string, error) {
	fmt.Fprintf(output, "Datenordner auf der SSD [%s]: ", defaultDir)
	scanner := bufio.NewScanner(input)
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return "", err
		}
		return "", errors.New("Einrichtung abgebrochen: kein Datenordner eingegeben")
	}
	selected := strings.TrimSpace(scanner.Text())
	if selected == "" {
		selected = defaultDir
	}
	return selected, nil
}

func backupDirForDataDir(dataDir string) string {
	return filepath.Join(filepath.Dir(dataDir), filepath.Base(dataDir)+"-backups")
}

func pathWithin(root, path string) bool {
	relative, err := filepath.Rel(filepath.Clean(root), filepath.Clean(path))
	return err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator))
}

func validateExternalMount(mount mountInfo) error {
	if mount.Target == "" || mount.Target == "/" {
		return errors.New("der Pfad liegt auf dem Systemdatenträger")
	}
	if mount.Target != defaultInstallMount && !strings.HasPrefix(mount.Target, "/mnt/") && !strings.HasPrefix(mount.Target, "/media/") {
		return fmt.Errorf("System-Mountpoint %s wird nicht verändert; SSD unter /mnt oder /media mounten", mount.Target)
	}
	if !strings.HasPrefix(mount.Source, "/dev/") || strings.Contains(mount.Source, "mmcblk") {
		return fmt.Errorf("unerwartete Mount-Quelle %s", mount.Source)
	}
	if strings.Contains(mount.Source, "[") {
		return errors.New("Bitte das SSD-Dateisystem direkt statt eines Bind-/Subvolume-Mounts verwenden")
	}
	switch mount.FileSystem {
	case "ext4", "ext3", "ext2", "xfs":
		return nil
	default:
		return fmt.Errorf("Dateisystem %s wird nicht unterstützt; ext4 empfohlen", mount.FileSystem)
	}
}

func findMountForPath(path string) (mountInfo, error) {
	probe := filepath.Clean(path)
	for {
		if _, err := os.Stat(probe); err == nil {
			break
		}
		parent := filepath.Dir(probe)
		if parent == probe {
			break
		}
		probe = parent
	}
	output, err := exec.Command("findmnt", "-rn", "-T", probe, "-o", "TARGET,SOURCE,FSTYPE").Output()
	if err != nil {
		return mountInfo{}, err
	}
	return parseMountInfo(string(output))
}

func parseMountInfo(output string) (mountInfo, error) {
	fields := strings.Fields(strings.TrimSpace(output))
	if len(fields) != 3 {
		return mountInfo{}, fmt.Errorf("unerwartete findmnt-Ausgabe %q", strings.TrimSpace(output))
	}
	return mountInfo{Target: fields[0], Source: fields[1], FileSystem: fields[2]}, nil
}

func mountInstallDevice(device, mountPoint string) error {
	if !strings.HasPrefix(device, "/dev/") || strings.ContainsAny(device, " \t\r\n") {
		return errors.New("ungültiges SSD-Gerät")
	}
	info, err := os.Stat(device)
	if err != nil {
		return fmt.Errorf("SSD-Gerät nicht gefunden: %w", err)
	}
	if info.Mode()&os.ModeDevice == 0 {
		return fmt.Errorf("%s ist kein Blockgerät", device)
	}
	if err = os.MkdirAll(mountPoint, 0755); err != nil {
		return err
	}
	if output, findErr := exec.Command("findmnt", "-rn", "-M", mountPoint, "-o", "SOURCE").Output(); findErr == nil {
		if strings.TrimSpace(string(output)) != device {
			return fmt.Errorf("%s ist bereits von einem anderen Gerät gemountet: %s", mountPoint, strings.TrimSpace(string(output)))
		}
		return nil
	}
	uuid, err := deviceUUID(device)
	if err != nil {
		return err
	}
	if output, mountErr := exec.Command("mount", "-U", uuid, mountPoint).CombinedOutput(); mountErr != nil {
		return fmt.Errorf("SSD konnte nicht gemountet werden: %s", strings.TrimSpace(string(output)))
	}
	return nil
}

func deviceUUID(device string) (string, error) {
	output, err := exec.Command("blkid", "-s", "UUID", "-o", "value", device).Output()
	if err != nil || strings.TrimSpace(string(output)) == "" {
		return "", fmt.Errorf("UUID des SSD-Geräts %s konnte nicht gelesen werden", device)
	}
	return strings.TrimSpace(string(output)), nil
}

type fstabEntry struct {
	Spec       string
	MountPoint string
	FileSystem string
	Options    string
	Pass       int
}

func (entry fstabEntry) line() string {
	return fmt.Sprintf("%s %s %s %s 0 %d", entry.Spec, entry.MountPoint, entry.FileSystem, entry.Options, entry.Pass)
}

func configureInstallStorage(storage installStorage, uid, gid int) error {
	if !storage.External {
		return nil
	}
	if err := ensureDirectory(storage.DataDir, 0700, uid, gid); err != nil {
		return err
	}
	if err := ensureDirectory(storage.BackupDir, 0700, 0, 0); err != nil {
		return err
	}
	if err := copyStateIfDestinationEmpty(stateDir, storage.DataDir); err != nil {
		return fmt.Errorf("Datenübernahme auf SSD fehlgeschlagen: %w", err)
	}
	if err := copyStateIfDestinationEmpty(backupDir, storage.BackupDir); err != nil {
		return fmt.Errorf("Backupübernahme auf SSD fehlgeschlagen: %w", err)
	}
	if output, err := exec.Command("chown", "-R", strconv.Itoa(uid)+":"+strconv.Itoa(gid), storage.DataDir).CombinedOutput(); err != nil {
		return fmt.Errorf("Besitzrechte auf SSD konnten nicht gesetzt werden: %s", strings.TrimSpace(string(output)))
	}
	if err := ensureInstallFstab(storage); err != nil {
		return err
	}
	if err := ensureDirectory(stateDir, 0700, uid, gid); err != nil {
		return err
	}
	if err := ensureDirectory(backupDir, 0700, 0, 0); err != nil {
		return err
	}
	for _, bind := range [][2]string{{storage.DataDir, stateDir}, {storage.BackupDir, backupDir}} {
		if err := ensureBindMount(bind[0], bind[1]); err != nil {
			return err
		}
	}
	if err := installStorageDropins(storage); err != nil {
		return err
	}
	return saveInstallStorage(storage)
}

func copyStateIfDestinationEmpty(source, destination string) error {
	if filepath.Clean(source) == filepath.Clean(destination) {
		return nil
	}
	if sameDirectory(source, destination) {
		return nil
	}
	if _, err := os.Stat(source); errors.Is(err, os.ErrNotExist) {
		return nil
	}
	entries, err := os.ReadDir(destination)
	if err != nil {
		return err
	}
	if len(entries) > 0 {
		return nil
	}
	// Copy into a sibling staging directory. A failed or interrupted copy is
	// never activated as the new production dataset.
	staging, err := os.MkdirTemp(filepath.Dir(destination), ".reifenapp-copy-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(staging)
	output, err := exec.Command("cp", "-a", source+"/.", staging+"/").CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s", strings.TrimSpace(string(output)))
	}
	empty := fmt.Sprintf("%s.empty-%d", destination, time.Now().UnixNano())
	if err = os.Rename(destination, empty); err != nil {
		return err
	}
	if err = os.Rename(staging, destination); err != nil {
		_ = os.Rename(empty, destination)
		return err
	}
	return os.Remove(empty)
}

func sameDirectory(first, second string) bool {
	firstInfo, firstErr := os.Stat(first)
	secondInfo, secondErr := os.Stat(second)
	return firstErr == nil && secondErr == nil && firstInfo.IsDir() && secondInfo.IsDir() && os.SameFile(firstInfo, secondInfo)
}

func ensureBindMount(source, destination string) error {
	if sameDirectory(source, destination) {
		return nil
	}
	if output, err := exec.Command("findmnt", "-rn", "-M", destination, "-o", "TARGET").Output(); err == nil && strings.TrimSpace(string(output)) != "" {
		return fmt.Errorf("%s ist bereits anderweitig gemountet", destination)
	}
	if output, err := exec.Command("mount", "--bind", source, destination).CombinedOutput(); err != nil {
		return fmt.Errorf("Bind-Mount %s fehlgeschlagen: %s", destination, strings.TrimSpace(string(output)))
	}
	if !sameDirectory(source, destination) {
		return fmt.Errorf("Bind-Mount %s konnte nicht verifiziert werden", destination)
	}
	return nil
}

func ensureInstallFstab(storage installStorage) error {
	path := "/etc/fstab"
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	physicalExists, err := physicalMountConfigured(string(data), storage)
	if err != nil {
		return err
	}
	entries := []fstabEntry{}
	if !physicalExists {
		entries = append(entries, fstabEntry{Spec: "UUID=" + storage.UUID, MountPoint: storage.MountPoint, FileSystem: storage.FileSystem, Options: "defaults,nofail,x-systemd.device-timeout=10s", Pass: 2})
	}
	entries = append(entries,
		fstabEntry{Spec: storage.DataDir, MountPoint: stateDir, FileSystem: "none", Options: "bind,nofail,x-systemd.requires-mounts-for=" + storage.MountPoint},
		fstabEntry{Spec: storage.BackupDir, MountPoint: backupDir, FileSystem: "none", Options: "bind,nofail,x-systemd.requires-mounts-for=" + storage.MountPoint},
	)
	updated := upsertFstabEntries(string(data), entries)
	if updated == string(data) {
		return nil
	}
	backupPath := path + ".reifenapp.bak-" + time.Now().UTC().Format("20060102T150405Z")
	if err = os.WriteFile(backupPath, data, 0644); err != nil {
		return err
	}
	return writeInstallFile(path, []byte(updated), 0644)
}

func physicalMountConfigured(content string, storage installStorage) (bool, error) {
	for _, line := range strings.Split(content, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 || strings.HasPrefix(strings.TrimSpace(line), "#") || fields[1] != storage.MountPoint {
			continue
		}
		if fields[0] == "UUID="+storage.UUID || fields[0] == storage.Source {
			return true, nil
		}
		configured, _ := filepath.EvalSymlinks(fields[0])
		actual, _ := filepath.EvalSymlinks(storage.Source)
		if configured != "" && actual != "" && configured == actual {
			return true, nil
		}
		return false, fmt.Errorf("Mountpoint %s ist in /etc/fstab bereits einem anderen Gerät zugeordnet; bestehenden Eintrag manuell prüfen", storage.MountPoint)
	}
	return false, nil
}

func upsertFstabEntries(content string, entries []fstabEntry) string {
	lines := strings.Split(strings.TrimSuffix(content, "\n"), "\n")
	for _, entry := range entries {
		kept := lines[:0]
		for _, line := range lines {
			fields := strings.Fields(line)
			if len(fields) >= 2 && !strings.HasPrefix(strings.TrimSpace(line), "#") {
				if fields[1] == entry.MountPoint {
					continue
				}
			}
			kept = append(kept, line)
		}
		lines = append(kept, entry.line())
	}
	return strings.Join(lines, "\n") + "\n"
}

func installStorageDropins(storage installStorage) error {
	requires := "RequiresMountsFor=" + stateDir + " " + backupDir + " " + storage.MountPoint + "\nAfter=local-fs.target\n"
	service := "[Unit]\n" + requires + "\n[Service]\nReadWritePaths=" + stateDir + " " + backupDir + " " + storage.DataDir + " " + storage.BackupDir + " " + storage.MountPoint + "\n"
	update := "[Unit]\n" + requires + "\n[Service]\nReadWritePaths=" + stateDir + " /opt/reifenapp/bin " + backupDir + " " + storage.DataDir + " " + storage.BackupDir + " " + storage.MountPoint + "\n"
	pathUnit := "[Unit]\n" + requires
	for _, dropin := range []struct {
		path    string
		content string
	}{
		{"/etc/systemd/system/reifenapp.service.d/ssd.conf", service},
		{"/etc/systemd/system/reifenapp-update.service.d/ssd.conf", update},
		{"/etc/systemd/system/reifenapp-update.path.d/ssd.conf", pathUnit},
	} {
		if err := os.MkdirAll(filepath.Dir(dropin.path), 0755); err != nil {
			return err
		}
		if err := writeInstallFile(dropin.path, []byte(dropin.content), 0644); err != nil {
			return err
		}
	}
	return nil
}

func loadInstallStorage() (installStorage, bool, error) {
	data, err := os.ReadFile(installConfigPath)
	if errors.Is(err, os.ErrNotExist) {
		return installStorage{}, false, nil
	}
	if err != nil {
		return installStorage{}, false, err
	}
	var storage installStorage
	if err = json.Unmarshal(data, &storage); err != nil || storage.DataDir == "" || storage.BackupDir == "" {
		return installStorage{}, false, errors.New("gespeicherte Server-Speicherkonfiguration ist ungültig")
	}
	return storage, true, nil
}

func saveInstallStorage(storage installStorage) error {
	data, err := json.MarshalIndent(storage, "", "  ")
	if err != nil {
		return err
	}
	return writeInstallFile(installConfigPath, append(data, '\n'), 0600)
}

func writeInstallFile(path string, data []byte, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".reifenapp-install-file-")
	if err != nil {
		return err
	}
	temporary := file.Name()
	defer os.Remove(temporary)
	if err = file.Chmod(mode); err == nil {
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
