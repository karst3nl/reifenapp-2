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

- Globale Taskleiste mit Home-Button; darunter der Titel des Vorgangs. Details:
  [Oberfläche und Navigation](oberflaeche.md).
- **Platzauswahl** über Lagerort und Nummer oder über einen Deep-Link. Die
  Auswahlfelder nutzen die app-eigene Darstellung; das native Feld bleibt die
  Datenquelle.
- Vorgangsspezifische Felder; Pflichtfelder sind markiert.
- **Mitarbeiter** als Pflichtauswahl aus den aktiven Mitarbeitern.
- **Hinweise (optional)** in Neueinlagerung, Reservierung und Auslagerung.
  Das Feld ist nie Pflicht, wird vor dem Speichern getrimmt und ist auf
  **2000 Zeichen** begrenzt.
- Fußleiste mit Statusanzeige und der Schaltfläche zum Speichern.
- Nach erfolgreichem Speichern erscheint der Erfolgsbereich mit Platz und
  Mitarbeiter sowie dem Link zum PDF-Beleg. Bei der Neueinlagerung kommt ein
  sichtbarer manueller Link **Etikett als PDF öffnen** hinzu. Die Seite bleibt
  geöffnet und bietet einen neuen Vorgang und den Weg zurück zur Startseite.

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

Die Neueinlagerung läuft in **fünf Schritten**: Platz, Kunde/Fahrzeug,
Reifengrößen, Zubehör/Mitarbeiter und Zusammenfassung. Vorder- und Hinterachse
werden gemeinsam auf der Seite **Reifengrößen** erfasst; beide Achsen haben
Reifengröße und Profiltiefe. Zubehör wie Radkappen, Radschrauben und
Felgenschloss ist als vorhanden oder nicht vorhanden anzugeben; vorhandenes
Zubehör benötigt einen Lagerort.

Mit **Ohne Felgen (nur 4 lose Reifen)** lässt sich ein Radsatz ohne Felgen
einlagern. Dann entfällt die Felgenart, und Radkappen, Radschrauben sowie
Felgenschloss gelten automatisch als nicht vorhanden. Suche, A4-Beleg und
Etikett zeigen in diesem Fall **Ohne Felgen**. Der erfolgreiche Vorgang erzeugt
einen Historieneintrag und einen A4-Beleg.

## Reservierung

`/reservation.html` reserviert einen freien Platz für Kunde und Kennzeichen.
Fahrzeugangaben sind nicht erforderlich. Ein bereits belegter oder reservierter
Platz wird abgewiesen. Optionale Hinweise werden am aktiven Reservierungsanspruch
gespeichert und erscheinen im Suchtreffer und im Beleg. Die Reservierung erzeugt
einen Historieneintrag und einen Beleg.

## Auslagerung

`/release.html` gibt eine aktive Belegung frei. Beim Öffnen wird die aktuelle
Belegung geladen und vor dem Speichern ausdrücklich bestätigt. Optionale Hinweise
werden am Auslagerungsvorgang gespeichert und im Suchtreffer sowie im Beleg als
**Hinweise zur Auslagerung** angezeigt. Der Vorgang erzeugt einen
Historieneintrag und einen Beleg; der Platz ist anschließend frei.
Reservierungen werden darüber nicht storniert.

## Deep-Links

Alle drei Seiten akzeptieren `?area=<Lagerort>&number=<Nummer>`, zum Beispiel
`/storage.html?area=C1&number=12`. Ungültige oder nicht zum Vorgang passende
Plätze werden beim Laden gemeldet; die Auswahl kann anschließend im Formular
korrigiert werden.

## PDF und Erfolg

Jeder erfolgreiche Vorgang liefert `pdf_url`. Die Seite öffnet den Beleg in einem
neuen Tab und hält zusätzlich einen sichtbaren Link bereit. Blockiert der Browser
den Tab, führt der Link weiterhin zum Beleg. Eine erfolgreiche Neueinlagerung
liefert außerdem `label_url`; **Etikett als PDF öffnen** öffnet dieses Etikett nur
nach ausdrücklichem Anklicken und erzeugt weder einen weiteren automatischen Tab
noch einen CUPS-Auftrag. Reservierung und Auslagerung liefern kein `label_url`.
Erfolge und Mitarbeiterstatistik zählen den gespeicherten Vorgang automatisch mit.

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
