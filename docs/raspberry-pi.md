# Raspberry Pi: Produktivbetrieb mit SSD und systemd

Diese Anleitung ist der empfohlene Weg für eine fertige Werkstattinstallation.
Sie benötigt nur die ARM64-Release-Datei. Der geführte Installer richtet die SSD,
den Dienstbenutzer, systemd, automatische Mounts, Updates und den Healthcheck ein.

Aktueller Stand: **v0.14.2** mit **Schema 34**. Die installierte Version lässt
sich über `GET /api/health` prüfen.

## 1. Voraussetzungen

- Raspberry Pi 3 B/B+ oder neuer, Raspberry Pi OS Lite 64-bit (`aarch64`).
- Externe SSD mit ausreichender Stromversorgung, empfohlen mit **ext4**.
- SSH-Benutzer mit sudo-Recht; Ethernet für den Dauerbetrieb empfohlen.
- Im Router eine DHCP-Reservierung für den Pi einrichten.

Architektur und SSD prüfen:

```bash
uname -m
lsblk -f
```

Eine neue SSD kann mit `sudo mkfs.ext4 -L reifenapp-data /dev/sda1` formatiert
werden. **Achtung:** Dieser Befehl löscht alle Daten auf der angegebenen Partition.
Das tatsächliche Gerät vorher mit `lsblk -f` eindeutig prüfen und niemals eine
vorhandene Werkstatt-SSD formatieren.

## 2. Eine Datei herunterladen

```bash
curl --fail --location \
  https://github.com/karst3nl/reifenapp-2/releases/latest/download/reifenapp-linux-arm64 \
  --output "$HOME/reifenapp"
chmod +x "$HOME/reifenapp"
```

## 3. Geführte Serverinstallation

Mit SSD-Partition, beispielsweise `/dev/sda1`:

```bash
sudo "$HOME/reifenapp" --install --data-device /dev/sda1
```

Der Installer fragt nach dem Datenordner:

```text
Datenordner auf der SSD [/mnt/reifenapp-ssd/reifenapp]:
```

Die Vorgabe mit Eingabetaste übernehmen oder einen anderen Ordner auf derselben
SSD eingeben. Anschließend führt der Installer automatisch aus:

- SSD mounten und ihren UUID-Eintrag in `/etc/fstab` absichern,
- Daten- und Backupordner anlegen,
- vorhandene Daten aus `/var/lib/reifenapp` nur in ein noch leeres SSD-Ziel kopieren,
- Standardpfade per Bind-Mount auf die SSD legen,
- Dienstbenutzer und systemd-Dienste installieren,
- automatischen Start nach Neustart aktivieren,
- Datenbank initialisieren bzw. den vorhandenen Bestand verwenden,
- HTTP-Healthcheck mit der installierten Version durchführen.

Ist die SSD bereits unter `/mnt/reifenapp-ssd` gemountet, kann der Datenordner auch
direkt angegeben werden:

```bash
sudo "$HOME/reifenapp" --install --data-dir /mnt/reifenapp-ssd/reifenapp
```

Der Installer verändert einen bereits vorhandenen SSD-Bestand nicht durch eine
zusätzliche Kopie aus dem alten Datenverzeichnis. Er verwendet diesen Bestand.
Eine bestehende Installation mit derselben Version und gespeicherter
Speicherkonfiguration verwendet deren Datenordner erneut.

Läuft die App bereits als Dienst, vor einem erneuten Installationslauf zuerst
kontrolliert beenden, damit Datenbank und Port nicht doppelt verwendet werden:

```bash
sudo systemctl stop reifenapp.service reifenapp-update.service
```

## 4. Übergabe und Betrieb

Nach erfolgreichem Abschluss ausdrücklich die ausgegebene Adresse notieren:
Üblicherweise **http://reifenapp.local:8080** oder `http://PI-IP:8080`.

Der Kunde muss lediglich Pi und SSD mit Strom und Netzwerk verbinden und diese
Adresse im Werkstattnetz öffnen. Ein Terminal oder Bildschirm ist für den Betrieb
nicht erforderlich. Beim ersten Admin-Login mit Benutzer `admin` und dem
Startpasswort `Reifenapp-Start2026!` sofort ein eigenes Passwort festlegen:
[Erste Anmeldung](erste-anmeldung.md).

