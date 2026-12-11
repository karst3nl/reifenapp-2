# Lagerorte und Nummernbereiche verwalten

Unter **Administration → Lagerplätze** lassen sich neue Lagerorte anlegen und
Nummernbereiche bestehender Orte ändern. Der **PDF-Editor** ist ein eigener Bereich
in derselben Administration. Beim Wechsel bleibt ein ungespeicherter PDF-Entwurf
erhalten; vor dem Verwerfen offener Lagerplatzänderungen erscheint eine Nachfrage.

## Vorhandene Installation aktualisieren

Server und alle anderen Prozesse mit Zugriff auf die Datenbank stoppen.
Nach einem Update einmal mit `-migrate` starten:

```sh
go run . -migrate
# Für die getrennte Entwicklungsdatenbank stattdessen:
go run . -dev -migrate
```

Migration `008_storage_areas.sql` übernimmt die bisherigen sechs Bereiche und alle
Platzkennungen. Vor dem Upgrade erfolgen Integritätsprüfung und konsistentes Backup.
Kunden, Belegungen, Reservierungen, Historie, Admin-Passwort und PDF-Vorlagen bleiben
erhalten. Anschließend reicht der normale Start ohne `-migrate`.

## Lagerort anlegen

1. Mit dem eigenen Admin-Passwort anmelden und „Lagerplätze“ öffnen.
2. „Neuen Lagerort anlegen“ wählen.
3. Kennung, erste und letzte Lagernummer eingeben und speichern.

Beispiel: `HALLE2`, erste Nummer `100`, letzte Nummer `150` erzeugt 51 auswählbare
Plätze von `HALLE2.100` bis `HALLE2.150`. Der Bereich ist einschließlich beider Grenzen.

Kennungen dürfen 1–12 Großbuchstaben, Ziffern, Unterstriche oder Bindestriche
enthalten. Nummern sind ganzzahlig von 1 bis 100000; pro Ort sind höchstens 10000
zusammenhängende Plätze möglich. Gleiche Nummern in unterschiedlichen Lagerorten
sind zulässig, vollständige Platzkennungen sind eindeutig.

## Bestehenden Bereich bearbeiten

Die Übersicht zeigt den Zahlenbereich und die Anzahl aller, belegten, reservierten
und freien Plätze. Über „Bearbeiten“ lassen sich erste und letzte Nummer ändern.
Die Vorschau zeigt den resultierenden Bereich vor dem Speichern.

- **Erweitern:** Zusätzliche Nummern stehen anschließend zur Verfügung.
- **Verkleinern oder verschieben:** Nur möglich, wenn alle wegfallenden Plätze
  weder aktiv belegt noch aktiv reserviert sind. Andernfalls wird die gesamte
  Änderung abgewiesen; es findet keine automatische Auslagerung oder Stornierung statt.
- **Historie:** Wegfallende Platzkennungen werden deaktiviert, nicht gelöscht.
  Frühere Vorgänge bleiben suchbar und ihre Belege abrufbar. Wird der Bereich
  später erweitert, können die alten Nummern wieder aktiviert werden.
- **Gleichzeitige Bearbeitung:** Veraltete Änderungen werden mit einem Konflikt
  abgewiesen. „Neu laden“ wählen und den aktuellen Bereich erneut bearbeiten.

Bestehende Lagerortkennungen werden nicht umbenannt. Eine automatische Umnummerierung
belegter Radsätze und das vollständige Löschen von Lagerorten sind nicht Bestandteil
dieses Bereichs. So bleiben die bisherigen Zuordnungen erhalten.

Neueinlagerung, Reservierung, Radwechsel und Auslagerung laden die aktuelle
Auswahl beim Öffnen neu. Bereits offene Formulare werden beim Speichern zusätzlich
gegen den aktuellen Katalog geprüft. Nach einer Bereichsänderung ein offenes
Formular schließen und erneut öffnen, um seine Auswahlliste zu aktualisieren.

