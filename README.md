# Reifenapp 2.0

**Reifenlager verwalten. Lokal arbeiten. Daten selbst behalten.**

Eine Open-Source-Reifenlagerverwaltung für Kfz-Werkstätten: Kunden und Lagerplätze
finden, Radsätze einlagern, reservieren und auslagern – mit nachvollziehbarer
Historie und druckbaren DIN-A4-Belegen. Ohne Cloudpflicht.

[Loslegen](#schnellstart) · [Raspberry Pi / SSH](docs/raspberry-pi.md) · [Funktionen](#funktionen) · [Dokumentation](#dokumentation) · [Mitmachen](#mitmachen)

**MIT-Lizenz** · **Go ≥ 1.23** · **SQLite** · **HTML, CSS & Vanilla JavaScript**

![Aktuelle Startseite mit fiktiven Testdaten, Zählern, Schnellsuche und sechs Aktionsschaltflächen](docs/images/startseite.png)

> **Veröffentlichter Stand:** [`main`](https://github.com/karst3nl/reifenapp-2/tree/main).
> Weitere Entwicklung findet auf `beta` statt. Den Umfang der Prüfung und noch offene
> Punkte beschreibt der [Abnahmebericht](docs/pruefung-main.md).

## Funktionen

| Bereich | Was bereits funktioniert |
| --- | --- |
| Saisonfortschritt | Automatische Sommer-/Wintersaison und Zähler gebuchter Wechsel im aktuellen Lagerbestand. |
| Historie | Eigene Seite mit Suche, Vorgangs-/Zeitraum-/Statusfiltern, Seitenwechsel, vollständigen Details und PDF-Nachdruck. |
| Reifenwarnungen | Anzeige oben rechts mit aktuellem Zähler; Übersicht aller Verschleißwarnungen einschließlich Historie, seitenweise nachladbar. |
| Schnellsuche | Kunden, Kennzeichen, Lagerplätze und Vorgänge suchen; Treffer werden speicherschonend in Seiten geladen. Karten mit allen Vorgangsdaten aufklappen. Hinweise und niedrige Profiltiefen direkt sehen – auch bei abgeschlossenen Auslagerungen. Aktive Belegungen bieten **Radwechsel** und **Auslagerung** mit vorausgefüllten Daten direkt aus dem Treffer. |
| Neueinlagerung | Kunden- und Fahrzeugdaten, beide Achsen, Profiltiefen und Zubehör erfassen; Lagerplatz direkt prüfen. |
| Radwechsel | Sommer- und Winterradsatz desselben Kunden auf demselben Lagerplatz tauschen; der Tausch wird als ein Radwechsel gespeichert. |
| Reservierung | Freie Lagerplätze nur mit Lagerplatz, Kunde und Kennzeichen reservieren; eine Fahrzeugauswahl ist nicht erforderlich. Passende Reservierungen werden bei der Einlagerung übernommen. |
| Auslagerung | Belegung nach Bestätigung aufheben und den Platz wieder freigeben; Historie erhalten. |
| Druckbelege | Nach jedem erfolgreichen Vorgang automatisch eine einseitige A4-PDF im neuen Tab öffnen; Belegdatum und Nachdruck über die Suche. |
| Lagerplatzverwaltung | Lagerorte anlegen, Nummernbereiche ändern und freie, belegte oder reservierte Plätze überblicken. |
| Umlagerung | Aktive Belegungen im Adminbereich verschieben; belegte Ziele tauschen die Belegungen, beide Bewegungen werden historisiert. Reservierte oder inaktive Ziele sind ausgeschlossen. |
| Fahrzeughersteller | Auswahlliste im Adminbereich verwalten; die Änderung gilt für Neueinlagerung und Radwechsel. |
| Lagerbewegungen | Anzeige lange unveränderter Belegungen oben rechts, mit einstellbarer Frist und seitenweise ladbarer Detailübersicht. |
| CSV-Import | Alte Vorgänge mit Vorschau importieren, als CSV-Archiv durchsuchen und Originaldateien aufbewahren. |
| Etikettendruck | USB-Druck über lokales CUPS für ARGOX OS-214EX PRO; 78 × 51-mm-Vorlage, Testdruck und automatische Aufträge nach Einlagerung/Radwechsel. |
| Backups | Vollständige Datenbank als ZIP herunterladen, inklusive offline lesbarer HTML-Übersicht und JSON-Export. |
| Softwareupdates | Konfigurierbares öffentliches GitHub-Repository prüfen und stabile Releases nach vollständigem Backup über einen geschützten systemd-Helfer installieren; mit Versions- und Healthcheck sowie automatischem Rückfall. |
| Administration | Backups, Lagerplätze, Zubehörlisten, anpassbare Fahrzeughersteller, passwortgeschützter PDF-Designer, Etikettendrucker und Softwareupdates. |

Aktive Belegungen und Reservierungen dürfen sich nicht überschneiden. Diese Regel
wird auch in der Datenbank abgesichert. Die Ausgangskonfiguration enthält 640 Lagerplätze in den Bereichen
**C1, C2, C3, C4, OL und OR**. Weitere Lagerorte und Zahlenbereiche sind im Adminbereich verwaltbar.

Die Aufbewahrungsorte für Zubehör sind unter **Administration → Zubehör** bearbeitbar.
Die Fahrzeugherstellerliste lässt sich unter **Administration → Fahrzeuge** bearbeiten;
sie enthält unter anderem Mitsubishi und gilt für Neueinlagerung und Radwechsel.
Fahrzeugmodelle bleiben Freitext; Reservierungen benötigen keine Fahrzeugauswahl.
Weitere Auswahllisten, etwa Reifen- und Felgenarten, sind weiterhin fest vorgegeben.
Beim Radwechsel bleibt der Lagerplatz dem Kunden zugeordnet. Der bisher gelagerte
Satz wird abgelöst und der andere Satz auf demselben Platz eingelagert. Der
Tausch erzeugt nur einen Radwechsel-Eintrag, keine Auslagerung. Frühere Angaben
bleiben in der Historie erhalten.

## Schnellstart

### Eine Datei herunterladen und starten (Linux-PC oder Raspberry Pi)

Jedes stabile Release enthält eine Datei für Standard-Linux-PCs (**AMD64/x86-64**)
und eine für den Raspberry Pi (**ARM64**). Go, Git und ein Frontend-Build sind nicht
erforderlich.

**Standard-Linux-PC:**

```sh
curl --fail --location \
  https://github.com/karst3nl/reifenapp-2/releases/latest/download/reifenapp-linux-amd64 \
  --output reifenapp
```

**Raspberry Pi OS 64-bit:**

```sh
curl --fail --location \
  https://github.com/karst3nl/reifenapp-2/releases/latest/download/reifenapp-linux-arm64 \
  --output reifenapp
```

Danach auf beiden Systemen:

```sh
chmod +x reifenapp
./reifenapp
```

Beim ersten Start fragt die App nach dem gewünschten Datenordner, legt ihn bei
Bedarf an, initialisiert die Datenbank und startet anschließend direkt den Server.
Die Auswahl wird für den nächsten Start gespeichert und lässt sich mit
`./reifenapp --setup` ändern. Ein Ordner auf der externen SSD kann direkt als
`/mnt/reifenapp-ssd/reifenapp` angegeben werden. Für einen Start ohne dauerhafte
Änderung der Auswahl: `./reifenapp --data-dir /pfad/zum/datenordner`.

Öffne anschließend **[http://127.0.0.1:8080](http://127.0.0.1:8080)** auf dem
jeweiligen Rechner. Für den Zugriff aus dem Werkstattnetz mit
`./reifenapp --addr 0.0.0.0:8080` starten.
Details zu Datenpfaden, SSD und Backup: [Ein-Datei-Start](docs/einfacher-start.md).
Für automatischen Start nach einem Neustart stattdessen die
[systemd-Einrichtung](docs/setup-systemdienst-ssd.md) verwenden.

### Server nach dem Schließen des Terminals weiterlaufen lassen

Führe zuerst wie oben beschrieben den interaktiven Erststart aus und wähle den
Datenordner. Danach kannst du den Server mit **Strg+C** beenden und auf beiden
Linux-Varianten im Hintergrund starten:

```sh
nohup ./reifenapp --addr 0.0.0.0:8080 > "$HOME/reifenapp.log" 2>&1 &
echo $! > "$HOME/reifenapp.pid"
curl --fail http://127.0.0.1:8080/api/health
```

Der Prozess bleibt nach dem Schließen des Terminals bzw. der SSH-Sitzung aktiv.
Logs findest du mit `tail -f "$HOME/reifenapp.log"`. Zum kontrollierten Beenden:

```sh
kill "$(cat "$HOME/reifenapp.pid")"
rm -f "$HOME/reifenapp.pid"
```

Diese einfache Variante startet nach einem Neustart oder Absturz nicht automatisch
neu. Für den dauerhaften Serverbetrieb auf einem **Raspberry Pi** daher stattdessen
den systemd-Dienst installieren:

```sh
sudo ./reifenapp --install
sudo systemctl status reifenapp.service --no-pager
```

Der Dienst läuft ohne offenes Terminal und startet nach dem Pi-Neustart automatisch.
Er verwendet `/var/lib/reifenapp` als Datenverzeichnis; ein zuvor mit `--data-dir`
gewählter Bestand wird nicht automatisch übernommen. Für Daten und Backups auf der
externen SSD einschließlich Mounts und Autostart verwende die
[Setup-Anleitung für systemd und SSD](docs/setup-systemdienst-ssd.md).

### Entwicklungsdaten oder eigene Daten

| Startbefehl | Datenbank | Inhalt beim ersten Start |
| --- | --- | --- |
| `go run . -dev` | `data/development.sqlite` | Klar gekennzeichnete, fiktive Beispieldaten |
| `go run .` | `data/reifenapp.sqlite` | Leere Datenbank für eigene Einträge |

Bestehende Datenbanken werden weder zurückgesetzt noch erneut mit Beispielen
befüllt. Beide Betriebsarten verwenden getrennte Datenbanken. Entwicklungsdaten
gehören nicht in die produktive Datenbank.

### Administration einrichten

Öffne **Administration** und melde dich bei einer neuen Datenbank mit dem festen
Benutzernamen `admin` und dem Startpasswort `Reifenapp-Start2026!` an.
Beim ersten Login musst du ein eigenes Passwort festlegen, bevor der Adminbereich
freigeschaltet wird. Es wird ausschließlich als bcrypt-Hash lokal gespeichert.

Nach dem Login wählst du zwischen **Lagerplätze**, **Umlagerung**, **PDF-Editor**, **Backup**, **CSV-Import**, **Zubehör**, **Fahrzeuge**, **Softwareupdate** und **Etikettendrucker**.
Unter [Backup](docs/backups.md) kannst du die komplette Datenbank herunterladen,
die HTML-Übersicht ansehen und ein ZIP-Backup in einer noch leeren Neuinstallation
im Adminbereich laden.
Die [Lagerplatzverwaltung](docs/lagerplaetze.md) zeigt die Belegung und erlaubt neue
Lagerorte sowie Änderungen der Nummernbereiche.

Im [PDF-Designer](docs/pdf-designer.md) kannst du A4-Vorlagen für die einzelnen
Vorgänge gestalten, testen und aktivieren. Das Raster dient nur als Gestaltungshilfe
und wird nicht mitgedruckt. Belege tragen das Vorgangsdatum; ältere Vorgänge ohne
lesbares Datum werden als **Nicht erfasst** gekennzeichnet.

Unter **Fahrzeuge** pflegst du die Herstellerliste für Neueinlagerung und Radwechsel.
Fahrzeugmodelle bleiben Freitext. Unter **Softwareupdate** legst du das öffentliche
GitHub-Repository fest (Standard: `karst3nl/reifenapp-2`) und prüfst stabile
`vMAJOR.MINOR.PATCH`-Releases. Erst nach deiner Bestätigung erstellt der
geschützte Systemdienst ein vollständiges Backup, installiert die neue ARM64-Datei,
führt Migrationen aus und prüft Version und Health-Endpunkt. Schlägt der Start fehl,
wird der vorherige Stand wiederhergestellt. Details:
[Raspberry Pi und Updates](docs/raspberry-pi.md#5-stabile-github-updates-im-adminbereich).

Alte Exporte lassen sich unter **CSV-Import** nach einer Vorschau übernehmen.
Die Einträge sind in Suche und Historie als **CSV-Import** markiert. Aktuelle
Lagerbelegungen bleiben unverändert. [Importanleitung und Dateiformat](docs/csv-import.md).

Die Startseite zeigt oben rechts die Zahl **reservierter** und **freier**
Lagerplätze. Berücksichtigt werden nur aktive Lagerplätze und aktuelle Belegungen
bzw. Reservierungen. Die Zähler aktualisieren sich nach Vorgängen, bei Rückkehr
zur Seite und jede Minute automatisch.

Die Anzeige **Ohne Bewegung** oben rechts meldet belegte Plätze ohne erfasste
Einlagerung oder Radwechsel seit standardmäßig **12 Monaten**. Der Zähler wird
getrennt und speicherschonend ermittelt; ein Klick zeigt Kunde, Kennzeichen und
letzte Bewegung seitenweise. Unter **Administration → Lagerplätze** lässt sich die
Frist zwischen 1 und 120 Monaten einstellen. Freie Plätze, Reservierungen und
CSV-Archivdaten lösen keine Meldung aus. Bestände ohne verlässlichen
Bewegungszeitpunkt werden separat als unklar gezählt.

Für den USB-Etikettendruck bietet **Administration → Etikettendrucker** eine eigene
78 × 51-mm-Vorlage, Druckerauswahl, Testdruck und Auftragsübersicht. Die Automatik
ist zunächst deaktiviert. Vor Aktivierung CUPS und den passenden Argox-Treiber
einrichten und einen Ausdruck am Gerät prüfen. [Einrichtung und Druckablauf](docs/etikettendrucker.md).

### Raspberry Pi als Werkstattserver

Für den Betrieb ohne Bildschirm gibt es eine [vollständige SSH-Anleitung](docs/raspberry-pi.md)
mit systemd-Autostart, stabiler LAN-Adresse, getrenntem Datenverzeichnis, GitHub-Updates,
Backups und kontrolliertem Rückfall. Die stabile `reifenapp-linux-arm64`-Datei enthält
Webdateien, Migrationen, PDF-Schriften und Installationsvorlagen; `--install` richtet
Dienstbenutzer, Datenverzeichnisse, systemd-Dienste und den geschützten Update-Helfer
ein. Dienstvorlagen und Update-Skript liegen unter [`deploy/`](deploy/). Der Dienst
läuft auch nach dem Abmelden und startet beim Pi-Neustart.

Bei **Neueinlagerung und Radwechsel** sind die Zubehörangaben Pflicht: Für Radkappen,
Radschrauben und Felgenschloss jeweils ausdrücklich „Vorhanden“ oder „Nicht vorhanden“
auswählen. Bei vorhandenem Zubehör ist ein Aufbewahrungsort aus dem Dropdown nötig.
Die Listen lassen sich unter **Administration → Zubehör** bearbeiten.
[Zubehörlisten und Pflichtangaben](docs/zubehoer.md).

## Aktualisieren

**Pi-Installation:** Im Adminbereich unter **Softwareupdate → Version prüfen** eine
neue stabile Version suchen und nach dem angezeigten Backup-Hinweis installieren.
Währenddessen ist die App kurz nicht erreichbar; die Seite lädt nach erfolgreichem
Neustart neu. Ablauf, Logs und manueller Rückfall stehen in der
[Raspberry-Pi-Anleitung](docs/raspberry-pi.md#5-stabile-github-updates-im-adminbereich).

Die folgenden Befehle gelten für eine Quellcode-Installation auf dem Entwicklungs-
oder Desktoprechner. Beende den laufenden Server mit **Strg+C** und prüfe eigene
Codeänderungen mit `git status`, bevor du aktualisierst:

```sh
git fetch origin
git switch main
git pull --ff-only origin main
go run . -dev -migrate
```

Für die Datenbank mit eigenen Einträgen stattdessen `go run . -migrate` verwenden.
Ein erforderliches Schema-Upgrade läuft erst nach Integritätsprüfung und
automatischem, konsistentem Backup. Alle anderen Prozesse mit Zugriff auf diese
Datenbank müssen vorher beendet sein. Anschließend genügt wieder der normale
Startbefehl. Details: [Betrieb und API](docs/betrieb-und-api.md).

## Daten bleiben lokal

SQLite-Datenbanken, WAL-/SHM-Dateien, Backups, lokale Konfigurationen und Geheimnisse
sind über `.gitignore` vom Repository ausgeschlossen. Die App speichert ihre
Laufzeitdaten im Verzeichnis `data/`.

Der Server lauscht standardmäßig nur auf `127.0.0.1`. Der Admin-Login schützt den
Adminbereich; die normalen Werkstattfunktionen haben derzeit keinen Login.
LAN-Betrieb braucht daher ein passend abgesichertes Werkstattnetz. Eine öffentliche
Internetbereitstellung ist nicht der vorgesehene Betriebsmodus.

Der Betrieb als headless Server auf einem **Raspberry Pi 3 B/B+ mit 1 GB RAM** ist
mit einer einzelnen ARM64-Release-Datei, systemd-Installation und begrenzter Go-
Parallelität vorbereitet. Suche, Warnungen und Lagerbewegungen laden Ergebnisse
seitenweise. Softwareupdates werden im Adminbereich nach einem vollständigen Backup
angestoßen; nur die ausdrückliche Update-Prüfung kontaktiert GitHub. Die Anwendung
ist auf echter Pi-3-Hardware noch nicht geprüft; Neustart, Speicherverhalten,
LAN-Zugriff und Etikettendruck vor Ort testen.

## Entwicklung

Ein Go-Webserver liefert API und eingebettete Webdateien aus. SQLite verwendet
WAL und versionierte SQL-Migrationen; erfolgreiche Vorgänge und ihre
Historienschnappschüsse werden gemeinsam gespeichert.

```text
main.go                 Einstiegspunkt, Konfiguration und Webserver
internal/               Datenbank, HTTP-Handler, Modelle, PDF-Erzeugung und Release-Updater
web/                    HTML, CSS und Vanilla JavaScript
migrations/             Versionierte SQL-Migrationen
docs/                   Anleitungen, Projektübersicht und Prüfberichte
deploy/                 systemd-Dienste, Path-Trigger, root-geschützter Release-Updater und Entwickler-Update-Skript
.github/                Release-Workflow für stabile AMD64- und ARM64-Dateien aus Tags
AGENTS.md               Arbeitsregeln für Beiträge
data/                   Lokale Laufzeitdaten, nicht versioniert
```

Prüfungen und Build aus dem Repository-Stamm:

```sh
go test ./...
go test -race ./...
go vet ./...
go build -o bin/reifenapp .
```

Automatisierte Tests verwenden temporäre Datenbanken und ausschließlich fiktive Daten.

## Dokumentation

- [Anforderungsabgleich und Prüfung vor main-Übernahme](docs/pruefung-main.md)

- [Raspberry Pi: SSH, Autostart, LAN und GitHub-Updates](docs/raspberry-pi.md)
- [USB-Etikettendrucker einrichten](docs/etikettendrucker.md)

- [Backups herunterladen, lesen und wiederherstellen](docs/backups.md)
- [Saisonanzeige und Zählweise](docs/saison.md)
- [Historie verwenden](docs/historie.md)
- [Betrieb, Datenbank und HTTP-API](docs/betrieb-und-api.md)
- [Lagerorte und Nummernbereiche verwalten](docs/lagerplaetze.md)
- [PDF-Designer und Admin-Einrichtung](docs/pdf-designer.md)
- [Kennzeichen und Landkreis-Auswahl](docs/kennzeichen.md)
- [Fachliche Projektübersicht](docs/projektuebersicht.md) – enthält auch geplante Funktionen
- [Prüfberichte zur Beta](docs/pruefung-beta-formular.md)

## Mitmachen

Fehler gefunden oder eine Idee? Erstelle ein
[Issue](https://github.com/karst3nl/reifenapp-2/issues) mit einer nachvollziehbaren
Beschreibung. Pull Requests bitte gegen **`beta`** richten.

Lies vor Änderungen die [Arbeitsregeln](AGENTS.md), halte Beiträge überschaubar
und führe passende Tests aus. Das bestehende Oberflächendesign bleibt ohne
abgesprochene Änderung erhalten. Verwende in Tests, Screenshots und Fehlerberichten
nur fiktive Daten; veröffentliche keine Kundendaten, Datenbanken, Backups oder Zugangsdaten.

## Lizenz

Der Projektcode steht unter der [MIT-Lizenz](LICENSE) und kann auch kommerziell
verwendet, verändert und weitergegeben werden. Urhebervermerk und Lizenztext müssen
erhalten bleiben. Bibliotheken und eingebettete Schriften unterliegen ihren
eigenen Lizenzen: [Hinweise zu Drittanbietern](THIRD_PARTY_NOTICES.md).
