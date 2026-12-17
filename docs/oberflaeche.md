# Oberfläche und Navigation

Die Werkstattseiten teilen sich eine feste Taskleiste und einheitliche
Bedienelemente. Die Oberfläche bleibt auch ohne JavaScript benutzbar: Fehlt die
Erweiterung für Auswahlfelder, erscheinen die nativen Browser-Elemente.

## Globale Taskleiste

Die Taskleiste steht auf jeder Seite fest am oberen Rand: Startseite, Historie,
Rangliste, Administration, Neueinlagerung, Auslagerung, Umlagerung, Reservierung
und Radwechsel. Ihre Höhe und der Seitenabstand sind pro Bildschirmgröße bereits
vor dem ersten Zeichnen reserviert und ändern sich nicht durch nachgeladene
Zahlen oder Systemdaten. Der Seiteninhalt beginnt darunter und wird nicht
verdeckt. Die Leiste wird bereits fertig vom Server ausgeliefert und ist damit
ab dem ersten Bild vollständig vorhanden – ohne leeren Rahmen, Platzhalter oder
Layout-Sprung. Beim Seitenwechsel bleibt sie visuell an derselben Stelle und
der neue Seiteninhalt erscheint ohne Übergangsanimation.
Auch die Systemkachel erhält ihre Startwerte mit der Seite; die im Adminbereich
ausgewählten Kennzahlen werden im Hintergrund fortgeschrieben, der Druckerstatus
aus dem zuletzt bekannten Stand aktualisiert.

| Bereich | Inhalt |
| --- | --- |
| Links | Lagerdaten **Gesamt**, **Belegt**, **Frei** und **Reserviert**, daneben der Saisonfortschritt |
| Mitte | Home-Button zur Startseite (`/`) |
| Rechts | Warnungs-Buttons direkt links neben der kompakten Systemkachel mit den im Adminbereich ausgewählten Kennzahlen (Uptime, RAM, CPU, Druckerstatus) |

Die Leiste ist auf allen Seiten gleich aufgebaut. Auch auf Unterseiten werden
Saisonstand und Warnungs-Icons angezeigt; die Warnungs-Icons öffnen nach dem
Wechsel zur Startseite direkt den passenden Dialog.

### Benachrichtigungscenter

Die Systemkachel ist zugleich ein Link zur Administration und besitzt einen
kleinen Aufklapp-Griff. Das Center öffnet sich bündig unter der Kachel, nutzt
dieselbe Breite und ist auf allen Seiten erreichbar. Es zeigt die getrennten
App-Warteschlangen für Etiketten- und Belegdruck, Druckerstatus sowie aktuelle
Fehler- oder Systemhinweise. Systemkennzahlen wie Uptime, RAM und CPU bleiben
nur in der Systemkachel. Die Anzeige fragt keine CUPS-Aufträge ab und verwendet
die App-Zustände; eine Übergabe an CUPS ist kein bestätigter physischer Ausdruck.
Klick außerhalb oder `Esc` schließt das Center.

Die Zähler werden beim Laden, nach Vorgängen, beim Zurückkehren zur Seite und
regelmäßig im Hintergrund aktualisiert. Fehlen Messwerte, zeigt die Taskleiste
statt eines erfundenen Werts einen Hinweis.

**Frei** und **Reserviert** sind anklickbar:

- Auf der Startseite öffnen sie den Kapazitätsdialog mit den jeweiligen Plätzen.
- Auf allen anderen Seiten führen sie zur Startseite und öffnen dort direkt den
  passenden Tab (`/?capacity=free` beziehungsweise `/?capacity=reserved`).

Der Home-Button ersetzt die früheren Links **← Startseite** in den Kopfzeilen.
Er ist auf allen Seiten durchgehend orange dargestellt. Auf der Startseite trägt
er zusätzlich `aria-current="page"`.

### Saison und Warnungen

In derselben Taskleisten-Zeile stehen:

- der **Saisonfortschritt** direkt neben den Lagerdaten, mit Saison, Zähler,
  schmalem Fortschrittsbalken und Details,
- die Buttons **Ohne Bewegung** und **Reifenwarnungen** mit Zähler direkt links
  neben der Systemkachel; ab 1440 px Breite mit Namen, sonst als kompakte
  Icon-Buttons mit Zähler-Badge.

Beide Warnungsbuttons verwenden einschließlich ihrer Zähler-, Hinweis- und
Fehlerzustände auf allen Seiten dasselbe Design und öffnen ihre Dialoge. Auf
Unterseiten wird dafür zur Startseite gewechselt. Details zu den Zahlen stehen unter [Saison](saison.md),
[Lagerplätze](lagerplaetze.md) und in der
[Betriebs- und API-Dokumentation](betrieb-und-api.md).

### Responsive Verhalten

- Auf breiten Bildschirmen stehen Lagerdaten, Home-Button und Systemkachel in
  einer Zeile; der Home-Button bleibt exakt mittig.
- Auf Tablets und Mobilgeräten bleiben die Bereiche erhalten, die Lagerdaten
  umbrechen und die Systemkachel wird kompakter.
- Der Home-Button bleibt auch beim Umbruch mittig auf seiner Zeile.
- Saisonfortschritt und Warnungs-Icons bleiben in der Taskleiste; auf schmalen
  Bildschirmen werden die Gruppen kompakt untereinander angeordnet.

## Seitentitel und Marke

Die sichtbare Marke **Reifenapp 2.0** erscheint nicht mehr in der Oberfläche.
Browser-Titel nennen nur den Seitennamen, zum Beispiel **Startseite**,
**Historie**, **Administration** oder **Interaktiver Radwechsel**. Produktname
und Versionsangaben bleiben in README, Changelog und dieser Dokumentation.

## Auswahlfelder

Alle nativen `<select>`-Felder erhalten eine app-eigene Darstellung mit eigener
Listbox. Das gilt auch für Felder, die erst zur Laufzeit erzeugt oder neu befüllt
werden, etwa Lagerort, Nummernbereich, Mitarbeiter oder Fahrzeughersteller.

- Das native `<select>` bleibt die **einzige Datenquelle** für Wert, Name,
  Pflichtfeld, Deaktivierung, Formularprüfung und serverseitige Auswertung. Es
  wird nicht durch ein verstecktes Eingabefeld ersetzt.
- Die Listbox erscheint in der Top-Layer (Popover API) und wird daher nicht von
  Dialogen, Tabellen, Scroll-Bereichen oder der festen Taskleiste abgeschnitten.
- Bedienung per Tastatur und Screenreader folgt dem Combobox-Muster: Der Fokus
  bleibt auf dem Auswahlfeld, die aktive Option wird über
  `aria-activedescendant` geführt.
- Ein Mutation Observer erkennt neue oder geänderte Optionen und baut die
  Listbox beim nächsten Öffnen neu auf.
- Ohne Popover-Unterstützung oder bei fehlendem JavaScript bleibt das native
  Auswahlfeld aktiv. In Dialogen ohne Popover-Unterstützung wird bewusst das
  native Popup verwendet.

Die Darstellung ist rein visuell; gespeicherte Werte und die API sind unverändert.

## Verwandte Seiten

- [Startseite konfigurieren](startseite-konfigurieren.md)
- [Interaktive Vorgänge](interaktive-vorgaenge.md)
- [Interaktiver Radwechsel](interaktiver-radwechsel.md)
- [Overlay-Farben](overlay-farben.md)