## Kapazitätsübersicht und Aktionen

Die Zähler **Frei** und **Reserviert** in der globalen Taskleiste öffnen auf
der Startseite die Kapazitätsübersicht. Auf allen anderen Seiten führen sie zur
Startseite und öffnen dort den passenden Tab. Die Plätze sind nach Lagerort gruppiert und innerhalb eines
Lagerorts numerisch sortiert (`OL.1`, `OL.2`, `OL.10`). Ein Klick auf einen Platz
öffnet die passende Aktion:

| Platz | Aktionen |
| --- | --- |
| Frei | **Neueinlagerung** oder **Reservierung** |
| Reserviert | **Neueinlagerung** (Reservierung umwandeln) oder **Reservierung aufheben** |

Reservierungen zeigen zusätzlich Kunde, Kennzeichen, Fahrzeug und den Zeitpunkt.
Die Aktionen öffnen die jeweilige Seite mit `?area=...&number=...`; siehe
[Interaktive Vorgänge](interaktive-vorgaenge.md). Die Auslagerung ist auf
belegte Plätze beschränkt und läuft über `/release.html`.

### Reservierung aufheben

Das Aufheben einer Reservierung verlangt einen aktiven Mitarbeiter und eine
ausdrückliche Bestätigung. Optional lässt sich eine Begründung erfassen. Der Platz
wird frei; die Reservierung wird als Storno mit Zeitpunkt, Mitarbeiter und Grund
in `reservation_cancellations` protokolliert.

Das Storno erzeugt **keinen** erfolgreichen Vorgang: Es entsteht kein neuer
Historieneintrag, kein PDF-Beleg und kein Erfolgszuwachs. Die bisherige Historie
bleibt unverändert. Ist die Reservierung inzwischen nicht mehr aktiv oder wurde
der Platz geändert, antwortet der Server mit HTTP 409; die Liste wird neu geladen.

## Umlagerung

Die Startseite bietet allen Mitarbeitern den Vorgang **Umlagerung**. Damit lässt
sich ein belegter Radsatz auswählen und mit Lagerort und Platznummer direkt auf
einen anderen Platz umtragen. Der Zielplatz muss nicht frei sein:

- Bei einem freien Ziel entsteht eine normale Belegung.
- Bei einem belegten oder reservierten Ziel bleibt der vorhandene Eintrag
  bestehen. Es entsteht eine **Doppelbelegung**, die vor dem Speichern
  ausdrücklich bestätigt wird.
- Ein Admin löst die Doppelbelegung im Bestand auf, indem er einen der beiden
  Einträge löscht oder auslagert.
- Jede Umlagerung erscheint mit Quell- und Zielplatz in der Historie.

## Bestand bearbeiten

Unter **Administration → Bestand bearbeiten** lassen sich aktive Belegungen und
Reservierungen korrigieren. Die Liste und die Platzauswahl sind nach Lagerort und
Nummer numerisch sortiert.

- Ein Lagerplatzwechsel ist nur auf einen **freien** Platz möglich.
- Belegte oder reservierte Zielplätze werden abgewiesen.
- **Ein Tausch zweier belegter Plätze findet nicht statt.** Die gegenteilige
  Aussage im früheren Wiki ist veraltet. Für einen Tausch zuerst einen Platz
  regulär freigeben und den Bestand anschließend dorthin verschieben.
- Platzwechsel erscheinen als eigener Vorgang **Umlagerung**; die übrigen
  Korrekturen werden mit Vorher-/Nachher-Daten protokolliert.
- **Ohne Felgen** ist auch hier korrigierbar. Bei aktivem Häkchen entfällt die
  Felgenart und das Zubehör wird als nicht vorhanden gespeichert.
- **Hinweise** stehen in der Liste und lassen sich im Bearbeiten-Dialog für
  Belegungen und Reservierungen bearbeiten, ergänzen oder leeren (maximal 2000
  Zeichen).
