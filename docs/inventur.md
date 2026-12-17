# Inventur

Unter **Administration → Inventur** lässt sich eine Inventurrunde für einen
Lagerort oder alle aktiven Lagerorte vorbereiten. Die Runde speichert den
erwarteten Bestand zu diesem Zeitpunkt als unveränderlichen Soll-Stand.

## Runde vorbereiten und Checkliste drucken

1. Lagerort oder **Alle aktiven Lagerorte** auswählen.
2. Prüfer auswählen und **Neue Inventur vorbereiten** anklicken.
3. In der Rundenliste **Checkliste-PDF** öffnen und ausdrucken.

Die Checkliste führt jeden aktiven Lagerplatz numerisch sortiert auf – auch
freie Plätze und Reservierungen. Bei belegten oder reservierten Plätzen zeigt
sie die gespeicherten Angaben zur Identifikation. Auf dem Ausdruck können
**Stimmt / Abweichung** und ein Hinweis handschriftlich ergänzt werden.

## Ergebnisse erfassen

Nach der physischen Runde die offene Inventur unter **Ergebnisse erfassen**
öffnen. Die App zeigt jeweils einen Lagerplatz als Karte. Wischen nach rechts
markiert **Stimmt**, Wischen nach links öffnet die Auswahl für die Abweichung.
Dieselben Aktionen sind zusätzlich über Schaltflächen bedienbar. Mit **Zurück**
und **Später prüfen** kann man sich durch die Runde bewegen; ungeprüfte Plätze
bleiben offen. Hinweise sind optional und können bis zu 2000 Zeichen umfassen.

Mögliche Ergebnisse richten sich nach dem Soll-Zustand:

| Soll-Zustand | Ergebnisse |
| --- | --- |
| Belegt | Vorhanden und korrekt, Radsatz fehlt, anderer Radsatz / Platzabweichung, beschädigt, sonstige Abweichung |
| Reserviert | Platz frei wie reserviert, unerwartet belegt, Reservierung unklar, sonstige Abweichung |
| Frei | Frei wie erwartet, unerwarteter Radsatz gefunden, sonstige Belegung, sonstige Abweichung |

Die Eingaben werden einzeln gespeichert. Erst wenn alle Plätze geprüft sind,
lässt sich die Runde abschließen. Danach steht die **aktualisierte
Checkliste-PDF** mit Prüfergebnis, Hinweisen und Zusammenfassung der
Abweichungen zur Verfügung.
Offene Runden können später fortgesetzt werden; abgeschlossene Runden bleiben
in der Rundenliste nachvollziehbar.

## Wichtig: Inventur ändert den Bestand nicht

Ein Ergebnis wie **Radsatz fehlt** wird als Inventurabweichung dokumentiert.
Es löst keine Auslagerung aus und löscht oder verändert keinen Bestand. Nach
Prüfung kann ein Admin nötige Korrekturen wie gewohnt unter
**Administration → Bestand bearbeiten** durchführen.

Die Runde bezieht sich auf den Soll-Stand beim Erstellen der Checkliste.
Änderungen am Lagerbestand danach werden auf der Karte und im Ergebnis-PDF als
Konflikt markiert, aber nicht überschrieben; die Inventurbeobachtung bleibt
separat dokumentiert.

## Daten und API

Inventurrunden und Platzprüfungen liegen lokal in SQLite. Sie sind im
vollständigen Datenbankbackup enthalten. Die Endpunkte benötigen eine
Admin-Sitzung; Schreibzugriffe zusätzlich `X-CSRF-Token`.

- `GET /api/admin/inventory/rounds`: letzte Runden mit Fortschritt.
- `POST /api/admin/inventory/rounds`: Soll-Stand für einen Lagerort oder alle
  aktiven Lagerorte erfassen.
- `GET /api/admin/inventory/rounds/{id}`: Runde samt gespeicherten Ergebnissen.
- `POST /api/admin/inventory/rounds/{id}/items/{itemID}`: Ergebnis und Hinweis
  für einen Platz speichern.
- `POST /api/admin/inventory/rounds/{id}/complete`: vollständig geprüfte Runde
  abschließen.
- `GET /api/admin/inventory/rounds/{id}/pdf?view=checklist` beziehungsweise
  `view=results`: Checkliste oder Ergebnis-PDF erzeugen.