Status prüfen:

```bash
sudo systemctl status reifenapp.service --no-pager
sudo systemctl status reifenapp-update.path --no-pager
curl --fail http://127.0.0.1:8080/api/health
findmnt /mnt/reifenapp-ssd /var/lib/reifenapp /var/backups/reifenapp
```

Vor der Übergabe einmal kontrolliert neu starten:

```bash
sudo reboot
```

Danach müssen alle drei Mounts, der Dienst und der Healthcheck wieder funktionieren.
Zusätzlich Suche, Historie, ein PDF und – falls verwendet – den Etikettendruck mit
realistischem Datenbestand testen.

## Speicherorte

| Logischer Pfad | Physischer Inhalt |
| --- | --- |
| `/var/lib/reifenapp` | Bind-Mount des gewählten SSD-Datenordners |
| `/var/lib/reifenapp/data/reifenapp.sqlite` | Produktionsdatenbank auf der SSD |
| `/var/lib/reifenapp/local/` | Lokale Dateien und Firmenkopf auf der SSD |
| `/var/lib/reifenapp/update/` | Update-Anforderung und Status auf der SSD |
| `/var/backups/reifenapp` | Bind-Mount des SSD-Backupordners |
| `/opt/reifenapp/bin/reifenapp` | Programmdatei, root-eigen |
| `/etc/reifenapp/` | Lokale Adress- und Speicherkonfiguration |

Die SSD-Kennzeichnung und fstab-Einträge dürfen nicht gelöscht werden. Fehlt die
SSD, sollen die Dienste nicht mit einer leeren SD-Karten-Datenbank starten;
Mountfehler zuerst mit `findmnt` und `journalctl` prüfen.

## 5. Softwareupdates

Im Adminbereich **Softwareupdate** öffnen, das öffentliche Repository prüfen und
nach Bestätigung das stabile Update installieren. Der geschützte Helfer erstellt
vorher ein vollständiges Backup unter `/var/backups/reifenapp/update-<Zeitstempel>/`,
lädt ausschließlich `reifenapp-linux-arm64`, prüft deren SHA-256-Digest,
migriert die Datenbank und kontrolliert Version und Healthcheck. Bei Fehlern
versucht er, die vorherige Binärdatei und die gesicherte Datenbank
wiederherzustellen. Ablauf, Status und manueller Rückfall:
[Softwareupdates](softwareupdates.md).

```bash
sudo journalctl -u reifenapp-update.service -n 150 --no-pager
sudo ls -lh /var/backups/reifenapp
```

Updates nicht durch einfaches Überschreiben der systemd-Binärdatei ersetzen.

## 6. Backups und SD-Kartenwechsel

Die SSD schützt bei einem Defekt der SD-Karte, ersetzt aber kein zweites Backup.
Regelmäßig **Administration → Backup** herunterladen und das ZIP auf einem anderen
Rechner oder Datenträger aufbewahren. Zusätzlich einmal die Wiederherstellung
testen.

Bei defekter SD-Karte und intakter SSD:

1. Raspberry Pi OS 64-bit neu installieren und SSH einrichten.
2. SSD anschließen, **nicht formatieren**.
3. Aktuelle ARM64-Datei herunterladen.
4. Denselben Installationsbefehl mit der vorhandenen SSD-Partition ausführen.
5. Den bisherigen Datenordner, normalerweise `/mnt/reifenapp-ssd/reifenapp`, wählen.
6. Dienst, Datenbestand und Healthcheck prüfen.

Vor einem geplanten Update oder einer Hardwareänderung immer zusätzlich ein ZIP-
Backup außerhalb des Pis erstellen.

## 7. Etikettendruck und Fehlerdiagnose

Für CUPS, Treiber und Testdruck siehe [Etikettendrucker](etikettendrucker.md).
Die Druckautomatik erst nach einem erfolgreichen physischen Test aktivieren.

Logs und Speicherplatz:

```bash
sudo journalctl -u reifenapp.service -n 100 --no-pager
sudo journalctl -u reifenapp-update.service -n 150 --no-pager
df -h
```

Keine Portweiterleitung ins Internet einrichten. Der Adminbereich hat einen Login,
die normalen Werkstattfunktionen derzeit nicht; der Betrieb gehört in ein
abgesichertes lokales Werkstattnetz.
