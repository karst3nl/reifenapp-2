# USB-Etikettendrucker: ARGOX OS-214EX PRO

Die App erstellt eine einseitige PDF von **78 × 51 mm** und übergibt sie auf dem
App-Server ohne Browser-Druckdialog an eine lokale CUPS-USB-Warteschlange.
Der A4-Beleg wird unabhängig davon erstellt und im Browser geöffnet; optional
kann ihn der separate [Belegdrucker](belegdrucker.md) automatisch über eine
eigene CUPS-Warteschlange drucken.
Es werden keine neuen Go-Abhängigkeiten benötigt.

## Drucker unter Linux oder Raspberry Pi einrichten

Der Drucker wird an dem Rechner angeschlossen und eingerichtet, auf dem die App
läuft – nicht am Browser-Rechner im Werkstattnetz. Die folgenden Schritte gelten
für einen normalen Linux-PC und für Raspberry Pi OS. Paketnamen und
Berechtigungsgruppen können sich je Verteilung unterscheiden.

1. Drucker per USB anschließen. Etiketten und passendes Transferfarbband nach
   Gerätehandbuch einlegen und den Etikettensensor kalibrieren.
2. CUPS und die PDF-Filter installieren, dann den Dienst starten:

   ```bash
   # Debian, Ubuntu, Raspberry Pi OS:
   sudo apt-get update
   sudo apt-get install -y cups cups-filters

   # Arch Linux, CachyOS:
   sudo pacman -S cups cups-filters

   sudo systemctl enable --now cups.service
   ```

3. USB-Verbindung prüfen:

   ```bash
   lsusb
   lpinfo -v | grep -i usb
   ```

   Der Drucker muss als USB-Gerät erscheinen. Bei fehlender Erkennung zuerst
   Kabel, Stromversorgung und `dmesg` prüfen.

