// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package updater

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

const (
	serviceUser = "reifenapp"
	stateDir    = "/var/lib/reifenapp"
	binaryPath  = "/opt/reifenapp/bin/reifenapp"
)

func Install(deploy fs.FS, version string, options InstallOptions) error {
	if options.Output == nil {
		options.Output = os.Stdout
	}
	if os.Geteuid() != 0 {
		return errors.New("Installation benötigt root-Rechte. Mit sudo ./reifenapp --install starten.")
	}
	if runtime.GOOS != "linux" || runtime.GOARCH != "arm64" {
		return fmt.Errorf("Dieses Installationspaket ist für linux/arm64 gebaut, erkannt wurde %s/%s.", runtime.GOOS, runtime.GOARCH)
	}
	if !stableTag.MatchString(version) {
		return errors.New("Nur ein stabiles, mit vMAJOR.MINOR.PATCH versioniertes Release kann installiert werden.")
	}
	if _, err := exec.LookPath("systemctl"); err != nil {
		return errors.New("systemd/systemctl ist auf diesem System nicht verfügbar.")
	}
	if _, err := exec.LookPath("useradd"); err != nil {
		return errors.New("useradd ist auf diesem System nicht verfügbar.")
	}
	for _, command := range []string{"findmnt", "blkid", "mount", "cp"} {
		if _, err := exec.LookPath(command); err != nil {
			return fmt.Errorf("Benötigter Systembefehl fehlt: %s", command)
		}
	}
	if err := checkInstallConflicts(); err != nil {
		return err
	}
	alreadyInstalled := false
	if _, err := os.Stat(binaryPath); err == nil {
		cmd := exec.Command(binaryPath, "-version")
		output, versionErr := cmd.Output()
		if versionErr != nil || strings.TrimSpace(string(output)) != version {
			return errors.New("Unter /opt/reifenapp/bin ist bereits eine andere Version installiert. Bestehende Binärdatei sichern und nicht überschreiben.")
		}
		alreadyInstalled = true
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	storage, err := resolveInstallStorage(options)
	if err != nil {
		return err
	}

	if _, err := user.Lookup(serviceUser); errors.Is(err, user.UnknownUserError(serviceUser)) {
		if output, addErr := exec.Command("useradd", "--system", "--user-group", "--home-dir", stateDir, "--shell", "/usr/sbin/nologin", serviceUser).CombinedOutput(); addErr != nil {
			return fmt.Errorf("Dienstkonto konnte nicht angelegt werden: %s", output)
		}
	} else if err != nil {
		return err
	}
	account, err := user.Lookup(serviceUser)
	if err != nil {
		return err
	}
	uid, err := strconv.Atoi(account.Uid)
	if err != nil {
		return err
	}
	gid, err := strconv.Atoi(account.Gid)
	if err != nil {
		return err
	}
	if err = configureInstallStorage(storage, uid, gid); err != nil {
		return fmt.Errorf("Serverspeicher konnte nicht eingerichtet werden: %w", err)
	}
	for _, directory := range []struct {
		path string
		mode os.FileMode
		uid  int
		gid  int
	}{
		{"/opt/reifenapp", 0755, 0, 0},
		{filepath.Dir(binaryPath), 0755, 0, 0},
		{"/etc/reifenapp", 0755, 0, 0},
		{stateDir, 0700, uid, gid},
		{filepath.Join(stateDir, "data"), 0700, uid, gid},
		{filepath.Join(stateDir, "local"), 0700, uid, gid},
		{filepath.Join(stateDir, "update"), 0750, uid, gid},
		{backupDir, 0700, 0, 0},
	} {
		if err = ensureDirectory(directory.path, directory.mode, directory.uid, directory.gid); err != nil {
			return err
		}
	}
	if !alreadyInstalled {
		if err = installExecutable(binaryPath); err != nil {
			return err
		}
	}
	if err = installEnvExample(deploy); err != nil {
		return err
	}
	if err = runAsServiceUser(context.Background(), serviceUser, stateDir, binaryPath, "-migrate-only"); err != nil {
		if !alreadyInstalled {
			_ = os.Remove(binaryPath)
		}
		return fmt.Errorf("Datenbank konnte nicht initialisiert werden: %w", err)
	}
	for _, name := range []string{"reifenapp.service", "reifenapp-update.service", "reifenapp-update.path"} {
		if err = installUnit(deploy, name); err != nil {
			return err
		}
	}
	if err = systemctl(context.Background(), "daemon-reload"); err != nil {
		return err
	}
	if err = systemctl(context.Background(), "enable", "--now", "reifenapp-update.path"); err != nil {
		return err
	}
	if err = systemctl(context.Background(), "enable", "--now", "reifenapp.service"); err != nil {
		return err
	}
	address := installedListenAddress()
	if err = waitHealthy(context.Background(), updateHealthURL(address), version); err != nil {
		return fmt.Errorf("Dienst wurde installiert, aber der Healthcheck ist fehlgeschlagen: %w; Logs: sudo journalctl -u reifenapp.service -n 100", err)
	}
	if err = systemctl(context.Background(), "is-active", "--quiet", "reifenapp.service"); err != nil {
		return errors.New("Healthcheck einer anderen laufenden Instanz verworfen: reifenapp.service ist nicht aktiv")
	}
	fmt.Fprintln(options.Output, "Reifenapp läuft als systemd-Dienst und startet automatisch.")
	fmt.Fprintf(options.Output, "Aufruf im Werkstattnetz: %s\n", publicInstallURL(address))
	fmt.Fprintf(options.Output, "Daten: %s\n", storage.DataDir)
	fmt.Fprintf(options.Output, "Backups: %s\n", storage.BackupDir)
	return nil
}

func checkInstallConflicts() error {
	for _, unit := range []string{"reifenapp.service", "reifenapp-update.service"} {
		output, err := exec.Command("systemctl", "show", "--property", "ActiveState", "--value", unit).Output()
		if err == nil {
			state := strings.TrimSpace(string(output))
			if state == "active" || state == "activating" || state == "reloading" {
				return fmt.Errorf("%s läuft oder startet gerade; Dienst und Direktstart vor der Installation kontrolliert beenden", unit)
			}
		}
	}
	processes, err := runningReifenappProcesses()
	if err != nil {
		return err
	}
	if len(processes) > 0 {
		return fmt.Errorf("andere Reifenapp-Prozesse laufen noch (PID %s); Direktstart zuerst beenden, damit Datenbank und Port nicht doppelt verwendet werden", strings.Join(processes, ", "))
	}
	return nil
}

func runningReifenappProcesses() ([]string, error) {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil, fmt.Errorf("laufende Prozesse konnten nicht geprüft werden: %w", err)
	}
	current := strconv.Itoa(os.Getpid())
	result := []string{}
	for _, entry := range entries {
		if !entry.IsDir() || entry.Name() == current {
			continue
		}
		if _, err = strconv.Atoi(entry.Name()); err != nil {
			continue
		}
		executable, readErr := os.Readlink(filepath.Join("/proc", entry.Name(), "exe"))
		if readErr != nil {
			continue
		}
		if isReifenappExecutable(executable) {
			result = append(result, entry.Name())
		}
	}
	return result, nil
}

