# Roadmap: CSV-Import – Saisonzählung und Historienstatus

> **Archiviert.** Dieses Dokument beschreibt die ursprüngliche Planung und kann
> vom aktuellen Stand abweichen. Verbindlich sind
> [CSV-Import](../csv-import.md) und die [Dokumentationsübersicht](../README.md).

Stand: 2026-12-07
Status: M4 (CSV-Saisonzählung) umgesetzt; übrige Meilensteine weiterhin geplant.

## Ziel

CSV-Exporte aus dem alten Programm `karst3nl/Reifensuchapp` sollen künftig:

1. alle CSV-`Radwechsel` im Zeitraum der aktuellen Saison im Saisonfortschritt zählen – auch wenn die Räder später ausgelagert wurden;
2. in der Historie einen aus dem CSV-Verlauf abgeleiteten damaligen Status anzeigen statt pauschal „Lagerstatus nicht abgeleitet“;
3. den letzten eindeutigen Vorgang pro gültigem Platz als Anfangsbestand in die
   neue App übernehmen, ohne bestehende Belegungen zu überschreiben oder
   Dubletten zu erzeugen.

## Leitentscheidungen

- **Saison:** Alle CSV-Radwechsel im aktuellen Saisonzeitraum zählen als erledigt, unabhängig von einer späteren Auslagerung.
- **CSV-Anfangsbestand:** Der letzte erkannte Vorgang pro gültigem Platz erzeugt
  beim ersten Import native Kunden-, Fahrzeug-, Radsatz- und Belegungsdaten.
  Ältere Vorgänge bleiben Archiv; vorhandene Belegungen werden nicht überschrieben.
- **Historie:** Der Status wird ausschließlich aus der CSV-Ereignisreihenfolge abgeleitet und als Archivstatus angezeigt.
- **Unklare Fälle bleiben sichtbar:** Ungültige Lagerplätze, unlesbare Daten und widersprüchliche Folgen werden als „Status unklar“ mit Grund ausgewiesen.

## Meilensteine

### M1 – Ableitungslogik für den CSV-Verlauf

Voraussetzung: keine.  
Ergebnis: Eine testbare Funktion, die aus CSV-Ereignissen einen damaligen Platzstatus ableitet.

Aufgaben:

- [ ] `internal/importcsv/derive.go` anlegen.
- [ ] Ereignisse je Lagerplatz chronologisch sortieren: Datum, bei Gleichstand `history_events.id`.
- [ ] Zustandsautomat `free` / `stored` / `reserved` implementieren.
- [ ] Pro Zeile ableiten: `state_after`, `is_latest`, `superseded_by`, `successor_operation`, `conflict`.
- [ ] Regeln für `storage`, `wheel_change`, `release`, `reservation` und unbekannte Vorgänge umsetzen.
- [ ] Zeilen ohne lesbares Datum als `unknown` behandeln und nicht in die Zustandsfolge einbeziehen.
- [ ] Konfliktfälle erkennen:
  - Radwechsel ohne vorherige Einlagerung
  - Auslagerung ohne Bestand
  - Reservierung auf belegtem Platz
  - Platz ohne Auslagerung neu belegt
  - Kunde/Kennzeichen weicht am selben Platz ab
- [ ] Tests in `internal/importcsv/derive_test.go`.

**Fertig, wenn:** Die Ableitung für Einlagerung → Radwechsel → Auslagerung, Reservierungen, Identitätswechsel, Gleichstände und unlesbare Daten korrekt und getestet ist.

---

### M2 – Persistenz, Migration und Backfill

Voraussetzung: M1.  
Ergebnis: Der abgeleitete Status wird dauerhaft gespeichert und für bestehende Importe nachberechnet.

Aufgaben:

- [ ] Migration `migrations/020_csv_derived_status.sql` anlegen.
- [ ] Tabelle `csv_event_state` mit `event_id`, `place`, `operation`, `occurred_at`, `tire_type`, `state_after`, `is_latest`, `superseded_by`, `successor_operation`, `conflict`, `computed_at` anlegen.
- [ ] Indizes auf `place` und `(state_after, is_latest)` anlegen.
- [ ] Tabelle `csv_state_meta` für `algorithm_version` und `computed_at` anlegen.
- [ ] In `internal/database/database.go`: `currentSchema = 20` und Migration in die Liste aufnehmen.
- [ ] `internal/database/csv_state.go` mit `RebuildCSVEventStates`, `ensureCSVEventStates` und `rebuildCSVEventStatesTx` anlegen.
- [ ] Beim Start vorhandene CSV-Importe automatisch nachberechnen, wenn Meta-Version fehlt, abweicht oder die Zeilenzahl nicht passt.
- [ ] In `internal/database/csv_import.go` den Status nach dem Einfügen innerhalb derselben Transaktion neu berechnen.
- [ ] Tests in `internal/database/csv_state_test.go` und Erweiterung von `csv_import_test.go`.

