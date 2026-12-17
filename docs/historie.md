# Historie

Die Schaltfläche **Historie** auf der Startseite öffnet `/history.html`.
Die Seite liest die vorhandenen Vorgangsschnappschüsse aus SQLite. Sie benötigt
keine zusätzliche Migration und verändert oder löscht keine Kundendaten.

## Übersicht und Suche

Alle gespeicherten Neueinlagerungen, Radwechsel, Reservierungen, Auslagerungen und
Umlagerungen erscheinen mit den neuesten Vorgängen zuerst. Die Zähler beziehen sich auf
alle Treffer des aktuellen Filters, nicht nur auf die sichtbare Seite.

Die Suche berücksichtigt Kundenname, Kennzeichen, Lagerplatz, Fahrzeug, Vorgangsart,
Hinweise und Zubehör; in Altbeständen kann auch ein früherer Monteur-Text
auffindbar bleiben. Bei Zubehör sind sowohl die Bezeichnungen
`Radkappen`, `Radschrauben` und `Felgenschloss` als auch Aufbewahrungsorte und
CSV-Originalwerte durchsuchbar. Groß-/Kleinschreibung, Leerzeichen und Bindestriche
werden ignoriert; Umlaute werden unterstützt. Weitere Filter:

- Vorgangsart und aktueller Lagerstatus;
- Zeitraum von/bis einschließlich des gewählten Tages, in der Zeitzone des Browsers;
- erfasste Vorgänge oder übernommenen Altbestand;
- Vorgänge mit niedriger Profiltiefe oder erfasstem Hinweis.

„Filter zurücksetzen“ zeigt wieder alle Vorgänge. Mit 20, 50 oder 100 Einträgen
pro Seite sind auch ältere Vorgänge ohne Suchbegriff erreichbar.

## Vorgangsdetails und Verläufe

Die Karten zeigen Lagerplatz, Name, Kennzeichen und Fahrzeug in einer gemeinsamen
Kopfzeile; die Reifenart steht bereits dort. Per Pfeil oder Tastatur lassen sich
Reifengrößen, Profiltiefen, Zubehör und dessen Lagerorte, Mitarbeiter, Hinweise
und bei Auslagerungen die Hinweise zur Auslagerung aufklappen. Ein separater
Monteur wird bei neuen Vorgängen nicht mehr erfasst; ältere Einträge können ihn
weiterhin enthalten. Bei
CSV-Altbeständen wird ein fehlender nativer Zubehörwert in den Details als
`CSV-Angabe` aus dem unveränderten Original angezeigt. „Beleg als PDF“ öffnet den
Vorgang zum Nachdrucken über die vorhandene PDF-Erzeugung. Bei nicht aus CSV
stammenden Neueinlagerungen und Radwechseln steht daneben **Etikett als PDF** zur
Verfügung. Die PDF-Links verwenden die aktuell gespeicherte Vorlage und erzeugen
keinen Druckauftrag. Reservierungen, Auslagerungen, Umlagerungen und CSV-Einträge
haben keinen Etikettenlink.

Zusätzlich erscheinen für geeignete Vorgänge die Aktionen **Beleg manuell
drucken** und – bei konfigurierter USB-Warteschlange – **Etikett manuell drucken**.
Der manuelle Belegdruck muss im Adminbereich separat freigeschaltet sein und ist
standardmäßig aus. Die Rückmeldung bestätigt nur das Vormerken in der
App-Warteschlange, nicht die Übergabe an CUPS oder den physischen Ausdruck.

„Kundenverlauf“, „Fahrzeugverlauf“ und „Platzverlauf“ setzen die übrigen Filter zurück
und suchen nach dem jeweiligen Namen, Kennzeichen beziehungsweise Lagerplatz.
Das sind Textsuchen, keine automatische Zusammenführung von Kunden mit gleichem Namen.

Die fachlichen Angaben bleiben die damaligen Werte. Beispielsweise behält eine
Reservierung ihr ursprüngliches Fahrzeug, auch wenn bei der späteren Einlagerung
andere Angaben erfasst wurden. Der angezeigte **Lagerstatus heute** bezieht sich
dagegen auf die aktuelle Belegung oder Reservierung dieses Vorgangs. Ein älterer
Vorgang wird nicht wieder aktiv, wenn derselbe Platz neu belegt wird.

