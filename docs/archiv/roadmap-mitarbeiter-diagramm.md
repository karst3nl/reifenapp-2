# Roadmap: Mitarbeiter-Kuchendiagramm

> **Archiviert.** Dieses Dokument beschreibt die ursprüngliche Planung und kann
> vom aktuellen Stand abweichen. Verbindlich sind
> [Mitarbeiter](../mitarbeiter.md) und die [Dokumentationsübersicht](../README.md).

Stand: 2026-12-08
Status: umgesetzt (Startseite direkt links, Adminbereich, eigene Farben)

## Ziel

Die Vorgänge aller Mitarbeiter sollen als Kuchendiagramm sichtbar sein:

- **Startseite:** Vorgänge der **aktuellen Saison** je Mitarbeiter.
- **Adminbereich:** Vorgänge **seit Beginn** je Mitarbeiter inklusive Gesamtzähler.
- **Admin-Korrekturen zählen nicht.**
- Mitarbeiternamen dürfen angezeigt werden.
- Keine externe Chart-Bibliothek und kein Frontend-Build. Umsetzung als SVG.

## Zählregeln

Gezählt werden ausschließlich `recorded`-Vorgänge mit Mitarbeiterzuordnung:

- Neueinlagerung (`storage`)
- Radwechsel (`wheel_change`)
- Reservierung (`reservation`)
- Auslagerung (`release`)
- Umlagerung (`relocation`)

Nicht gezählt werden:

- Admin-Korrekturen (`admin_stock_corrections`)
- CSV-Importe (`source='csv'`) und sonstige Altbestände
- Vorgänge ohne Mitarbeiter als eigenes Segment; sie werden separat als
  „Nicht zugeordnet“ ausgewiesen

Inaktive Mitarbeiter bleiben sichtbar, wenn sie im Zeitraum Vorgänge hatten.

## Zeitraum

- **Startseite:** `models.CurrentSeason(time.Now())`, Zeitzone `Europe/Berlin`.
  Gezählt wird vom Saisonstart bis jetzt.
- **Adminbereich:** keine Zeitbegrenzung (Allzeit).
- Die Saisonbezeichnung (z. B. „Winter 2026/27“) wird im Startseiten-Dialog
  angezeigt.

## Backend

### Datenbank

Datei: `internal/database/employees.go`

- `EmployeeActivityStats` um einen Zeitraum erweitern:
  - Parameter `from`, `until time.Time`; Nullwerte bedeuten Allzeit.
  - Filter über `history_index.occurred_ns` (indiziert), nicht über Textdaten.
- `EmployeeActivityReport` erweitern:
  - `Scope string` (`season` oder `all`)
  - `Season *models.Season` (nur bei `season`)
  - `Unassigned int` (Vorgänge ohne Mitarbeiter im Zeitraum)
- `EmployeeActivity.Total` künftig **ohne** Korrekturen berechnen:
  `Storage + WheelChange + Reservation + Release + Relocation`.
- `Correction` bleibt als eigenes Feld für die Admin-Tabelle erhalten.
- Die bestehende Zeile „Nicht zugeordnet“ (ID 0) kann im Ergebnis bleiben;
  das Diagramm filtert sie heraus und nutzt `Unassigned` für den Hinweis.
- Abfrage effizient gestalten: gefilterte CTE über
  `history_events JOIN history_index`, danach Gruppierung je Mitarbeiter.
  Keine sechs ungefilterten korrelierten Subqueries pro Mitarbeiter.

### API

Datei: `internal/handlers/employees.go`

- `period`-Query-Parameter:
  - `period=season` → aktuelle Saison
  - `period=all` → Allzeit (Standard für Abwärtskompatibilität)
- Bei `season`:
  - `season := models.CurrentSeason(now())`
  - `from = season.Start`
  - `until = min(season.End, now()+1ns)`
  - `Season` in die Antwort aufnehmen.
- Bei ungültigem `period` → HTTP 400.
- Handler mit injizierbarer `now`-Funktion für Tests, analog zu
  `seasonProgress`.

Routen:

| Methode und Pfad | Zweck |
| --- | --- |
| `GET /api/employee-stats?period=season` | Startseite: aktuelle Saison |
| `GET /api/admin/employee-stats?period=all` | Admin: Allzeit |

Die Admin-Route bleibt geschützt. Die öffentliche Route liefert die Saisonwerte
für die Startseite; Namen sind ausdrücklich erlaubt.

Beispielantwort:

```json
{
  "scope": "season",
  "season": {
    "kind": "winter",
    "label": "Winter 2026/27",
    "mounted_type": "Winter",
    "stored_type": "Sommer",
    "start": "2026-10-01T00:00:00+02:00",
    "end": "2027-04-01T00:00:00+02:00"
  },
  "items": [
    {
      "employee_id": 1,
      "name": "Anna Beispiel",
      "active": true,
      "storage": 3,
      "wheel_change": 5,
      "reservation": 1,
      "release": 2,
      "relocation": 0,
      "correction": 0,
      "total": 11
    }
  ],
  "total": 11,
  "unassigned": 0
}
```

### Tests

- `internal/database/employees_test.go`
  - Allzeit-Zählung ohne Korrekturen.
  - Saisonfilter: Vorgänge innerhalb/außerhalb der Saison.
  - Inaktiver Mitarbeiter mit Vorgängen im Zeitraum.
  - CSV- und Korrektur-Vorgänge werden nicht gezählt.
  - „Nicht zugeordnet“ separat.
