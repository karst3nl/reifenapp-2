# Interaktiver Radwechsel

Der Startseiten-Button **Radwechsel** öffnet die Seite `/wheel-change.html` mit
einem geführten Radwechsel in fünf Schritten. Dieser Ablauf ist der Standard;
einen separaten klassischen Radwechsel-Dialog gibt es nicht mehr.

## Voraussetzungen

- Ein **aktiver Mitarbeiter** ist vorhanden. Jeder neue Vorgang verlangt eine
  Mitarbeiterauswahl; inaktive Mitarbeiter stehen nicht zur Verfügung.
- Der Lagerplatz ist **belegt**, nicht frei und nicht reserviert.
- Kunde und Kennzeichen sind am Platz hinterlegt. Der Vorgang wird nur für denselben
  Kunden und dasselbe Kennzeichen gespeichert.

## Seitenaufbau

- Globale Taskleiste mit Home-Button; darunter der Titel **Interaktiver
  Radwechsel** ([Oberfläche und Navigation](oberflaeche.md)).
- Fortschrittsleiste über die fünf Schritte.
- Inhaltsbereich des aktuellen Schritts.
- Fußleiste mit **Zurück**, Statusanzeige und **Weiter** beziehungsweise
  **Radwechsel speichern**.
- Nach erfolgreichem Speichern bleibt die Seite geöffnet und zeigt den
  Erfolgsbereich mit Platz, Mitarbeiter, Links für PDF-Beleg und PDF-Etikett sowie
  **Neuer Radwechsel** und **Zur Startseite**.

## Ablauf

1. **Suchen und Platz wählen**
   Suchfeld mit Kurzverzögerung (Debounce) nach Kunde, Kennzeichen oder
   Lagerplatz. Die Trefferliste nennt Platz, Kunde, Kennzeichen und Fahrzeug.
   Ein Klick lädt den Bestand über `GET /api/wheel-changes/context` und springt
   zu Schritt 2. Ein Deep-Link `?area=C1&number=12` aus der Kapazitätsübersicht
   oder aus der Suche öffnet denselben Schritt direkt für diesen Platz. Die
   manuelle Eingabe von Lagerbereich und Nummer im Formular entfällt.
2. **Bestand und Fahrzeug**
   Kompaktes Zwei-Spalten-Layout: links der aktuelle Radsatz mit Kunde,
   Kennzeichen, Fahrzeug, Reifen- und Felgenart, Größen, Profiltiefen und Zubehör;
   rechts nur noch Fahrzeugmarke und -modell. Die Reifenart des neuen Radsatzes
   wird erst in Schritt 3 erfasst. Marke und Modell sind aus dem Bestand
   vorbelegt und korrigierbar. Ziel ist die vollständige Ansicht bei
   1366 × 768 ohne Scrollen.
3. **Neuer Radsatz, Größen und Profiltiefen**
   Kompakter Schritt: Auf breiten Bildschirmen stehen **Vorder- und Hinterachse
   nebeneinander**, auf schmalen Ansichten untereinander. Je Achse gilt ein
   festes, ausgerichtetes Raster:
   - Zeile 1: Breite, Querschnitt, Zoll,
   - Zeile 2: Traglastindex, Geschwindigkeitsindex, Profiltiefe.

   Die Auswahl für **Traglastindex** ist auf sinnvolle Pkw-Werte **82–110**
   begrenzt, der **Geschwindigkeitsindex** auf **T, U, H, V, W, Y und (Y)**.
   Unrealistisch niedrige Last- und Speed-Indizes werden nicht mehr angeboten.
   Die Labels haben eine einheitliche Mindesthöhe, damit die Felder nicht
   verspringen. **Größen der Vorderachse übernehmen** bleibt verfügbar.
   Die vorbelegten Reifengrößen stammen ausschließlich aus dem **zuletzt
   gespeicherten Satz derselben Reifenart** – also aus dem Radsatz, der gerade
   nicht eingelagert ist. Ist beispielsweise Winter eingelagert, werden die
   Größen des letzten Sommer-Eintrags verwendet, nicht die des eingelagerten
   Wintersatzes. Fehlt ein solcher Eintrag, bleiben die Größenfelder leer und
   müssen manuell gewählt werden.
   **Ohne Felgen (nur 4 lose Reifen)** steht als eigene, volle Zeile unter
   Reifen- und Felgenart; damit entfällt die Felgenart, und der neue Radsatz
   wird als vier lose Reifen geführt. Suche, A4-Beleg und Etikett zeigen dann
   **Ohne Felgen**. Hinweise
   sind kürzer gefasst, die Abstände enger. Bei 1366 × 768 und 1920 × 1080 ist
   kein vertikales Scrollen nötig; auf Mobilgeräten bleibt der Schritt
   scrollbar.
