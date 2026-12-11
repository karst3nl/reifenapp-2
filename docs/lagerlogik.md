# Lagerlogik

Diese Seite beschreibt die fachlichen Regeln hinter Lagerplätzen, Vorgängen und
Reservierungen. Die Bedienung steht unter [Lagerplätze](lagerplaetze.md), die
Formulare unter [Interaktive Vorgänge](interaktive-vorgaenge.md) und
[Interaktiver Radwechsel](interaktiver-radwechsel.md).

## Lagerplätze und Nummernbereiche

Ein Lagerplatz besteht aus **Lagerort** und **Nummer**, zum Beispiel `C1.2`.
Die Ausgangskonfiguration enthält 640 Plätze in C1, C2, C3, C4, OL und OR.
Weitere Lagerorte und durchgehende Nummernbereiche lassen sich im Adminbereich
anlegen. Bereichsgrenzen sind einschließlich; pro Lagerort sind höchstens 10.000
zusammenhängende Plätze möglich.

Wird ein Bereich verkleinert oder verschoben, dürfen keine aktiven Belegungen
oder Reservierungen wegfallen. Andernfalls wird die gesamte Änderung abgewiesen.
Wegfallende Platzkennungen werden für die Historie deaktiviert, nicht gelöscht.
Lagerortkennungen werden nicht umbenannt und belegte Radsätze nicht automatisch
umnummeriert.

## Aktive Ansprüche

Pro Lagerplatz ist grundsätzlich **ein aktiver Anspruch** vorgesehen. Eine
Reservierung bleibt immer eindeutig; zusätzlich darf ein Radsatz nur einen
aktiven Anspruch haben. Eine **Umlagerung** darf einen bereits belegten oder
reservierten Zielplatz jedoch bewusst doppelt belegen. In diesem Fall bleiben
beide Bestandseinträge aktiv, bis ein Admin einen davon im Bestand löscht.
Neueinlagerung und Radwechsel weisen mehrfach belegte Plätze ab.

## Vorgänge

| Vorgang | Wirkung | Historie |
| --- | --- | --- |
| Neueinlagerung | belegt einen freien Platz; übernimmt eine passende Reservierung | Einlagerung |
| Reservierung | sperrt einen freien Platz für Kunde und Kennzeichen | Reservierung |
| Radwechsel | tauscht den eingelagerten Satz gegen den anderen Satz desselben Kunden am selben Platz | Radwechsel |
| Auslagerung | gibt eine bestätigte Belegung frei | Auslagerung |
| Umlagerung | trägt einen aktiven Bestand direkt auf einen anderen Platz um; belegte Ziele werden vorübergehend doppelt belegt | Umlagerung |
| Lagerplatzwechsel (Admin) | verschiebt einen aktiven Bestand auf einen freien Platz | Umlagerung |

Neueinlagerung, Reservierung, Radwechsel und Auslagerung erzeugen einen
unveränderlichen Historieneintrag und einen A4-Beleg. Alle vier Vorgänge können
optional **Hinweise** aufnehmen (maximal 2000 Zeichen, nie Pflicht). Bei
Reservierungen hängen sie am Reservierungsanspruch, bei Auslagerungen am
Auslagerungsvorgang; Suche und Beleg zeigen sie an. Eine Umlagerung erscheint
als eigener Historieneintrag mit Quell- und Ziellagerplatz; für sie ist kein
separater PDF-Beleg vorgesehen. Neue Vorgänge verlangen einen aktiven
Mitarbeiter; siehe [Mitarbeiter](mitarbeiter.md).

Ein Radsatz kann mit **Ohne Felgen (nur 4 lose Reifen)** eingelagert oder
gewechselt werden. Dann entfällt die Felgenart; Zubehör gilt automatisch als
nicht vorhanden. Suche, Beleg und Etikett kennzeichnen den Satz als
**Ohne Felgen**.

## Reservierungen

- Nur freie Plätze können reserviert werden.
- Eine Neueinlagerung übernimmt die Reservierung nur, wenn **Kundenname und
  Kennzeichen** übereinstimmen. Der Namensabgleich ignoriert Großschreibung und
  verdichtet Leerzeichen; beim Kennzeichen werden zusätzlich Bindestriche
  ignoriert.
- Passt die Reservierung nicht, wird die Einlagerung abgewiesen.
- Eine Reservierung ist kein Radwechsel. Auf einem reservierten Platz ist erst
  eine Umwandlung in eine Belegung oder das Aufheben der Reservierung möglich.

### Reservierung aufheben

Das Aufheben verlangt einen aktiven Mitarbeiter und eine ausdrückliche
Bestätigung; optional ist eine Begründung möglich. Der Platz wird frei. Das
Storno wird mit Zeitpunkt, Mitarbeiter und Grund in
`reservation_cancellations` protokolliert.

Das Storno erzeugt **keinen** erfolgreichen Vorgang: kein Historieneintrag, kein
PDF-Beleg und kein Erfolgszuwachs. Ist die Reservierung inzwischen nicht mehr
aktiv oder wurde der Platz geändert, antwortet der Server mit HTTP 409 und die
Liste wird neu geladen.

## Radwechsel

Der Radwechsel bleibt auf dem bisherigen Kundenplatz. Voraussetzung sind ein
belegter Platz sowie übereinstimmender Kunde und übereinstimmendes Kennzeichen.
Alter und neuer Radsatz werden atomar getauscht: Der alte Satz wird intern
abgelöst, der neue eingelagert.

