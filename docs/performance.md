# Performance und Diagnose

Die vorhandenen Benchmarkmessungen stammen von **v0.16.0** (Schema 36) und
bleiben ein historischer Vergleich. Für **v0.17.0** (Schema 37) werden keine
neuen Benchmarkwerte behauptet; die Vorgehensweise zur Prüfung auf einem
Raspberry Pi bleibt dieselbe.

## SQLite und Datenzugriff

- **WAL-Modus** mit `synchronous=NORMAL`, Fremdschlüsseln, 5 Sekunden
  Busy-Timeout und `txlock=immediate` für schreibende Transaktionen.
- **32 MiB Cache**, `temp_store=MEMORY` und **64 MiB Memory-Mapping**.
- Vier parallele Lesezugriffe nach abgeschlossener Migration; während einer
  Migration bleibt eine Verbindung aktiv.
- `PRAGMA optimize` aktualisiert die Planerstatistik beim Start und nach
  CSV-Importen.
- Versionierte SQL-Migrationen und `VACUUM INTO` für konsistente Backups vor
  Schema-Upgrades. Details: [Betrieb und HTTP-API](betrieb-und-api.md).

Die Einstellungen verbessern vor allem Suche, Historie und die vielen kleinen
Abfragen der Startseite. Sie ersetzen keine ausreichende Pi-Hardware oder ein
funktionierendes Netzwerk.

## history_index

Die abgeleitete Tabelle `history_index` enthält den normalisierten Suchtext der
Historieneinträge, Zubehörbezeichnungen und CSV-Originalwerte, die
Profilwarnungsanzahl, ein separates Hinweis-Flag und den exakten Zeitstempel in
Nanosekunden. Trigger halten den Index bei neuen Vorgängen aktuell; Migration
und Nachberechnung füllen bestehende Datenbanken.

Die Historientabelle selbst bleibt unveränderlich. Der Suchindex ist abgeleitet
und kann bei Bedarf aus den Historieneinträgen neu aufgebaut werden. Filter,
Zählung und Seitenschnitt laufen in SQL; nur die sichtbaren Einträge werden als
JSON gelesen.

## Gebündelte Startseite

`GET /api/dashboard` liefert Lagerplätze, Saison, Reifenwarnungen,
Bewegungszähler und Druckhinweise in einer Antwort. Die Startseite fragt diesen
Endpunkt regelmäßig
ab und lädt Einzelendpunkte nur für geöffnete Listen. Fokuswechsel und
erfolgreiche Schreibvorgänge aktualisieren sofort. Fällt ein Teilbereich aus,
bleiben die übrigen Werte erhalten; der Fehler steht unter `errors`.

## Statische Dateien

Versionierte `/css/`- und `/js/`-Dateien mit `?v=` werden ein Jahr unverändert
zwischengespeichert. HTML und APIs verwenden `no-store`, damit ein Update sofort
sichtbar wird. Fehlt der Versionsparameter, wird die Datei revalidiert.

## Historischer Vergleich

Eine ältere Vergleichsmessung verwendete eine synthetische Datenbank mit 20.000
CSV-Historieneinträgen auf Linux AMD64 (Ryzen 7 7840HS) mit `go test -bench`:

| Vorgang | Scan + JSON in Go | Mit Suchindex |
| --- | ---: | ---: |
| Historie, erste Seite, Treffer auf alle Zeilen | ca. 128 ms | ca. 8,8 ms |
| Suche, erste Seite, Treffer auf alle Zeilen | ca. 128 ms | ca. 0,48 ms |

Die Werte zeigen, dass die Arbeit nicht mehr von der Gesamtzahl der
Historieneinträge abhängt. Sie sind **keine Garantie für den Raspberry Pi** und
wurden nicht mit dem aktuellen Datenbestand neu erhoben.

Benchmark lokal ausführen:

```bash
GOCACHE="$PWD/.cache/go-build" GOMODCACHE="$PWD/.cache/go-mod" \
GOTMPDIR="$PWD/.cache/tmp" TMPDIR="$PWD/.cache/tmp" \
go test ./internal/database -run '^$' \
  -bench 'Benchmark(BrowseHistory|SearchPage|LegacyScanAll)$' -benchtime=3x
```

## Prüfung auf dem Pi

Nach einem Update über **Administration → Softwareupdate**:

```bash
systemctl status reifenapp --no-pager
journalctl -u reifenapp --since "10 minutes ago" --no-pager | tail -50
curl --fail http://127.0.0.1:8080/api/health
```

Die Startzeile nennt `GOMAXPROCS`, CPU-Anzahl, SQLite-Einstellungen,
Datenbankgröße und Historieneinträge. Anschließend im Browser prüfen:

1. Startseite laden.
2. Suche nach einem bekannten Kunden oder Kennzeichen.
3. Historie öffnen und eine Seite weiterblättern.
4. CSV-Importe filtern.
5. Einen Radwechsel und eine Auslagerung durchführen.

Bei Problemen stellt der Pi-Updater die vorherige installierte Version und die
gesicherte Datenbank wieder her. Ablauf und Grenzen:
[Softwareupdates](softwareupdates.md).

## Bewusste Grenzen

- `GOMAXPROCS=2` und `GOMEMLIMIT=384MiB` bleiben in der systemd-Unit. Der
  Updater ändert keine Unit-Dateien; diese Werte sind nicht die Grundlage der
  Suchindex-Verbesserung.
- Die Pi-Hardware (SD-Karte, Stromversorgung, Temperatur) kann weiterhin
  bremsen. Bei anhaltend langsamen Antworten zuerst `vcgencmd get_throttled` und
  `vcgencmd measure_temp` prüfen.
- Sehr große CSV-Importe und viele gleichzeitige Schreibvorgänge bleiben
  begrenzt; die App ist für eine Werkstatt und nicht für einen Serververbund
  ausgelegt.
