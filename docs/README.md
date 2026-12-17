# Dokumentation

Die veröffentlichte Fassung dieser Anleitungen liegt im
[Dokumentations-Wiki](https://github.com/karst3nl/reifenapp-2/wiki). Die Dateien
in diesem Ordner sind die **Quelldateien fürs Wiki**. Die Wiki-Startseite wird
separat aus `docs/wiki/Home.md` erzeugt. Relative Links werden beim
Abgleich in Wiki-Seiten umgeschrieben; Ablauf und Mapping stehen unter
**Technik & Entwicklung**.

Der [Projekt-README](../README.md) erklärt in Kurzform, was die App ist, was sie
kann und wie die Lagerlogik funktioniert.

## Einstieg

| Dokument | Inhalt |
| --- | --- |
| [Benutzerhandbuch (PDF)](handbuch/reifenapp-handbuch.pdf) | Druckfertiges DIN-A4-Handbuch für den Werkstattalltag inklusive Admin-Kapitel |
| [Erste Anmeldung](erste-anmeldung.md) | Admin-Login, Startpasswort, Passwortwechsel und aktuelle Adminbereiche |
| [Lagerlogik](lagerlogik.md) | Lagerplätze, ein aktiver Anspruch, Vorgänge, Reservierungen und Bestandskorrekturen |
| [Screenshots](screenshots.md) | Screenshot-Galerie und Reproduktion mit fiktiven Daten |
| [Raspberry Pi: Produktivbetrieb mit SSD und systemd](raspberry-pi.md) | Schnellstart, geführter Installer, SSD-Mount, Autostart, LAN und Wiederherstellung |
| [Direktstart ohne systemd](einfacher-start.md) | Schnellstart als löschbarer Testordner, eigener Datenordner und manueller Betrieb |

## Installation & Betrieb

| Dokument | Inhalt |
| --- | --- |
| [Softwareupdates](softwareupdates.md) | Pi-Updater, Backup, Healthcheck, Rückfall und manueller Update-Ablauf |
| [Betrieb und HTTP-API](betrieb-und-api.md) | Datenbank, Migrationen, Lagerregeln und alle API-Endpunkte |
| [Performance und Diagnose](performance.md) | SQLite-Einstellungen, Suchindex, Startseiten-Bündelung und Pi-Prüfung |
| [Backups](backups.md) | ZIP-Backup herunterladen, offline lesen und wiederherstellen |
| [Etikettendrucker](etikettendrucker.md) | CUPS unter Linux und Raspberry Pi, Argox OS-214EX PRO, Testdruck und Automatik |
| [Belegdrucker](belegdrucker.md) | Automatischer A4-Belegdruck über eine lokale USB-CUPS-Warteschlange, Testdruck und Auftragsliste |

## Bedienung

| Dokument | Inhalt |
| --- | --- |
| [Lagerplätze](lagerplaetze.md) | Lagerorte, Nummernbereiche, Kapazitätsaktionen, Reservierung aufheben und Fristen |
| [Interaktive Vorgänge](interaktive-vorgaenge.md) | Neueinlagerung, Reservierung und Auslagerung inklusive Platzauswahl und Deep-Links |
| [Interaktiver Radwechsel](interaktiver-radwechsel.md) | Standard-Radwechsel als eigene Seite in fünf Schritten |
| [Saison](saison.md) | Konfigurierbarer Saisonbereich, Sommer/Winter, Zählweise und Wechselstand |
| [Historie](historie.md) | Suche, Filter, Vorgangsdetails und PDF-Nachdruck |
| [Oberfläche und Navigation](oberflaeche.md) | Globale Taskleiste, Home-Button, Systemkachel, responsive Ansicht und app-eigene Auswahlfelder |
| [Startseite konfigurieren](startseite-konfigurieren.md) | Startseiten-Buttons verschieben, ergänzen, umbenennen und ausblenden |
| [Overlay-Farben](overlay-farben.md) | Suchtreffer-Hervorhebung und Lagerplatz-Kennzeichnung anpassen |
| [Zubehör](zubehoer.md) | Pflichtauswahl und Aufbewahrungsorte |
| [Kennzeichen](kennzeichen.md) | Landkreis-Auswahl und Format |

## Administration

| Dokument | Inhalt |
| --- | --- |
| [Inventur](inventur.md) | Runde und PDF-Checkliste vorbereiten, Plätze prüfen, Ergebnisse erfassen und dokumentieren |
| [PDF-Designer](pdf-designer.md) | A4-Vorlagen, Firmenlogo und Belege |
| [Mitarbeiter](mitarbeiter.md) | KPI-Karten, Detail-Dialog, Gesamt- und Saison-Vorgänge anzeigen, Löschen/Wiederherstellen, Erfolge zurücksetzen und Statistik |
| [Erfolge](erfolge.md) | Erfolge verwalten, Reset je Mitarbeiter und Rangliste |
| [CSV-Import](csv-import.md) | Altbestand prüfen, übernehmen und fehlende Bestände nachrüsten |

## Technik & Entwicklung

| Dokument | Inhalt |
| --- | --- |
| [Technik](technik.md) | Go, SQLite, Vanilla JS, eine Binärdatei, Datenhaltung und Sicherheit |
| [Entwicklung](entwicklung.md) | Voraussetzungen, Tests, lokaler Start mit `-dev`, Migrationen und Fiktivdaten-Regel |
| [Wiki-Abgleich](wiki-sync.md) | Seiten-Mapping, Link-Rewrite, `--dry-run`, `--push` und keine Auto-Pushes |

## Archiv

Frühere Planungs- und Prüfstände. Sie können vom aktuellen Verhalten abweichen.

| Dokument | Herkunft |
| --- | --- |
| [Archiv-Übersicht](archiv/README.md) | Einstieg in die archivierten Dokumente |
| [Projektübersicht](archiv/projektuebersicht.md) | Frühe fachliche Planung und Anforderungen |
| [Prüfung Meilenstein 1](archiv/pruefung-meilenstein-1.md) | Erster Entwicklungsstand |
| [Prüfung Neueinlagerung](archiv/pruefung-neueinlagerung.md) | Abnahme der Einlagerungsfunktion |
| [Prüfung Beta-Formular](archiv/pruefung-beta-formular.md) | Beta-Test des Formulars |
| [Abnahme main](archiv/pruefung-main.md) | Prüfung vor der Übernahme auf `main` |
| [Roadmap CSV-Import](archiv/roadmap-csv-import.md) | Ursprüngliche Planung zu Saisonzählung und Historienstatus |
| [Roadmap Mitarbeiter-Kuchendiagramm](archiv/roadmap-mitarbeiter-diagramm.md) | Ursprüngliche Planung zum Mitarbeiterdiagramm |

## Grundsätze

- Die App speichert alle Daten lokal in SQLite. Es gibt keine Cloudpflicht.
- Der Server lauscht standardmäßig nur auf `127.0.0.1`.
- Der Adminbereich ist passwortgeschützt; die normalen Werkstattfunktionen
  benötigen derzeit keinen Login.
- Backups enthalten Kundendaten und gehören nicht in Git oder in öffentliche
  Fehlerberichte.
