# Wiki-Abgleich

Die Dateien unter `docs/` sind die Quelldateien für das
[Dokumentations-Wiki](https://github.com/karst3nl/reifenapp-2/wiki). Der Abgleich
läuft lokal über `scripts/sync-wiki.sh`; die Release-Workflows veröffentlichen
nur Binärdateien und keine Wiki-Seiten.

## Ablauf

Voraussetzung: Python 3, Git und Zugriff auf das Wiki-Repository. Das Ziel ist
standardmäßig `/tmp/reifenapp-wiki` und lässt sich über `WIKI_DIR` ändern.

1. Änderungen unter `docs/` lokal prüfen und committen.
2. Vorschau ohne Schreiben erzeugen:

   ```bash
   ./scripts/sync-wiki.sh --dry-run
   ```

   Die Vorschau nennt das Wiki-Ziel und alle Seiten, die sich ändern würden.
3. Die Seiten- und Linkänderungen kontrollieren.
4. Wiki-Repository klonen beziehungsweise aktualisieren und Änderungen lokal
   committen:

   ```bash
   ./scripts/sync-wiki.sh
   ```

   Ohne `--push` wird nur im lokalen Wiki-Repository committet.
5. Erst nach Prüfung veröffentlichen:

   ```bash
   ./scripts/sync-wiki.sh --push
   ```

`--push` committet die geänderten Seiten und pusht sie anschließend. Eine eigene
Commit-Nachricht ist mit `--message "…"` möglich. Zugangsdaten kommen aus der
lokalen Git-Konfiguration. Das Werkzeug gehört nicht in die CI und wird nicht
automatisch von GitHub Actions ausgeführt.

## Seiten-Mapping

Maßgeblich ist die Mapping-Datei `docs/wiki-map.tsv`. Relative `.md`-Links werden
anhand dieser Tabelle in Wiki-Seiten umgeschrieben; der Anker hinter `#` bleibt
erhalten.

| Quelldatei | Wiki-Seite |
| --- | --- |
| `docs/erste-anmeldung.md` | `Erste-Anmeldung` |
| `docs/raspberry-pi.md` | `Raspberry-Pi-Installation` |
| `docs/einfacher-start.md` | `Test-ohne-systemd` |
| `docs/betrieb-und-api.md` | `Betrieb-und-API` |
| `docs/backups.md` | `Backups` |
| `docs/softwareupdates.md` | `Softwareupdates` |
| `docs/performance.md` | `Performance` |
| `docs/lagerplaetze.md` | `Lagerplaetze` |
| `docs/lagerlogik.md` | `Lagerlogik` |
| `docs/interaktive-vorgaenge.md` | `Interaktive-Vorgaenge` |
| `docs/interaktiver-radwechsel.md` | `Interaktiver-Radwechsel` |
| `docs/historie.md` | `Historie` |
| `docs/saison.md` | `Saison` |
| `docs/mitarbeiter.md` | `Mitarbeiter` |
| `docs/erfolge.md` | `Erfolge` |
| `docs/startseite-konfigurieren.md` | `Startseite-konfigurieren` |
| `docs/overlay-farben.md` | `Overlay-Farben` |
| `docs/zubehoer.md` | `Zubehoer` |
| `docs/csv-import.md` | `CSV-Import` |
| `docs/kennzeichen.md` | `Kennzeichen` |
| `docs/pdf-designer.md` | `PDF-Designer` |
| `docs/etikettendrucker.md` | `Etikettendruck` |
| `docs/technik.md` | `Technik` |
| `docs/entwicklung.md` | `Entwicklung` |
| `docs/screenshots.md` | `Screenshots` |
| `docs/wiki-sync.md` | `Wiki-Sync` |

Zusätzlich werden die vorbereiteten Seiten unter `docs/wiki/` übernommen:
`Home`, `_Sidebar`, `_Footer`, `Neueinlagerung`, `Radwechsel`, `Auslagerung` und
`Reservierung`. Diese Seiten dürfen Wiki-relative Links wie `(Lagerlogik)`
enthalten.

`docs/README.md` ist die Übersicht im Repository und wird nicht als eigene
Wiki-Seite gespiegelt. Die Wiki-Startseite ist `docs/wiki/Home.md`.

## Link-Regeln

- Links innerhalb der gemappten `docs/`-Dateien werden auf Wiki-Seiten
  umgeschrieben.
- `../README.md` wird auf den GitHub-README verlinkt.
- Links auf `docs/archiv/…` bleiben als GitHub-Blob-Links erhalten, weil das
  Archiv nicht als eigene Wiki-Seite gespiegelt wird.
- Bilder unter `docs/images/` werden auf die Rohdatei im `main`-Branch verlinkt.
- Externe `http://`- und `https://`-Links bleiben unverändert.
- Nicht gemappte lokale Ziele werden als Warnung gemeldet. Die Vorschau bricht
  nicht ab; vor dem Push die Warnungen prüfen und den Link korrigieren.
- `docs/` bleibt die einzige Quelle. Das Wiki wird nicht von Hand gepflegt.

## Keine Auto-Pushes

Der Abgleich ist ein bewusster lokaler Schritt. CI und Release-Pipeline pushen
weder Wiki-Seiten noch Dokumentationszweige. Ein fehlgeschlagener oder
unvollständiger Abgleich bleibt dadurch sichtbar und kann vor dem Push korrigiert
werden.
