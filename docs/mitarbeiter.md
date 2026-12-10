# Mitarbeiter

Die App speichert zu jedem neuen Vorgang, welcher Mitarbeiter ihn ausgeführt
hat. So lässt sich in der Historie und auf dem Beleg nachvollziehen, wer eine
Einlagerung, einen Radwechsel, eine Reservierung, eine Auslagerung oder einen
Lagerplatzwechsel (in der Historie als Umlagerung gespeichert) gebucht hat.

## Mitarbeiter verwalten

Administration → **Mitarbeiter**.

Der Reiter zeigt oben KPI-Karten mit den wichtigsten Kennzahlen und darunter eine
kompakte Tabelle. Ein Klick auf einen Mitarbeiter öffnet den Detail-Dialog mit
Stammdaten, Statistik, Erfolgen und den Aktionen.

- **Anlegen:** Namen eingeben und **Mitarbeiter anlegen** wählen.
- **Bearbeiten:** Im Detail-Dialog Namen, Farbe oder Aktivstatus ändern.
- **Deaktivieren:** Ein deaktivierter Mitarbeiter bleibt in bestehenden
  Vorgängen sichtbar, kann aber bei neuen Vorgängen nicht mehr ausgewählt
  werden.
- **Löschen:** **Löschen** im Detail-Dialog entfernt einen Mitarbeiter aus der
  Auswahl und aus der namentlichen Statistik, ohne Historie oder Vorgänge zu
  löschen. Seine erfassten Vorgänge zählen in der Statistik als **Nicht
  zugeordnet**. Die Löschung ist ein Soft-Delete mit `deleted_at`; der letzte
  aktive Mitarbeiter kann nicht gelöscht werden. Über **Gelöschte anzeigen**
  erscheint die Liste der gelöschten Mitarbeiter; **Wiederherstellen** holt einen
  Eintrag zurück. Wiederhergestellte Mitarbeiter sind zunächst **inaktiv** und
  müssen im Detail-Dialog geprüft und wieder aktiviert werden.
- **Statistik:** Die Tabelle zählt Einlagerungen, Radwechsel, Reservierungen,
  Auslagerungen und Umlagerungen je Mitarbeiter. Admin-Korrekturen werden separat
  ausgewiesen und zählen nicht in die erfassten Vorgänge. Bestandslöschungen sind
  reine Admin-Aufgaben, erzeugen keinen Mitarbeiter-Vorgang und werden separat im
  Löschprotokoll geführt. Vorgänge ohne Mitarbeiter und Vorgänge gelöschter
  Mitarbeiter erscheinen als **Nicht zugeordnet**.
- **Gesamt-Vorgänge (Anzeige):** Im Detail-Dialog lässt sich die gewünschte
  Gesamtzahl frei einstellen. Intern speichert die App daraus den Korrekturwert
  `adjustment = gewünschte Gesamtzahl − recorded_total`. `recorded_total` ist die
  Summe der tatsächlich erfassten Vorgänge. Die Anzeige gilt nur für die
  Allzeit-Gesamtzahl im Adminbereich; Saisonkarte, Einzelzahlen, Historie und
  Erfolge bleiben unverändert.
- **Saison-Vorgänge (Anzeige):** Zusätzlich lässt sich je Mitarbeiter eine
  Anzeigeanpassung für den **aktuellen Saisonzeitraum** speichern. Sie gilt nur
  für diese Saison und verändert weder Allzeit-Zahlen noch Einzelstatistik,
  Historie oder Erfolge. Beim Wechsel in eine andere Saison wird der passende
  gespeicherte Wert verwendet; ohne Eintrag zählt die erfasste Saisonleistung.
- **Erfolge zurücksetzen:** Im Detail-Dialog setzt **Erfolge zurücksetzen** den
  Erfolgsfortschritt des Mitarbeiters nach Bestätigung zurück. Die App speichert
  dafür die aktuellen Allzeit-Zähler als Basis in
  `employee_achievement_resets`. Danach zählen nur noch Vorgänge nach diesem
  Zeitpunkt; alle Erfolge sind zunächst wieder gesperrt. Statistik, Historie und
  die Erfolgsdefinitionen bleiben unverändert. Details: [Erfolge](erfolge.md).
- **Erfolge:** Der Detail-Dialog zeigt die freigeschalteten Erfolge und den Fortschritt.
  Die Berechnung nutzt die echten Allzeit-Vorgänge abzüglich einer gespeicherten
  Basis; Korrekturwerte zählen nicht mit.
- **Farbe:** Optional lässt sich je Mitarbeiter eine eigene Farbe für das
  Kuchendiagramm wählen. Ohne eigene Farbe wird automatisch eine Farbe aus der
  Palette verwendet. Die Farbe erscheint identisch auf der Startseite und im
  Adminbereich.
