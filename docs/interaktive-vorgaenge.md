# Interaktive Vorgänge

Neueinlagerung, Reservierung und Auslagerung nutzen eigene Seiten mit einem
geführten Ablauf. Der Radwechsel ist auf
[Interaktiver Radwechsel](interaktiver-radwechsel.md) beschrieben.

| Vorgang | Seite | Erlaubte Plätze |
| --- | --- | --- |
| Neueinlagerung | `/storage.html` | frei und reserviert |
| Reservierung | `/reservation.html` | nur frei |
| Auslagerung | `/release.html` | nur belegt |

## Gemeinsame Bedienung

- Kopf mit **← Startseite** und dem Titel des Vorgangs.
- **Platzauswahl** über Lagerort und Nummer oder über einen Deep-Link.
- Vorgangsspezifische Felder; Pflichtfelder sind markiert.
- **Mitarbeiter** als Pflichtauswahl aus den aktiven Mitarbeitern.
- Fußleiste mit Statusanzeige und der Schaltfläche zum Speichern.
- Nach erfolgreichem Speichern erscheint der Erfolgsbereich mit Platz und
  Mitarbeiter sowie dem Link zum PDF-Beleg. Die Seite bleibt geöffnet und bietet
  einen neuen Vorgang und den Weg zurück zur Startseite.

Die Seiten laden den aktuellen Lagerkatalog beim Öffnen. Ein bereits offenes
Formular wird beim Speichern zusätzlich gegen den aktuellen Stand geprüft. Nach
einer Änderung an Lagerorten oder Nummernbereichen das Formular neu öffnen.

## Platzauswahl

Ein Klick auf einen Platz in der Kapazitätsübersicht öffnet die passende Seite
mit `?area=...&number=...`. Der Parameter wird als Vorschlag übernommen; die
Seite prüft den Platz beim Laden und beim Speichern erneut. Ohne Deep-Link lässt
sich der Platz im Formular über Lagerort und Nummer wählen.

Die Kapazitätsübersicht bietet je Platz nur die zulässigen Aktionen an:

- **Freier Platz:** Neueinlagerung oder Reservierung.
- **Reservierter Platz:** Neueinlagerung (Reservierung umwandeln) oder
  Reservierung aufheben.

Die Auslagerung ist auf belegte Plätze beschränkt.

## Neueinlagerung

`/storage.html` belegt einen freien Platz. Ist der Platz reserviert, wird die
Reservierung nur übernommen, wenn **Kundenname und Kennzeichen** übereinstimmen.
Der Namensabgleich ignoriert Großschreibung und verdichtet Leerzeichen; beim
Kennzeichen werden zusätzlich Bindestriche ignoriert. Passt die Reservierung
nicht, weist der Server den Vorgang ab.

Für die Neueinlagerung werden beide Achsen mit Reifengröße und Profiltiefe
erfasst. Zubehör wie Radkappen, Radschrauben und Felgenschloss ist als vorhanden
oder nicht vorhanden anzugeben; vorhandenes Zubehör benötigt einen Lagerort.
Der erfolgreiche Vorgang erzeugt einen Historieneintrag und einen A4-Beleg.

## Reservierung

`/reservation.html` reserviert einen freien Platz für Kunde und Kennzeichen.
Fahrzeugangaben sind nicht erforderlich. Ein bereits belegter oder reservierter
Platz wird abgewiesen. Die Reservierung erzeugt einen Historieneintrag und einen
Beleg.

## Auslagerung

`/release.html` gibt eine aktive Belegung frei. Beim Öffnen wird die aktuelle
Belegung geladen und vor dem Speichern ausdrücklich bestätigt. Der Vorgang
erzeugt einen Historieneintrag und einen Beleg; der Platz ist anschließend frei.
Reservierungen werden darüber nicht storniert.

## Deep-Links

Alle drei Seiten akzeptieren `?area=<Lagerort>&number=<Nummer>`, zum Beispiel
`/storage.html?area=C1&number=12`. Ungültige oder nicht zum Vorgang passende
Plätze werden beim Laden gemeldet; die Auswahl kann anschließend im Formular
korrigiert werden.

## PDF und Erfolg

Jeder erfolgreiche Vorgang liefert `pdf_url`. Die Seite öffnet den Beleg in einem
neuen Tab und hält zusätzlich einen sichtbaren Link bereit. Blockiert der Browser
den Tab, führt der Link weiterhin zum Beleg. Erfolge und Mitarbeiterstatistik
zählen den gespeicherten Vorgang automatisch mit.

## Fehlerfälle

| Situation | Verhalten |
| --- | --- |
| Platz ungültig oder nicht vorhanden | HTTP 422; Platz neu wählen |
| Platz bereits belegt oder reserviert | HTTP 409; passende Aktion wählen oder Platz freigeben |
| Reservierung passt nicht zu Kunde und Kennzeichen | HTTP 409; Angaben prüfen oder Reservierung aufheben |
| Kein aktiver Mitarbeiter gewählt | HTTP 422 mit Feld `employee_id`; aktiven Mitarbeiter auswählen |
| Pflichtfeld fehlt oder ist ungültig | HTTP 422; die betroffenen Felder werden markiert |
| Verbindungsfehler | Fehlermeldung mit erneutem Versuch; Eingaben bleiben erhalten |
| Browser blockiert den PDF-Tab | Der sichtbare PDF-Link bleibt verfügbar |

Details zu den Endpunkten stehen in [Betrieb und HTTP-API](betrieb-und-api.md).
