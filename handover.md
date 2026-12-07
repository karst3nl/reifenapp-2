# Handover für den nächsten Agenten

Stand: 2026-12-04  
Ersetzt das vorherige Handover (Umlagerung/Backup) – dessen Inhalt ist in der Git-Historie.

## 1. Projekt und Regeln

- **Projekt:** Reifenapp 2.0
- **Workspace:** `/home/karsten/Dokumente/reifenapp-2.0`
- **Repo:** `/home/karsten/Dokumente/reifenapp-2.0/reifenapp-2`
- **Branch:** `main`, letzter Commit `3bb5da2 Streamline README and organize documentation`
- **Remote:** `https://github.com/karst3nl/reifenapp-2`
- Verbindlich: `reifenapp-2/AGENTS.md` und globale Regeln.
- **Keine Commits, Pushes, Tags, Branches oder Merges ohne ausdrückliche Freigabe von Karsten.**
- `main` muss immer lauffähig bleiben.
- Nur im Projektordner arbeiten; keine echten Kunden-/Fahrzeugdaten.
- `testen/` niemals committen.
- Jedes Release braucht **Linux AMD64** und **Raspberry Pi ARM64**.

## 2. Aktueller Auftrag (höchste Priorität)

Karsten ist **nicht am Pi**. Nach der Pi-3-Codeanpassung sind die Ladezeiten
sehr lang. Issue **#11 „App sehr langsam auf dem pi“** muss zuerst analysiert
und umgesetzt werden. Alle Anpassungen sollen in einem **neuen, weiterhin
lauffähigen Release** landen, das er später auf dem Pi installieren kann.

Geplanter Release-Stand: **v0.4.0** (aktuell letztes Release: v0.3.0).
Scope bewusst eng: nur Performance und dafür nötige Tests/Migrationen/Doku.
Keine CSV-Verhaltensänderung, keine neuen Admin-Features in diesem Release.

Wichtig:

- Der Updater ersetzt nur das Binary und ruft `-migrate-only` auf. Er ändert
  **keine systemd-Unit und keine Env-Datei**. Änderungen an `GOMAXPROCS` oder
  `GOMEMLIMIT` in `deploy/reifenapp.service` erreichen den Pi also nicht
  automatisch und dürfen nicht die einzige Optimierung sein.
- Schemaänderungen müssen additiv und automatisch migrierbar sein, weil der
  Updater vor dem Start `-migrate-only` ausführt.
- Der Pi wird erst nach dem Release getestet. Updater hat Backup, Healthcheck
  und automatischen Rückfall; trotzdem konservativ bleiben.

## 3. Offene GitHub-Issues

| # | Titel | Einschätzung |
|---|---|---|
| 11 | App sehr langsam auf dem pi | `performance`, `area:pi`, **high** – aktueller Fokus |
| 14 | Umlagerung zeigt keine CSV-Import-Lagerplätze | `bug`/`enhancement`, `area:csv`/`area:storage`, high – braucht fachliche Entscheidung: CSV bleibt Archiv oder wird echte Belegung |
| 10 | CSV import besser einpflegen | `enhancement`, `area:csv`, medium – hängt mit Roadmap CSV zusammen |
| 7 | Monteur-Auswahl in Radwechsel/Neueinlagerung/Reservierung/Auslagerung | `enhancement`, `area:ui`/`area:storage`, medium |
| 12 | Einträge per Admin bearbeitbar machen | `enhancement`, `area:admin`, medium–large, Konzept nötig |
| 13 | Labeldrucker-Anleitung auf Pi Linux anpassen | `documentation`, `area:printing`/`area:pi`, low |

Es gibt derzeit **keine** eigenen Status-/Prioritätslabels im Repo, nur die
GitHub-Standardlabels. Ein Issue-Workflow wurde besprochen, aber noch **nicht**
als Datei angelegt.

## 4. Bereits erledigte Vorarbeit (nicht zurückbauen)

Aus einer früheren Aufgabe existiert eine CSV-Roadmap:

- Neu: `docs/roadmap-csv-import.md`
- Verlinkt aus `docs/README.md` und `docs/csv-import.md`

Inhalt: CSV-Radwechsel sollen in der Saison zählen, Historienstatus aus der
CSV-Ereignisreihenfolge ableiten, aber **keine** echten Kunden/Fahrzeuge/
Radsätze/Belegungen aus CSV erzeugen. Diese Entscheidungen gelten weiter.