Es entsteht genau ein Radwechsel-Eintrag. Ein zusätzlicher Auslagerungsvorgang
oder Auslagerungsbeleg entsteht nicht. Derselbe bereits eingelagerte Reifentyp
wird als Konflikt abgewiesen, auch bei doppeltem Absenden. Bei einem Fehler
bleibt die alte Belegung unverändert.

## Auslagerung

Die Auslagerung ist auf belegte Plätze beschränkt und verlangt eine vorher
ermittelte `claim_id` sowie eine ausdrückliche Bestätigung. Damit wird keine
inzwischen geänderte Belegung versehentlich freigegeben. Der Platz ist danach
frei; Reservierungen werden darüber nicht storniert.

## Umlagerung

Die Umlagerung ist für alle Mitarbeiter über die Startseite erreichbar. Ein
belegter Radsatz wird mit einem Ziel-Lagerort und einer Zielnummer hart auf den
neuen Platz umgetragen. Es findet **kein Tausch** statt und der Zielplatz muss
nicht frei sein.

- Ist der Zielplatz frei, bleibt es bei einer normalen Belegung.
- Ist er bereits belegt oder reserviert, entsteht eine **Doppelbelegung**. Der
  bestehende Eintrag bleibt unverändert.
- Die Werkstatt sieht vor dem Speichern eine Warnung und bestätigt die
  Doppelbelegung ausdrücklich.
- Ein Admin löst die Doppelbelegung im Bestand auf, indem er einen der beiden
  Einträge löscht bzw. auslagert.
- Die Bewegung wird als **Umlagerung** mit Quell- und Ziellagerplatz in der
  Historie gespeichert; ein PDF-Beleg entsteht nicht.

## Bestand bearbeiten

Unter **Administration → Bestand bearbeiten** lassen sich aktive Belegungen und
Reservierungen korrigieren. Die Liste und die Platzauswahl sind nach Lagerort und
Nummer numerisch sortiert (`OL.1`, `OL.2`, `OL.10`).

- Der Zielplatz muss existieren, aktiv und **frei** sein.
- Ein belegter oder reservierter Zielplatz wird abgewiesen.
- **Es gibt keinen Tausch zweier belegter Plätze.** Die frühere Wiki-Aussage
  „Umlagerung tauscht zwei belegte Plätze“ ist falsch. Für einen Tausch zuerst
  einen Platz regulär freigeben; danach kann der Bestand dorthin verschoben
  werden.
- Ein Platzwechsel wird als eigener Historieneintrag **Umlagerung** mit Quell-
  und Ziellagerplatz gespeichert. Die ursprüngliche Historie bleibt unverändert.
- Änderungen werden mit Vorher-/Nachher-Snapshots in `admin_stock_corrections`
  protokolliert. Gleichzeitige Änderungen werden über die Revision mit HTTP 409
  abgewiesen.
- **Ohne Felgen** lässt sich auch bei einer Bestandskorrektur setzen oder
  aufheben. Bei aktivem Häkchen entfällt die Felgenart und das Zubehör wird als
  nicht vorhanden gespeichert.
- **Hinweise** sind in der Liste als eigene Spalte sichtbar und lassen sich im
  Bearbeiten-Dialog für Belegungen und Reservierungen ändern, ergänzen oder
  leeren. Sie sind optional und auf 2000 Zeichen begrenzt.

Ein Eintrag kann ausdrücklich gelöscht werden. Die Belegung wird freigegeben
oder die Reservierung storniert; Kunden, Fahrzeuge, Reifendaten und Historie
bleiben erhalten. Die Löschung wird in `admin_stock_deletions` protokolliert und
kann rückgängig gemacht werden, solange der Platz frei und der Radsatz nicht
anderweitig aktiv ist.

## Saison

Maßgeblich ist **Europe/Berlin**. Ohne festen Saisonbereich gilt:

- Winter: 1. Oktober bis 31. März.
- Sommer: 1. April bis 30. September.

Im Adminbereich lässt sich ein fester, einschließlich begrenzter Saisonbereich
mit Bezeichnung und Saisonart setzen. Liegt der heutige Tag außerhalb, gibt es
keine aktive Saison. Die Saisonanzeige betrachtet den aktuellen Bestand.
Zusätzlich zählen CSV-Radwechsel der aktuellen Saison als erledigt, auch wenn der
Radsatz später ausgelagert wurde. Details: [Saison](saison.md).

## Ohne Bewegung

Die Frist für **Ohne Bewegung** ist im Adminbereich zwischen 1 und 120 Monaten
einstellbar; Standard sind 12 Monate. Als Bewegung zählt die letzte erfasste
Einlagerung, der letzte Radwechsel oder ein Lagerplatzwechsel der aktuellen
Belegung. Eine Auslagerung entfernt die Meldung. Reservierungen, freie Plätze und
CSV-Altbestände gelten nicht als Bewegungsnachweis. Unklare Zeitpunkte werden
separat gezählt, ohne eine Liegezeit zu erfinden.

## Technische Absicherung

Die Regeln liegen in SQLite-Transaktionen und Datenbank-Constraints. Die API
liefert bei ungültigen Angaben HTTP 422, bei Konflikten durch Belegung,
Reservierung oder Revision HTTP 409. Die vollständigen Endpunkte stehen unter
[Betrieb und HTTP-API](betrieb-und-api.md).
