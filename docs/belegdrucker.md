# A4-Belegdruck über CUPS

Die App kann den vollständigen DIN-A4-Beleg nach einem Vorgang automatisch an
eine lokale USB-CUPS-Warteschlange übergeben. Dieser **Belegdrucker** ist vom
[Etikettendrucker](etikettendrucker.md) getrennt: eigene Warteschlange, eigene
Einstellungen und eine eigene Auftragsliste. Im Browser wird kein Druckdialog
geöffnet. Ohne aktivierte Automatik bleibt der bisherige Ablauf mit PDF-Link
unverändert.

## Voraussetzungen

- CUPS und die PDF-Filter sind auf dem Rechner installiert, auf dem die App läuft.
- Der A4-Drucker ist per USB angeschlossen und als lokale CUPS-USB-Warteschlange
  eingerichtet. Netzwerkdrucker werden in der App nicht angeboten.
- Der Dienstbenutzer der App darf die Warteschlange nutzen (`lpstat`, `lp`).
- Die App benötigt keine zusätzlichen Go-Abhängigkeiten und keine
  Internetverbindung.

Einrichtung und Berechtigungsprüfung entsprechen dem
[Etikettendrucker](etikettendrucker.md#drucker-unter-linux-oder-raspberry-pi-einrichten).
Statt der 78 × 51 mm breiten Etikettenrolle wird die USB-Warteschlange des
A4-Druckers gewählt. Netzwerkdrucker werden nicht angeboten.

## In der App konfigurieren

1. **Administration → Belegdrucker** öffnen.
2. **USB-Drucker aktualisieren** und den A4-USB-Drucker auswählen.
3. Exemplare je Vorgang festlegen: **1 bis 5**, Standard ist eins.
4. **Automatischen Belegdruck aktivieren** und die gewünschten Vorgänge
   anhaken: Neueinlagerung, Radwechsel, Reservierung und Auslagerung sind
   einzeln wählbar.
5. Einstellungen speichern. Die Automatik ist im Auslieferungszustand
   **deaktiviert**; alle Vorgangsarten sind erst nach dem Aktivieren wirksam.
6. Mit **Testdruck** einen fiktiven A4-Beleg erzeugen und Papier, Format und
   Ausrichtung am Gerät prüfen.

Der separate Schalter **Manuellen Belegdruck in Suche und Historie freigeben** ist
standardmäßig deaktiviert und unabhängig von der Automatik. Nur wenn er aktiviert
ist und eine lokale USB-Warteschlange konfiguriert wurde, erscheint in Suche und
Historie die Aktion **Beleg manuell drucken**. Wiederholte manuelle Aufträge
werden gespeichert, ohne automatische Aufträge zu duplizieren; die Rückmeldung
bestätigt nur das Vormerken, nicht die Übergabe oder den physischen Ausdruck.

Die Einstellungen gelten für neue Vorgänge. Ein Wechsel der Warteschlange wirkt
nicht rückwirkend auf bereits vorgemerkte Aufträge.

## Aufträge und Status

Ein automatischer Auftrag wird in derselben Datenbanktransaktion wie der
Vorgang gespeichert. Bei abgewiesenen Formularen entsteht kein Druckauftrag. Ein
Hintergrundprozess übergibt die Aufträge nacheinander an CUPS.

Die Adminliste zeigt die letzten 100 Aufträge mit Vorgang, Status, CUPS-ID,
Meldung und PDF-Link:

- **Vorgemerkt:** Noch nicht übergeben.
- **Übergabe läuft:** Der Hintergrundprozess arbeitet daran.
- **An CUPS übergeben:** CUPS hat eine Auftragsnummer bestätigt. Das ist keine
  Bestätigung des physischen Ausdrucks.
- **Fehlgeschlagen:** Die Übergabe ist gescheitert, etwa wegen fehlender
  Warteschlange oder Druckvorlage.
- **Übergabe unklar:** Timeout oder Serverabbruch während der Übergabe. Vor einem
  erneuten Versuch CUPS und den Drucker prüfen.
- **Abgebrochen:** Ein ausstehender Auftrag wurde verworfen.

Es gibt **keine automatischen Wiederholungen** fehlgeschlagener oder unklarer
Aufträge. Ein erneuter Versuch muss in der Auftragsliste ausdrücklich bestätigt
werden und verwendet die gespeicherten Vorgangsdaten. Bereits an CUPS übergebene
Aufträge lassen sich in der App nicht erneut senden. Jeder Auftrag bietet
unabhängig vom Status einen **PDF-Link**; damit lässt sich der Beleg manuell
öffnen und über den Browser drucken.

Beim Neustart werden ausstehende Aufträge weiterverarbeitet; unterbrochene
Übergaben werden als unklar markiert. Nur **einen App-Server pro Datenbank**
betreiben. Ein Datenbankbackup enthält die App-Aufträge, aber nicht die
CUPS-Konfiguration oder den Gerätezustand.

## Hinweise auf der Startseite

Das **[Benachrichtigungscenter](oberflaeche.md)** an der Systemkachel zeigt auf
allen Seiten getrennte App-Warteschlangen für Etiketten- und Belegdruck,
Druckerstatus und aktuelle Fehlermeldungen. Die Systemkachel selbst zeigt den
Status der konfigurierten Drucker und bleibt ein Link zur Administration. Die
Anzeige fragt keine CUPS-Aufträge ab; eine Übergabe an CUPS bestätigt nicht den
physischen Ausdruck. Der Werkstattvorgang bleibt bei einem Druckfehler
vollständig gespeichert.

## API

| Methode und Pfad | Zweck |
| --- | --- |
| `GET/POST /api/admin/document-print/config` | Belegdruck-Einstellungen lesen oder mit Revision speichern (Admin, CSRF) |
| `GET /api/admin/document-print/printers` | Lokale USB-CUPS-Warteschlangen und Status für A4-Belege; Netzwerkdrucker werden ausgeschlossen |
| `POST /api/admin/document-print/test` | Fiktiven A4-Testbeleg vormerken (Admin, CSRF) |
| `GET /api/admin/document-print/jobs` | Letzte 100 Belegdruck-Aufträge auflisten |
| `POST /api/admin/document-print/jobs/{id}` | Auftrag nach Bestätigung erneut versuchen oder abbrechen |
| `GET /api/document-print-jobs/{id}/pdf` | Gespeicherten A4-Beleg eines Auftrags öffnen |

Die Einstellungen bestehen aus `enabled`, `manual_enabled`, `queue`, `copies`
sowie den Schaltern `storage`, `wheel_change`, `reservation` und `release`. Ungültige Werte oder
eine fehlende Warteschlange werden mit HTTP 422 abgewiesen, ein
Revisionskonflikt mit HTTP 409. Weitere Endpunkte:
[Betrieb und HTTP-API](betrieb-und-api.md).