## 5. Codeanalyse zu #11 (bereits geprüft)

Vermutete bzw. belegte Ursachen:

1. **`internal/database/history_browse.go`** – `BrowseHistory` lädt alle
   Historienzeilen bis zum Cursor, entpackt JSON und filtert/paginiert in Go.
   Bei vielen CSV-Importen O(n).
2. **`internal/database/result_pages.go`** – Suche scannt und normalisiert
   Zeilen, bis 25 Treffer gefunden sind; bei seltenen Begriffen fast alle
   Ereignisse.
3. **`internal/database/database.go`** – `db.SetMaxOpenConns(1)`: alle
   Anfragen serialisieren über eine Verbindung. DSN aktuell nur
   `_foreign_keys=on&_journal_mode=WAL&_busy_timeout=5000&_txlock=immediate`.
4. **`deploy/reifenapp.service`** – `GOMAXPROCS=2`, `GOMEMLIMIT=384MiB`.
   Pi 3 hat 4 Kerne; Werte sind aber vom Updater nicht änderbar (siehe oben).
5. **Fehlendes SQLite-Tuning:** kein größerer Cache, kein `mmap`,
   `synchronous` nicht gesetzt, `temp_store` nicht gesetzt.
6. **Dashboard:** `web/js/capacity.js`, `season.js`, `warnings.js`,
   `inactivity.js` fragen jeweils getrennt alle 60 s ab, zusätzlich bei Fokus.
   Kein gebündelter Endpoint.
7. **Statische Dateien:** keine langen Cache-Header für versionierte
   `/css/`- und `/js/`-URLs.
8. **Hardware möglich:** SD-Karte, Stromversorgung, Temperatur/Throttling.

Nützliche Stellen:

- `main.go` – Routen, Server-Timeouts, Startablauf
- `internal/database/database.go` – `currentSchema = 16`, DSN, Migration
- `migrations/014_history_order_index.sql`, `016_storage_relocations.sql`
- `internal/database/relocations.go`, `inactivity.go`
- `internal/handlers/{history,search,capacity,warnings,inactivity}.go`
- `web/index.html` – Script-Versionen für Cache-Busting

## 6. Release-Plan v0.4.0 – Code fertig, ungetestet auf Pi

Status: Implementierung, Tests und Doku sind fertig; der Arbeitsbaum ist
**uncommitted**. Commit/Push/Tag erst nach Freigabe von Karsten.

### Phase 0 – Messgrundlage ohne Pi

- [x] Benchmark `internal/database/performance_test.go` mit 20.000
  synthetischen CSV-Einträgen (nur Testdaten, keine echten Kunden).
- [x] `BenchmarkLegacyScanAll` bildet das alte Verhalten (alle Zeilen scannen
  und JSON entpacken) als Vergleich ab.
- [x] Messwerte in `docs/performance.md` dokumentiert.

### Phase 1 – SQLite und Abfragen

- [x] `SetMaxOpenConns`: 1 während der Migration, danach 4.
- [x] DSN: `_synchronous=NORMAL`, `_cache_size=-32768`.
- [x] `temp_store=MEMORY` und `mmap_size=67108864` über einen registrierten
  `ConnectHook`; mattn/go-sqlite3 hat dafür keine DSN-Schalter.
- [x] `PRAGMA optimize` beim Öffnen und nach jedem CSV-Import.
- [x] Indizes: `history_events(claim_id,id)` und
  `history_index(occurred_ns DESC,event_id DESC)`.

### Phase 2 – Historie und Suche

- [x] `BrowseHistory`: Filter, Gesamtzahl und Vorgangsarten per SQL;
  `LIMIT/OFFSET`; stabiler Snapshot über die Event-ID.
- [x] `history_index(event_id,search_text,warning_count,occurred_ns)` mit
  Insert-Trigger, Backfill-Migration und exakter Nanosekunden-Zeit.
  `setHistoryEventTime` pflegt den exakten Wert in `history.go`,
  `relocations.go` und `csv_import.go` nach.
- [x] `SearchPage`, `TreadWarningPage`, `TreadWarningSummary` und
  `historyResults` nutzen `history_index`; nur die sichtbare Seite wird als
  JSON entpackt.
- [x] `season.go` und `inactivity.go` nutzen `latest`-CTEs statt korrelierter
  Subqueries.

### Phase 3 – Frontend/Dashboard

