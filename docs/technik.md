# Technik

Reifenapp 2.0 ist eine lokale Webanwendung. Ein einzelner Go-Prozess liefert die
Oberfläche, die HTTP-API und die PDF-Belege aus und speichert alle Daten in einer
SQLite-Datei. Es gibt keinen separaten Datenbankserver, keinen Cloudzwang und
keinen Frontend-Build.

## Bausteine

- **Backend:** Go ≥ 1.26.12 mit `net/http`, ohne Web-Framework.
- **Datenbank:** SQLite über `mattn/go-sqlite3` mit CGO, WAL-Modus, Fremdschlüsseln
  und versionierten SQL-Migrationen.
- **Frontend:** eingebettetes HTML, CSS und Vanilla JavaScript; Open Sans wird lokal mit ausgeliefert.
- **PDF:** lokale Erzeugung mit eingebetteten Schriften und optionalen Logos.
- **Auslieferung:** eine Binärdatei für Linux AMD64 und eine für Linux ARM64.
  Webdateien, Migrationen und PDF-Schriften sind eingebettet.

Der aktuelle Release ist **v0.17.0** mit **Schema 37**. Die Datenbank wird
beim Start geprüft; erforderliche Upgrades laufen ausdrücklich über `-migrate`
und erstellen vorher ein konsistentes Backup. Details:
[Betrieb und HTTP-API](betrieb-und-api.md).

## Projektstruktur

```text
main.go        Start, Flags und öffentliche Routen
startup.go     Datenordner, Erststart und Installationshilfen
internal/      Datenbank, Handler, Modelle, PDF, Druck, Systemstatus und Updater
web/           Oberfläche (HTML, CSS, JavaScript)
migrations/    Versionierte SQL-Migrationen
deploy/        systemd- und Update-Vorlagen
scripts/       Start-, Prüf- und Screenshot-Hilfen
docs/          Dokumentation und Screenshots
data/          Lokale Datenbank und Laufzeitdaten (nicht in Git)
```

## Datenhaltung

Der Datenordner enthält:

| Pfad | Inhalt |
| --- | --- |
| `data/reifenapp.sqlite` | Produktionsdatenbank |
| `data/development.sqlite` | Getrennte Datenbank für `-dev` mit fiktiven Beispieldaten |
| `local/` | Lokale Einstellungen, zum Beispiel der Firmenkopf |
| `update/` | Update-Anforderung und Status des Pi-Updaters |

SQLite legt bei WAL-Betrieb zusätzlich `-wal`- und `-shm`-Dateien sowie
zeitgestempelte Sicherungen an. Datenbank, WAL- und SHM-Dateien nicht aus
verschiedenen Zeitpunkten mischen und nicht als vermeintliche Fehlerbehebung
löschen. Ein vollständiges Backup geht über **Administration → Backup**:
[Backups](backups.md).

## Sicherheit und Netzbetrieb

- Der Server lauscht standardmäßig nur auf `127.0.0.1:8080`.
- Die App benötigt für den laufenden Betrieb keine Internetverbindung. Nur die
  Prüfung und Installation von Softwareupdates greift auf GitHub zu.
- Der Adminbereich ist passwortgeschützt. Die normalen Werkstatt-Endpunkte
  benötigen derzeit keinen Login; der Betrieb gehört deshalb in ein abgesichertes
  lokales Werkstattnetz.
- Die App stellt selbst kein TLS bereit. Für LAN-Betrieb Netz, Firewall und
  Zugriffsrechte festlegen und keine Portweiterleitung ins Internet einrichten.
- Backups und Datenbankkopien enthalten Kundendaten und gehören nicht in Git oder
  in öffentliche Fehlerberichte.

Installation und Dauerbetrieb: [Raspberry Pi mit SSD und systemd](raspberry-pi.md).
Test ohne Dienst: [Direktstart ohne systemd](einfacher-start.md). Entwicklung:
[Entwicklung](entwicklung.md). Ladezeiten und Diagnose:
[Performance und Diagnose](performance.md).