Eine Umlagerung über die Startseite oder eine Lagerplatzänderung über **Bestand
bearbeiten** erscheint als eigener Umlagerungseintrag mit Quell- und
Ziellagerplatz. Der vorherige Einlagerungs- oder Radwechselvorgang bleibt
unverändert und wird nicht fälschlich als aktuelle Belegung markiert.

Bei Altbeständen sind nicht mehr vorhandene Angaben als nicht erfasst gekennzeichnet.
Sie werden nicht erfunden. Historische Verschleißwarnungen beziehen sich auf die
damalige Messung. PDFs verwenden die aktuell aktivierte Druckvorlage und die
unveränderten damaligen Vorgangsdaten.

## Radwechsel auf dem bisherigen Kundenplatz

Ein Radwechsel ersetzt die aktive Belegung auf demselben Kundenplatz und erzeugt
genau einen neuen Historieneintrag der Art **Radwechsel**. Die bisherige Belegung
wird intern abgelöst; es entstehen weder ein Auslagerungsvorgang noch ein
Auslagerungsbeleg. Alte Reifenangaben und ursprüngliche Belege bleiben erhalten.
Nur das ausdrückliche Auslagerungsformular protokolliert eine Auslagerung und
gibt den Kundenplatz frei. Bereits zuvor gespeicherte Historieneinträge werden
durch diese Änderung nicht nachträglich gelöscht.

## Aktualisieren und Fehlerfälle

Eine Ereignis-ID-Grenze hält neu hinzugekommene Vorgänge während des Blätterns aus
der bestehenden Seitenauswahl heraus. „Aktualisieren“ oder eine Filteränderung
startet eine neue Auswahl und nimmt neue Vorgänge auf. Änderungen des heutigen
Lagerstatus können weiterhin die Treffer eines Statusfilters verändern.

Ladefehler, keine Treffer und ungültige Datumsbereiche werden ausdrücklich angezeigt.
Mit „Aktualisieren“ lässt sich erneut laden. Es gibt hier keine Bearbeitung,
Löschung oder rückwirkende Änderung von Vorgängen. Ein aktiver Bestand kann im
Adminbereich unter **Bestand bearbeiten** gelöscht werden; der Vorgang bleibt
dabei als unveränderlicher Historieneintrag erhalten. Solange der Platz frei
bleibt, lässt sich eine solche Löschung in der Liste **Letzte Löschungen** über
**Rückgängig** wiederherstellen.

## HTTP-API

`GET /api/history` liefert `items`, `total`, `page`, `page_size`, `pages`, `snapshot`
und `operations` (Treffer je Vorgangsart). Leere Auswahl: `items: []`, `total: 0`,
`pages: 0`. Antworten verwenden `Cache-Control: no-store`.

| Parameter | Bedeutung |
| --- | --- |
| `q` | Suchtext, höchstens 200 Zeichen |
| `operation` | `storage`, `wheel_change`, `reservation`, `release` oder `relocation` |
| `status` | `active` oder `closed`; aktueller Lagerstatus des Vorgangs |
| `source` | `recorded` oder `legacy` |
| `from` | Inklusiver Startzeitpunkt als RFC3339, einschließlich Zeitzone |
| `until` | Exklusiver Endzeitpunkt als RFC3339; Oberfläche sendet den Beginn des Folgetags |
| `warnings` | `true` für Vorgänge mit Profil- oder Hinweiswarnung |
| `page` | Seite ab 1; Standard 1 |
| `page_size` | 20, 50 oder 100; Standard 20 |
| `snapshot` | Ereignis-ID-Grenze aus der ersten Antwort für weitere Seiten; 0/fehlend startet neu |

Ungültige Parameter liefern HTTP 400, Datenbankfehler HTTP 500. Schreibmethoden
auf diesem Endpunkt sind nicht vorgesehen. Die Datenbank wird zeilenweise gelesen;
nur die angeforderte Seite wird im Ergebnis gehalten. Unicode-Suche und präzise
Zeitfilter werden in Go ausgewertet.