4. **Zubehör und Mitarbeiter**
   Radkappen, Radschrauben und Felgenschloss als vorhanden oder nicht vorhanden
   erfassen, jeweils mit Lagerort. Bei **Ohne Felgen** gelten alle drei
   Zubehörteile automatisch als nicht vorhanden und sind nicht auswählbar.
   Danach den aktiven Mitarbeiter auswählen. Feldhöhen und Abstände folgen dem
   Raster aus Schritt 3. Ein Feld **Hinweise (optional)** nimmt bis zu
   2000 Zeichen auf; es ist nie Pflicht und erscheint in Suche und Beleg.
5. **Zusammenfassung und Speichern**
   Drei kompakte Karten nebeneinander: Platz/Fahrzeug, neuer Radsatz sowie
   Zubehör/Mitarbeiter. Auf Mobilgeräten erscheinen sie einspaltig. Angaben prüfen
   und über **Zurück** korrigieren. **Radwechsel speichern** bucht den Vorgang.

Die neue Reifenart wird in Schritt 3 als Gegenstück vorbelegt (Sommer ↔ Winter);
bei Ganzjahr oder unklarer Angabe bleibt die Auswahl offen. „Weiter“ prüft nur
den aktuellen Schritt; „Zurück“ behält die Eingaben.

## PDF-Beleg nach dem Speichern

Nach erfolgreichem Speichern erzeugt der Server den Beleg und liefert `pdf_url`.
Die Seite nutzt die vorhandene Beleg-Logik (`ReceiptTabs`):

- Der Beleg-Tab wird bereits beim Absenden vorbereitet und nach Erfolg mit der
  PDF-Adresse geöffnet.
- Zusätzlich bleibt der Link **Beleg als PDF öffnen** sichtbar.
- Blockiert der Browser den Tab, führt der Link weiterhin zum Beleg.
- Statt eines sofortigen Schließens erscheint der Erfolgsbereich mit den Angaben
  zum Vorgang.

Zusätzlich liefert der erfolgreiche Radwechsel `label_url`. Der sichtbare Link
**Etikett als PDF öffnen** rendert das 78 × 51-mm-Etikett aus dem gespeicherten
Vorgang und der aktuell gespeicherten Etikettenvorlage. Er öffnet keinen
zusätzlichen Tab automatisch und erzeugt keinen CUPS-Auftrag; die bisherige
automatische Etikettenübergabe und der Beleg-Tab bleiben unverändert.

## Buchungslogik

- Die Seite speichert über denselben Endpunkt `POST /api/wheel-changes` wie die
  übrigen Vorgänge. Es gibt keine zweite Buchungslogik.
- Die serverseitigen Regeln für Platz, Kunde, Kennzeichen, Reifentyp und Mitarbeiter
  gelten unverändert. Der Assistent benötigt keine zusätzliche Datenbanktabelle.
- Es entsteht genau ein Radwechsel-Eintrag. Der alte Satz wird abgelöst, der neue
  eingelagert; ein zusätzlicher Auslagerungsbeleg entsteht nicht.

## Fehlerfälle

| Situation | Verhalten |
| --- | --- |
| Keine Treffer | Die Trefferliste bleibt leer; Suchbegriff prüfen oder einen anderen Platz wählen. |
| Verbindungsfehler | Die Seite zeigt eine Fehlermeldung und bietet an, die Suche erneut auszuführen. |
| Platz ungültig oder nicht vorhanden | HTTP 422; zurück zu Schritt 1 und Platz neu wählen |
| Platz frei | HTTP 404; der Platz hat keinen eingelagerten Radsatz. Erst einlagern. |
| Platz reserviert | HTTP 409; eine Reservierung ist kein Radwechsel. Reservierung aufheben oder den Platz regulär belegen. |
| Falscher Kunde oder falsches Kennzeichen | Der Server weist den Vorgang ab. Angaben prüfen; der Assistent ersetzt nicht die bestehende Zuordnung. |
| Fehlende Belegungsdetails | Der Assistent zeigt die fehlenden Angaben als „Nicht erfasst“ und verlangt die neuen Radsatzdaten vollständig. |
| Kein aktiver Mitarbeiter gewählt | HTTP 422 mit Feld `employee_id`; aktiven Mitarbeiter auswählen. |
| Derselbe bereits eingelagerte Reifentyp | Wird als Konflikt abgewiesen, auch bei doppeltem Absenden. |
| Browser blockiert den PDF-Tab | Der sichtbare Link **Beleg als PDF öffnen** bleibt verfügbar. |

Der Kontext des Platzes wird über
`GET /api/wheel-changes/context?area=...&number=...` gelesen. Details zu den
Endpunkten stehen in [Betrieb und HTTP-API](betrieb-und-api.md). Die gemeinsame
Bedienung von Neueinlagerung, Reservierung und Auslagerung beschreibt
[Interaktive Vorgänge](interaktive-vorgaenge.md).