func isReifenappExecutable(path string) bool {
	path = strings.TrimSuffix(path, " (deleted)")
	return strings.HasPrefix(filepath.Base(path), "reifenapp")
}

func installedListenAddress() string {
	data, err := os.ReadFile("/etc/reifenapp/reifenapp.env")
	if err != nil {
		return "0.0.0.0:8080"
	}
	return parseEnvironmentAddress(string(data))
}

func parseEnvironmentAddress(content string) string {
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, found := strings.Cut(line, "=")
		if !found || strings.TrimSpace(key) != "REIFENAPP_ADDR" {
			continue
		}
		value = strings.TrimSpace(value)
		if len(value) >= 2 && (value[0] == '"' && value[len(value)-1] == '"' || value[0] == '\'' && value[len(value)-1] == '\'') {
			value = value[1 : len(value)-1]
		}
		if value != "" {
			return value
		}
	}
	return "0.0.0.0:8080"
}

func publicInstallURL(address string) string {
	_, port, err := net.SplitHostPort(address)
	if err != nil {
		port = "8080"
	}
	return "http://reifenapp.local:" + port
}

func ensureDirectory(path string, mode os.FileMode, uid, gid int) error {
	if err := os.MkdirAll(path, mode); err != nil {
		return err
	}
	if err := os.Chown(path, uid, gid); err != nil {
		return err
	}
	return os.Chmod(path, mode)
}

func installEnvExample(deploy fs.FS) error {
	path := "/etc/reifenapp/reifenapp.env"
	if _, err := os.Stat(path); err == nil {
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	data, err := fs.ReadFile(deploy, "deploy/reifenapp.env.example")
	if err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	_, writeErr := file.Write(data)
	closeErr := file.Close()
	if writeErr != nil {
		return writeErr
	}
	return closeErr
}

func installUnit(deploy fs.FS, name string) error {
	data, err := fs.ReadFile(deploy, "deploy/"+name)
	if err != nil {
		return err
	}
	path := filepath.Join("/etc/systemd/system", name)
	tmp, err := os.CreateTemp("/etc/systemd/system", ".reifenapp-unit-")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	if _, err = tmp.Write(data); err == nil {
		err = tmp.Sync()
	}
	closeErr := tmp.Close()
	if err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Chmod(tmpPath, 0644)
	}
	if err == nil {
		err = os.Rename(tmpPath, path)
	}
	if err != nil {
		_ = os.Remove(tmpPath)
	}
	return err
}

func installExecutable(destination string) error {
	source, err := os.Executable()
	if err != nil {
		return err
	}
	in, err := os.Open(source)
	if err != nil {
		return err
	}
	defer in.Close()
	tmp, err := os.CreateTemp(filepath.Dir(destination), ".reifenapp-install-")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	_, copyErr := io.Copy(tmp, in)
	if copyErr == nil {
		copyErr = tmp.Sync()
	}
	closeErr := tmp.Close()
	if copyErr == nil {
		copyErr = closeErr
	}
	if copyErr == nil {
		copyErr = os.Chmod(tmpPath, 0755)
	}
	if copyErr == nil {
		copyErr = os.Chown(tmpPath, 0, 0)
	}
	if copyErr == nil {
		copyErr = os.Rename(tmpPath, destination)
	}
	if copyErr != nil {
		_ = os.Remove(tmpPath)
	}
	return copyErr
}
