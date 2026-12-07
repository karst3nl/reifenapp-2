# Performance und Diagnose

Diese Seite beschreibt die Ladezeit-Verbesserungen ab **v0.4.0** und wie die
Wirkung auf einem Raspberry Pi geprüft wird.

## Was v0.4.0 ändert

- **SQLite:** vier parallele Lesezugriffe statt einer Verbindung, größerer
  Cache, `synchronous=NORMAL`, `temp_store=MEMORY`, 64 MiB Memory-Mapping und
  `PRAGMA optimize` beim Start und nach CSV-Importen.
- **Historie:** Filter, Zählung und Seitenschnitt laufen in SQL. Es werden nur
  noch die sichtbaren Einträge als JSON gelesen.
- **Suche und Reifenwarnungen:** Eine abgeleitete Tabelle `history_index`
  enthält normalisierten Suchtext inklusive Zubehörbezeichnungen und
  CSV-Zubehörwerten, die Profilwarnungsanzahl, ein separates Hinweis-Flag und den
  exakten Zeitstempel in Nanosekunden. Die Tabelle wird per Trigger und Migration
  gefüllt.
- **Startseite:** Ein Aufruf `/api/dashboard` bündelt Lagerplätze, Saison,
  Reifenwarnungen und Bewegungszähler. Das Frontend fragt nur noch alle fünf
  Minuten nach; Fokus und Schreibvorgänge aktualisieren weiterhin sofort.
- **Statische Dateien:** Versionierte `/css/`- und `/js/`-Dateien werden ein
  Jahr unverändert zwischengespeichert. HTML und APIs bleiben `no-store`.

Die Schemaänderung ist additiv. Der Updater führt vor dem Start automatisch
`-migrate-only` aus und legt vorher ein Backup an.

## Messung ohne Pi

Synthetische Datenbank mit 20.000 CSV-Historieneinträgen, Linux AMD64
(Ryzen 7 7840HS), `go test -bench`:

| Vorgang | Vorher (Scan + JSON in Go) | Nachher |
| --- | ---: | ---: |
| Historie, erste Seite, Treffer auf alle Zeilen | ca. 128 ms | ca. 8,8 ms |
| Suche, erste Seite, Treffer auf alle Zeilen | ca. 128 ms | ca. 0,48 ms |

Die Werte sind keine Pi-Garantie. Sie zeigen, dass die Arbeit nicht mehr von
der Gesamtzahl der Historieneinträge abhängt.

Benchmark lokal ausführen:

```bash
GOCACHE="$PWD/.cache/go-build" GOMODCACHE="$PWD/.cache/go-mod" \
GOTMPDIR="$PWD/.cache/tmp" TMPDIR="$PWD/.cache/tmp" \
go test ./internal/database -run '^$' \
  -bench 'Benchmark(BrowseHistory|SearchPage|LegacyScanAll)$' -benchtime=3x
```

## Prüfung auf dem Pi

Nach dem Update über **Administration → Softwareupdate**:

```bash
systemctl status reifenapp --no-pager
journalctl -u reifenapp --since "10 minutes ago" --no-pager | tail -50
```

Die Startzeile nennt `GOMAXPROCS`, CPU-Anzahl, SQLite-Einstellungen,
Datenbankgröße und Historieneinträge. Anschließend im Browser prüfen:

1. Startseite laden.
2. Suche nach einem bekannten Kunden oder Kennzeichen.
3. Historie öffnen und eine Seite weiterblättern.
4. CSV-Importe filtern.
5. Einen Radwechsel und eine Auslagerung durchführen.

Bei Problemen kann über den Adminbereich auf **v0.3.0** zurückgegangen werden.
Der Updater stellt dabei Binary und Datenbank aus dem Backup wieder her.

## Bewusste Grenzen

- `GOMAXPROCS=2` und `GOMEMLIMIT=384MiB` bleiben in der systemd-Unit. Der
  Updater ändert keine Unit-Dateien; diese Werte sind nicht die Grundlage der
  Verbesserung.
- Die Pi-Hardware (SD-Karte, Stromversorgung, Temperatur) kann weiterhin
  bremsen. Bei anhaltend langsamen Antworten zuerst `vcgencmd get_throttled`
  und `vcgencmd measure_temp` prüfen.
- Die Historientabelle bleibt unveränderlich. Der Suchindex ist abgeleitet und
  kann bei Bedarf aus den Historieneinträgen neu aufgebaut werden.
