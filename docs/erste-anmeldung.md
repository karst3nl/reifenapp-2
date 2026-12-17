# Erste Anmeldung

Die Administration ist passwortgeschützt. Die normalen Werkstattseiten
(Startseite, Einlagerung, Reservierung, Radwechsel, Auslagerung, Umlagerung, Historie)
benötigen weiterhin keinen Login.

## Anmelden

1. `http://127.0.0.1:8080/admin.html` oder die anklickbare Systemkachel rechts
   in der globalen Taskleiste öffnen.
2. Benutzer **`admin`** ist bereits eingetragen.
3. Startpasswort **`Reifenapp-Start2026!`** eingeben.

Beim ersten Login ist nur der Passwortwechsel freigeschaltet. Erst danach
erscheinen die Adminbereiche.

## Startpasswort ersetzen

- Mindestens 12 Zeichen, höchstens 72 Bytes.
- Das Startpasswort und das bisherige Passwort dürfen nicht erneut gewählt werden.
- Nach dem Speichern werden alle alten Sitzungen ungültig.
- Spätere Änderungen über **Passwort ändern** verlangen zusätzlich das aktuelle
  Passwort.
- Ein Passwort-Reset ohne aktuelles Passwort ist nicht vorgesehen; dafür nicht die
  Kundendatenbank löschen.

Das Passwort wird nur als bcrypt-Hash in der lokalen SQLite-Datenbank gespeichert.
Es gilt getrennt für die normale und die Entwicklungsdatenbank. Details zur
Sitzung und API stehen unter [Betrieb und HTTP-API](betrieb-und-api.md), die
PDF-Verwaltung unter [PDF-Designer](pdf-designer.md).

## Aktuelle Adminbereiche

Die Navigation ist nach Aufgaben gruppiert. Am Desktop erscheint sie als
Seitenleiste, auf schmalen Bildschirmen umbrechen die Gruppen in mehrere Zeilen.
Sie scrollt mit der Seite und hat keinen eigenen Scrollbereich. Innerhalb der
Gruppen bleiben die Adminbereiche in fester Reihenfolge:

| Bereich | Aufgabe | Anleitung |
| --- | --- | --- |
| Lagerplätze | Lagerorte anlegen, Nummernbereiche ändern, Frist für fehlende Bewegung | [Lagerplätze](lagerplaetze.md) |
| Inventur | Checkliste drucken, Ergebnisse je Lagerplatz erfassen und Runde als PDF abschließen | [Inventur](inventur.md) |
| Overlay | Suchtreffer- und Lagerplatzfarben, Startseiten-Buttons | [Overlay-Farben](overlay-farben.md), [Startseite konfigurieren](startseite-konfigurieren.md) |
| Bestand bearbeiten | Belegungen und Reservierungen korrigieren, Lagerplatz wechseln, löschen und rückgängig machen | [Lagerlogik](lagerlogik.md) |
| Mitarbeiter | KPI-Karten, Detail-Dialog, Gesamt- und Saison-Anzeige, Löschen/Wiederherstellen, Erfolge zurücksetzen | [Mitarbeiter](mitarbeiter.md) |
| Saison | Fester Saisonbereich mit Bezeichnung, Art, Start und Ende | [Saison](saison.md) |
| Erfolge | Erfolgsdefinitionen verwalten | [Erfolge](erfolge.md) |
| PDF-Editor | A4-Vorlagen und Firmenlogo bearbeiten | [PDF-Designer](pdf-designer.md) |
| Backup | Vollständiges ZIP-Backup herunterladen und in eine Neuinstallation laden | [Backups](backups.md) |
| Zubehör | Aufbewahrungsorte für Radkappen, Radschrauben und Felgenschloss | [Zubehör](zubehoer.md) |
| Fahrzeuge | Fahrzeughersteller für die Formulare pflegen | [Betrieb und HTTP-API](betrieb-und-api.md) |
| Softwareupdate | Stabile GitHub-Releases prüfen und auf dem Pi installieren | [Softwareupdates](softwareupdates.md) |
| Etikettendrucker | CUPS-Warteschlange, Etikettenvorlage und Testdruck | [Etikettendrucker](etikettendrucker.md) |
| Belegdrucker | Lokale USB-CUPS-Warteschlange für automatische A4-Belege, Testdruck und Aufträge | [Belegdrucker](belegdrucker.md) |
| CSV-Import | Altbestand prüfen, importieren und fehlende Bestände nachrüsten | [CSV-Import](csv-import.md) |

Den Adminbereich erreicht man direkt über `/admin.html` oder über die
anklickbare Systemkachel rechts in der globalen Taskleiste. Einen separaten
Startseiten-Button **Administration** gibt es nicht mehr; alte gespeicherte
Layouts werden beim Laden bereinigt.
