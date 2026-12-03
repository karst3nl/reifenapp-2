# Handover für den nächsten Agenten

## Projekt und Arbeitsregeln

- **Projekt:** Reifenapp 2.0
- **Arbeitsverzeichnis:** `/home/karsten/Dokumente/reifenapp-2.0/reifenapp-2`
- **Branch:** `develop` (`origin/develop`)
- Änderungen sind lokal und nicht committed. Keine Branches, Commits, Pushes oder Merges ohne Freigabe durch Karsten.
- Vor weiteren Änderungen den Arbeitsbaum prüfen und vorhandene lokale Änderungen erhalten. `AGENTS.md` enthält die verbindlichen Arbeitsregeln.

## Aufgabe und Umsetzung

Karsten wollte eine Admin-Funktion, um Radsätze auf andere Lagerplätze umzulagern. Die ursprüngliche Anforderung war ein freier Zielplatz; anschließend wurde ergänzt, dass Umlagerungen auch bei belegtem Ziel funktionieren müssen.

1. Eine aktive Belegung soll auf einen anderen Lagerplatz wechseln.
2. Ist das Ziel durch eine aktive Belegung belegt, werden Quell- und Zielbelegung atomar getauscht. Beide Bewegungen werden als eigene Historieneinträge dokumentiert.
3. Reservierte oder inaktive Ziele sind nicht zulässig.

Umgesetzt ist ein Adminbereich **„Umlagerung“**: Belegung auswählen, Ziellagerort und Lagernummer festlegen und die Umlagerung bestätigen. Quelle und Ziel werden serverseitig geprüft; ein leerer Zielplatz wird direkt verwendet, bei belegtem Ziel werden die Belegungen atomar getauscht. Alle betroffenen Belegungen und Saisonstände bleiben erhalten. Für Umlagerungen werden keine PDF-Belege erstellt.

Umlagerungen erscheinen in Suche und Historie mit Quelle, Ziel und Zeitpunkt. Frühere Einträge bleiben unverändert; nur der jüngste Eintrag einer Belegung gilt als aktuell. Warnungen und die Anzeige letzter Lagerbewegungen berücksichtigen Umlagerungen.

### Backup-Wiederherstellung

Eine Neuinstallation kann ein ZIP-Backup im Adminbereich unter **Backup** hochladen, solange noch keine Kunden oder Vorgänge gespeichert sind. Der Upload läuft über `POST /api/admin/backup/restore` mit multipart-Feld `backup`; Admin-Sitzung und CSRF-Token sind erforderlich.

Das Archiv wird auf Format, Prüfsumme, SQLite-Integrität, Fremdschlüssel und Schemaversion geprüft. Unterstützte Migrationen laufen auf der vorgemerkten Kopie. Vor Aktivierung wird die aktuelle Datenbank als ZIP-Sicherheitskopie unter `data/` gespeichert; ein enthaltener Firmenkopf wird ebenfalls übernommen. Bis zum Neustart sperrt die Wartungsmiddleware Schreibzugriffe. Auf Raspberry Pi anschließend `sudo systemctl restart reifenapp` ausführen; danach gilt das Admin-Passwort vom Zeitpunkt des Backups. Bei einem Fehler während der Aktivierung bleibt die bisherige Datenbank aktiv und der fehlgeschlagene Restore wird verworfen.

Für eine leere CLI-Installation bleibt `go run . -restore-backup DATEI.zip` (optional mit `-dev`) als Alternative verfügbar. Eine aktive oder bereits mit Kunden/Vorgängen gefüllte Datenbank wird nicht überschrieben.

## Wichtige Dateien

- `internal/database/backup.go`, `internal/database/backup_test.go` – Backup-Prüfung und sichere Wiederherstellung
- `internal/handlers/backup.go`, `internal/handlers/backup_restore_test.go`, `internal/handlers/admin.go` – geschützter Upload und Vormerkung
- `main.go`, `main_test.go` – CLI-Option `-restore-backup` und Aktivierung vorgemerkter Backups beim Start
- `docs/backups.md`, `README.md`, `web/admin.html`, `web/js/admin.js`, `web/css/admin.css` – Upload-Formular und Wiederherstellungsanleitung
- `web/admin.html`, `web/js/admin.js` – Adminnavigation und Umlagerungsformular
- `internal/handlers/relocations.go`, `internal/handlers/admin.go` – geschützte Admin-API `GET/POST /api/admin/relocations`
- `internal/database/relocations.go` – Kandidatenliste und transaktionaler Platzwechsel
- `migrations/016_storage_relocations.sql` – Schemaerweiterung; `currentSchema` in `internal/database/database.go` ist 16
- `internal/database/relocations_test.go` – Platzwechsel, Tausch belegter Plätze, wiederholte Umlagerungen, Historie, Warnungen und Migration bestehender CSV-Archivdaten
- `internal/database/{database.go,history_browse.go,inactivity.go,result_pages.go}`, `internal/models/search.go`, `internal/handlers/{history.go,admin_test.go}` – Historien-/Suchintegration
- `web/{history.html,js/history.js,js/search-card.js}` – Anzeige und Filter
- `README.md`, `docs/betrieb-und-api.md`, `docs/historie.md` – Dokumentation

## Aktueller Arbeitsbaum

Alle Änderungen sind lokal und uncommitted. Beim Start dieses Handovers zeigte `git status --short --branch` den Branch `develop` (`origin/develop`) und Änderungen aus den Aufgaben **Umlagerung** sowie **Backup-Wiederherstellung**:

- Geändert: `README.md`, `docs/backups.md`, `docs/betrieb-und-api.md`, `docs/historie.md`
- Geändert: `internal/database/backup.go`, `backup_test.go`, `database.go`, `history_browse.go`, `inactivity.go`, `result_pages.go`
- Geändert: `internal/handlers/admin.go`, `admin_test.go`, `backup.go`, `history.go`
- Geändert: `internal/models/search.go`, `main.go`, `main_test.go`
- Geändert: `web/admin.html`, `web/css/admin.css`, `web/history.html`, `web/js/admin.js`, `history.js`, `search-card.js`
- Neu/untracked: `handover.md`, `migrations/016_storage_relocations.sql`, `internal/database/relocations.go`, `internal/database/relocations_test.go`, `internal/handlers/relocations.go`, `internal/handlers/backup_restore_test.go`

Diese Änderungen nicht zurücksetzen, überschreiben, committen oder anderweitig per Git verändern, außer Karsten gibt sie ausdrücklich frei. Vor neuen Änderungen den Arbeitsbaum erneut prüfen.

## Prüfungen

Erfolgreich ausgeführt:

- `go test ./...`
- `go vet ./...`
- `go build ./...`
- `git diff --check`

Die Tests decken unter anderem belegte Platzwechsel, Restore-Prüfungen, Admin-/CSRF-Schutz, Vormerkung, Neustart-Aktivierung und Schutz einer nicht leeren Datenbank ab. Eine JavaScript-Syntaxprüfung wurde nicht ausgeführt.

## Betriebshinweis

Bei bestehenden Datenbanken muss vor dem normalen Start ein erforderliches Schema-Upgrade weiterhin explizit ausgeführt werden: Server stoppen und einmal mit `go run . -migrate` starten. Das Upgrade erstellt vorher automatisch ein Backup. Die automatische Migration beim Backup-Restore betrifft nur die validierte, vorgemerkte Kopie. Produktive Datenbanken wurden nicht verändert; Tests verwenden temporäre Datenbanken und fiktive Daten.
