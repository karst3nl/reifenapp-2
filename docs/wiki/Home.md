# Reifenapp 2.0

**Reifenlager verwalten. Lokal arbeiten. Daten selbst behalten.**

Reifenapp 2.0 ist eine lokale Webanwendung für Kfz-Werkstätten. Sie verwaltet
Kunden, Fahrzeuge und Radsätze, organisiert den Saisonwechsel und dokumentiert
jeden Vorgang nachvollziehbar – ohne Cloud und ohne Abo.

![Startseite mit fiktiven Testdaten](https://raw.githubusercontent.com/karst3nl/reifenapp-2/main/docs/images/startseite.png)

**Aktuelle Version:** [v0.15.7](https://github.com/karst3nl/reifenapp-2/releases/tag/v0.15.7) ·
[Repository](https://github.com/karst3nl/reifenapp-2) ·
[Issues](https://github.com/karst3nl/reifenapp-2/issues) ·
[README](https://github.com/karst3nl/reifenapp-2#readme)

## Schnellstart

| Ziel | Anleitung |
| --- | --- |
| Werkstattbetrieb auf dem Raspberry Pi | [Installation und SSD einrichten](Raspberry-Pi-Installation) |
| Test auf Linux oder Raspberry Pi | [Test ohne systemd](Test-ohne-systemd) |
| Erste Anmeldung im Adminbereich | [Erste Anmeldung](Erste-Anmeldung) |
| Software aktualisieren | [Softwareupdates](Softwareupdates) |

## Bedienung

- [Lagerlogik](Lagerlogik) – Plätze, Reservierungen, Radwechsel und Regeln
- [Interaktive Vorgänge](Interaktive-Vorgaenge) – Neueinlagerung, Reservierung und Auslagerung
- [Interaktiver Radwechsel](Interaktiver-Radwechsel) – Standard-Radwechsel in fünf Schritten
- [Historie](Historie) – Suche, Filter und Nachdruck
- [Saison](Saison) – fester Saisonbereich, Sommer/Winter und Wechselstand
- [Mitarbeiter](Mitarbeiter) – Statistik, Anzeige-Korrekturen, Löschen/Wiederherstellen und Erfolgs-Reset
- [Erfolge](Erfolge) – Erfolge verwalten und Rangliste
- [Oberfläche und Navigation](Oberflaeche) – Taskleiste, Home-Button und Auswahlfelder

## Administration

- [Lagerplätze verwalten](Lagerplaetze)
- [Startseite konfigurieren](Startseite-konfigurieren)
- [Overlay-Farben](Overlay-Farben)
- [Backups](Backups)
- [PDF-Designer](PDF-Designer)
- [Etikettendruck](Etikettendruck)
- [Belegdruck](Belegdruck)
- [Zubehörlisten](Zubehoer)
- [CSV-Import](CSV-Import)
- [Kennzeichen-Auswahlliste](Kennzeichen)

## Betrieb und Entwicklung

- [Raspberry Pi: Produktivbetrieb](Raspberry-Pi-Installation)
- [Test ohne systemd](Test-ohne-systemd)
- [Softwareupdates](Softwareupdates)
- [Betrieb und HTTP-API](Betrieb-und-API)
- [Technik](Technik)
- [Entwicklung](Entwicklung)
- [Performance](Performance)
- [Screenshots](Screenshots)
- [Wiki-Sync](Wiki-Sync)

## Grundsätze

- Alle Daten bleiben lokal in SQLite.
- Der Server lauscht standardmäßig nur auf `127.0.0.1`.
- Der Adminbereich ist passwortgeschützt; die Werkstattfunktionen benötigen derzeit keinen Login.
- Backups enthalten Kundendaten und gehören nicht in Git oder öffentliche Fehlerberichte.
- In Tests, Screenshots und Fehlerberichten nur fiktive Daten verwenden.
