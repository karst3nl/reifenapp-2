# Alte CSV-Vorgänge importieren

Nach einem Update den Server beenden und mit `go run . -migrate` starten.
Migration 009 erweitert die Historie; die Anwendung sichert bestehende Datenbanken
vor einer Migration automatisch. Andere Prozesse mit Datenbankzugriff vorher beenden.

1. Administration öffnen und anmelden, dann **CSV-Import** wählen.
2. Die lokale Exportdatei auswählen und **Vorschau prüfen** anklicken.
3. Vorgänge, Dubletten, Prüfhinweise sowie die Zahl der neuen Belegungen,
   Reservierungen und Konflikte kontrollieren. Die Vorschau speichert nichts.
4. Die Archivübernahme bestätigen und den Import starten.

Vor jedem neuen Import erstellt die Anwendung eine geprüfte SQLite-Sicherung neben
der laufenden Datenbank (`data/*.backup-csv-*`). Der Import wird vollständig in einer
Transaktion gespeichert. Bei einem Fehler wird kein Teilimport übernommen.

Die ursprüngliche Planung zu Saisonfortschritt und Historienstatus steht im
Archiv: [Roadmap CSV-Import](archiv/roadmap-csv-import.md). Der aktuelle Stand
ist unten und in [Saison](saison.md) beschrieben.

## Datenerhaltung

Importierte Vorgänge sind in Schnellsuche und Historie mit **CSV-Import** gekennzeichnet.
Die Historie bietet eigene Filter für CSV-Quelle und Archivstatus. Auch Originalwerte
sind durchsuchbar. In der aufgeklappten Karte stehen die Originalspalten einschließlich
nicht erfasster Felder und Prüfhinweise. Die vollständige unveränderte Originaldatei
kann im Adminbereich erneut heruntergeladen werden und ist im Gesamtbackup enthalten.

Die Übernahme erhält alle historischen Vorgänge und bildet zusätzlich den
Anfangsbestand für eine neue Installation. Pro Lagerplatz zählt der letzte
eindeutig erkannte Vorgang in der Dateireihenfolge:

- Neueinlagerung oder Radwechsel erzeugt eine aktive Belegung.
- Reservierung erzeugt eine aktive Reservierung.
- Auslagerung hebt einen früheren Bestand auf.
- Leere Tätigkeiten verändern den zuletzt erkannten Bestand nicht; unbekannte
  Vorgänge machen ihn ungültig, statt einen alten Bestand weiterlaufen zu lassen.
- Alte oder ungültige Lagerplatzkennungen bleiben nur Archiv.

Der aktuelle CSV-Bestand erscheint dadurch in Suche, Kapazität, Saisonstand und
Verschleißauswertung und kann anschließend mit den normalen Funktionen der neuen
App weiterverwendet werden. CSV-Radwechsel der aktuellen Saison zählen im
Saisonfortschritt mit; Dubletten und bereits erfasste App-Radwechsel werden
dabei nicht doppelt gezählt. Ausdrücklich gelöschte Bestände werden aus dieser
historischen Zählung ausgenommen. Die CSV-Herkunft und Originalwerte bleiben sichtbar.
Ein bereits in der neuen App belegter oder reservierter Platz wird niemals
überschrieben; der betreffende CSV-Vorgang bleibt Archiv und erhält einen
Konflikthinweis. Ältere CSV-Vorgänge und ausgelagerte Plätze erzeugen keine
Belegung und keine nachträglich erfundene PDF-Quittung.

Dieselbe Datei kann nicht doppelt importiert werden. Bei überlappenden Exporten werden
identische Vorgänge anhand aller Originalspaltenwerte nur einmal angelegt; jede neue
Datei mit ihren Originalzeilen bleibt dennoch erhalten. Unterschiedliche Schreibweisen
werden nicht automatisch zusammengeführt. Fehlende Schlussfelder und explizit leere
Schlussfelder gelten für diesen Vergleich als gleich.

## Unterstütztes Format

- Höchstens 10 MiB und 10.000 nichtleere Vorgänge pro Datei.
- Komma, Semikolon oder Tabulator; korrekt in Anführungszeichen gesetzte Werte werden unterstützt.
- UTF-8, Windows-1252 sowie UTF-16 mit BOM.
- Pflichtspalten: `DATUM`, `TÄTIGKEIT`, `NAME`, `KENNZEICHEN`, `LAGERPLATZ`.
- Optionale bekannte Spalten: `AUTO`, `REIFENART`, `FELGENART`, `PROFILTIEFEVORNE`,
  `PROFILTIEFEHINTEN`, `RADSCHRAUBEN`, `FELGENSCHLOSS`, `RADKAPPEN`, `HINWEISE`.
- Zusätzliche Spalten und verkürzte Datensätze bleiben erhalten. Nicht eindeutige
  Werte werden mit Prüfhinweisen und unverändertem Original gespeichert.
- Deutsche Datumsangaben mit optionaler Uhrzeit gelten als Zeit in Europe/Berlin;
  ISO-Daten werden ebenfalls erkannt. Unlesbare Daten bleiben als Original verfügbar,
  erhalten aber keinen erfundenen Zeitpunkt und erscheinen nicht in Datumsfiltern.
