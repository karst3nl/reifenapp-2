# Dokumentation

Die veröffentlichte Fassung dieser Anleitungen liegt im
[Dokumentations-Wiki](https://github.com/karst3nl/reifenapp-2/wiki). Die Dateien
in diesem Ordner sind die Quelldateien.

Der [README](../README.md) erklärt in Kurzform, was die App ist, was sie kann und
wie die Lagerlogik funktioniert.

## Installation und Betrieb

| Dokument | Inhalt |
| --- | --- |
| [Raspberry Pi: Produktivbetrieb mit SSD und systemd](raspberry-pi.md) | Geführter Installer, SSD-Mount, Autostart, LAN, Updates und Wiederherstellung |
| [Direktstart ohne systemd](einfacher-start.md) | Löschbarer Testordner, eigener Datenordner und manueller Start |
| [Betrieb und HTTP-API](betrieb-und-api.md) | Datenbank, Migrationen, Lagerregeln und API-Endpunkte |
| [Performance und Diagnose](performance.md) | Ladezeiten, Suchindex, Startseiten-Bündelung und Pi-Prüfung |
| [Backups](backups.md) | ZIP-Backup herunterladen, offline lesen und wiederherstellen |
| [Etikettendrucker](etikettendrucker.md) | CUPS, Argox OS-214EX PRO, Testdruck und Automatik |

## Bedienung

| Dokument | Inhalt |
| --- | --- |
| [Lagerplätze](lagerplaetze.md) | Lagerorte, Nummernbereiche, Belegung und Fristen |
| [Overlay-Farben](overlay-farben.md) | Suchtreffer-Hervorhebung und Lagerplatz-Kennzeichnung anpassen |
| [Startseite konfigurieren](startseite-konfigurieren.md) | Startseiten-Buttons verschieben, ergänzen, umbenennen und ausblenden |
| [Interaktive Vorgänge](interaktive-vorgaenge.md) | Gemeinsame Bedienung von Neueinlagerung, Reservierung und Auslagerung inklusive Platzauswahl und Deep-Links |
| [Interaktiver Radwechsel](interaktiver-radwechsel.md) | Standard-Radwechsel als eigene Seite in fünf Schritten |
| [Mitarbeiter](mitarbeiter.md) | Mitarbeiter anlegen, deaktivieren, Gesamt-Vorgänge anzeigen, Erfolge zurücksetzen und Statistik |
| [Erfolge](erfolge.md) | Erfolge verwalten, Reset je Mitarbeiter und Rangliste |
| [Saison](saison.md) | Sommer/Winter, Zählweise und Wechselstand |
| [Historie](historie.md) | Suche, Filter, Vorgangsdetails und PDF-Nachdruck |
| [PDF-Designer](pdf-designer.md) | Admin-Login, A4-Vorlagen und Belege |
| [Zubehör](zubehoer.md) | Pflichtauswahl und Aufbewahrungsorte |
| [CSV-Import](csv-import.md) | Altbestand prüfen und übernehmen |
| [Kennzeichen](kennzeichen.md) | Landkreis-Auswahl und Format |

## Entwicklung

| Dokument | Inhalt |
| --- | --- |
| [Roadmap CSV-Import](roadmap-csv-import.md) | Geplante Saisonzählung und abgeleiteter Historienstatus für CSV-Importe |
| [Arbeitsregeln](../AGENTS.md) | Git-Workflow, Tests und Umgang mit Daten |
| [Archiv](archiv/README.md) | Frühere Projekt- und Prüfberichte |

## Grundsätze

- Die App speichert alle Daten lokal in SQLite. Es gibt keine Cloudpflicht.
- Der Server lauscht standardmäßig nur auf `127.0.0.1`.
- Der Adminbereich ist passwortgeschützt; die normalen Werkstattfunktionen
  benötigen derzeit keinen Login.
- Backups enthalten Kundendaten und gehören nicht in Git oder in öffentliche
  Fehlerberichte.