**Fertig, wenn:** Neue Importe und bestehende Datenbanken ohne erneuten CSV-Import einen vollständigen `csv_event_state` besitzen.

---

### M3 – Historie und UI

Voraussetzung: M2.  
Ergebnis: CSV-Zeilen zeigen einen verständlichen Archivstatus statt der pauschalen Meldung.

Aufgaben:

- [ ] `internal/models/search.go` um `ArchiveState`, `ArchiveLatest`, `ArchiveNote`, `ArchiveSuccessor` erweitern.
- [ ] `BrowseHistory`, `resultPage` und `historyResults` per `LEFT JOIN csv_event_state` erweitern.
- [ ] Scan- und Zuweisungslogik ergänzen; Nicht-CSV-Zeilen bleiben unverändert.
- [ ] `web/js/search-card.js`:
  - pauschalen Text `CSV-Archiv · Lagerstatus nicht abgeleitet` entfernen;
  - abgeleitete Labels anzeigen:
    - `CSV-Archiv · damals eingelagert (letzter CSV-Stand)`
    - `CSV-Archiv · Radwechsel, damals eingelagert (letzter CSV-Stand)`
    - `CSV-Archiv · damals ausgelagert`
    - `CSV-Archiv · damals reserviert`
    - `CSV-Archiv · damals eingelagert, später ausgelagert`
    - `CSV-Archiv · damals eingelagert, durch späteren Vorgang ersetzt`
    - `CSV-Archiv · Status unklar` plus Grund
  - Detailtext auf „Status aus dem CSV-Verlauf abgeleitet. Keine PDF-Quittung, keine aktive Lagerbelegung.“ ändern.
- [ ] `web/history.html`: Hilfetext anpassen und Cache-Parameter für `search-card.js` erhöhen.
- [ ] Tests in `internal/database/history_browse_test.go`.

**Fertig, wenn:** Jede CSV-Zeile entweder einen abgeleiteten Status oder einen konkreten Unklar-Grund zeigt und die pauschale Meldung nicht mehr vorkommt.

---

### M4 – Saisonfortschritt

Status: umgesetzt.
Voraussetzung: M2. Kann parallel zu M3 umgesetzt werden.  
Ergebnis: CSV-Radwechsel der aktuellen Saison zählen im Saisonfortschritt mit.

Aufgaben:

- [ ] `SeasonProgress` um `CSVCompleted` mit JSON-Feld `csv_completed` erweitern.
- [ ] CSV-`wheel_change`-Ereignisse mit lesbarem Datum im Saisonzeitraum und `occurred_at <= now` laden.
- [ ] Eindeutigen Dedup-Schlüssel verwenden: normalisiertes Kennzeichen (oder Name), Lagerplatz, Kalendertag in `Europe/Berlin`.
- [ ] Doppelzählung mit bereits erfassten `recorded`-Radwechseln desselben Schlüssels vermeiden.
- [ ] `CSVCompleted` zu `Completed` addieren; `Total = Completed + Open` beibehalten.
- [ ] Spätere Auslagerungen, Reifentyp und ungültige Lagerplätze dürfen die Zählung nicht verhindern, solange Datum und Vorgangsart gültig sind.
- [ ] `web/js/season.js`: Erklärungstext und Detailanzeige „davon X aus CSV-Import“ ergänzen; Cache-Parameter erhöhen.
- [ ] Tests in `internal/database/season_test.go` für:
  - Radwechsel in der Saison
  - Radwechsel außerhalb der Saison
  - spätere Auslagerung
  - zukünftiges Datum
  - doppelten Dedup-Schlüssel
  - vorhandenen echten Radwechsel
  - `csv_completed`

**Fertig, wenn:** Die Saisonanzeige CSV-Radwechsel korrekt zählt, ohne Belegungen doppelt zu erzeugen oder Vorgänge doppelt zu zählen.

