# Changelog

Alle wesentlichen Änderungen an Reifenapp 2.0. Das Format orientiert sich an
[Keep a Changelog](https://keepachangelog.com/de/1.1.0/), die Versionen folgen
[Semantic Versioning](https://semver.org/lang/de/).

## [Unreleased]

### Hinzugefügt

- CI für Tests, Vet, JavaScript-Syntax, Dokumentationslinks und AMD64-Build.
- Issue-/Pull-Request-Templates, Sicherheitsrichtlinie und Screenshot-Anleitung.

### Geändert

- README, Docs und Wiki für v0.12.0 neu strukturiert und um neue Screenshots
  ergänzt.
- Abgeschlossene Roadmaps ins Archiv verschoben.

## [0.12.0] – 2026-12-08

### Hinzugefügt

- Interaktive Vorgänge als Standard: Neueinlagerung, Reservierung, Auslagerung
  und Radwechsel laufen über eigene Seiten mit geführter Schrittfolge.
- Platz-Aktionen: freie und reservierte Lagerplätze sind anklickbar und bieten
  passende Aktionen direkt aus der Übersicht.
- Adminbereich Mitarbeiter mit KPI-Karten, Detailansicht, frei einstellbarer
  Anzeige der Gesamt-Vorgänge und Erfolgs-Reset je Mitarbeiter.
- Rangliste und Erfolgsliste je Saison oder Allzeit, inklusive Sortierung.
- Dokumentationsprüfung für lokale Markdown-Links.

### Geändert

- Startseite zeigt nur das kompakte Mitarbeiterdiagramm; Erfolge stehen in der
  Rangliste und im Adminbereich.
- Sortierung und Darstellung von Mitarbeitern, Vorgängen und Startseiten-Buttons
  vereinheitlicht.

### Behoben

- Interaktiver Radwechsel validiert Eingaben konsistent und zeigt Fehler sichtbar
  an.
- Radwechsel übernimmt passende alte Kennzeichen, ohne bestehende Belegungen zu
  verlieren.

### Datenbank

- Schema 30 mit Migration für den aktuellen Stand.

## [0.11.x] – frühere Releases

### Hinzugefügt

- Konfigurierbare Startseite mit verschiebbaren, ergänzbaren und ausblendbaren
  Buttons.
- Overlay-Farben für Suchtreffer und Lagerplatz-Kennzeichnung.
- Geführter Radwechsel als eigene Seite, Kapazitätsübersicht mit Platzaktionen
  und PDF-Fokusmodus.
- Löschen mit Undo, Mitarbeiterfarben und kompakte Startseite.
- Reifenwarnungen aus Hinweisen und Notizen, bearbeitbarer Lagerplatz im Bestand.

### Behoben

- CSV-Zubehör wird korrekt in Suche und Bestandsbearbeitung übernommen.
- Reservierungsformular blendet nicht benötigte Achsenfelder aus.

[Unreleased]: https://github.com/karst3nl/reifenapp-2/compare/v0.12.0...HEAD
[0.12.0]: https://github.com/karst3nl/reifenapp-2/compare/v0.11.2...v0.12.0
[0.11.x]: https://github.com/karst3nl/reifenapp-2/compare/v0.10.0...v0.11.2