- Allwetter wird für die Anzeige als Ganzjahr und `Alu` als Aluminium eingeordnet;
  Profiltiefen mit `mm` und Dezimalkomma werden normalisiert, ohne auf halbe
  Millimeter zu runden.
- Das alte Zubehör wird in die nativen Felder für Radschrauben, Felgenschloss und
  Radkappen übernommen. `Gleich` bei Radschrauben bedeutet **keine gesonderten oder
  anderen Radschrauben vorhanden**. Bei Felgenschloss bedeuten `Gleich` und `Keins`
  **nicht vorhanden** (das alte Formular verwendete für die Anzeige „Keins“ den
  Wert `Gleich`). `Kofferraum`, `Beifahrerseite` (inklusive der alten Schreibweise
  `Beiffahrerseite`), `Auf montiertem Radsatz` und `eingelagert` werden als
  Aufbewahrungsort erkannt. `Kein`, `Keins`, `Keine` und `Nein` bedeuten nicht
  vorhanden. Leere Angaben, `-` und `noch kein Wechsel` bleiben bewusst unerfasst
  statt falsch als nicht vorhanden zu erscheinen. Andere unbekannte Werte erhalten
  weiterhin einen Prüfhinweis und bleiben als Originalwert sichtbar.
- Die drei Zubehörspalten sind in Suche, Trefferdetails, Historie und PDF sichtbar.
  Die Suche findet sowohl die Spaltennamen (`Radkappen`, `Radschrauben`,
  `Felgenschloss`) als auch die Werte und Aufbewahrungsorte (`Kofferraum`,
  `Beifahrerseite`, `Gleich`, `noch kein Wechsel`). Fehlt bei Altbeständen eine
  native Zuordnung, zeigt die App den CSV-Originalwert als `CSV-Angabe`.
- Fehlende alte Aufbewahrungsorte wie `Beifahrerseite` oder `Auf montiertem Radsatz`
  werden beim CSV-Import ergänzt, damit die Werte im Bestandsformular wie normale
  Eingaben auswählbar und speicherbar bleiben.
- Alte Datumstexte wie `01.02.24 von KL`, `reserviert am 02.03.2024 von MW`
  oder `02.03.24 - KL/MS` liefern sowohl den Zeitpunkt als auch das Feld Monteur.
  Das vollständige Original bleibt in den CSV-Feldern erhalten. Unlesbare oder
  widersprüchliche Angaben werden nicht geraten.

Dateien mit fehlerhafter CSV-Struktur oder uneindeutiger Kopfzeile werden vollständig
abgewiesen. Vorschau zeigt höchstens 50 Zeilen; die Zähler berücksichtigen die ganze Datei.
Die Zuordnung und die Bestandsableitung erfolgen beim Import. Für bereits mit einer
älteren App-Version importierte Dateien steht die unten beschriebene Nachverarbeitung
bereit; historische CSV-Texte und Originalwerte bleiben unverändert.

## Bereits importierte CSV und neue App-Vorgänge

Wurde die CSV früher nur als Archiv importiert und wurden danach bereits Vorgänge mit
der neuen App erfasst, **keine neue Datenbank anlegen und die Datei nicht erneut
importieren**. Stattdessen:

1. Update auf die Version mit Bestandsnachverarbeitung durchführen. Die Migration
   und der Import erstellen automatisch Sicherungen.
2. **Administration → CSV-Import → Bereits importierte CSV nachrüsten** öffnen.
3. **Vorhandenen Bestand prüfen** wählen. Die Vorschau speichert nichts und zeigt
   neue Belegungen, Reservierungen, ersetzte Altbuchungen, Konflikte und die Zahl
   der aktiven CSV-Bestände, bei denen das Zubehör aktualisiert würde.
4. **Fehlende Bestände und Zubehör ergänzen** bestätigen.

Dabei werden die gespeicherten Original-CSV-Dateien erneut gelesen, aber keine
Historieneinträge dupliziert. Plätze mit irgendeinem Vorgang aus der neuen App
bleiben vollständig unverändert – auch wenn der Platz inzwischen wieder frei ist.
Bestehende Belegungen, Kunden-, Fahrzeug- und Reifendaten werden nicht
überschrieben. Die Nachverarbeitung ergänzt fehlende native Bestandsdaten und
aktualisiert bei aktiven CSV-Beständen ausschließlich die nativen Zubehörfelder
(Radschrauben, Felgenschloss, Radkappen). Fehlt ein alter Aufbewahrungsort nur in
der aktuellen Auswahlliste, wird er ebenfalls append-only ergänzt. Bestände mit
Admin-Korrekturen bleiben unangetastet. Die unveränderliche CSV-Historie wird nicht
verändert. Vor dem Lauf wird ein Backup erstellt; der Vorgang kann wiederholt
werden und ist idempotent.

CSV-Dateien enthalten personenbezogene Daten. Originalexporte, Backups und Laufzeitdaten
lokal geschützt aufbewahren und niemals ins Repository hochladen.
