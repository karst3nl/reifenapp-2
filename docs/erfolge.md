# Erfolge

Die App kann Mitarbeitern Erfolge für erfasste Vorgänge anzeigen – ähnlich wie
Auszeichnungen in Videospielen. Die Erfolge werden automatisch aus den echten
Vorgängen berechnet. Eine manuelle Vergabe gibt es nicht.

## Verwaltung

Administration → **Erfolge**.

In der Liste stehen alle Erfolge einschließlich inaktiver Einträge mit Name, Icon,
Metrik, Schwelle, Status und Reihenfolge.

- **Anlegen:** Name, Beschreibung, Icon, Metrik, Schwelle, Reihenfolge und
  Aktivstatus erfassen.
- **Bearbeiten:** Eintrag öffnen, Werte ändern und speichern.
- **Löschen:** Eintrag nach Bestätigung entfernen.
- **Aktivieren/Deaktivieren:** Inaktive Erfolge werden auf der Startseite nicht
  angezeigt und nicht gezählt.
- **Standard-Erfolge ergänzen:** Legt fehlende Standard-Erfolge wieder an.
  Vorhandene eigene Erfolge bleiben erhalten; bei einem Namenskonflikt wird der
  Standard übersprungen.

## Metriken und Schwelle

| Metrik | Gezählt werden |
| --- | --- |
| `total` | Alle echten Vorgänge |
| `storage` | Einlagerungen |
| `wheel_change` | Radwechsel |
| `reservation` | Reservierungen |
| `release` | Auslagerungen |
| `relocation` | Umlagerungen |

Die **Schwelle** gibt an, wie viele Vorgänge für den Erfolg nötig sind. Ein Erfolg
gilt als freigeschaltet, sobald der Allzeit-Wert die Schwelle erreicht. Der
Fortschritt wird live aus den Statistiken berechnet; es gibt keine separate
Award-Tabelle und keine manuelle Zuerkennung.

Manuelle Korrekturen am Mitarbeiter-Gesamt zählen **nicht** mit. Erfolge verwenden
ausschließlich die tatsächlich erfassten Vorgänge und betrachten immer die
Allzeit-Werte, unabhängig von der auf der Startseite gewählten Saison.

## Anzeige auf der Startseite

Im Mitarbeiterbereich der Startseite stehen ein Button **Erfolge** mit der Anzahl
freigeschalteter Erfolge sowie kompakte Badges der wichtigsten Erfolge. Der Dialog
listet alle Mitarbeiter und je Mitarbeiter die aktiven Erfolge:

- freigeschaltete Erfolge als farbiges Badge,
- offene Erfolge gedimmt mit Fortschrittsbalken und Wert, zum Beispiel `12 / 25`,
- Beschreibung und Metrik.

Die Anzeige ändert nichts an der Saisonstatistik oder am Saison-Diagramm.

## Mitarbeiterübersicht

Im Admin-Reiter **Mitarbeiter** zeigt die Spalte **Erfolge** die Anzahl
freigeschalteter Erfolge je Mitarbeiter. Die Berechnung erfolgt zusammen mit der
Mitarbeiterstatistik aus denselben Allzeit-Vorgängen.

## Standard-Erfolge

Die Ausgangskonfiguration enthält fiktive Standard-Erfolge, zum Beispiel:

| Erfolg | Metrik | Schwelle |
| --- | --- | --- |
| Erster Vorgang | `total` | 1 |
| Rädertauscher | `wheel_change` | 10 |
| Saisonprofi | `wheel_change` | 50 |
| Einlagerer | `storage` | 25 |
| Reservierungsprofi | `reservation` | 10 |
| Auslagerungsprofi | `release` | 25 |
| Allrounder | `total` | 100 |
| Lagermeister | `total` | 500 |

Alle Standard-Erfolge sind editierbar, deaktivierbar und löschbar.

## API

| Methode und Pfad | Zweck |
| --- | --- |
| `GET /api/admin/achievements` | Alle Erfolge inklusive inaktiver (Admin) |
| `POST /api/admin/achievements` | Erfolg anlegen (Admin) |
| `POST /api/admin/achievements/{id}` | Erfolg bearbeiten (Admin) |
| `DELETE /api/admin/achievements/{id}` | Erfolg löschen (Admin) |
| `POST /api/admin/achievements/restore-defaults` | Fehlende Standard-Erfolge ergänzen (Admin) |

Die Endpunkte benötigen Admin-Sitzung und CSRF-Token. Änderungen verwenden die
gelesene Revision; ein Konflikt antwortet mit HTTP 409, ungültige Werte mit
HTTP 422. Details: [Betrieb und HTTP-API](betrieb-und-api.md).
