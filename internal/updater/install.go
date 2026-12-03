package updater

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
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

func Install(deploy fs.FS, version string) error {
	if os.Geteuid() != 0 {
		return errors.New("Installation benötigt root-Rechte. Mit sudo ./reifenapp-linux-arm64 --install starten.")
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
	if err := exec.Command("systemctl", "is-active", "--quiet", "reifenapp.service").Run(); err == nil {
		return errors.New("Der Reifenapp-Dienst läuft. Installer nicht während des Betriebs ausführen; vorhandene Installation zuerst sichern und kontrolliert stoppen.")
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
		{"/var/backups/reifenapp", 0700, 0, 0},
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
	fmt.Println("Reifenapp installiert und als systemd-Dienst gestartet.")
	fmt.Println("Aufruf im Werkstattnetz: http://<Pi-IP>:8080")
	return nil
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