- `internal/handlers/employees_test.go`
  - `period=season` liefert Saison-Label und gefilterte Werte.
  - `period=all` liefert Allzeit.
  - Ungültiger `period`-Wert → 400.
  - Admin-Route bleibt geschützt.

## Frontend

### Gemeinsame Chart-Komponente

Neue Dateien:

- `web/js/employee-chart.js`
  - `window.EmployeeChart.render(container, report, options)`
  - SVG-Donut mit Legende, Anzahl und Prozent.
  - Tooltip/Titel je Segment mit Aufschlüsselung nach Vorgangsart.
  - Leerer Zustand: „Noch keine Vorgänge im Zeitraum.“
  - Sortierung nach Anzahl absteigend.
  - Feste, gut unterscheidbare Farbpalette.
  - Responsive über `viewBox` und `max-width: 100%`.
  - Barrierefreiheit: `role="img"`, `aria-label`, Legende als Liste,
    zusätzliche Textzusammenfassung.
- `web/css/chart.css`
  - Layout für Diagramm, Legende, Dialog und Admin-Panel.
  - Einbindung auf Startseite und Adminseite.

### Startseite

Dateien: `web/index.html`, `web/js/employee-chart.js`, `web/css/chart.css`

- Button **Mitarbeiter** im Kopfbereich neben „Ohne Bewegung“ und
  „Reifenwarnungen“.
- Dialog mit:
  - Titel inklusive Saisonbezeichnung.
  - Donut und Legende.
  - Gesamtzahl in der Donut-Mitte.
  - Hinweis „Nicht zugeordnet: X“ (falls > 0).
  - Button „Aktualisieren“.
- Daten werden beim Öffnen des Dialogs geladen:
  `GET /api/employee-stats?period=season`.
- Bei offenem Dialog nach `workshop-data-changed` neu laden.
- Fehlerzustand mit erneutem Versuch.
- Cache-Versionen für `employee-chart.js`, `chart.css` und `index.html`
  erhöhen.

### Adminbereich

Dateien: `web/admin.html`, `web/js/admin.js`

- Im Panel **Mitarbeiter** oberhalb der Tabelle:
  - Überschrift „Vorgänge je Mitarbeiter · Allzeit“.
  - Donut mit Gesamtzahl in der Mitte.
  - Hinweis „Ohne Admin-Korrekturen“.
- Laden zusammen mit `loadEmployees`:
  `GET /api/admin/employee-stats?period=all`.
- Die bestehende Tabelle bleibt erhalten; `Gesamt` zeigt künftig die
  Vorgänge ohne Korrekturen, die Spalte `Korrekturen` bleibt separat.
- Cache-Versionen für `admin.js`, `employee-chart.js` und `chart.css` erhöhen.

## Umsetzungsschritte

1. Backend-Abfrage um Zeitraum und `Total` ohne Korrekturen erweitern.
2. API-Parameter `period` und Antwortfelder `scope`, `season`, `unassigned`
   ergänzen.
3. Tests für Datenbank und Handler erweitern; bestehende Tests grün halten.
4. `employee-chart.js` und `chart.css` anlegen.
5. Startseite: Button, Dialog, Laden/Aktualisieren, Fehler- und Leerzustand.
6. Adminbereich: Diagramm in das Mitarbeiter-Panel einbauen.
7. Responsive und Tastaturbedienung prüfen.
8. Doku aktualisieren:
   - `docs/mitarbeiter.md`
   - `docs/betrieb-und-api.md`
   - ggf. `docs/saison.md`
9. Release erstellen (siehe offene Punkte).

## Abnahmekriterien

1. Startseite zeigt für die aktuelle Saison die Vorgänge je Mitarbeiter als
   Kuchendiagramm.
2. Adminbereich zeigt die Allzeit-Vorgänge je Mitarbeiter und die Gesamtzahl.
3. Admin-Korrekturen und CSV-Importe werden nicht gezählt.
4. Inaktive Mitarbeiter mit Vorgängen erscheinen weiterhin.
5. „Nicht zugeordnet“ wird separat ausgewiesen.
6. Das Diagramm funktioniert ohne externe Bibliothek und ist auf dem Pi
   responsiv bedienbar.
7. Leerer Zeitraum und Ladefehler werden verständlich angezeigt.
8. Alle bestehenden Tests bleiben grün; neue Tests decken Zeitraum und
   Ausschlussregeln ab.

## Entscheidungen bei der Umsetzung

1. **„Nicht zugeordnet“:** nur als Hinweis unter dem Diagramm, nicht als Segment.
2. **Vorgangsarten:** Einlagerung, Radwechsel, Reservierung, Auslagerung und
   Umlagerung werden gezählt; Admin-Korrekturen und CSV-/Altbestände nicht.
3. **Startseite:** Diagramm dauerhaft links im Hauptbereich; kein Button und kein Dialog mehr.
4. **Farben:** eigene Farbe je Mitarbeiter im Adminbereich, Fallback-Palette bei leerer Farbe.
5. **Release:** noch offen; keine Version/Tag ohne Freigabe.

## Hinweis zum Arbeitsstand

Vor der Umsetzung den aktuellen Arbeitsbaum koordinieren. Es können
uncommittete Änderungen anderer Agenten vorhanden sein; nicht überschreiben.
