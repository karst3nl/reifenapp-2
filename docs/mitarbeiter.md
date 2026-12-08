# Mitarbeiter

Die App speichert zu jedem neuen Vorgang, welcher Mitarbeiter ihn ausgeführt
hat. So lässt sich in der Historie und auf dem Beleg nachvollziehen, wer eine
Einlagerung, einen Radwechsel, eine Reservierung, eine Auslagerung oder einen
Lagerplatzwechsel (in der Historie als Umlagerung gespeichert) gebucht hat.

## Mitarbeiter verwalten

Administration → **Mitarbeiter**.

- **Anlegen:** Namen eingeben und **Mitarbeiter anlegen** wählen.
- **Bearbeiten:** In der Tabelle **Bearbeiten** wählen, Namen ändern oder den
  Haken **Aktiv für neue Vorgänge** entfernen.
- **Deaktivieren:** Ein deaktivierter Mitarbeiter bleibt in bestehenden
  Vorgängen sichtbar, kann aber bei neuen Vorgängen nicht mehr ausgewählt
  werden. Gelöscht wird niemand, damit die Historie vollständig bleibt.
- **Statistik:** Die Tabelle zählt Einlagerungen, Radwechsel, Reservierungen,
  Auslagerungen und Umlagerungen je Mitarbeiter. Admin-Korrekturen werden separat
  ausgewiesen und zählen nicht in **Gesamt**. Bestandslöschungen sind reine
  Admin-Aufgaben, erzeugen keinen Mitarbeiter-Vorgang und werden separat im
  Löschprotokoll geführt. Vorgänge ohne Mitarbeiter erscheinen als **Nicht zugeordnet**.
- **Vorgänge-Korrektur:** Im Mitarbeiterformular lässt sich ein Korrekturwert
  zwischen -1.000.000 und 1.000.000 eintragen. Er wird ausschließlich auf die
  Allzeit-Gesamtzahl im Adminbereich addiert. Die erfassten Einzelzahlen und die
  Saisonkarte der Startseite bleiben unverändert.
- **Anpassung:** Die Spalte **Anpassung** zeigt den Korrekturwert. Die Gesamtspalte
  enthält echte Vorgänge plus Korrektur; ein Tooltip nennt die Zusammensetzung,
  zum Beispiel „12 erfasste Vorgänge + 3 Korrektur“.
- **Erfolge:** Die Spalte **Erfolge** zeigt die Anzahl freigeschalteter Erfolge.
  Die Berechnung nutzt die echten Allzeit-Vorgänge; Korrekturwerte zählen nicht mit.
  Details: [Erfolge](erfolge.md).
- **Farbe:** Optional lässt sich je Mitarbeiter eine eigene Farbe für das
  Kuchendiagramm wählen. Ohne eigene Farbe wird automatisch eine Farbe aus der
  Palette verwendet. Die Farbe erscheint identisch auf der Startseite und im
  Adminbereich.
- **Diagramm:** Auf der Startseite steht das Kuchendiagramm der aktuellen Saison
  direkt links im Hauptbereich, ohne Öffnen eines Dialogs. Im Adminbereich zeigt
  dasselbe Diagramm die Vorgänge seit Beginn. CSV-Importe, Altbestände und
  Admin-Korrekturen zählen nicht mit.

Regeln:

- Namen müssen eindeutig sein; Groß-/Kleinschreibung und doppelte Leerzeichen
  werden dabei nicht unterschieden.
- Mindestens ein Mitarbeiter muss aktiv bleiben.
- Vorgänge verweisen auf die Mitarbeiternummer. Eine Umbenennung gilt deshalb
  auch für bereits gespeicherte Vorgänge, ohne die Historie selbst zu verändern.
- Die **Vorgänge-Korrektur** ist nur eine Anzeigeanpassung der Allzeit-Gesamtzahl
  im Adminbereich. Sie verändert keine Historieneinträge, keine Einzelzahlen und
  keine Erfolge.

## Pflichtauswahl bei Vorgängen

Bei folgenden Aktionen muss ein aktiver Mitarbeiter ausgewählt werden:

- Neueinlagerung, Radwechsel und Reservierung auf der Startseite,
- Auslagerung auf der Startseite,
- Bestand bearbeiten im Adminbereich, auch bei einem Lagerplatzwechsel.

Ohne aktiven Mitarbeiter können keine neuen Vorgänge gespeichert werden. Nach
einer Neuinstallation oder einem Update auf diese Version zuerst im Adminbereich
mindestens einen Mitarbeiter anlegen.

## Daten und API

Die Migration `020_employees.sql` legt die Tabelle `employees` an und verknüpft
Vorgänge, Bestandsdetails und Admin-Korrekturen über `employee_id`. Bestehende
Vorgänge bleiben ohne Zuordnung und werden als **Nicht zugeordnet** gezählt.

| Methode und Pfad | Zweck |
| --- | --- |
| `GET /api/employees` | Aktive Mitarbeiter für die Vorgangsformulare |
| `GET /api/employee-stats?period=season` | Auswertung der aktuellen Saison (öffentlich); `period=all` für Allzeit. Zusätzlich `achievements`, `achievement_count` und `adjustment` je Mitarbeiter |
| `GET /api/admin/employees` | Alle Mitarbeiter inklusive inaktiver (Admin) |
| `POST /api/admin/employees` | Mitarbeiter anlegen, inklusive `adjustment` (Admin) |
| `POST /api/admin/employees/{id}` | Umbenennen, aktivieren/deaktivieren oder `adjustment` ändern mit Revision (Admin) |
| `GET /api/admin/employee-stats?period=all` | Auswertung im Adminbereich inklusive Erfolgen |
| `GET /api/admin/achievements` | Erfolge verwalten; siehe [Erfolge](erfolge.md) |

## Beleg und PDF-Designer

Der Standardbeleg zeigt den Mitarbeiter in der Kopfgruppe. Im PDF-Designer steht
das Datenfeld **Mitarbeiter** zusätzlich zur Verfügung. Bereits gespeicherte
eigene Vorlagen bleiben unverändert und können das Feld bei Bedarf ergänzen.
