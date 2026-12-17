# Startseite konfigurieren

Die Buttons der Startseite lassen sich im Adminbereich anpassen. Die Konfiguration
gilt für die gesamte Installation und ist keine reine Darstellungsoption pro
Browser.

## Bedienung

1. Administration über die Systemkachel oder `/admin.html` öffnen und anmelden.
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
| Einlagerung | Seite `/storage.html` für eine Neueinlagerung |
| Radwechsel | Interaktiver Radwechsel auf `/wheel-change.html` (Standard) |
| Auslagerung | Seite `/release.html` für eine Auslagerung |
| Umlagerung | Seite `/relocation.html` zum Umtragen eines belegten Radsatzes |
| Reservierung | Seite `/reservation.html` für eine Reservierung |
| Historie | Seite `/history.html` |
| Reifenlauf | Optionales Mini-Spiel als Dialog mit Mitarbeiter-Bestenliste und Mainz-Bilddiashow |

Das Ausgangslayout enthält Radwechsel, Neueinlagerung, Auslagerung, Reservierung,
Historie und Umlagerung. **Reifenlauf** ist standardmäßig nicht eingeblendet und
wird bei Bedarf im Overlay-Manager als eigener Button hinzugefügt. Es gibt genau
einen Radwechsel-Button. Die übrigen Vorgänge laufen
über die interaktiven Seiten; klassische Dialoge werden nicht mehr als eigene
Startseitenaktion angeboten. Die frühere eingebaute Aktion **Administration**
existiert nicht mehr: Der Adminbereich ist über die anklickbare Systemkachel oben
rechts und direkt über `/admin.html` erreichbar. Alte gespeicherte Layouts werden
beim Laden und Speichern um diesen Button bereinigt.

Die frühere Aktion `interactive_wheel_change` wird nur noch als Altbestand
normalisiert: Beim Laden und Speichern wird sie auf `wheel_change` abgebildet,
doppelte eingebaute Aktionen werden entfernt. Ein separater Test-Button entsteht
nicht.

## Regeln

- Maximal 24 Buttons, mindestens ein sichtbarer Button.
- Jede eingebaute Aktion darf nur einmal vorkommen.
- Beschriftungen dürfen nicht leer sein; Icons müssen aus der festen Liste stammen.
- Die Reihenfolge in der Liste entspricht der Reihenfolge auf der Startseite.

## Globale Taskleiste und Systemstatus

Die Startseite teilt sich die feste Taskleiste mit allen anderen Seiten. Links
stehen die Lagerdaten **Gesamt**, **Belegt**, **Frei** und **Reserviert**, mittig
der Home-Button und rechts eine anklickbare **Systemkachel**. Die Systemkachel
führt zur Administration und zeigt kompakte, kundenfreie Betriebsdaten. Unter
**Administration → Systemkachel** lässt sich auswählen, welche Kennzahlen
angezeigt werden: Uptime, Arbeitsspeicher, CPU-Auslastung und Druckerstatus.
Die CPU-Last (Load Average) erscheint nicht mehr. Mindestens eine Kennzahl muss
sichtbar bleiben. Fehlende Messwerte werden als Hinweis statt als erfundener Wert
angezeigt. Die Kachel ersetzt den früheren Startseiten-Button **Administration**.

Auf der Startseite zeigt die Taskleiste zusätzlich den Saisonfortschritt sowie
die Buttons **Ohne Bewegung** und **Reifenwarnungen**. Ab 1440 px
Bildschirmbreite stehen die Namen neben den Icons, auf schmaleren Geräten
bleiben die kompakten Icon-Buttons mit Zähler. Auf Tablets und Mobilgeräten
umbrechen die Lagerdaten; der Home-Button bleibt mittig. Aufbau und Bedienung:
[Oberfläche und Navigation](oberflaeche.md).

Die Systemkachel trägt auf der Startseite und auf allen anderen Seiten einen
kleinen Aufklapp-Griff. Er öffnet das bündig anschließende
**Benachrichtigungscenter** mit getrennten App-Warteschlangen für Etiketten- und
Belegdruck, Druckerstatus und aktuellen Fehlermeldungen. Fehlgeschlagene oder
unklare Aufträge sind aktuelle Zustände und keine bestätigbare Historie. Die App
fragt keine CUPS-Aufträge ab; eine Übergabe an CUPS bestätigt nicht den
physischen Ausdruck. Klick außerhalb oder `Esc` schließt das Center; die
Systemkachel selbst bleibt der Link zur Administration. Details:
[Etikettendrucker](etikettendrucker.md) und [Belegdrucker](belegdrucker.md).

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