- [x] `GET /api/dashboard` bündelt Kapazität, Saison, Warnungen und
  Inaktivität; Teilfehler stehen unter `errors`, gesunde Bereiche bleiben.
- [x] `web/js/dashboard.js` cached 30 s; die vier Kacheln nutzen ihn.
  Polling von 60 s auf 5 Minuten reduziert, Fokus/Schreibvorgänge laden sofort.
- [x] `static_cache.go`: versionierte `/css/`- und `/js/`-URLs
  `public, max-age=31536000, immutable`; HTML und APIs `no-store`.

### Phase 4 – Diagnose und Release

- [x] `internal/database/diagnostics.go` loggt `GOMAXPROCS`, CPUs,
  SQLite-PRAGMAs, Datenbankgröße und Historienanzahl beim Start.
- [x] Doku: neu `docs/performance.md`; `docs/betrieb-und-api.md` und
  `docs/README.md` aktualisiert; CSV-Roadmap auf Schema 18 verschoben.
- [ ] Release Notes und Tag `v0.4.0` (nach Freigabe).
- [ ] ARM64-CI-Smoke-Test; der Workflow baut ARM64 bereits.

### Messwerte (AMD64, 20.000 Einträge, `-benchtime=3x`)

| Vorgang | Vorher (Scan + JSON in Go) | Nachher |
| --- | ---: | ---: |
| Historie, Seite 1 | ca. 128 ms | ca. 8,8 ms |
| Suche, Seite 1 | ca. 128 ms | ca. 0,48 ms |

### Abnahmekriterien

- [x] Messung dokumentiert.
- [x] `go test ./...`, `go vet ./...`, `go build ./...` grün.
- [x] Migration Schema 16 → 17 inkl. Backup, Backfill und exakter Zeit
  getestet (`history_index_migration_test.go`).
- [x] AMD64-Smoke-Test lokal: `/api/health`, `/api/dashboard`,
  Cache-Header, Suche, Startdiagnose.
- [ ] Pi-Test nach dem Release.
- [ ] ARM64-Build in CI prüfen.

## 7. Arbeitsbaum beim Übergeben

`git status --short` zeigt lokal, **uncommitted** (Stand nach der Umsetzung):

- Geändert: `.gitignore`, `README.md`, `docs/README.md`,
  `docs/betrieb-und-api.md`, `docs/csv-import.md`, `docs/lagerplaetze.md`,
  `docs/pdf-designer.md`, `handover.md`, `main.go`, `web/index.html`,
  `web/js/{capacity,season,warnings,inactivity}.js`,
  `internal/database/{csv_import,database,database_test,history,history_browse,inactivity,relocations,result_pages,season}.go`.
- Neu: `docs/performance.md`, `docs/roadmap-csv-import.md`,
  `migrations/017_history_index.sql`,
  `internal/database/{dashboard,diagnostics,history_index}.go`,
  `internal/database/{history_index,history_index_migration,performance}_test.go`,
  `internal/handlers/{dashboard,dashboard_test}.go`,
  `static_cache.go`, `static_cache_test.go`, `web/js/dashboard.js`.
- `.cache/` ist jetzt in `.gitignore` und enthält nur lokale Build-Caches und
  Smoke-Test-Artefakte.

Die Änderungen an `docs/README.md`, `docs/csv-import.md` und die neue Roadmap
gehören zur CSV-Vorarbeit. Die übrigen älteren Doku-Änderungen waren bereits
vorher lokal vorhanden. **Nicht zurücksetzen oder überschreiben.**

## 8. Nächste Schritte

1. Karsten prüft den Stand lokal auf AMD64 (Start, Startseite, Suche,
   Historie, Warnungen, CSV-Filter).
2. Nach Freigabe: Commit, Push, Tag `v0.4.0`, Release-Workflow für AMD64 und
   ARM64 prüfen, Release Notes veröffentlichen.
3. Pi-Update über den Adminbereich; Startdiagnose und Prüfliste aus
   `docs/performance.md` durchführen und Messwerte notieren.
4. Danach Issue #11 schließen und #14/#10 fachlich entscheiden.

## 9. Offene Entscheidungen / Risiken

- **#14:** CSV-Bestände sind bewusst keine echten `storage_claims`. Vor einer
  Umsetzung muss Karsten entscheiden: CSV bleibt Archiv oder wird echte
  Belegung (große Rekonstruktion, Risiko Doppelungen).
