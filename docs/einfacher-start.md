# Ein-Datei-Start mit wählbarem Datenordner

Diese Variante ist für **Tests und erweiterte Nutzung** auf einem Standard-Linux-PC
(AMD64/x86-64) oder Raspberry Pi (ARM64) gedacht. Go, Git, ein Frontend-Build und
eine systemd-Einrichtung sind dafür nicht erforderlich. Webseiten, Migrationen und
PDF-Schriften sind in der einen Programmdatei enthalten.

**Für den Produktivbetrieb beim Kunden ist dagegen ausschließlich der geführte
Installer aus [Raspberry Pi: Produktivbetrieb mit SSD und systemd](raspberry-pi.md)
empfohlen.** Der Direktstart endet mit dem Terminal und startet nach einem Neustart
nicht automatisch.

## 1. Eine Datei herunterladen und ausführen

Jedes Release enthält beide Varianten. Mit `uname -m` lässt sich die Architektur
prüfen: `x86_64` benötigt AMD64, `aarch64` benötigt ARM64.

**Standard-Linux-PC:**

```bash
curl --fail --location \
  https://github.com/karst3nl/reifenapp-2/releases/latest/download/reifenapp-linux-amd64 \
  --output reifenapp
```

**Raspberry Pi:**

```bash
curl --fail --location \
  https://github.com/karst3nl/reifenapp-2/releases/latest/download/reifenapp-linux-arm64 \
  --output reifenapp
```

Danach auf beiden Systemen:

```bash
chmod +x reifenapp
./reifenapp
```

Beim ersten interaktiven Start fragt die App nach dem Datenverzeichnis:

```text
Reifenapp – Ersteinrichtung
Wähle einen Ordner für Datenbank, lokale Einstellungen und Update-Dateien.
Für eine externe SSD z. B. /mnt/reifenapp-ssd/reifenapp eingeben.
Datenverzeichnis [/home/DEIN-BENUTZER/reifenapp-data]:
```

- **Eingabetaste** übernimmt den angezeigten Ordner.
- Alternativ einen eigenen absoluten Pfad oder `~/mein-ordner` eingeben.
- Der Ordner und die Unterordner `data/`, `local/` und `update/` werden bei Bedarf
  angelegt. Eine neue Datenbank wird automatisch initialisiert.
- Danach läuft der Server bereits. Lokal auf dem Rechner:
  **http://127.0.0.1:8080**. Mit `--addr 0.0.0.0:8080` ist er zusätzlich unter
  `http://RECHNER-IP:8080` im Werkstattnetz erreichbar.

Beispiel für SSD und LAN in einem Schritt:

```bash
./reifenapp --data-dir /mnt/reifenapp-ssd/reifenapp --addr 0.0.0.0:8080
```

## 2. Gespeicherte Auswahl und spätere Starts

Die interaktive Auswahl wird in der Startkonfiguration des angemeldeten
Benutzers gespeichert, üblicherweise unter:

```text
~/.config/reifenapp/config.json
```

Beim nächsten `./reifenapp` verwendet die App denselben Datenordner ohne erneute
Abfrage. Das Terminal muss während dieser einfachen Betriebsart geöffnet bleiben;
**Strg+C** beendet den Server kontrolliert.

Die Auswahl später ändern:

```bash
./reifenapp --setup
```

Einen Ordner nur für diesen Start angeben, ohne die gespeicherte Auswahl zu ändern:

```bash
./reifenapp --data-dir /pfad/zum/datenordner
```

Für Skripte ist alternativ `REIFENAPP_DATA_DIR=/pfad/zum/datenordner` möglich.
Die Reihenfolge ist `--data-dir`, dann `REIFENAPP_DATA_DIR`, dann die gespeicherte
Auswahl. `--setup` startet die interaktive Neuauswahl.

## Daten innerhalb des gewählten Ordners

| Pfad relativ zum Datenordner | Inhalt |
| --- | --- |
| `data/reifenapp.sqlite` | Produktionsdatenbank |
| `data/development.sqlite` | Nur bei Start mit `-dev`: getrennte Datenbank mit fiktiven Beispieldaten |
| `local/receipt-header.json` | Optionaler lokaler Firmenkopf |
| `update/` | Lokale Update-/Wartungsdateien |

SQLite erzeugt zusätzlich WAL-/SHM-Dateien und zeitgestempelte Sicherungen neben
der Datenbank. Der gesamte gewählte Ordner gehört auf den gewünschten
Datenträger. Beim Defekt der SD-Karte bleibt er erhalten, wenn er sich auf der
externen SSD befindet.

Die App legt dort außerdem die Kennzeichnungsdatei `.reifenapp-data-directory`
an. Ist ein gespeicherter Datenordner oder diese Kennzeichnung beim nächsten Start
nicht vorhanden, bricht die App mit einem Hinweis ab, statt unbemerkt eine neue
leere Datenbank an anderer Stelle zu erzeugen. SSD/Mount prüfen oder mit `--setup`
bewusst einen anderen Ordner wählen. Die Kennzeichnungsdatei nicht löschen.

## Externe SSD

Die SSD muss **vor dem Start dauerhaft gemountet** sein, zum Beispiel unter
`/mnt/reifenapp-ssd`. Einen bestehenden Mount prüfen:

```bash
findmnt /mnt/reifenapp-ssd
```

Danach im Einrichtungsdialog `/mnt/reifenapp-ssd/reifenapp` wählen. Für den
automatischen SSD-Mount und Dienststart nach jedem Neustart verwende stattdessen
den [geführten systemd-Installer](setup-systemdienst-ssd.md).

Ein eigener `--data-dir` aktiviert nicht den geschützten systemd-Softwareupdater;
dieser ist fest mit den Standardpfaden der systemd-Installation verbunden. Für
diesen einfachen Betrieb Updates durch Herunterladen und Ersetzen der einen
Programmdatei durchführen. Vorher ein Backup aus dem Adminbereich auf einen zweiten
Datenträger kopieren und die Update-Hinweise der Version beachten.

## Bestehende Daten übernehmen oder SD-Karte ersetzen

Eine bereits vorhandene `reifenapp.sqlite` wird im gewählten Ordner unter `data/`
weiterverwendet und nicht zurückgesetzt. Datenbanken nur im kontrolliert beendeten
Zustand oder über ein App-Backup übernehmen; Haupt-, WAL- und SHM-Dateien nicht
aus verschiedenen Zeitpunkten mischen.

Nach dem Ersatz der SD-Karte die eine Programmdatei erneut herunterladen, die
bestehende SSD mounten und `./reifenapp --setup` ausführen. Dabei wieder denselben
Ordner auf der SSD auswählen. Die vorhandene Kennzeichnung und Datenbank werden
übernommen; die Startkonfiguration auf der neuen SD-Karte wird neu angelegt.

Ein heruntergeladenes ZIP-Backup kann alternativ in eine neue Installation
eingespielt werden:

```bash
./reifenapp --data-dir /pfad/zum/leeren/datenordner --restore-backup backup.zip
./reifenapp --data-dir /pfad/zum/datenordner
```

Bei einem erforderlichen Schemaupgrade gelten weiterhin die Hinweise unter
[Betrieb und API](betrieb-und-api.md). Die SSD allein ersetzt kein zweites Backup:
Regelmäßig **Administration → Backup** nutzen und das ZIP zusätzlich außerhalb des
Pis aufbewahren.
