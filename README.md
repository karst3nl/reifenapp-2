<div align="center">

# Reifenapp 2.0

**Reifenlager verwalten. Lokal arbeiten. Daten selbst behalten.**

Kunden, Fahrzeuge und Radsätze einlagern, Saisonwechsel buchen und jeden Vorgang
nachvollziehbar dokumentieren – als lokale Webanwendung für Kfz-Werkstätten,
ohne Cloud und ohne Abo.

[Funktionen](#funktionen) · [Ablauf](#so-funktioniert-es) · [Lagerlogik](#lagerlogik) · [Schnellstart](#schnellstart) · [Dokumentation](docs/README.md)

[![MIT-Lizenz](https://img.shields.io/badge/Lizenz-MIT-2ea44f)](LICENSE)
[![Go](https://img.shields.io/badge/Go-%E2%89%A51.23-00ADD8)](go.mod)
[![SQLite](https://img.shields.io/badge/SQLite-WAL-003B57)](docs/betrieb-und-api.md)
[![Linux](https://img.shields.io/badge/Linux-ARM64%20%7C%20AMD64-555)](docs/raspberry-pi.md)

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

## Funktionen

| Bereich | Was die App abdeckt |
| --- | --- |
| **Lagern** | Neueinlagerung, Reservierung, Radwechsel, Auslagerung und Lagerplatzänderung im Bestand – mit Platzprüfung und Historie. Radwechsel, Neueinlagerung, Reservierung und Auslagerung laufen über eigene interaktive Seiten. |
| **Finden** | Schnellsuche nach Kunde, Kennzeichen, Lagerplatz und Vorgang; der neueste Treffer ist hervorgehoben. Kunden-, Fahrzeug- und Platzverlauf sowie anklickbare Zähler für freie und reservierte Plätze inklusive Aktionsauswahl. |
| **Auswerten** | Saisonfortschritt inklusive CSV-Radwechseln, kompaktes Mitarbeiterdiagramm mit eigenen Farben, Rangliste und Erfolgsliste je Saison oder Allzeit, Reifenwarnungen aus Profiltiefe und Hinweisen, lange unveränderte Belegungen und Lagerplatzstatistik. |
| **Drucken** | Einseitige DIN-A4-Belege, eigener PDF-Designer mit fensterangepasster Ansicht und optionaler 78 × 51-mm-Etikettendruck über CUPS. |
| **Verwalten** | Lagerorte und Nummernbereiche, Mitarbeiter mit KPI-Karten, Detailansicht, frei einstellbarer Gesamt-Vorgänge-Anzeige und Erfolgs-Reset, Startseiten-Buttons, Erfolge, Zubehörlisten, Fahrzeughersteller, Bestand bearbeiten/löschen und rückgängig machen, Overlay-Farben, CSV-Import inklusive Zubehör und vollständige Backups. |
| **Aktualisieren** | Stabile GitHub-Releases mit Backup, Healthcheck und automatischem Rückfall auf dem Raspberry Pi. |

Der Startseiten-Button **Radwechsel** öffnet den interaktiven Ablauf in fünf
Schritten auf `/wheel-change.html`; am Ende steht ein PDF-Beleg bereit. Denselben
Standard nutzen **Neueinlagerung** (`/storage.html`), **Reservierung**
(`/reservation.html`) und **Auslagerung** (`/release.html`). Unter
**Administration → Overlay** lassen sich die Farben der Suchtreffer-Hervorhebung
und der Lagerplatz-Kennzeichnung anpassen. Im selben Reiter lassen sich die
Startseiten-Buttons verschieben, ergänzen, umbenennen, mit Icon versehen und
ausblenden. Die Startseite zeigt nur das kompakte Mitarbeiterdiagramm; Erfolge
stehen in der Rangliste und im Adminbereich. Die Mitarbeitertabelle bietet eine
frei einstellbare Anzeige der Gesamt-Vorgänge und einen Erfolgs-Reset je
Mitarbeiter.

Für Neueinlagerung und Radwechsel werden beide Achsen mit Reifengröße und
Profiltiefe erfasst. Zubehör wie Radkappen, Radschrauben und Felgenschloss ist
ausdrücklich als vorhanden oder nicht vorhanden anzugeben. Reifenwarnungen nutzen
die Schwellen **Sommer ≤ 3 mm** und **Winter/Ganzjahr ≤ 4 mm**. Zusätzlich zählt
jeder nichtleere Eintrag im Feld **Hinweise/Bemerkungen** als Reifenwarnung.

## So funktioniert es

```mermaid
flowchart LR
    K[Kunde und Fahrzeug] --> E[Radsatz einlagern]
    E --> S{Saisonwechsel?}
    S -->|ja| W[Radwechsel auf demselben Platz]
    S -->|nein| A[Auslagern]
    W --> H[Historie und Beleg]
    A --> H
    E -.-> H
```

1. **Kunde und Fahrzeug erfassen** – Name, Kennzeichen, Marke und Modell.
2. **Radsatz einlagern** – Lagerplatz prüfen, Reifendaten und Zubehör erfassen.
3. **Saisonwechsel buchen** – Sommer- und Winterradsatz werden auf demselben Platz getauscht.
4. **Auslagern oder reservieren** – freie Plätze vormerken, Belegungen freigeben, Vorgänge nachdrucken.

Jeder erfolgreiche Vorgang erzeugt einen unveränderlichen Historieneintrag,
erfasst den ausführenden Mitarbeiter und einen druckbaren A4-Beleg.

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
| **Lagerplatzwechsel** | im Bestand bearbeiten; belegte oder reservierte Ziele werden abgewiesen | Umlagerung |

Wichtige Regeln:

- Pro Platz ist immer nur **ein aktiver Anspruch** möglich – entweder Belegung oder Reservierung. Das sichert die Datenbank mit einem eindeutigen Index ab, nicht nur die Oberfläche.
- Eine Reservierung wird bei der Einlagerung nur übernommen, wenn **Kundenname und Kennzeichen** übereinstimmen.
- Beim **Radwechsel** bleibt der Platz dem Kunden zugeordnet. Der bisherige Satz wird abgelöst, der neue Satz eingelagert; es entsteht genau ein Radwechsel-Eintrag, keine zusätzliche Auslagerung.
- Beim **Verkleinern eines Nummernbereichs** bleiben alte Platzkennungen für die Historie erhalten und werden nur deaktiviert. Belegte oder reservierte Plätze dürfen nicht wegfallen.
- **Saison:** Winter vom 1. Oktober bis 31. März, Sommer vom 1. April bis 30. September (Europe/Berlin). Der Zähler betrachtet nur den aktuellen Bestand.
- **Ohne Bewegung:** Standardmäßig 12 Monate; die Frist ist zwischen 1 und 120 Monaten einstellbar.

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

## Dokumentation

Alle Anleitungen und Betriebsdetails:
**[Dokumentations-Wiki](https://github.com/karst3nl/reifenapp-2/wiki)**

Die Wiki-Seiten werden aus den Dateien unter [`docs/`](docs/) gepflegt.

| Thema | Einstieg |
| --- | --- |
| Installation & Betrieb | [Raspberry Pi](https://github.com/karst3nl/reifenapp-2/wiki/Raspberry-Pi-Installation) · [Direktstart](https://github.com/karst3nl/reifenapp-2/wiki/Test-ohne-systemd) · [Betrieb & API](https://github.com/karst3nl/reifenapp-2/wiki/Betrieb-und-API) |
| Bedienung | [Lagerplätze](https://github.com/karst3nl/reifenapp-2/wiki/Lagerplaetze) · [Interaktive Vorgänge](https://github.com/karst3nl/reifenapp-2/wiki/Interaktive-Vorgaenge) · [Mitarbeiter](https://github.com/karst3nl/reifenapp-2/wiki/Mitarbeiter) · [Saison](https://github.com/karst3nl/reifenapp-2/wiki/Saison) · [Historie](https://github.com/karst3nl/reifenapp-2/wiki/Historie) |
| Daten & Druck | [Backups](https://github.com/karst3nl/reifenapp-2/wiki/Backups) · [PDF-Designer](https://github.com/karst3nl/reifenapp-2/wiki/PDF-Designer) · [Etikettendruck](https://github.com/karst3nl/reifenapp-2/wiki/Etikettendruck) |
| Import & Extras | [CSV-Import](https://github.com/karst3nl/reifenapp-2/wiki/CSV-Import) · [Zubehör](https://github.com/karst3nl/reifenapp-2/wiki/Zubehoer) · [Kennzeichen](https://github.com/karst3nl/reifenapp-2/wiki/Kennzeichen) |

## Technik

- **Backend:** Go ≥ 1.23 mit `net/http`, ohne Web-Framework.
- **Datenbank:** SQLite im WAL-Modus, versionierte SQL-Migrationen, Fremdschlüssel und transaktionale Vorgänge.
- **Frontend:** eingebettetes HTML, CSS und Vanilla JavaScript; kein Build-Schritt.
- **Auslieferung:** eine Binärdatei für Linux ARM64 und AMD64, inklusive Webdateien, Migrationen und PDF-Schriften.

```text
main.go        Start, Flags und HTTP-Routen
internal/      Datenbank, Handler, Modelle, PDF und Updater
web/           Oberfläche (HTML, CSS, JavaScript)
migrations/    Versionierte SQL-Migrationen
docs/          Dokumentation und Screenshots
deploy/        systemd- und Update-Vorlagen
scripts/       Startskript für die Testumgebung
```

Entwicklung:

```sh
go test ./...
go test -race ./...
go vet ./...
go build -o bin/reifenapp .
```

## Mitmachen

Fehler oder Ideen als [Issue](https://github.com/karst3nl/reifenapp-2/issues)
melden. Pull Requests sind willkommen. Vor Änderungen [AGENTS.md](AGENTS.md)
lesen. In Tests und Screenshots nur fiktive Daten verwenden.

## Lizenz

[MIT-Lizenz](LICENSE) – kommerzielle Nutzung, Änderung und Weitergabe erlaubt.
Hinweise zu eingebetteten Bibliotheken und Schriften:
[THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