---

### M5 – Dokumentation und Abnahme

Voraussetzung: M3 und M4.  
Ergebnis: Verhalten ist dokumentiert und vollständig geprüft.

Aufgaben:

- [ ] `docs/csv-import.md` im Abschnitt „Datenerhaltung“ aktualisieren:
  - aktive CSV-Bestände und ihre Weiterverwendung; historische CSV-Vorgänge
    erhalten keine PDF-Quittung;
  - Historienstatus wird aus dem CSV-Verlauf abgeleitet;
  - CSV-Radwechsel der aktuellen Saison zählen mit, auch bei späterer Auslagerung;
  - unklare Fälle bleiben als solche sichtbar.
- [ ] `docs/saison.md` um die CSV-Zählung ergänzen, falls dort die Zählweise beschrieben ist.
- [ ] `docs/historie.md` um den abgeleiteten CSV-Status ergänzen.
- [ ] Vollständige Tests und `go vet` ausführen.
- [ ] Manuell prüfen: Vorschau, Import, Historie, Saisonanzeige, Neustart mit bestehenden Importen.

**Fertig, wenn:** Alle Abnahmekriterien erfüllt sind und die Dokumentation das tatsächliche Verhalten beschreibt.

## Abhängigkeiten

```text
M1 ──► M2 ──► M3 ──► M5
          └──► M4 ──► M5
```

M3 und M4 können nach M2 parallel bearbeitet werden.

## Abnahmekriterien

1. Ein CSV-Radwechsel im aktuellen Saisonzeitraum erhöht `completed` und `csv_completed`.
2. Eine spätere CSV-Auslagerung reduziert diese Zählung nicht.
3. Radwechsel außerhalb der Saison oder mit unlesbarem Datum zählen nicht.
4. Ein bereits in der neuen App erfasster Radwechsel desselben Fahrzeugs am selben Tag wird nicht doppelt gezählt.
5. CSV-Zeilen zeigen einen abgeleiteten Status statt „Lagerstatus nicht abgeleitet“.
6. Unklare Fälle zeigen „Status unklar“ mit konkretem Grund.
7. Nur der letzte eindeutige Vorgang pro gültigem Platz erzeugt einen aktiven
   Bestand; vorhandene Belegungen und Reservierungen bleiben unverändert.
8. Bestehende CSV-Importe werden beim Start automatisch nachberechnet.
9. Alle bestehenden Tests bleiben grün.

## Risiken und Gegenmaßnahmen

| Risiko | Gegenmaßnahme |
| --- | --- |
| Alte CSV-Daten sind widersprüchlich | Konflikte ableiten und als „Status unklar“ mit Grund anzeigen, nicht raten. |
| Doppelzählung durch überlappende Exporte | Vorhandener `import_key` plus Saison-Dedup-Schlüssel. |
| Doppelzählung mit neuer App | Abgleich mit `recorded`-Radwechseln über Kennzeichen/Name, Platz und Kalendertag. |
| Falsche Reihenfolge bei gleichen Zeitstempeln | Sortierung über `history_events.id` als stabile Importreihenfolge. |
| Performance bei vielen CSV-Zeilen | Status einmalig speichern, Indizes auf Platz und Status, Rebuild nur bei Bedarf. |
| Versehentliches Überschreiben neuer Bestände | Bestandsableitung nur für freie gültige Plätze; Konflikte bleiben Archiv und werden angezeigt. |

## Später / optional

- Unterstützung für Exporte aus `3-OLD` mit abschließender leerer Kopfzeilenspalte (`...,profiltiefe,`).
- Admin-Schaltfläche „CSV-Status neu berechnen“.
- Zusätzlicher Historienfilter nach abgeleitetem CSV-Status.

## Verifikation

```bash
GOCACHE="$PWD/.cache/go-build" \
GOMODCACHE="$PWD/.cache/go-mod" \
GOTMPDIR="$PWD/.cache/tmp" \
TMPDIR="$PWD/.cache/tmp" \
go test ./...
```

```bash
GOCACHE="$PWD/.cache/go-build" \
GOMODCACHE="$PWD/.cache/go-mod" \
GOTMPDIR="$PWD/.cache/tmp" \
TMPDIR="$PWD/.cache/tmp" \
go vet ./...
```