- **Diagramm:** Die Startseite zeigt nur das kompakte Kuchendiagramm der aktuellen
  Saison, einschließlich eines im Adminbereich festgelegten Saisonbereichs. In
  seiner Mitte steht die Gesamtzahl der dargestellten Mitarbeiter-Vorgänge als
  reine Zahl; **Nicht zugeordnet** bleibt separat ausgewiesen. Das Diagramm
  öffnet keinen Dialog und zeigt keine Erfolge oder Badges. Im Adminbereich zeigt
  dasselbe Diagramm ohne zentrale Gesamtzahl die Vorgänge seit Beginn.
  CSV-Importe, Altbestände und Admin-Korrekturen zählen nicht mit.
- **Rangliste:** `/ranking.html` zeigt Rangliste und Erfolgsliste je Mitarbeiter
  für die aktuelle Saison oder Allzeit. Siehe [Erfolge](erfolge.md).

Regeln:

- Namen müssen eindeutig sein; Groß-/Kleinschreibung und doppelte Leerzeichen
  werden dabei nicht unterschieden.
- Mindestens ein Mitarbeiter muss aktiv bleiben.
- Vorgänge verweisen auf die Mitarbeiternummer. Eine Umbenennung gilt deshalb
  auch für bereits gespeicherte Vorgänge, ohne die Historie selbst zu verändern.
- Die **Gesamt-Vorgänge (Anzeige)** ist nur eine Anzeigeanpassung der
  Allzeit-Gesamtzahl im Adminbereich. Sie verändert keine Historieneinträge, keine
  Einzelzahlen und keine Erfolge.

## Pflichtauswahl bei Vorgängen

Bei folgenden Aktionen muss ein aktiver Mitarbeiter ausgewählt werden:

- Neueinlagerung, Radwechsel und Reservierung,
- Auslagerung,
- Reservierung aufheben in der Kapazitätsübersicht,
- Bestand bearbeiten im Adminbereich, auch bei einem Lagerplatzwechsel.

Ohne aktiven Mitarbeiter können keine neuen Vorgänge gespeichert werden. Nach
einer Neuinstallation oder einem Update auf diese Version zuerst im Adminbereich
mindestens einen Mitarbeiter anlegen.

## Daten und API

Die Migration `020_employees.sql` legt die Tabelle `employees` an und verknüpft
Vorgänge, Bestandsdetails und Admin-Korrekturen über `employee_id`. Bestehende
Vorgänge bleiben ohne Zuordnung und werden als **Nicht zugeordnet** gezählt.
`026_employee_adjustment.sql` ergänzt den Korrekturwert,
`028_employee_achievements.sql` die Erfolgsdefinitionen,
`029_employee_achievement_resets.sql` die Reset-Basis und
`032_season_employee.sql` die Spalte `deleted_at` sowie die Tabelle
`employee_season_adjustments` für Saison-Korrekturen.

| Methode und Pfad | Zweck |
| --- | --- |
| `GET /api/employees` | Aktive Mitarbeiter für die Vorgangsformulare |
| `GET /api/employee-stats?period=season` | Auswertung der aktuellen Saison (öffentlich); `period=all` für Allzeit. Zusätzlich `recorded_total`, `total`, `adjustment`, `achievements`, `achievement_count` und `achievement_reset_at` je Mitarbeiter |
| `GET /api/admin/employees` | Alle Mitarbeiter inklusive inaktiver; mit `?deleted=1` auch gelöschte (Admin) |
| `POST /api/admin/employees` | Mitarbeiter anlegen, inklusive `adjustment` und optional `season_adjustment` (Admin) |
| `POST /api/admin/employees/{id}` | Umbenennen, aktivieren/deaktivieren, `adjustment` oder `season_adjustment` ändern mit Revision (Admin) |
| `POST /api/admin/employees/{id}/delete` | Mitarbeiter nach Bestätigung und Revision soft-löschen (Admin, CSRF) |
| `POST /api/admin/employees/{id}/restore` | Gelöschten Mitarbeiter nach Revision wiederherstellen; kommt inaktiv zurück (Admin, CSRF) |
| `POST /api/admin/employees/{id}/achievements/reset` | Erfolgsfortschritt auf den aktuellen Stand zurücksetzen (Admin, CSRF) |
| `GET /api/admin/employee-stats?period=all` | Auswertung im Adminbereich inklusive Erfolgen |
| `GET /api/admin/achievements` | Erfolge verwalten; siehe [Erfolge](erfolge.md) |

## Beleg und PDF-Designer

Der Standardbeleg zeigt den Mitarbeiter in der Kopfgruppe. Im PDF-Designer steht
das Datenfeld **Mitarbeiter** zusätzlich zur Verfügung. Bereits gespeicherte
eigene Vorlagen bleiben unverändert und können das Feld bei Bedarf ergänzen.
