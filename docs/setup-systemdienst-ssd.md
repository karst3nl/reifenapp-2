# Einfache Einrichtung: Systemdienst + SSD-Datenspeicher

Diese Anleitung richtet die Reifenapp auf einem Raspberry Pi als `systemd`-Dienst ein
und speichert wichtige Daten auf einer externen SSD. So bleiben Daten auch erhalten,
wenn die SD-Karte des Pis defekt ist.

## Was wird erreicht

- Reifenapp läuft als Dienst (`reifenapp.service`) und startet automatisch.
- Datenbank, lokale Dateien, Update-Status und Backups liegen auf der externen SSD.
- Die bekannten Standardpfade bleiben gültig, werden aber per Bind-Mount auf die SSD
  umgeleitet:
  - `/var/lib/reifenapp` → `<SSD-Mount>/reifenapp`
  - `/var/backups/reifenapp` → `<SSD-Mount>/reifenapp-backups`
- Der geschützte Update-Helfer bleibt aktiv.

## Voraussetzungen

- Raspberry Pi OS Lite 64-bit, `systemd`, SSH-Zugriff.
- Stabile ARM64-Release-Datei `reifenapp-linux-arm64`.
- Externe SSD am Pi, idealerweise mit ext4-Dateisystem und eigener Stromversorgung/Hub.
- Die SSD muss dauerhaft am selben Pi angeschlossen bleiben.

> Wichtig: Eine SSD schützt vor SD-Karten-Defekten, nicht vor SSD-Defekt, Diebstahl
> oder versehentlichem Löschen. Zusätzlich regelmäßig Backups auf einen zweiten
> Datenträger kopieren.

## 1. SSD prüfen

SSD anschließen und Gerät ermitteln:

```bash
lsblk -f
```

Beispiel: Partition `/dev/sda1` mit ext4 und UUID. Falls die SSD neu ist, zuerst ein
Dateisystem erstellen (löscht alle Daten auf der Partition):

```bash
sudo mkfs.ext4 -L reifenapp-data /dev/sda1
```

## 2. Setup-Skript ausführen

Im Repository liegt `deploy/setup.sh`. Es kann die SSD mounten, fstab-Einträge setzen,
die App installieren, Daten migrieren und systemd-Overrides schreiben.

Mit Gerät (empfohlen bei Ersteinrichtung):

```bash
cd /pfad/zum/reifenapp-2
chmod +x deploy/setup.sh
sudo ./deploy/setup.sh --binary ./reifenapp-linux-arm64 --data-device /dev/sda1
```

Wenn die SSD bereits unter `/mnt/reifenapp-ssd` gemountet ist:

```bash
sudo ./deploy/setup.sh --binary ./reifenapp-linux-arm64 --data-mount /mnt/reifenapp-ssd
```

Optionaler Port/Adresse:

```bash
sudo ./deploy/setup.sh --binary ./reifenapp-linux-arm64 --data-device /dev/sda1 --addr 0.0.0.0:8080
```

## 3. Prüfung

```bash
findmnt /mnt/reifenapp-ssd /var/lib/reifenapp /var/backups/reifenapp
sudo systemctl status reifenapp.service --no-pager
sudo systemctl status reifenapp-update.path --no-pager
curl -fsS http://127.0.0.1:8080/api/health
ls -la /mnt/reifenapp-ssd/reifenapp/data
```

Erwartung:

- `findmnt` zeigt die SSD und zwei Bind-Mounts.
- `reifenapp.service` ist `active (running)`.
- Healthcheck liefert JSON mit `"status":"ok"`.

## 4. Neustart-Test

Vor dem Werkstatteinsatz:

```bash
sudo reboot
```

Nach dem Neustart prüfen, ob die SSD-Mounts und der Dienst wieder aktiv sind:

```bash
findmnt /var/lib/reifenapp /var/backups/reifenapp
sudo systemctl status reifenapp.service --no-pager
```

## 5. Backup-Verhalten

- App-interne/Update-Backups landen in `/var/backups/reifenapp`, also auf der SSD.
- Zusätzlich wichtige Sicherung: Das ZIP aus **Administration → Backup** regelmäßig
  auf einen anderen Rechner/USB-Stick kopieren.
- Vor Updates prüft der eingebaute Updater die Version und erstellt Backups gemäß
  bestehendem Ablauf.

## 6. SD-Karte austauschen / Wiederherstellung

Wenn die SD-Karte kaputt ist, aber die SSD intakt:

1. Neues Raspberry Pi OS auf SD installieren.
2. Reifenapp-Release und dieses Setup-Skript bereitstellen.
3. SSD anschließen, aber **nicht formatieren**.
4. Setup erneut ausführen:

   ```bash
   sudo ./deploy/setup.sh --binary ./reifenapp-linux-arm64 --data-device /dev/sda1
   ```

5. Dienst prüfen. Die vorhandene SQLite-Datenbank auf der SSD wird weiterverwendet.

## 7. Manuelle Einrichtung (ohne Skript)

Nur falls das Skript nicht genutzt werden soll:

1. SSD mounten und fstab-Eintrag mit UUID erstellen.
2. `sudo ./reifenapp-linux-arm64 --install` ausführen.
3. Dienst stoppen.
4. `/var/lib/reifenapp` nach `<SSD>/reifenapp` kopieren.
5. `/var/backups/reifenapp` nach `<SSD>/reifenapp-backups` kopieren.
6. Bind-Mounts in `/etc/fstab` eintragen.
7. systemd-Overrides mit `RequiresMountsFor` und passenden `ReadWritePaths` setzen.
8. `systemctl daemon-reload` und Dienst starten.

Die manuelle Variante ist fehleranfälliger; bevorzugt das Skript verwenden.

## Sicherheitshinweise

- Das Setup-Skript muss als root laufen, weil es systemd, fstab und Besitzrechte setzt.
- Keine Kundendaten in Git committen.
- SSD mit passender Sicherung montieren; kein öffentliches Netzwerkfreigabe-Ziel.
- Nach dem Setup Admin-Passwort im Adminbereich setzen/prüfen.
