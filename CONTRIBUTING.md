# Mitmachen

Reifenapp 2.0 ist eine lokale Webanwendung in Go mit SQLite und Vanilla
JavaScript. Vor Änderungen bitte [AGENTS.md](AGENTS.md) lesen.

## Voraussetzungen

- Go 1.26.12 oder neuer
- gcc für CGO und `github.com/mattn/go-sqlite3`
- Node.js 22 (nur für die JavaScript-Syntaxprüfung)
- Bash und übliche Linux-Werkzeuge

## Lokales Setup

```sh
git clone https://github.com/karst3nl/reifenapp-2.git
cd reifenapp-2
go mod download
go run . -dev
```

`-dev` verwendet eine separate Entwicklungsdatenbank mit fiktiven Daten. Der
Server läuft standardmäßig auf <http://127.0.0.1:8080>.

## Tests und Prüfungen

```sh
go test ./...
go test -race ./...
go vet ./...
bash scripts/check-docs.sh
for file in web/js/*.js; do node --check "$file"; done
```

Alternativ über das Makefile:

```sh
make test
make race
make vet
make check
make build
```

Ein lokaler Build liegt danach unter `bin/reifenapp`.

## Fiktive Daten

In Tests, Screenshots, Issues und Pull Requests ausschließlich fiktive Kunden,
Fahrzeuge und Kennzeichen verwenden. Keine echten Daten, keine Zugangsdaten,
keine Backups und keine lokalen Datenbanken einchecken. `testen/`, `data/`,
`local/` und `dist/` bleiben lokal.

## Lizenz der Beiträge

Reifenapp 2.0 steht unter der GNU Affero General Public License v3.0 oder
später (AGPL-3.0-or-later). Mit dem Einreichen eines Pull Requests erklärst du
dich damit einverstanden, dass dein Beitrag unter dieser Lizenz veröffentlicht
wird. Du bestätigst, dass du die Rechte am Beitrag besitzt und dass eingebrachter
Fremdcode unter einer mit der AGPL-3.0 kompatiblen Lizenz steht und in
[THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) ergänzt wird. Neue Quelldateien
tragen den SPDX-Hinweis `AGPL-3.0-or-later`.

## Pull Requests

1. Im aktuell ausgecheckten Branch arbeiten; keine neuen Branches oder Merges
   ohne Zustimmung.
2. Änderung klein und nachvollziehbar halten.
3. Tests, Race-Test, Vet und Dokumentationsprüfung lokal ausführen.
4. Bei UI-Änderungen Screenshots mit fiktiven Daten ergänzen.
5. Dokumentation unter `docs/` aktualisieren, wenn sich Verhalten oder
   Bedienung ändert.
6. Pull Request mit dem Template ausfüllen: Änderung, Tests, Screenshots,
   Doku/Wiki und Checkliste.

## Dokumentation und Wiki

Die Dateien unter `docs/` sind die Quelle für das
[Wiki](https://github.com/karst3nl/reifenapp-2/wiki). `docs/README.md` verlinkt
die Anleitungen. Neue Dokumente dort einordnen und relative Links prüfen.
`bash scripts/check-docs.sh` meldet fehlende lokale Ziele.

## Screenshots

Screenshots zeigen ausschließlich fiktive Daten. Keine echten Kennzeichen,
Namen oder Kontaktdaten. Bilder unter `docs/images/` ablegen und im Markdown
mit relativen Pfaden einbinden. Das Makefile-Ziel `make screenshots` verweist
auf die lokale Anleitung `scripts/screenshots/README.md`, sofern vorhanden.
