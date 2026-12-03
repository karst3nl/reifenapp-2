# Systemdienst und SSD

Für die Einrichtung wird kein separates Setup-Skript mehr benötigt. Der geführte
Installer ist direkt in der einen ARM64-Programmdatei enthalten:

```bash
chmod +x reifenapp
sudo ./reifenapp --install --data-device /dev/sda1
```

`/dev/sda1` durch die tatsächliche SSD-Partition ersetzen und den angezeigten
Datenordner übernehmen oder anpassen. Der Installer richtet SSD-Mounts, Daten- und
Backupordner, systemd, Autostart und Healthcheck ein.

Bei einer bereits gemounteten SSD:

```bash
sudo ./reifenapp --install --data-dir /mnt/reifenapp-ssd/reifenapp
```

Die vollständige und aktuelle Anleitung einschließlich Übergabe, Neustart-Test,
Updates und Wiederherstellung steht unter
[Raspberry Pi: Produktivbetrieb mit SSD und systemd](raspberry-pi.md).

Für einen vorübergehenden Test ohne Dienstinstallation siehe
[Direktstart ohne systemd](einfacher-start.md).