- **#10:** konkrete CSV-Aktionsarten und Beispiel-CSV fehlen noch.
- **Pi-Messwerte fehlen:** Ohne Baseline kann die Optimierung nur auf
  synthetischen Daten bewertet werden. Beim ersten Pi-Zugriff Messbefehle aus
  Abschnitt 5/6 nachholen.
- **`GOMAXPROCS=2`** könnte auf Pi 3 unnötig bremsen, ist aber ohne
  Unit-Änderung nicht Teil des Releases. Nicht als Hauptmaßnahme einplanen.
- **Datenbank-Backup:** Vor jedem Pi-Update über den Adminbereich prüfen, dass
  Backup und Rückfall auf v0.3.0 funktionieren.

## 10. Nachtrag: CSV-Feldintegration und Anfangsbestand (v0.5.0)

Nach dem Release v0.4.0 hat Karsten die reale Datei `daten-altes-programm.csv`
bereitgestellt. Sie bleibt lokal und ist ausdrücklich in `.gitignore`; kein Upload.

Umgesetzt und lokal getestet:

- Alte Zubehörwerte werden native Felder. Wichtig: `Radschrauben=Gleich` bedeutet
  **keine gesonderten/anderen Radschrauben**, nicht „Am Radsatz“.
- Alte Datumstexte mit `von ...` liefern Datum und Monteur; `Alu` wird Aluminium.
- Neue fachliche Entscheidung ersetzt die frühere Archiv-only-Regel: Beim ersten
  CSV-Import in eine neue Installation erzeugt der letzte eindeutige Vorgang pro
  gültigem Platz den aktuellen Anfangsbestand. Leere Tätigkeit ändert ihn nicht;
  unbekannte Vorgänge und Auslagerungen räumen ihn. Bestehende Belegungen werden
  nicht überschrieben, sondern als Konflikt ausgewiesen.
- Migration `018_csv_live_stock.sql`, `currentSchema=18`: CSV-Historie darf mit
  einer aktiven Belegung verknüpft sein; ältere CSV-Zeilen bleiben Archiv.
- Aktive CSV-Bestände können anschließend normal ausgelagert, gewechselt oder
  aus einer Reservierung übernommen werden. Keine PDF-Quittung für alte CSV-Zeilen.
- Reale Vorschau auf leerer Datenbank: **174 belegte, 10 reservierte Plätze**,
  keine Konflikte. Eine Platzangabe mit Tabulator bleibt ungültig und nur Archiv.
- Für Karstens tatsächliche Ausgangslage (CSV bereits archivimportiert, danach neue
  App-Vorgänge) gibt es zusätzlich **Bereits importierte CSV nachrüsten**:
  `PreviewCSVStockRebuild` / `RebuildCSVStock`. Gespeicherte Originaldateien werden
  erneut gelesen, keine Historie dupliziert. Plätze mit irgendeinem `recorded`-
  Vorgang werden vollständig ausgelassen, auch wenn sie inzwischen frei sind.
  Die Funktion ist idempotent und erstellt vorher ein Backup.
- `go test ./...`, `go vet ./...`, `go build ./...` grün.

Freigabe von Karsten: Commit, Push und Release **v0.5.0**. Für den Produktivbetrieb
zuerst Backup herunterladen, dann aktualisieren und unter **CSV-Import → Bereits
importierte CSV nachrüsten** die Vorschau prüfen, erst danach ergänzen.

## 11. Nachtrag: Produktions-UI und Admin-Bestandseditor (uncommitted)

- Sichtbare Fiktiv-/Test-Hinweise aus Startseite, Historie, PDF-Editor und
  Etikettenbereich entfernt. Druckerkalibrierung bleibt als Produktivfunktion.
- Neuer Admin-Bereich **Bestand bearbeiten** für aktive Belegungen und
  Reservierungen. Keine Platzänderung und kein Löschen im Editor.
- Migration `019_admin_stock_corrections.sql`, `currentSchema=19`:
  `storage_claims.revision` für Optimistic Concurrency und Tabelle
  `admin_stock_corrections` mit Zeitpunkt, Summary, Vorher-/Nachher-JSON.
- APIs: `GET /api/admin/stock-records`, `GET/POST
  /api/admin/stock-records/{id}`, `GET /api/admin/stock-corrections`.
- Gleiche Validierung wie normale Vorgänge; Reservierungen mit reduzierten
  Pflichtfeldern. Historie und CSV-Originale bleiben unverändert.
