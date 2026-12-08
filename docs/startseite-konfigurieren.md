# Startseite konfigurieren

Die Buttons der Startseite lassen sich im Adminbereich anpassen. Die Konfiguration
gilt für die gesamte Installation und ist keine reine Darstellungsoption pro
Browser.

## Bedienung

1. **Administration** öffnen und anmelden.
2. In der Navigation **Overlay** wählen.
3. Im Abschnitt **Startseite · Buttons** die gewünschte Änderung vornehmen.
4. **Speichern** wählen. Die Startseite übernimmt die Änderung beim nächsten Laden.

Der Abschnitt bietet eine Liste aller Buttons mit Reihenfolge, Icon, Beschriftung,
Ziel und Sichtbarkeit. Jede Zeile lässt sich bearbeiten oder löschen. Die
Reihenfolge ändert man per Drag & Drop oder über die Schaltflächen **Hoch** und
**Runter**; die Tastaturbedienung ist damit ebenfalls möglich. Über **Button
hinzufügen** kommt ein neuer Eintrag hinzu. **Standard wiederherstellen** setzt das
Formular auf das Ausgangslayout zurück; gespeichert wird erst mit **Speichern**.
**Neu laden** verwirft ungespeicherte Änderungen.

## Felder

| Feld | Bedeutung |
| --- | --- |
| Beschriftung | Sichtbarer Text des Buttons, 1–40 Zeichen |
| Icon | Auswahl aus der festen Icon-Liste der App |
| Zielart | Eingebaute Aktion oder eigene URL |
| Aktion | Bei eingebauten Buttons die zugehörige Funktion |
| URL | Bei eigenen Buttons die Zieladresse |
| Sichtbar | Blendet den Button auf der Startseite ein oder aus |

Eigene URLs sind nur mit `http://`, `https://` oder als interner Pfad, der mit `/`
beginnt, zulässig. `javascript:` und andere Schemata werden abgewiesen.

## Eingebaute Aktionen

| Aktion | Ziel |
| --- | --- |
| Einlagerung | Formular für eine Neueinlagerung |
| Radwechsel | Klassischer Radwechsel-Dialog |
| Interaktive Radwechsel | Seite `/wheel-change.html` (Testversion) |
| Auslagerung | Formular für eine Auslagerung |
| Reservierung | Formular für eine Reservierung |
| Historie | Seite `/history.html` |
| Administration | Seite `/admin.html` |

Das Ausgangslayout enthält Radwechsel, Interaktive Radwechsel, Neueinlagerung,
Auslagerung, Reservierung, Historie und Administration.

## Regeln

- Maximal 24 Buttons, mindestens ein sichtbarer Button.
- Jede eingebaute Aktion darf nur einmal vorkommen.
- Beschriftungen dürfen nicht leer sein; Icons müssen aus der festen Liste stammen.
- Die Reihenfolge in der Liste entspricht der Reihenfolge auf der Startseite.
- Der Button **Administration** darf entfernt oder unsichtbar geschaltet werden.
  Der Adminbereich bleibt in diesem Fall direkt über `/admin.html` erreichbar;
  die Oberfläche zeigt beim Entfernen einen entsprechenden Warnhinweis.

## Fallback

Die Startseite lädt die Konfiguration über `GET /api/start-page`. Ist der Endpunkt
nicht erreichbar oder liefert er keine gültige Konfiguration, bleiben die
statischen Standard-Buttons der Startseite aktiv. Eine fehlerhafte Konfiguration
kann die Navigation daher nicht vollständig blockieren.

## Revisionskonflikt

Jede Admin-Anfrage enthält die zuletzt gelesene Revision. Hat eine andere Sitzung
zwischenzeitlich gespeichert, antwortet der Server mit HTTP 409. Dann **Neu laden**,
die Änderungen erneut vornehmen und nochmals speichern. Ungültige Werte werden mit
HTTP 422 abgewiesen.

Die technischen Endpunkte stehen in [Betrieb und HTTP-API](betrieb-und-api.md).
