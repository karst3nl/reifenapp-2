# Mitarbeiter

Die App speichert zu jedem neuen Vorgang, welcher Mitarbeiter ihn ausgeführt
hat. So lässt sich in der Historie und auf dem Beleg nachvollziehen, wer eine
Einlagerung, einen Radwechsel, eine Reservierung, eine Auslagerung oder eine
Umlagerung gebucht hat.

## Mitarbeiter verwalten

Administration → **Mitarbeiter**.

- **Anlegen:** Namen eingeben und **Mitarbeiter anlegen** wählen.
- **Bearbeiten:** In der Tabelle **Bearbeiten** wählen, Namen ändern oder den
  Haken **Aktiv für neue Vorgänge** entfernen.
- **Deaktivieren:** Ein deaktivierter Mitarbeiter bleibt in bestehenden
  Vorgängen sichtbar, kann aber bei neuen Vorgängen nicht mehr ausgewählt
  werden. Gelöscht wird niemand, damit die Historie vollständig bleibt.
- **Statistik:** Die Tabelle zählt Einlagerungen, Radwechsel, Reservierungen,
  Auslagerungen, Umlagerungen und Admin-Korrekturen je Mitarbeiter. Vorgänge
  ohne Mitarbeiter erscheinen als **Nicht zugeordnet**.

Regeln:

- Namen müssen eindeutig sein; Groß-/Kleinschreibung und doppelte Leerzeichen
  werden dabei nicht unterschieden.
- Mindestens ein Mitarbeiter muss aktiv bleiben.
- Vorgänge verweisen auf die Mitarbeiternummer. Eine Umbenennung gilt deshalb
  auch für bereits gespeicherte Vorgänge, ohne die Historie selbst zu verändern.

## Pflichtauswahl bei Vorgängen

Bei folgenden Aktionen muss ein aktiver Mitarbeiter ausgewählt werden:

- Neueinlagerung, Radwechsel und Reservierung auf der Startseite,
- Auslagerung auf der Startseite,
- Umlagerung im Adminbereich,
- Bestand bearbeiten im Adminbereich.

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
| `GET /api/employee-stats` | Auswertung je Mitarbeiter (öffentlich) |
| `GET /api/admin/employees` | Alle Mitarbeiter inklusive inaktiver (Admin) |
| `POST /api/admin/employees` | Mitarbeiter anlegen (Admin) |
| `POST /api/admin/employees/{id}` | Umbenennen oder aktivieren/deaktivieren mit Revision (Admin) |
| `GET /api/admin/employee-stats` | Auswertung im Adminbereich |

## Beleg und PDF-Designer

Der Standardbeleg zeigt den Mitarbeiter in der Kopfgruppe. Im PDF-Designer steht
das Datenfeld **Mitarbeiter** zusätzlich zur Verfügung. Bereits gespeicherte
eigene Vorlagen bleiben unverändert und können das Feld bei Bedarf ergänzen.
