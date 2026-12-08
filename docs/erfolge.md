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
- **Aktivieren/Deaktivieren:** Inaktive Erfolge werden in der Rangliste und bei
  der Erfolgsauswertung nicht angezeigt und nicht gezählt.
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
gilt als freigeschaltet, sobald der gewertete Allzeit-Wert die Schwelle erreicht.
Der Fortschritt wird live aus den Statistiken berechnet; es gibt keine separate
Award-Tabelle und keine manuelle Zuerkennung.

Manuelle Korrekturen am Mitarbeiter-Gesamt zählen **nicht** mit. Erfolge verwenden
ausschließlich die tatsächlich erfassten Vorgänge und betrachten immer die
Allzeit-Werte, unabhängig von der auf der Startseite gewählten Saison.

## Zurücksetzen je Mitarbeiter

Im Admin-Reiter **Mitarbeiter** lässt sich der Erfolgsfortschritt eines
Mitarbeiters im Detail-Drawer über **Erfolge zurücksetzen** zurücksetzen. Nach
einer Bestätigung speichert die App die aktuellen Allzeit-Zähler als Basis in
`employee_achievement_resets`.

- Gewertet wird danach nur noch die Differenz zwischen aktuellem Zähler und Basis.
- Alle Erfolge sind unmittelbar nach dem Reset wieder gesperrt und müssen erneut
  verdient werden.
- Ein erneuter Reset ersetzt die bisherige Basis; frühere Erfolge können dadurch
  erneut gesperrt werden.
- Mitarbeiterstatistik, Saisonwerte, Historie und Belege bleiben unverändert.
- Erfolgsdefinitionen, Schwellen und Metriken bleiben unverändert.
- Korrekturwerte für die Anzeige der Gesamt-Vorgänge zählen weiterhin nicht mit.

## Anzeige auf der Startseite

Die Startseite zeigt nur das kompakte Mitarbeiterdiagramm der aktuellen Saison.
Es gibt dort keine Erfolgsanzahl, keine Badges und keinen Erfolgsdialog. Die
Erfolge stehen im Adminbereich und auf der Rangliste zur Verfügung.

## Rangliste

`/ranking.html` zeigt Rangliste und Erfolgsliste getrennt für die aktuelle Saison
und für Allzeit. Die Rangliste ordnet die Mitarbeiter nach ihren erfassten
Vorgängen; die Erfolgsliste zeigt freigeschaltete und offene Erfolge mit
Fortschritt. Korrekturwerte der Gesamt-Vorgänge verändern die Rangliste nicht.
Die Seite ist eine Anzeige und ändert keine Statistik.

## Mitarbeiterübersicht

Im Admin-Reiter **Mitarbeiter** zeigt die kompakte Tabelle die Anzahl
freigeschalteter Erfolge je Mitarbeiter. Der Detail-Drawer listet die einzelnen
Erfolge mit Fortschritt und bietet den Reset. Die Berechnung erfolgt zusammen mit
der Mitarbeiterstatistik aus denselben Allzeit-Vorgängen abzüglich einer
gespeicherten Reset-Basis.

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
| `POST /api/admin/employees/{id}/achievements/reset` | Erfolgsfortschritt eines Mitarbeiters auf den aktuellen Stand zurücksetzen (Admin) |

Die Endpunkte benötigen Admin-Sitzung und CSRF-Token. Änderungen verwenden die
gelesene Revision; ein Konflikt antwortet mit HTTP 409, ungültige Werte mit
HTTP 422. Details: [Betrieb und HTTP-API](betrieb-und-api.md).
