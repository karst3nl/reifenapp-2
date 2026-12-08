# Interaktiver Radwechsel (Testversion)

Der Startseiten-Button **Interaktive Radwechsel** öffnet einen geführten Radwechsel
in fünf Schritten. Der Button ist als **Test** gekennzeichnet. Der klassische Button
**Radwechsel** und sein Formular bleiben unverändert und sind weiterhin der reguläre
Weg.

## Voraussetzungen

- Ein **aktiver Mitarbeiter** ist vorhanden. Jeder neue Vorgang verlangt eine
  Mitarbeiterauswahl; inaktive Mitarbeiter stehen nicht zur Verfügung.
- Der Lagerplatz ist **belegt**, nicht frei und nicht reserviert.
- Kunde und Kennzeichen sind am Platz hinterlegt. Der Vorgang wird nur für denselben
  Kunden und dasselbe Kennzeichen gespeichert.
- Für Tests ausschließlich fiktive Daten oder die Entwicklungsdatenbank verwenden.

## Ablauf

1. **Platz/Fahrzeug finden**
   Nach Kunde, Kennzeichen oder Lagerplatz suchen oder Lagerbereich und Nummer
   eingeben. Die Auswahl lädt den aktuellen Bestand des Platzes.
2. **Bestand prüfen**
   Der Schritt zeigt Kunde, Kennzeichen, Fahrzeug und den eingelagerten Radsatz mit
   Reifenart, Größen und Profiltiefen. Der neue Reifentyp wird als Gegenstück
   vorbelegt (Sommer ↔ Winter); bei Ganzjahr oder unklarer Angabe bleibt die Auswahl
   offen.
3. **Neuer Radsatz**
   Reifengrößen und Profiltiefen für Vorder- und Hinterachse erfassen. Die Größen
   sind aus dem Bestand vorbelegt, die Profiltiefen bleiben leer und sind Pflicht.
   **Größen der Vorderachse übernehmen** erleichtert die Eingabe bei gleicher Größe.
4. **Zubehör und Mitarbeiter**
   Radkappen, Radschrauben und Felgenschloss als vorhanden oder nicht vorhanden
   erfassen, jeweils mit Lagerort. Danach den Mitarbeiter auswählen.
5. **Zusammenfassung und Speichern**
   Alle Angaben prüfen und über **Zurück** korrigieren. **Speichern** bucht den
   Radwechsel.

„Weiter“ prüft nur den aktuellen Schritt; „Zurück“ behält die Eingaben. Beim
Schließen mit ungespeicherten Änderungen erscheint eine Rückfrage. Nach erfolgreichem
Speichern schließt der Dialog, und Startseite sowie Zähler werden aktualisiert.

## Abgrenzung zum klassischen Radwechsel

- Der klassische Radwechsel bleibt unverändert verfügbar und ist keine Testfunktion.
- Der Assistent speichert über denselben Endpunkt `POST /api/wheel-changes` wie das
  bestehende Formular. Es gibt keine zweite Buchungslogik.
- Die serverseitigen Regeln für Platz, Kunde, Kennzeichen, Reifentyp und Mitarbeiter
  gelten unverändert. Der Assistent benötigt keine zusätzliche Datenbanktabelle.
- Wie beim klassischen Radwechsel entsteht genau ein Radwechsel-Eintrag. Der alte
  Satz wird abgelöst, der neue eingelagert; ein zusätzlicher Auslagerungsbeleg
  entsteht nicht.

## Fehlerfälle

| Situation | Verhalten |
| --- | --- |
| Platz ungültig oder nicht vorhanden | HTTP 422; zurück zu Schritt 1 und Platz neu wählen |
| Platz frei | HTTP 404; der Platz hat keinen eingelagerten Radsatz. Erst einlagern. |
| Platz reserviert | HTTP 409; eine Reservierung ist kein Radwechsel. Reservierung klären oder den Platz regulär belegen. |
| Falscher Kunde oder falsches Kennzeichen | Der Server weist den Vorgang ab. Angaben prüfen; der Assistent ersetzt nicht die bestehende Zuordnung. |
| Fehlende Belegungsdetails | Der Assistent zeigt die fehlenden Angaben als „Nicht erfasst“ und verlangt die neuen Radsatzdaten vollständig; alternativ den klassischen Radwechsel verwenden. |
| Kein aktiver Mitarbeiter gewählt | HTTP 422 mit Feld `employee_id`; aktiven Mitarbeiter auswählen. |
| Derselbe bereits eingelagerte Reifentyp | Wird als Konflikt abgewiesen, auch bei doppeltem Absenden. |

Der Kontext des Platzes wird über
`GET /api/wheel-changes/context?area=...&number=...` gelesen. Details zu den
Endpunkten stehen in [Betrieb und HTTP-API](betrieb-und-api.md).
