# Entwicklung

## Voraussetzungen

- Linux mit Go ≥ 1.23.
- C-Toolchain (`gcc`) und Header für CGO, weil SQLite über `mattn/go-sqlite3`
  eingebunden ist.
- Git und ein Terminal. Ein Frontend-Build ist nicht erforderlich.

Auf Debian/Raspberry Pi OS reichen in der Regel:

```bash
sudo apt-get update
sudo apt-get install -y build-essential git
```

## Tests und Build

Im Repository-Stamm:

```bash
go test ./...
go test -race ./...
go vet ./...
go build -o bin/reifenapp .
```

Für einen ARM64-Build auf einem AMD64-Rechner wird eine passende
Cross-Toolchain benötigt; die Release-Pipeline baut beide Varianten. Die
veröffentlichten Dateien heißen `reifenapp-linux-amd64` und
`reifenapp-linux-arm64`.

## Lokal starten

```bash
go run . -dev
```

`-dev` verwendet `data/development.sqlite`. Nur eine neu erstellte
Entwicklungsdatenbank wird mit fiktiven Beispieldaten befüllt; vorhandene
Datenbanken werden nicht neu befüllt. Die Produktionsdatenbank wird mit
`go run .` verwendet.

Der Server läuft standardmäßig auf `http://127.0.0.1:8080`. Für einen Test im
lokalen Netz:

```bash
go run . -dev -addr 0.0.0.0:8080
```

Weitere Startvarianten und Datenordner: [Direktstart ohne systemd](einfacher-start.md).

## Migrationen

Versionierte SQL-Dateien liegen in `migrations/`. Eine neue Datenbank wird beim
Start initialisiert. Ein bestehendes älteres Schema wird nicht automatisch
verändert:

```bash
go run . -migrate
# Nur für die Entwicklungsdatenbank:
go run . -dev -migrate
```

Vorher alle Prozesse mit Zugriff auf die Datenbank beenden. Die Migration prüft
die Integrität und erstellt mit `VACUUM INTO` eine Sicherung. Bei einem Fehler
findet keine Migration statt. Details und Sicherungsnamen:
[Betrieb und HTTP-API](betrieb-und-api.md#lokale-daten-und-migrationen).

## Beiträge

- Im aktuell ausgecheckten Branch arbeiten; keine fremden Änderungen
  überschreiben.
- Kleine, nachvollziehbare Änderungen mit Tests.
- Vor dem Abschluss `go test ./...` und `go vet ./...` ausführen.
- Die Arbeitsregeln in `AGENTS.md` im Repository beachten.

## Fiktivdaten-Regel

In Tests, Screenshots, Beispieldaten, Fehlerberichten und Dokumentation
ausschließlich fiktive Kunden-, Fahrzeug- und Kennzeichendaten verwenden. Keine
echten Kundendaten, Datenbanken, Backups oder lokalen Exporte in Git aufnehmen.
Die Entwicklungsdatenbank ist getrennt; sie ersetzt keine Sicherung der
Produktionsdaten.
