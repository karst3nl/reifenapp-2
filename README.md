<div align="center">

# Reifenapp 2.0

**Reifenlager verwalten. Lokal arbeiten. Daten selbst behalten.**

Kunden, Fahrzeuge und Radsätze einlagern, Saisonwechsel buchen und jeden Vorgang
nachvollziehbar dokumentieren – als lokale Webanwendung für Kfz-Werkstätten,
ohne Cloud und ohne Abo.

[Funktionen](#funktionen) · [Screenshots](#screenshots) · [Schnellstart](#schnellstart) · [Lagerlogik](#lagerlogik) · [Dokumentation](#dokumentation)

[![Release](https://img.shields.io/github/v/release/karst3nl/reifenapp-2?label=Release&color=2ea44f)](https://github.com/karst3nl/reifenapp-2/releases/latest)
[![CI](https://github.com/karst3nl/reifenapp-2/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/karst3nl/reifenapp-2/actions/workflows/ci.yml)
[![Go](https://img.shields.io/badge/Go-%E2%89%A51.23-00ADD8)](go.mod)
[![SQLite](https://img.shields.io/badge/SQLite-WAL-003B57)](docs/betrieb-und-api.md)
[![Linux](https://img.shields.io/badge/Linux-ARM64%20%7C%20AMD64-555)](docs/raspberry-pi.md)
[![AGPL-3.0](https://img.shields.io/badge/Lizenz-AGPL--3.0-2ea44f)](LICENSE)

<img src="docs/images/startseite.png" alt="Startseite von Reifenapp 2.0 mit fiktiven Testdaten" width="920">

</div>

## Was ist Reifenapp?

Reifenapp 2.0 ist die Lagerverwaltung für Reifen- und Radsätze einer Kfz-Werkstatt.
Sie läuft als ein einzelner Go-Prozess auf einem Linux-Rechner – im Dauerbetrieb
auf einem Raspberry Pi – und wird von den Mitarbeitern im Browser bedient.

- **Lokal:** SQLite-Datenbank, Backups und PDF-Vorlagen bleiben auf dem eigenen Gerät.
- **Schnell:** Suche nach Kunde, Kennzeichen oder Lagerplatz; Vorgänge in wenigen Schritten.
- **Nachvollziehbar:** Jede Einlagerung, jeder Wechsel und jede Auslagerung bleibt in der Historie.
- **Einfach:** Eine Programmdatei, kein Datenbankserver, kein Frontend-Build.

## Highlights

- **Interaktive Vorgänge:** Neueinlagerung, Reservierung, Radwechsel und Auslagerung als geführte Seiten, mit optionalen Hinweisen je Vorgang.
- **Klare Navigation:** Globale Taskleiste mit Lagerdaten, Home-Button und Systemstatus auf jeder Seite; app-eigene Auswahlfelder mit Tastatur- und ARIA-Unterstützung.
- **Administration:** Gruppierte Seitenleiste am Desktop, umbrechende Navigation auf Mobilgeräten und vereinheitlichte Formulare, Karten und Tabellen.
- **Schriftbild:** Open Sans wird lokal mit ausgeliefert; zur Laufzeit werden keine externen Schriftanbieter benötigt.
- **Lagerplatz-Aktionen:** Freie und reservierte Plätze direkt aus der Übersicht bearbeiten.
- **Inventur:** Druckbare Checkliste für belegte, reservierte und freie Plätze; Ergebnisse anschließend Platz für Platz erfassen und als PDF dokumentieren.
- **Mitarbeiter & Erfolge:** Statistik, Rangliste, Erfolge, Saison-Korrekturen sowie Löschen und Wiederherstellen mit erhaltener Historie.
- **Drucken:** A4-Belege auf Wunsch automatisch über einen lokalen USB-CUPS-Drucker, eigener PDF-Designer, optionaler Etikettendruck und manueller Nachdruck aus Suche und Historie.
- **Benachrichtigungscenter:** Aufklappbares Center an der Systemkachel auf allen Seiten mit getrennten App-Warteschlangen für Etiketten- und Belegdruck, Druckerstatus und aktuellen Hinweisen.
- **Reifenlauf:** Optionales Mini-Spiel für die Startseite mit Mitarbeiter-Bestenliste und Mainz-Bilddiashow, über den Overlay-Manager einblendbar.
- **Raspberry Pi:** SSD-Installer, systemd-Autostart, Systemstatus-Kachel und stabiler GitHub-Updater.

## Screenshots

| Startseite | Lagerplatz-Aktionen |
| --- | --- |
| ![Startseite](docs/images/startseite.png) | ![Freie und reservierte Plätze mit Aktionsauswahl](docs/images/kapazitaet-aktionen.png) |

| Interaktive Neueinlagerung | Interaktiver Radwechsel |
| --- | --- |
| ![Interaktive Neueinlagerung](docs/images/interaktive-neueinlagerung.png) | ![Interaktiver Radwechsel](docs/images/interaktiver-radwechsel.png) |

| Mitarbeiter im Adminbereich | Rangliste & Erfolge |
| --- | --- |
| ![Mitarbeiterverwaltung](docs/images/mitarbeiter-admin.png) | ![Rangliste und Erfolge](docs/images/rangliste-erfolge.png) |

<details>
<summary>Mobile Ansicht anzeigen</summary>

<img src="docs/images/startseite-mobil.png" alt="Mobile Startseite" width="360">

</details>

## Schnellstart

### Produktivbetrieb auf dem Raspberry Pi

Empfohlen für die Werkstatt: eine ARM64-Datei und der geführte Installer.

```sh
curl --fail --location \
  https://github.com/karst3nl/reifenapp-2/releases/latest/download/reifenapp-linux-arm64 \
  --output reifenapp
chmod +x reifenapp
lsblk -f
sudo ./reifenapp --install --data-device /dev/sda1
```

`/dev/sda1` durch die erkannte SSD-Partition ersetzen. Der Installer richtet
SSD-Mount, Datenordner, systemd-Autostart, Backups, Update-Helfer und Healthcheck
ein. Danach ist die App über die angezeigte Adresse erreichbar – üblicherweise
`http://reifenapp.local:8080` oder `http://PI-IP:8080`.

→ [Raspberry Pi: Produktivbetrieb mit SSD und systemd](docs/raspberry-pi.md)

### Test auf Linux oder Raspberry Pi

Ein Befehl legt einen löschbaren Testordner an, lädt die passende Datei und
startet den Server:

```sh
curl --fail --location \
  https://raw.githubusercontent.com/karst3nl/reifenapp-2/main/scripts/test-reifenapp.sh \
  --output test-reifenapp.sh
chmod +x test-reifenapp.sh
./test-reifenapp.sh
```

Später `./test-reifenapp.sh --update` für die neueste Version und
`./test-reifenapp.sh --reset` zum Löschen. Der Server läuft auf
**http://127.0.0.1:8080**.

→ [Direktstart ohne systemd](docs/einfacher-start.md)

### Erste Anmeldung

Administration öffnen, Benutzer `admin`, Startpasswort `Reifenapp-Start2026!`.
Beim ersten Login muss ein eigenes Passwort gesetzt werden.

→ [Erste Anmeldung](docs/erste-anmeldung.md)

## Funktionen

| Bereich | Was die App abdeckt |
| --- | --- |
| **Lagern** | Neueinlagerung, Reservierung, Radwechsel, Auslagerung und Lagerplatzänderung im Bestand – mit Platzprüfung, Historie und optionalen Hinweisen. Radwechsel, Neueinlagerung, Reservierung und Auslagerung laufen über eigene interaktive Seiten. Radsätze ohne Felgen werden als vier lose Reifen geführt. |
| **Finden** | Schnellsuche nach Kunde, Kennzeichen, Lagerplatz und Vorgang; Reifenart und Hinweise sind ohne Aufklappen sichtbar, der neueste Treffer ist hervorgehoben. Kunden-, Fahrzeug- und Platzverlauf sowie anklickbare Zähler für freie und reservierte Plätze inklusive Aktionsauswahl. |
| **Auswerten** | Saisonfortschritt inklusive CSV-Radwechseln, frei konfigurierbarer Saisonbereich, kompaktes Mitarbeiterdiagramm mit eigenen Farben, Rangliste und Erfolgsliste je Saison oder Allzeit, Reifenwarnungen aus Profiltiefe und Hinweisen, lange unveränderte Belegungen und Lagerplatzstatistik. |
| **Drucken** | Einseitige DIN-A4-Belege, optionaler automatischer Belegdruck über eine eigene CUPS-Warteschlange, eigener PDF-Designer, optionaler 78 × 51-mm-Etikettendruck sowie manueller Nachdruck von Etiketten und optional Belegen aus Suche und Historie. |
| **Verwalten** | Lagerorte und Nummernbereiche, Inventurrunden mit PDF-Checkliste und Ergebnis-PDF, Saisonzeitraum, Mitarbeiter mit KPI-Karten, Detailansicht, Saison-Korrekturen, Löschen/Wiederherstellen und Erfolgs-Reset, Startseiten-Buttons inklusive optionalem Reifenlauf, Erfolge, Zubehörlisten, Fahrzeughersteller, Bestand bearbeiten/löschen und rückgängig machen, Overlay-Farben, CSV-Import inklusive Zubehör und vollständige Backups. |
| **Aktualisieren** | Stabile GitHub-Releases mit Backup, Healthcheck und automatischem Rückfall auf dem Raspberry Pi. |

## Lagerlogik

Ein Lagerplatz besteht aus **Lagerort** und **Nummer**, zum Beispiel `C1.2`.
Die Ausgangskonfiguration enthält 640 Plätze in den Bereichen **C1, C2, C3, C4,
OL und OR**. Weitere Lagerorte und Nummernbereiche lassen sich im Adminbereich
anlegen und ändern.

| Vorgang | Wirkung auf den Lagerplatz | Historie |
| --- | --- | --- |
| **Neueinlagerung** | belegt einen freien Platz; eine passende Reservierung wird übernommen | Einlagerung |
| **Reservierung** | sperrt einen freien Platz für Kunde und Kennzeichen | Reservierung |
| **Radwechsel** | tauscht den eingelagerten Satz gegen den anderen Satz desselben Kunden | Radwechsel |
| **Auslagerung** | gibt den Platz wieder frei | Auslagerung |
| **Umlagerung** | trägt einen belegten Radsatz direkt auf einen anderen Platz um; belegte Ziele werden vorübergehend doppelt belegt | Umlagerung |
| **Bestand bearbeiten** | ändert Daten oder den Lagerplatz; belegte oder reservierte Ziele werden hier weiterhin abgewiesen | Umlagerung |

Wichtige Regeln:

- Reservierungen sind pro Platz eindeutig, und ein Radsatz darf nur einen aktiven Anspruch haben. Eine **Umlagerung** darf einen belegten oder reservierten Zielplatz bewusst doppelt belegen; ein Admin löst diese Doppelbelegung später durch Löschen eines Eintrags auf.
- Eine Reservierung wird bei der Einlagerung nur übernommen, wenn **Kundenname und Kennzeichen** übereinstimmen.
- Beim **Radwechsel** bleibt der Platz dem Kunden zugeordnet. Der bisherige Satz wird abgelöst, der neue Satz eingelagert; es entsteht genau ein Radwechsel-Eintrag, keine zusätzliche Auslagerung.
- Beim **Verkleinern eines Nummernbereichs** bleiben alte Platzkennungen für die Historie erhalten und werden nur deaktiviert. Belegte oder reservierte Plätze dürfen nicht wegfallen.
- **Saison:** Standardmäßig Winter vom 1. Oktober bis 31. März und Sommer vom 1. April bis 30. September (Europe/Berlin). Im Adminbereich lässt sich ein fester, einschließlich begrenzter Saisonbereich mit eigener Bezeichnung setzen; außerhalb dieses Bereichs gibt es keine aktive Saison. Der Zähler betrachtet nur den aktuellen Bestand.
- **Ohne Bewegung:** Standardmäßig 12 Monate; die Frist ist zwischen 1 und 120 Monaten einstellbar.

Mehr Details: [Lagerlogik](docs/lagerlogik.md) · [Lagerplätze](docs/lagerplaetze.md)

## Technik

- **Backend:** Go ≥ 1.23 mit `net/http`, ohne Web-Framework.
- **Datenbank:** SQLite im WAL-Modus, versionierte SQL-Migrationen, Fremdschlüssel und transaktionale Vorgänge.
- **Frontend:** eingebettetes HTML, CSS und Vanilla JavaScript; kein Build-Schritt. Einheitliche Auswahlfelder und eine feste Taskleiste auf allen Seiten.
- **Auslieferung:** eine Binärdatei für Linux ARM64 und AMD64, inklusive Webdateien, Migrationen und PDF-Schriften.

```text
main.go        Start, Flags und HTTP-Routen
internal/      Datenbank, Handler, Modelle, PDF und Updater
web/           Oberfläche (HTML, CSS, JavaScript)
migrations/    Versionierte SQL-Migrationen
docs/          Dokumentation und Screenshots
deploy/        systemd- und Update-Vorlagen
scripts/       Startskript, Prüfungen und Screenshot-Hilfen
```

Entwicklung:

```sh
go test ./...
go test -race ./...
go vet ./...
go build -o bin/reifenapp .
```

→ [Technik](docs/technik.md) · [Entwicklung](docs/entwicklung.md) · [Betrieb und HTTP-API](docs/betrieb-und-api.md)

## Dokumentation

Alle Anleitungen und Betriebsdetails:
**[Dokumentations-Wiki](https://github.com/karst3nl/reifenapp-2/wiki)**

Die Wiki-Seiten werden aus den Dateien unter [`docs/`](docs/README.md) gepflegt.

| Thema | Einstieg |
| --- | --- |
| Benutzerhandbuch | [PDF für den Werkstattalltag](docs/handbuch/reifenapp-handbuch.pdf) |
| Installation & Betrieb | [Raspberry Pi](docs/raspberry-pi.md) · [Direktstart](docs/einfacher-start.md) · [Softwareupdates](docs/softwareupdates.md) · [Backups](docs/backups.md) |
| Bedienung | [Oberfläche & Navigation](docs/oberflaeche.md) · [Interaktive Vorgänge](docs/interaktive-vorgaenge.md) · [Radwechsel](docs/interaktiver-radwechsel.md) · [Mitarbeiter](docs/mitarbeiter.md) · [Erfolge](docs/erfolge.md) · [Historie](docs/historie.md) · [Saison](docs/saison.md) |
| Administration | [Lagerplätze](docs/lagerplaetze.md) · [Inventur](docs/inventur.md) · [Saison](docs/saison.md) · [PDF-Designer](docs/pdf-designer.md) · [Etikettendruck](docs/etikettendrucker.md) · [Belegdruck](docs/belegdrucker.md) · [CSV-Import](docs/csv-import.md) · [Zubehör](docs/zubehoer.md) · [Kennzeichen](docs/kennzeichen.md) |
| Technik | [Technik](docs/technik.md) · [Entwicklung](docs/entwicklung.md) · [Performance](docs/performance.md) · [Betrieb & API](docs/betrieb-und-api.md) |

## Mitmachen

Fehler oder Ideen als [Issue](https://github.com/karst3nl/reifenapp-2/issues)
melden. Pull Requests sind willkommen. Vor Änderungen
[CONTRIBUTING.md](CONTRIBUTING.md) und [AGENTS.md](AGENTS.md) lesen.
In Tests, Screenshots und Fehlerberichten nur **fiktive Daten** verwenden.

Sicherheitslücken bitte vertraulich über [SECURITY.md](SECURITY.md) melden.
Änderungen an der App: [CHANGELOG.md](CHANGELOG.md).

## Lizenz

Reifenapp 2.0 steht unter der
[GNU Affero General Public License v3.0 oder später](LICENSE).
Copyright (C) 2026 karst3nl and contributors.

Die AGPL verlangt, dass Nutzer, die die Anwendung über ein Netzwerk verwenden,
den Quellcode der eingesetzten Version erhalten können. Deshalb verlinkt jede
Seite auf „Lizenz & Quellcode“ (`/lizenz.html`) mit den vollständigen
Lizenztexten; derselbe Text ist unter `/LICENSE` und
`/THIRD_PARTY_NOTICES.md` abrufbar. Der Quellcode liegt unter
<https://github.com/karst3nl/reifenapp-2>, die Binärdateien geben Lizenz und
Dritthinweise zusätzlich mit `reifenapp -license` aus.

Hinweise zu eingebetteten Bibliotheken und Schriften:
[THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