4. Den passenden Linux-Treiber von der
   [Argox-Produktseite](https://www.argox.com/products-detail/os-214ex_pro-os-200_pro/)
   nach Herstelleranleitung installieren. Danach in den Linux-Druckereinstellungen
   oder im [lokalen CUPS](http://localhost:631) eine **USB-Warteschlange mit
   Treiber** anlegen, beispielsweise `Argox_USB`. Keine Raw-Warteschlange
   verwenden: Die App sendet PDF, keine PPLA/PPLB/PPLZ-Rohbefehle. Der Treiber
   muss PDF in die zum Gerät passende Druckersprache umwandeln können.

   Auf einem Pi ohne Bildschirm den CUPS-Port über SSH weiterleiten und dann im
   Browser des eigenen Rechners öffnen:

   ```bash
   ssh -L 631:localhost:631 BENUTZER@PI-ADRESSE
   # danach http://localhost:631 im lokalen Browser öffnen
   ```

5. Im Treiber 78 mm Breite, 51 mm Vorschublänge und das verwendete Material
   einstellen: Thermotransfer, Etikettenabstand/Sensor, Druckgeschwindigkeit und
   Schwärzung passend zu Rolle und Farbband. Diese Geräteeinstellungen erfolgen
   in CUPS beziehungsweise am Gerät.

6. Warteschlange und Geräte-URI prüfen:

   ```bash
   lpstat -h localhost -v
   lpstat -h localhost -p Argox_USB -l
   lpoptions -h localhost -p Argox_USB -l
   ```

   Die Geräte-URI muss mit `usb://` beginnen. Die App listet bewusst nur lokale
   USB-Warteschlangen auf. Dass eine Warteschlange existiert, bestätigt noch
   nicht, dass der Drucker eingeschaltet, mit Papier versorgt oder fehlerfrei
   verbunden ist.

7. Druckberechtigung des App-Benutzers prüfen. Bei der systemd-Installation läuft
   die App als Benutzer `reifenapp`:

   ```bash
   sudo -u reifenapp lpstat -h localhost -v
   sudo -u reifenapp lpoptions -h localhost -p Argox_USB -l
   ```

   Erscheint hier ein Berechtigungsfehler, den Benutzer nach Verteilungsanleitung
   zur Druckergruppe hinzufügen (häufig `lp` oder `lpadmin`) und den Dienst neu
   starten. Keine pauschalen Datei- oder Verzeichnisrechte setzen. Beim Direktstart
   muss der Linux-Benutzer drucken dürfen, der die App startet.

Der Server braucht die Befehle `lpstat` und `lp` im PATH. Die App läuft ohne
Root-Rechte. Sie installiert oder löscht keine Systemdrucker und ändert keine
CUPS-Systemeinstellungen.

## In der App konfigurieren

Nach einem Update Server beenden und `go run . -migrate` starten. Alle
ausstehenden Migrationen werden mit automatischer Datenbanksicherung
eingespielt. Anschließend:

1. **Administration → Etikettendrucker** öffnen und Druckerliste aktualisieren.
2. USB-Warteschlange und 1–8 Exemplare je Vorgang auswählen. Standard ist ein Etikett.
   Für vier einzelne Räder können vier Exemplare eingestellt werden.
3. Text- und Datenfelder konfigurieren: X/Y ab linker oberer Ecke, Breite/Höhe in mm,
   Schriftgröße in pt und Fettdruck. Maximal 20 Elemente innerhalb von 78 × 51 mm.
   Ein Präfix kann vor ein Datenfeld gesetzt werden; „Freitext“ enthält nur eigenen Text.
   Elemente dürfen sich bewusst überlagern; Positionen in der Vorschau kontrollieren.
4. Die PDF-Vorschau mit fiktiven Daten ansehen und die Einstellungen speichern.
5. **Ein Testetikett drucken** und Größe, Orientierung, Ränder und Lesbarkeit am
   tatsächlichen Gerät prüfen. Ein Testdruck erzeugt immer genau ein fiktives Etikett.
6. Automatik für **Neueinlagerung** und/oder **Radwechsel** aktivieren und speichern.
   Sie ist im Auslieferungszustand deaktiviert. Reservierungen, Auslagerungen,
   CSV-Importe und das Öffnen von Belegen lösen keinen Etikettendruck aus.

Die App verwendet `media=Custom.78x51mm`, `print-scaling=none`, einseitigen Druck,
keine Bannerseiten und eine unveränderte 78 × 51-mm-PDF. Falls der Treiber das
benutzerdefinierte Format nicht korrekt unterstützt, muss die Warteschlange vor
Aktivierung der Automatik entsprechend eingerichtet werden. Der Endabgleich
am physischen Drucker ist erforderlich; die Cloud-Entwicklungsumgebung hat keinen
Zugriff auf den USB-Drucker in der Werkstatt.

## Etikett manuell als PDF öffnen

Nach einer erfolgreichen Neueinlagerung oder einem Radwechsel zeigt der
Erfolgsbereich zusätzlich den sichtbaren Link **Etikett als PDF öffnen**. Auch die
gemeinsamen Karten in Suche und Historie bieten **Etikett als PDF** für diese beiden
Vorgangsarten an. Der Link öffnet `GET /api/labels/{claim}/{operation}.pdf` mit der
einseitigen 78 × 51-mm-PDF im Browser; ein zusätzlicher Tab wird nicht automatisch
geöffnet.

Das manuelle PDF verwendet den unveränderten historischen Vorgangsschnappschuss und
die **aktuell gespeicherte Etikettenvorlage**. Es funktioniert unabhängig von
`Enabled` und den Automatik-Schaltern, benötigt keine Admin-Sitzung oder CSRF und
ruft weder CUPS auf noch erzeugt es einen Druckauftrag. Reservierungen,
Auslagerungen, Umlagerungen und CSV-Einträge erhalten keinen manuellen
Etikettenlink. Der PDF-Link eines automatischen Auftrags bleibt davon getrennt und
verwendet weiterhin die im Auftrag gespeicherte Vorlage.

Zusätzlich bieten Suche und Historie für geeignete Vorgänge **Etikett manuell
drucken** an, sofern eine lokale USB-Warteschlange konfiguriert ist. Der manuelle
Druck ist von der Automatik unabhängig und erzeugt einen wiederholbaren manuellen
Auftrag; die PDF-Vorschau bleibt verfügbar. Die Rückmeldung bestätigt nur das
Vormerken in der App-Warteschlange, nicht die CUPS-Übergabe oder den physischen
Ausdruck.

## Aufträge und Fehler

Ein automatischer Auftrag wird **in derselben SQLite-Transaktion wie der Vorgang**
gespeichert. Bei abgewiesenen Formularen entsteht kein Druckauftrag. Jeder Vorgang
hat höchstens einen automatischen Etikettenauftrag. Neue Vorlagenänderungen wirken
nicht rückwirkend auf bereits vorgemerkte Aufträge.

Ein Hintergrundprozess übergibt etwa alle zwei Sekunden einen Auftrag an CUPS.
Der Druckstatus erscheint in der Systemkachel und im aufklappbaren
**Benachrichtigungscenter** an der Systemkachel auf allen Seiten. Fehlgeschlagene
oder unklare Aufträge werden dort als aktuelle Meldung angezeigt. Der gespeicherte
Werkstattvorgang bleibt bei einem Druckerfehler erhalten. Der Adminbereich zeigt
die letzten 100 Aufträge und aktualisiert die Liste alle fünf Sekunden. Jeder
Auftrag bietet einen **PDF-Link**, über den sich das gespeicherte Etikett
unabhängig vom Druckstatus manuell öffnen lässt.

- **Vorgemerkt:** Noch nicht übergeben; kann in der App abgebrochen werden.
- **Übergabe läuft:** Der Hintergrundprozess arbeitet daran.
- **An CUPS übergeben:** CUPS hat eine Auftragsnummer bestätigt. Das ist ausdrücklich
  keine Bestätigung des physischen Ausdrucks. Wartende, angehaltene oder fehlerhafte
  CUPS-Aufträge unter localhost:631 kontrollieren und dort verwalten.
- **Fehlgeschlagen:** Vor der Übergabe gescheitert, etwa weil Drucker oder Vorlage
  nicht verfügbar sind. Vollständiger Text wird passend verkleinert; passt er auch
  bei 6 pt nicht ins Feld, scheitert der Auftrag, statt Angaben still abzuschneiden.
- **Übergabe unklar:** Timeout, nicht bestätigte Auftragsnummer oder Serverabbruch
  während der Übergabe. Vor einem weiteren Versuch CUPS und vorhandene Etiketten prüfen.
- **Abgebrochen:** Noch ausstehender Auftrag wurde manuell verworfen.

Es gibt bewusst **keine automatischen Wiederholungen** fehlgeschlagener oder unklarer
Übergaben: Ein Drucker kann ein Etikett ausgegeben haben, bevor die App die Bestätigung
verlor. „Erneut versuchen“ benötigt eine ausdrückliche Bestätigung und verwendet die
aktuell gespeicherte Warteschlange/Vorlage mit den ursprünglichen Vorgangsdaten.
Bereits an CUPS übergebene Aufträge können in der App nicht erneut abgeschickt werden.

Beim Neustart werden ausstehende Aufträge weiterverarbeitet; unterbrochene Übergaben
werden als unklar markiert. Die Automatik-Einstellung steuert neue Vorgänge; bereits
vorgemerkte Aufträge bleiben erhalten und können einzeln abgebrochen werden.
Nur **einen App-Server pro Datenbank** betreiben. Beim Wiederherstellen eines älteren
Backups vor Anschluss des Druckers die darin enthaltenen ausstehenden Aufträge prüfen,
da sie im ursprünglichen System inzwischen bereits gedruckt worden sein können.
Datenbankbackup enthält Konfiguration und App-Aufträge, nicht die CUPS-Konfiguration
oder den Zustand des Geräts. Auch CUPS speichert Druckdaten lokal; entsprechend schützen.

## Raspberry Pi und lokale Netznutzung

Beim Pi-Betrieb muss der Drucker am Pi angeschlossen und dort in CUPS eingerichtet
sein. Den zur Architektur des Betriebssystems passenden Treiber verwenden; Argox
nennt auch Raspberry-Pi-Treiber auf seiner Produktseite. Unterstützung der
konkreten Betriebssystem-/Treiberkombination am Gerät prüfen.

Der Dienstbenutzer `reifenapp` muss die Warteschlange nutzen dürfen. Browser im
lokalen Netz lösen den Druck auf dem App-Server aus, nicht an ihrem eigenen
USB-Anschluss. Für den laufenden Druck ist keine Cloudverbindung erforderlich.
Installation und Dienstbetrieb: [Raspberry Pi mit SSD und systemd](raspberry-pi.md).

Technische Referenzen: [CUPS-Druckoptionen](https://www.cups.org/doc/options.html),
[Argox-Handbuch und Treiber](https://www.argox.com/products-detail/os-214ex_pro-os-200_pro/).
