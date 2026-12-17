# Changelog

Alle wesentlichen Änderungen an Reifenapp 2.0. Das Format orientiert sich an
[Keep a Changelog](https://keepachangelog.com/de/1.1.0/), die Versionen folgen
[Semantic Versioning](https://semver.org/lang/de/).

## [Unreleased]

## [0.18.0] – 2026-12-17

### Hinzugefügt

- **Manueller Druck:** Etiketten und optional A4-Belege lassen sich aus Suche
  und Historie erneut drucken. Der manuelle Belegdruck besitzt einen eigenen
  Admin-Schalter und ist standardmäßig deaktiviert; er ist unabhängig von der
  Automatik. Wiederholte manuelle Druckaufträge werden gespeichert, ohne
  automatische Aufträge zu duplizieren (Migration 038). Die bestehenden
  PDF-Vorschaulinks bleiben erhalten.
- **Benachrichtigungscenter:** Aufklappbares Center an der Systemkachel auf
  allen Seiten. Es zeigt getrennte App-Warteschlangen für Etiketten- und
  Belegdruck, Druckerstatus und aktuelle Meldungen. CUPS-Aufträge werden nicht
  abgefragt; die Übergabe an CUPS gilt nicht als bestätigter physischer Ausdruck.
- **Reifenlauf:** Optionales Mini-Spiel auf der Startseite, das über den
  Overlay-Manager als Startseiten-Button hinzugefügt werden kann. Ein Reifen
  springt über Schlaglöcher; Mitarbeiter-Bestenliste mit persönlicher
  Bestleistung (Migration 039) und Mainz-Bilddiashow mit acht Motiven und
  Bildnachweisen.

### Geändert

- **Startseite und Taskleiste:** Die Systemkachel besitzt einen Aufklapp-Griff
  für das bündig anschließende Benachrichtigungscenter. Die Systemwerte bleiben
  ausschließlich in der Kachel; das Center ist auf allen Seiten erreichbar und
  zeigt aktuelle Fehler- und Druckzustände statt bestätigbarer Historie.
- **Druckaufträge:** Manuelle und automatische Aufträge werden in der Datenbank
  unterschieden; manuelle Nachdrucke bleiben wiederholbar.
- **Inventur-PDF:** Checkliste und Ergebnis-PDF verwenden die lokal
  eingebettete Open Sans und ein überarbeitetes, kompakteres Layout.

### Version

- Version **0.18.0**, Schema **39**.

## [0.17.0] – 2026-12-17

### Hinzugefügt

- **Inventur:** Admins können pro Lagerort oder lagerortübergreifend eine
  Inventurrunde mit PDF-Checkliste vorbereiten, die Plätze danach
  kartenweise prüfen und ein Ergebnis-PDF mit Abweichungen erstellen. Die Runde
  speichert den Soll-Stand als Snapshot und ändert den Bestand nicht automatisch.
- **Schema 37:** Inventurrunden und Prüfergebnisse werden nachvollziehbar in
  SQLite gespeichert.

### Geändert

- **Administration:** Navigation in thematische Gruppen gegliedert und als
  responsive Seitenleiste am Desktop beziehungsweise umbrechende Navigation auf
  schmalen Bildschirmen gestaltet. Sie scrollt mit der Seite statt in einem
  eigenen Scrollbereich; Kopfbereich, Karten, Formulare und Tabellen sind
  optisch vereinheitlicht.
- **Schriftbild:** Die Weboberfläche verwendet Open Sans lokal aus dem
  App-Paket, ohne zur Laufzeit eine externe Schriftverbindung aufzubauen.
- **Bedienung:** Standardaktionen und Formularbuttons kompakter vereinheitlicht;
  die großen Startseiten-Aktionskacheln bleiben nahezu unverändert.
- **Belegdrucker:** In der App werden für A4-Belege nur noch lokal per USB
  angeschlossene CUPS-Warteschlangen angeboten und akzeptiert.

### Behoben

- **Belegdrucker:** Netzwerk-CUPS-Warteschlangen werden nicht mehr angezeigt
  oder als A4-Drucker akzeptiert. Das Adminformular prüft fehlende Bedienelemente
  vor dem Zugriff und vermeidet dadurch den Fehler auf `.checked`.
- **Lizenz:** Das Projekt steht jetzt unter der GNU Affero General Public
  License v3.0 oder später (AGPL-3.0-or-later). Copyright- und SPDX-Hinweise
  wurden in alle Quelldateien aufgenommen, die Webseiten zeigen einen
  Lizenzhinweis mit Quellcodeangebot, `/LICENSE` und
  `/THIRD_PARTY_NOTICES.md` werden ausgeliefert, und `-license` gibt die
  Lizenztexte auf der Konsole aus. Die Hinweise zu Drittkomponenten nennen
  die aktuellen Modulversionen.

### Version

- Version **0.17.0**, Schema **37**.

## [0.16.0] – 2026-12-11

### Hinzugefügt

- **Umlagerung:** Eigene Werkstattseite und Startseiten-Button für alle
  Mitarbeiter. Ein belegter Radsatz wird direkt auf einen neuen Lagerplatz
  umgetragen; die Bewegung erscheint als Umlagerung in der Historie.
- **Doppelbelegung:** Ist der Zielplatz bereits belegt oder reserviert, bleibt
  der bestehende Eintrag erhalten. Die Umlagerung erzeugt bewusst eine
  Doppelbelegung, die ein Admin im Bestand durch Löschen eines Eintrags
  auflöst. Reservierungen bleiben weiterhin je Platz eindeutig.

### Geändert

- **Seitenwechsel:** Die View-Transition-Animation zwischen Seiten wurde
  entfernt, weil sie auf der Zielhardware ruckelte. Erfolgs- und
  Dialoganimationen bleiben unverändert.
- **Schema 36:** Der eindeutige Index pro aktivem Lagerplatz entfällt, damit
  Doppelbelegungen möglich sind. Auslagerung und Radwechsel erkennen
  Doppelbelegungen und arbeiten mit dem ausgewählten Bestandseintrag.

### Version

- Version **0.16.0**, Schema **36**.

## [0.15.7] – 2026-12-11

### Behoben

- **Bestandsbearbeitung:** Profiltiefen aus dem Altbestand wie „7“ werden
  beim Öffnen der korrekten Auswahl „7.0“ zugeordnet und beim Speichern
  normalisiert. Bisher lehnte der Server den unveränderten Wert als
  „Bitte einen gültigen Wert auswählen.“ ab, ohne das Feld zu markieren.
- **Bestandsbearbeitung:** Serverfehler markieren jetzt das betroffene Feld
  direkt im Formular, zeigen die Meldung darunter an und fokussieren es.
- **Bestandsbearbeitung:** Unveränderte Altbestandswerte wie kompakte
  Kennzeichen (`SLS-HB229`) oder die Felgenart `lose Reifen` blockieren
  Korrekturen anderer Felder nicht mehr. Geänderte Werte werden weiterhin
  streng geprüft.

### Version

- Version **0.15.7**, Schema unverändert **35**.

## [0.15.6] – 2026-12-11

### Behoben

- **Softwareupdate:** Schlägt nach dem Austausch der Programmdatei das
  Schreiben des Migrationsstatus fehl, wird jetzt wie bei den übrigen
  Fehlerfällen auf Programmdatei und Datenbank zurückgerollt.
- **CSV-Import:** Zwei identische Zeilen für denselben Lagerplatz erzeugen
  keinen verwaisten aktiven Bestand mehr. Beim Duplikat wird der vorhandene
  Historieneintrag mit dem neu angelegten Bestand verknüpft.
- **CSV-Import:** Hinweise aus Reservierungszeilen werden in den aktiven
  Bestand übernommen und erscheinen damit auch in der Bestandsbearbeitung.
- **CSV-Import:** Vorschau und Import setzen jetzt auch ein längeres
  Lesezeitlimit; große Dateien werden auf langsamen Verbindungen nicht mehr
  nach 15 Sekunden abgebrochen. Die Bestandsübernahme begrenzt ihren
  Formular-Body.
- **CSV-Bestandsübernahme:** Ohne offene Änderungen wird keine weitere
  Datenbanksicherung mehr angelegt. Die Zähler werden nicht mehr doppelt
  gezählt, wenn Vorschau und Ausführung dieselbe Planung verwenden.
- **Historie:** Ein gespeicherter Seiten-Snapshot betrachtet nur Ereignisse bis
  zum Snapshot. Ein späterer Vorgang zum selben Bestand verändert die
  Statusfilter und Seitenzahlen eines älteren Snapshots nicht mehr.
- **Admin-Anmeldung:** Erfolgreiche Anmeldungen setzen den Fehlversuchszähler
  zurück. Mehrere korrekte Anmeldungen innerhalb einer Minute führen nicht mehr
  in die Sperre.
- **Bestandsbearbeitung:** Änderungs- und Lösch-Endpunkte nutzen dieselbe
  Prüfung wie die übrigen Admin-Endpunkte (Content-Type, Ursprung,
  unbekannte Felder, zusätzliche JSON-Daten). Reservierungs-Stornos begrenzen
  die Begründung auf 2000 Zeichen.
- **Druck:** Der Kalibrierungsdruck für Etiketten prüft vor dem CUPS-Aufruf,
  ob überhaupt eine Warteschlange konfiguriert ist, und meldet sonst
  „Drucker zuerst konfigurieren“.

### Oberfläche

- **PDF-Editor:** Die globale Taskleiste überdeckt im Vollbildmodus nicht mehr
  den Zurück-Button. Beim Verwerfen eines Entwurfs wird anschließend der
  gespeicherte Stand geladen; der verworfene Entwurf erscheint nicht erneut.
  Ein Klick auf den bereits aktiven Adminbereich lädt die Seite nicht mehr neu
  und verwirft keine Eingaben. Passwortwechsel, Verlassen und Schließen fragen
  ungespeicherte Änderungen konsistent ab.
- **Lagerplatzübersicht:** „Zurück“ aus dem Storno-Formular öffnet keinen
  zweiten Dialog mehr. Die Storno-Bestätigung bleibt sichtbar, und ein
  fehlgeschlagener Zählerabruf öffnet später nicht unerwartet den Dialog.
- **Geführte Einlagerung:** Beim Aufheben einer Reservierung werden übernommene
  Kunden- und Fahrzeugdaten vollständig geleert, auch wenn anschließend ein
  freier Platz gewählt wird.
- **Radwechsel:** Serverfehler zur Reifenart führen in den richtigen Schritt.
  Wiederholte Fehlversuche sammeln keine mehrfachen Fehlerboxen mehr.
- **Suche:** Fehlermeldungen beim Nachladen werden nach einem erfolgreichen
  Versuch entfernt. PDF- und Etikettenlinks werden wie in den übrigen Ansichten
  gegen erlaubte Ziele geprüft. Der Altbestandshinweis erscheint nur noch bei
  tatsächlichen Altbeständen.
- **Weitere Oberfläche:** Doppelte Klickpfade und veraltete Auswahllisten in der
  Bestandsbearbeitung, hängende „Mehr anzeigen“-Fehler bei unklaren
  Saisonbeständen sowie mehrere Singular-/Pluraltexte wurden korrigiert.
- Alle CSS- und JavaScript-Links tragen eine neue Versionskennung, damit
  Browser nach dem Update sicher die neuen Dateien laden.

### Version

- Version **0.15.6**, Schema unverändert **35**.

## [0.15.5] – 2026-12-11

### Geändert

- **Go 1.26.12** ist jetzt die verbindliche Build-Version. Die Abhängigkeiten
  `go-sqlite3`, `x/crypto`, `x/term` und `x/sys` wurden aktualisiert. Damit
  entfallen alle vom Go-Standardpaket gemeldeten Sicherheitslücken.
- Die Startseite enthält nur noch Suche, Schnellsuche, Dialoge und die
  Aktionsbuttons. Die nicht mehr erreichbaren Inline-Formulare für
  Neueinlagerung und Auslagerung wurden samt `storage.js` und `release.js`
  entfernt; beide Vorgänge laufen ausschließlich über die geführten Seiten.
- **Neue Einlagerung**, **Neue Reservierung** und **Neue Auslagerung** setzen
  nach dem Speichern jetzt Kunde, Kennzeichen, Fahrzeug, Mitarbeiter,
  Zubehör, Hinweise und die Lagerplatzauswahl vollständig zurück.
- Ungenutzte JavaScript-Hilfsfunktionen (`stepLabel`, `getSelected`,
  Destrukturierungsreste) und die ungenutzte Go-Funktion
  `achievementMetricValue` wurden entfernt.
- Eine Anweisung im Radwechsel-Assistenten wurde sprachlich an die übrigen
  Formulare angeglichen.

### Behoben

- Datenbankmigrationen werden nicht mehr aus einer fest verdrahteten Liste,
  sondern sortiert aus dem eingebetteten Migrationsverzeichnis geladen. Eine
  neue Migration kann dadurch nicht mehr versehentlich übersehen werden.
- **Migration 035** repariert Startseiten-Layouts, bei denen die Button-Liste
  durch eine neuere SQLite-Version als JSON-Text statt als JSON-Array
  gespeichert wurde. Betroffene Installationen erhalten ihre Buttons beim
  nächsten Start automatisch zurück.
- Migration 034 erzeugt das Button-Array auch auf aktuellen SQLite-Versionen
  direkt im richtigen JSON-Typ.
- Der Regressionstest deckt die Reparatur eines bereits gespeicherten
  fehlerhaften Layouts ab.
- Nach erfolgreichem Speichern in den geführten Abläufen bleibt keine
  veraltete Statusmeldung „Wird gespeichert …“ zurück.

### Version

- Version **0.15.5**, Schema **35**.

## [0.15.4] – 2026-12-10

### Geändert

- **Ohne Felgen** steht im interaktiven Radwechsel als eigene Zeile unter
  Reifen- und Felgenart.
- Traglastindex ist auf **82–110**, Geschwindigkeitsindex auf **T–Y** für
  durchschnittliche Pkw begrenzt.
- Version **0.15.4**, Schema unverändert **34**.

## [0.15.3] – 2026-12-10

### Geändert

- Neu erreichte **Erfolge** lassen zusätzlich Konfetti über den gesamten
  Bildschirm sprühen. Bei reduzierter Bewegung entfällt das Konfetti.
- Die **CPU-Last** entfällt aus der Systemkachel. Im Adminbereich **Systemkachel**
  lassen sich Uptime, Arbeitsspeicher, CPU-Auslastung und Druckerstatus einzeln
  für die Startseite ein- oder ausblenden.
- Beim **interaktiven Radwechsel** werden Reifengrößen nur noch aus dem zuletzt
  gespeicherten Satz derselben Reifenart übernommen, nicht mehr aus dem aktuell
  eingelagerten Radsatz. Das doppelte Feld **Reifenart** in Schritt 2 entfällt;
  die Reifenart wird nur noch in Schritt 3 erfasst.
- Version **0.15.3**, Schema unverändert **34**.

## [0.15.2] – 2026-12-10

### Geändert

- **Ohne Bewegung** und **Reifenwarnungen** zeigen ihre Namen ab 1440 px
  Bildschirmbreite jetzt auf allen Seiten, nicht nur auf der Startseite.
- Die **Systemkachel** zeigt keine Netzwerkraten mehr. Netzwerk-Messfehler
  beeinflussen damit auch nicht mehr den Status der Kachel.
- Neu erreichte **Erfolge** werden auf der Startseite mit einer kurzen Animation
  eingeblendet. Die Anzeige wartet, bis die Startseite sichtbar ist und kein
  Dialog offen ist; mehrere Erfolge laufen nacheinander. Vorgänge auf anderen
  Seiten werden nicht unterbrochen.
- Im Adminbereich **Erfolge** prüft **Animation testen** die Einblendung mit den
  aktuellen Formularwerten als Vorschau.
- Unter **Bestand bearbeiten** sind **Hinweise** jetzt in der Liste sichtbar und
  lassen sich bei Belegungen und Reservierungen bearbeiten, ergänzen oder leeren.
- **Reifenwarnungen** werden nur noch aus dem aktuellen, bearbeitbaren Bestand
  berechnet. Korrigierte Profiltiefen oder Hinweise entfernen die aktuelle Warnung
  sofort; historische Vorgänge bleiben in der Historie, werden aber nicht mehr als
  aktuelle Warnung angezeigt. Die Ansicht **Alle Vorgänge inkl. Historie** entfällt
  in der Warnungsübersicht.
- Version **0.15.2**, Schema unverändert **34**.

## [0.15.1] – 2026-12-10

### Geändert

- **Ohne Bewegung** und **Reifenwarnungen** zeigen auf der Startseite in der
  Taskleiste ab 1440 px Breite wieder ihren Namen neben dem Icon. Auf
  schmaleren Bildschirmen und Unterseiten bleiben die kompakten Icon-Buttons
  mit Zähler-Badge erhalten.
- Version **0.15.1**, Schema unverändert **34**.

## [0.15.0] – 2026-12-10

### Hinzugefügt

- **Etiketten manuell als PDF drucken:** Einlagerungen und Radwechsel bieten
  direkt nach dem Speichern sowie in Suche, Historie, Reifenwarnungen und
  „Keine Bewegung“ einen PDF-Link. Dabei werden die historischen Vorgangsdaten
  mit dem aktuell gespeicherten Etikettenlayout verwendet, ohne einen
  automatischen Druckauftrag zu erzeugen.
- Das Mitarbeiterdiagramm auf der Startseite zeigt die Gesamtzahl der
  Mitarbeiter-Vorgänge der aktuellen Saison wieder mittig an, ausschließlich
  als Zahl ohne zusätzlichen Text.

### Geändert

- Der Startseiten-Button ist in der globalen Taskleiste jetzt auf allen Seiten
  durchgehend orange dargestellt.
- Version **0.15.0**, Schema unverändert **34**.

### Behoben

- Reifenwarnungen und „Keine Bewegung“ werden auch in der Administration im
  einheitlichen Taskleisten-Design statt als generische Admin-Buttons gezeigt.
- Eindeutige Saison-Feldkennungen verhindern Konflikte zwischen Administration
  und globaler Taskleiste.
- **Reserviert** bleibt auch bei kompakten Desktopbreiten vollständig sichtbar;
  die Lagerdaten schrumpfen nicht mehr und Zähleränderungen verändern ihre
  Breite nicht.
- Die Taskleiste wird fertig vom Server ausgeliefert und erscheint ohne leeren
  Rahmen, Platzhalter oder Layout-Sprung bereits im ersten Bild. Das globale
  Einblenden des Seiteninhalts wurde entfernt. Wo der Browser es unterstützt,
  wechseln Taskleiste und Seiteninhalt per View Transition flüssig; reduzierte
  Bewegung wird respektiert. Die Startwerte werden mitgeliefert, sodass beim
  Seitenaufruf keine zusätzliche Dashboard-Abfrage nötig ist.
- Auch die **Systemkachel** wird mit Uptime, RAM, CPU, Netzwerk und dem zuletzt
  bekannten Druckerstatus bereits vom Server ausgeliefert und springt beim
  Seitenwechsel nicht mehr von „Lädt …“ auf Messwerte. Der Druckerstatus wird
  im Hintergrund aktualisiert, ohne den Seitenaufbau zu blockieren.

## [0.14.3] – 2026-12-09

### Geändert

- Die Taskleiste ist auf **allen Seiten identisch**, einschließlich Saisonstand
  und Warnungs-Icons in Radwechsel, Neueinlagerung, Auslagerung, Reservierung,
  Historie, Rangliste und Administration.
- **Reserviert** erhält in den Lagerdaten genügend Breite und wird nicht mehr
  abgeschnitten.
- Warnungs-Icons auf Unterseiten öffnen nach dem Wechsel zur Startseite direkt
  den passenden Dialog; der Link zu unklaren Saisonbeständen funktioniert
  ebenso.

## [0.14.2] – 2026-12-09

### Geändert

- **Schmalere Taskleiste:** Saisonfortschritt sitzt jetzt direkt neben den
  Lagerdaten, die Warnungs-Icons stehen direkt links neben der Systemkachel.
  Die separate zweite Startseiten-Zeile entfällt.
- Feste Taskleistenhöhen reduziert: Desktop 78 px, Tablet 132 px, Mobil 248 px.
- Fortschrittsbalken bleibt auch ohne aktive Saison unsichtbar reserviert und
  verändert die Höhe nicht.

## [0.14.1] – 2026-12-09

### Geändert

- **Taskleiste dauerhaft fixiert:** feste Höhen pro Bildschirmgröße, gleichmäßiger
  Abstand für den Seiteninhalt und keine Höhenänderung mehr durch nachgeladene
  Lager-, System- oder Saisondaten.
- **Saisonfortschritt** ist kompakt in die Taskleiste integriert und läuft als
  durchgehende Linie am unteren Rand; der Platz bleibt auch ohne aktive Saison
  reserviert.
- **Ohne Bewegung** und **Reifenwarnungen** werden in der Taskleiste nur noch
  als Icon-Buttons mit Zähler-Badge dargestellt.
- **Mitarbeiterdiagramm:** Die zentrale Vorgangsanzahl und der Text „Vorgänge“
  wurden entfernt.

## [0.14.0] – 2026-12-09

### Hinzugefügt

- **Globale Taskleiste** auf allen Seiten: links die Lagerdaten **Gesamt**,
  **Belegt**, **Frei** und **Reserviert**, mittig ein Home-Button und rechts eine
  kompakte Systemkachel mit Uptime, RAM, CPU, Netzwerk und Druckerstatus. Die
  Zähler **Frei** und **Reserviert** öffnen auf der Startseite den
  Kapazitätsdialog, auf allen anderen Seiten die Startseite mit dem passenden
  Tab.
- Zweite Taskleisten-Zeile auf der Startseite mit Saisonfortschritt und
  übereinander angeordneten Warnungsbuttons.
- App-eigene **Auswahllisten** für alle nativen `<select>`-Felder, einschließlich
  dynamisch erzeugter Felder. Tastatur- und ARIA-Bedienung, Darstellung in der
  Top-Layer und Rückfall auf das native Auswahlfeld.
- Dokumentationsseite [Oberfläche und Navigation](docs/oberflaeche.md).

### Geändert

- Sichtbare Marke **Reifenapp 2.0** aus allen Seiten entfernt; Browser-Titel
  nennen nur noch den Seitennamen. Die früheren Links **← Startseite** ersetzt
  der mittige Home-Button.
- **Radwechsel, Schritt 3** kompakt: Vorder- und Hinterachse stehen auf breiten
  Bildschirmen nebeneinander, **Ohne Felgen** ist in die Meta-Zeile integriert,
  Hinweise und Abstände sind kürzer. Bei 1366 × 768 und 1920 × 1080 ist kein
  vertikales Scrollen nötig; mobil bleibt der Schritt scrollbar.
- Taskleiste passt sich an Tablets und Mobilgeräte an: Home bleibt mittig, die
  Lagerdaten umbrechen.
- Version **0.14.0**, Schema unverändert **34**.

### Behoben

- Dynamisch nachgeladene Auswahlfelder erhalten ebenfalls die App-Darstellung.
- Die Auswahlliste wird nicht mehr von Dialogen, Tabellen oder der festen
  Taskleiste abgeschnitten.
- Die feste Taskleiste verdeckt keine Seiteninhalte mehr.

## [0.13.1] – 2026-12-09

### Geändert

- **Reifenwarnungen** und **Ohne Bewegung** werden im Kopfbereich der
  Startseite übereinander angeordnet. Auf schmalen Bildschirmen nutzen beide
  Buttons weiterhin die volle Breite.

## [0.13.0] – 2026-12-09

### Hinzugefügt

- Optionale **Hinweise** in Neueinlagerung, Radwechsel, Reservierung und
  Auslagerung, maximal 2000 Zeichen und nie Pflicht. Reservierungshinweise
  hängen am Anspruch, Auslagerungshinweise am Auslagerungsvorgang; Suche und
  PDF-Belege zeigen sie an.
- **Radsätze ohne Felgen:** Die Option **Ohne Felgen (nur 4 lose Reifen)** in
  Neueinlagerung und Radwechsel setzt das Zubehör automatisch auf nicht
  vorhanden. Suche, A4-Beleg und Etikett zeigen **Ohne Felgen**; die
  Bestandskorrektur im Adminbereich unterstützt die Angabe ebenfalls.
- **Systemstatus-Kachel** oben rechts auf der Startseite mit Uptime, RAM, CPU,
  Netzwerk und Druckerstatus, verlinkt zur Administration. Dazu Favicon,
  Saisonfortschrittsbalken und größere Schrift im Mitarbeiterdiagramm.
- **Druckhinweise** auf der Startseite für fehlgeschlagene oder unklare
  Etiketten- und A4-Belegaufträge.
- **A4-Belegdruck** über eine eigene CUPS-Warteschlange mit eigenen Einstellungen
  und Aufträgen im Adminbereich **Belegdrucker**. Die Automatik ist standardmäßig
  aus und lässt sich je Vorgangsart (Einlagerung, Radwechsel, Reservierung,
  Auslagerung) aktivieren.
- Manueller **PDF-Link je Etiketten- und Belegdruckauftrag**, unabhängig vom
  Druckstatus.
- **Fester Saisonbereich** im Adminbereich mit Bezeichnung, Saisonart sowie
  einschließlich Start- und Enddatum. Ohne Aktivierung gilt weiterhin der
  automatische April-/Oktober-Bereich.
- **Mitarbeiter soft-löschen und wiederherstellen** mit erhaltener Historie,
  Liste gelöschter Einträge und Wiederherstellung als zunächst inaktiver
  Mitarbeiter.
- **Saison-Vorgänge (Anzeige)** je Mitarbeiter und Saison.
- Neue API-Routen unter anderem für Systemstatus, Saison, Belegdruck,
  Mitarbeiter-Löschen/-Wiederherstellen sowie PDFs einzelner Druckaufträge.
- CI für Tests, Vet, JavaScript-Syntax, Dokumentationslinks und AMD64-Build.
- Issue-/Pull-Request-Templates, Sicherheitsrichtlinie und Screenshot-Anleitung.

### Geändert

- Die interaktive **Neueinlagerung** hat fünf Schritte; Vorder- und Hinterachse
  werden gemeinsam auf einer Seite erfasst.
- Suchtreffer zeigen die **Reifenart** bereits in der Kopfzeile. Ein separater
  **Monteur** wird bei neuen Vorgängen nicht mehr erfasst; frühere Werte bleiben
  in alten Daten und PDFs erhalten.
- Die Startseite verzichtet auf die separate Wortmarke **Reifenapp 2.0** und
  erhält ein Favicon.
- Der Startseiten-Button **Administration** entfällt; alte Layouts werden
  bereinigt. Der Adminbereich ist über die Systemkachel und `/admin.html`
  erreichbar.
- Die Administration enthält die Bereiche **Saison** und **Belegdrucker**.
- README, Docs und Wiki neu strukturiert und um Screenshots ergänzt.
- Abgeschlossene Roadmaps ins Archiv verschoben.

### Behoben

- Ein fester Saisonbereich wird einschließlich Enddatum ausgewertet. Liegt der
  heutige Tag außerhalb, erscheint keine aktive Saison und es gibt keinen
  irreführenden Rückfall auf April/Oktober.
- Hinweise werden vor dem Speichern getrimmt und auf 2000 Zeichen begrenzt.
- Bei felgenlosen Radsätzen wird kein Zubehör fälschlich als vorhanden
  gespeichert.
- Vorgänge gelöschter Mitarbeiter verfälschen die namentliche Statistik nicht
  mehr und zählen als **Nicht zugeordnet**.

### Datenbank

- Schema **34** mit den Migrationen `031_notes_rimless.sql`,
  `032_season_employee.sql`, `033_document_printing.sql` und
  `034_start_page_without_admin.sql`.
- Neue Tabellen `document_printer_settings`, `document_print_jobs`,
  `season_settings` und `employee_season_adjustments`; neue Spalten
  `employees.deleted_at`, `storage_claims.notes`, `storage_releases.notes` und
  `storage_details.without_rims`. Alle Änderungen sind additiv.

## [0.12.0] – 2026-12-08

### Hinzugefügt

- Interaktive Vorgänge als Standard: Neueinlagerung, Reservierung, Auslagerung
  und Radwechsel laufen über eigene Seiten mit geführter Schrittfolge.
- Platz-Aktionen: freie und reservierte Lagerplätze sind anklickbar und bieten
  passende Aktionen direkt aus der Übersicht.
- Adminbereich Mitarbeiter mit KPI-Karten, Detailansicht, frei einstellbarer
  Anzeige der Gesamt-Vorgänge und Erfolgs-Reset je Mitarbeiter.
- Rangliste und Erfolgsliste je Saison oder Allzeit, inklusive Sortierung.
- Dokumentationsprüfung für lokale Markdown-Links.

### Geändert

- Startseite zeigt nur das kompakte Mitarbeiterdiagramm; Erfolge stehen in der
  Rangliste und im Adminbereich.
- Sortierung und Darstellung von Mitarbeitern, Vorgängen und Startseiten-Buttons
  vereinheitlicht.

### Behoben

- Interaktiver Radwechsel validiert Eingaben konsistent und zeigt Fehler sichtbar
  an.
- Radwechsel übernimmt passende alte Kennzeichen, ohne bestehende Belegungen zu
  verlieren.

### Datenbank

- Schema 30 mit Migration für den aktuellen Stand.

## [0.11.x] – frühere Releases

### Hinzugefügt

- Konfigurierbare Startseite mit verschiebbaren, ergänzbaren und ausblendbaren
  Buttons.
- Overlay-Farben für Suchtreffer und Lagerplatz-Kennzeichnung.
- Geführter Radwechsel als eigene Seite, Kapazitätsübersicht mit Platzaktionen
  und PDF-Fokusmodus.
- Löschen mit Undo, Mitarbeiterfarben und kompakte Startseite.
- Reifenwarnungen aus Hinweisen und Notizen, bearbeitbarer Lagerplatz im Bestand.

### Behoben

- CSV-Zubehör wird korrekt in Suche und Bestandsbearbeitung übernommen.
- Reservierungsformular blendet nicht benötigte Achsenfelder aus.

[Unreleased]: https://github.com/karst3nl/reifenapp-2/compare/v0.18.0...HEAD
[0.18.0]: https://github.com/karst3nl/reifenapp-2/compare/v0.17.0...v0.18.0
[0.17.0]: https://github.com/karst3nl/reifenapp-2/compare/v0.16.0...v0.17.0
[0.16.0]: https://github.com/karst3nl/reifenapp-2/compare/v0.15.7...v0.16.0
[0.15.7]: https://github.com/karst3nl/reifenapp-2/compare/v0.15.6...v0.15.7
[0.15.6]: https://github.com/karst3nl/reifenapp-2/compare/v0.15.5...v0.15.6
[0.15.5]: https://github.com/karst3nl/reifenapp-2/compare/v0.15.4...v0.15.5
[0.15.4]: https://github.com/karst3nl/reifenapp-2/compare/v0.15.3...v0.15.4
[0.15.3]: https://github.com/karst3nl/reifenapp-2/compare/v0.15.2...v0.15.3
[0.15.2]: https://github.com/karst3nl/reifenapp-2/compare/v0.15.1...v0.15.2
[0.15.1]: https://github.com/karst3nl/reifenapp-2/compare/v0.15.0...v0.15.1
[0.15.0]: https://github.com/karst3nl/reifenapp-2/compare/v0.14.3...v0.15.0
[0.14.3]: https://github.com/karst3nl/reifenapp-2/compare/v0.14.2...v0.14.3
[0.14.2]: https://github.com/karst3nl/reifenapp-2/compare/v0.14.1...v0.14.2
[0.14.1]: https://github.com/karst3nl/reifenapp-2/compare/v0.14.0...v0.14.1
[0.14.0]: https://github.com/karst3nl/reifenapp-2/compare/v0.13.1...v0.14.0
[0.13.1]: https://github.com/karst3nl/reifenapp-2/compare/v0.13.0...v0.13.1
[0.13.0]: https://github.com/karst3nl/reifenapp-2/compare/v0.12.0...v0.13.0
[0.12.0]: https://github.com/karst3nl/reifenapp-2/compare/v0.11.2...v0.12.0
[0.11.x]: https://github.com/karst3nl/reifenapp-2/compare/v0.10.0...v0.11.2