- Datenbanktests für Validierung, Revision, Audit, Reservierung und fehlende
  Details. Browser-Test mit Bestandsliste, vollständiger Bearbeitung, Revision 2
  und sichtbarem Korrekturprotokoll erfolgreich.
- `go test ./...`, `go vet ./...`, `go build ./...` grün. Noch kein Commit/Push.

## 12. Mitarbeiterverwaltung (umgesetzt, uncommitted)

Backend war bereits vorbereitet (Migration `020_employees.sql`, Schema 20,
`internal/database/employees.go`, `internal/handlers/employees.go`). Ergänzt:

- Adminbereich **Mitarbeiter**: anlegen, umbenennen, aktivieren/deaktivieren,
  Revisionsschutz und Statistik je Mitarbeiter (inkl. „Nicht zugeordnet“).
- Pflichtauswahl eines aktiven Mitarbeiters in Neueinlagerung, Radwechsel,
  Reservierung, Auslagerung, Umlagerung und Bestand bearbeiten; die Formulare
  senden `employee_id`.
- `employees.js` wird auf der Startseite geladen; Liste wird 30 s gecacht.
- Historie/Suche zeigen den Mitarbeiter (Backend-Join war vorhanden).
- Standardbeleg und PDF-Designer: neues Datenfeld **Mitarbeiter**.
- Doku: neu `docs/mitarbeiter.md`; README, Historie, Betrieb/API und
  Doku-Index aktualisiert.
- Tests: `internal/database/employees_test.go`,
  `internal/handlers/employees_test.go`; Receipt-Tests angepasst.
- Lokal geprüft: `go test ./...`, `go vet ./...`, `go build ./...` grün;
  API-Smoke-Test für Anlegen, Vorgänge, Historie, Statistik, Korrektur,
  Umlagerung, Auslagerung und PDF auf temporärer Datenbank.
- Offen: Browser-Test durch Karsten, danach Commit/Push/Release.

## 13. Fehlerbehebung: „Bearbeiten“ im Bestandseditor ohne sichtbare Reaktion

- Ursache: Das Bearbeitungsformular liegt unter der Bestandsliste. Bei vielen
  aktiven Beständen (im Testdatensatz 184) wurde es zwar eingeblendet, blieb aber
  weit außerhalb des sichtbaren Bereichs; die Seite scrollte nicht mit.
- Fix in `web/js/stock-records.js`: Nach dem Öffnen wird das Formular per
  `scrollIntoView` sichtbar gemacht und der Kundenname fokussiert. Die
  Bewegungspräferenz (`prefers-reduced-motion`) wird berücksichtigt.
- Cache-Version in `web/admin.html` auf `stock-records-2` erhöht, damit
  Browser nicht die zuvor ein Jahr lang gecachte alte Skriptdatei verwenden.
- Geprüft mit WebKit-Harness gegen `admin.html` und `stock-records.js` mit 184
  Datensätzen: Formular wird sichtbar (vorher `scrollY=0`, Formular bei 6037 px;
  nachher im Viewport) und der Fokus liegt auf dem Kundenfeld.

## 14. Fehlerbehebung: Reifengrößen im Reservierungsformular sichtbar

- Ursache: Die Mitarbeiterauswahl lag innerhalb des Vorderachsen-Fieldsets.
  Im Reservierungsmodus wurde nur der innere Block `.front-axle-fields` über
  `hidden` ausgeblendet. Die Autorenregel `#storage-form .fields{display:grid}`
  überschrieb das `[hidden]`-Verhalten, sodass die Reifengrößen sichtbar, aber
  deaktiviert stehen blieben.
- Fix: Mitarbeiterauswahl in `web/index.html` aus dem Vorderachsen-Fieldset in
  einen eigenen Block `.front-axle-cell` verschoben. Im Reservierungsmodus wird
  jetzt das komplette Vorderachsen-Fieldset über die bestehende Regel
  `#storage-form fieldset[hidden]{display:none}` ausgeblendet; der
  Mitarbeiterbereich bleibt sichtbar.
- Cache-Versionen erhöht: `storage.css?v=employee-layout-2`,
  `storage.js?v=employees-3`.
- Geprüft mit gebautem Binary und WebKit gegen eine frische Instanz: Im
  Reservierungsmodus sind nur Lagerplatz/Kunde/Kennzeichen und Mitarbeiter
  sichtbar; Neueinlagerung und Radwechsel zeigen weiterhin alle Achs- und
  Zubehörfelder. `go test ./...`, `go vet ./...`, `go build` erfolgreich.
