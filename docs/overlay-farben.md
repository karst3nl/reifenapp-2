# Overlay-Farben

Im Adminbereich unter **Overlay** lassen sich vier Farben anpassen: die Hervorhebung
des neuesten Suchtreffers und die Kennzeichnung von Lagerplätzen in der App. Die
Einstellung ist eine reine Darstellungsoption. Vorgänge, Historie und PDF-Belege
bleiben inhaltlich unverändert.

## Bedienung

1. **Administration** öffnen und anmelden.
2. In der Navigation **Overlay** wählen.
3. Die vier Farbfelder über den Farbwähler ändern.
4. Die Vorschau prüfen. Sie zeigt eine Mini-Suchkarte mit Platz-Kennzeichnung und
   dem Badge „Neuester Treffer“.
5. **Speichern** wählen. Die Werte gelten nach dem nächsten Laden der betroffenen
   Seite.

**Standard wiederherstellen** setzt die vier Felder auf die Standardwerte zurück;
übernommen werden sie erst mit **Speichern**. **Neu laden** verwirft ungespeicherte
Änderungen und liest den gespeicherten Stand.

## Felder und Standardwerte

| Feld | Wirkung | Standard |
| --- | --- | --- |
| Suchtreffer-Umrandung | Rahmen des neuesten Suchtreffers | `#a84308` |
| Suchtreffer-Hintergrund | Hintergrund der hervorgehobenen Karte | `#fff7ef` |
| Lagerplatz-Schrift | Textfarbe der Lagerplatz-Kennzeichnung | `#a84308` |
| Lagerplatz-Hintergrund | Hintergrund der Lagerplatz-Kennzeichnung | `#fff0e3` |

Die Standardwerte entsprechen dem bisherigen Erscheinungsbild.

## Wo die Farben wirken

Die Platz-Kennzeichnung ist in der gesamten App dieselbe Komponente
(`.place-badge`) mit einheitlichem Radius, Padding und denselben Farbvariablen.

- **Startseite, Suche:** Der neueste Treffer erhält die gewählte Umrandung und den
  Hintergrund. Teilen sich mehrere Treffer das neueste Datum, erscheint zusätzlich
  das Badge **Neuester Treffer**. Beim Nachladen weiterer Seiten bleibt die
  Markierung erhalten.
- **Startseite, Suchkarten:** Die Lagerplatz-Kennzeichnung verwendet die gewählte
  Schrift- und Hintergrundfarbe.
- **Startseite, Kapazitätsdialog:** Auch die Platz-Kacheln und Reservierungs-Badges
  übernehmen die gewählten Lagerplatz-Farben.
- **Interaktiver Radwechsel:** Platz-Kennzeichnungen auf der Seite
  `/wheel-change.html` verwenden dieselbe Optik.
- **Auslagerung und Einlagerung:** Die Platz-Kennzeichnung folgt denselben Werten.
- **Historie:** Platz-Kennzeichnungen in der Historie verwenden dieselbe Komponente
  und dieselben Farben.
- **Saison-Dialog „Unklare Saisonbestände“:** Die dortigen Platz-Kennzeichnungen
  sind abgerundet und folgen denselben Farben.
- **Nicht betroffen:** PDF-Belege und die Tabellen im Adminbereich. Dort gelten die
  bisherigen Farben.

Die Startseite ruft die Werte beim Laden über `GET /api/appearance` ab. Die Antwort
wird nicht zwischengespeichert (`Cache-Control: no-store`). Ist der Endpunkt nicht
erreichbar, bleiben die eingebauten Standardwerte aktiv. Nach einer Änderung im
Adminbereich genügt daher ein Neuladen der betroffenen Seite.

## Startseite · Buttons

Derselbe Reiter **Overlay** enthält unter den Farben den Abschnitt
**Startseite · Buttons**. Dort lassen sich die Startseiten-Buttons verschieben,
löschen, hinzufügen, umbenennen sowie mit Icon und Sichtbarkeit versehen. Die
Konfiguration gilt für die gesamte Installation. Details, Regeln und das
Ausgangslayout: [Startseite konfigurieren](startseite-konfigurieren.md).

## Revisionskonflikt

Jede Admin-Anfrage enthält die zuletzt gelesene Revision. Hat eine andere Sitzung
zwischenzeitlich gespeichert, antwortet der Server mit HTTP 409. Dann **Neu laden**,
die gewünschten Farben erneut eintragen und nochmals speichern. Nicht blind
wiederholen, sonst bleibt die neuere Einstellung der anderen Sitzung nicht erhalten.

Ungültige Farbwerte werden abgewiesen; zulässig ist ausschließlich `#RRGGBB` mit
sechs Hex-Ziffern. Gespeichert wird nur mit gültiger Admin-Sitzung und CSRF-Token.
Die technischen Endpunkte stehen in [Betrieb und HTTP-API](betrieb-und-api.md).