- Löschen gibt den Platz frei und lässt sich rückgängig machen, solange der Platz
  frei und der Radsatz nicht anderweitig aktiv ist.

Die fachlichen Regeln stehen ausführlich unter [Lagerlogik](lagerlogik.md).

## Sortierung

Platzlisten und die Auswahl im **Bestand bearbeiten** sortieren Lagerort und
Nummer numerisch. Dadurch stehen `OL.1`, `OL.2` und `OL.10` in der erwarteten
Reihenfolge und nicht lexikografisch als `OL.1`, `OL.10`, `OL.2`.

## Technik und API

`storage_areas` enthält Kennung, Nummerngrenzen und Bearbeitungsrevision.
`storage_places.enabled` bestimmt, welche Kennungen aktuell auswählbar sind.
Historische Plätze und ihre Fremdschlüssel bleiben bestehen. Bereichsänderungen
und Platzaktualisierung laufen gemeinsam in einer unmittelbaren SQLite-Transaktion.
Aktive Ansprüche auf deaktivierte Plätze sind zusätzlich durch Trigger gesperrt.
Reservierungen bleiben je Platz eindeutig; Belegungen dürfen sich nur durch eine
bewusste Umlagerung vorübergehend einen Platz teilen. Ein Radsatz kann weiterhin
nur einen aktiven Anspruch haben.

Die folgenden Endpunkte benötigen eine Admin-Sitzung nach abgeschlossenem
Passwortwechsel; Schreibzugriffe benötigen zusätzlich `X-CSRF-Token`:

- `GET /api/admin/areas`: Bereiche inklusive Belegungszahlen und Revision laden.
- `POST /api/admin/areas`: Bereich anlegen oder ändern, etwa
  `{ "code": "HALLE2", "first_number": 100, "last_number": 150, "revision": 0 }`.
  Revision `0` bedeutet Neuanlage; Änderungen benötigen die geladene Revision.
  Erfolg liefert die aktualisierte Liste, ungültige Eingaben HTTP 422,
  Bearbeitungs- und Belegungskonflikte HTTP 409.

`GET /api/storage/options` liefert für die Werkstattformulare weiterhin die Liste
`area` und zusätzlich `storage_areas` mit den aktuellen Nummerngrenzen.

## Fehlende Lagerbewegung

Unter **Administration → Lagerplätze** lässt sich die Meldefrist auf 1 bis 120
Monate einstellen (Standard: 12 Monate). Die Einstellung wird lokal in SQLite
gespeichert und ist im vollständigen Datenbankbackup enthalten.

In der Startseiten-Taskleiste zeigt **Ohne Bewegung** die
Anzahl betroffener aktiver Belegungen. Ein Klick öffnet die Übersicht mit Kunde, Kennzeichen,
letzter erfasster Bewegung und vergangenen Tagen. Die Liste wird bei Vorgängen,
beim Zurückkehren zur Seite und jede Minute aktualisiert.

Als Bewegung zählt die letzte tatsächlich erfasste Einlagerung, der letzte
Radwechsel oder ein Lagerplatzwechsel der aktuellen Belegung. Die Monatsfrist wird ab diesem Zeitpunkt in
der Zeitzone Europe/Berlin berechnet (Kalendermonate mit Go AddDate). Ein erneuter
Radwechsel startet die Frist neu; eine Auslagerung entfernt die Meldung.
Reservierungen, freie Plätze, CSV-Archive und nachträglich rekonstruierte
Altbestandszeitpunkte gelten nicht als Bewegungsnachweis. Fehlende, ungültige
oder zukünftige Zeitpunkte werden als unklar gezählt, ohne eine Liegezeit zu erfinden.

Für das Update ist Migration 010 nötig: Server und andere Datenbankzugriffe
beenden, dann `go run . -migrate` starten. Vor der Migration wird automatisch
eine konsistente Sicherung erstellt.
