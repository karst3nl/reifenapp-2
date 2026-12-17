# Betrieb und HTTP-API

Diese Anleitung beschreibt **v0.18.0** mit **Schema 39**. Für Installation und
Schnellstart siehe [Dokumentationsübersicht](README.md) und
[Raspberry Pi mit SSD und systemd](raspberry-pi.md).

## Lokale Daten und Migrationen

Vollständige Downloads mit Offline-Leseexport sind unter **Administration → Backup**
verfügbar: [Sichern und Wiederherstellen](backups.md).

`go run .` verwendet `data/reifenapp.sqlite`, `go run . -dev` die getrennte
`data/development.sqlite`. Nur eine neu erstellte Entwicklungsdatenbank erhält
fiktive Beispieldaten. Vorhandene Datenbanken werden nicht neu befüllt.

Die stabile Ein-Datei-Version fragt beim ersten interaktiven Start nach einem
Datenordner und speichert die Auswahl. Darin liegen die Datenbank unter `data/`,
lokale Dateien unter `local/` und Wartungsdateien unter `update/`. Mit
`--data-dir PFAD` oder `REIFENAPP_DATA_DIR=PFAD` lässt sich der Ordner direkt
angeben; `--setup` wiederholt die Auswahl. Für einen löschbaren Testordner
`--data-dir ./daten` verwenden; dann wird keine Datei in `~/.config` angelegt.
Entwicklungsbuilds mit Version `development` behalten ohne diese Optionen das
bisherige Verzeichnislayout bei.
Details: [Ein-Datei-Start](einfacher-start.md).

Release **v0.18.0** verwendet **Schema 39**. Gegenüber v0.17.0 sind
`038_manual_print_jobs.sql` für wiederholbare manuelle Druckaufträge und
`039_tire_run_scores.sql` für persönliche Bestleistungen im Reifenlauf
hinzugekommen. Die Migrationen `031_notes_rimless.sql` bis
`037_inventory.sql` bleiben unverändert enthalten.

Die manuellen Druckoptionen kennzeichnen `label_print_jobs.manual` und
`document_print_jobs.manual`; die separate Einstellung
`document_printer_settings.manual_enabled` ist standardmäßig deaktiviert.
`tire_run_scores` speichert pro aktivem Mitarbeiter genau die höchste Punktzahl.
Zu den bisherigen Tabellen `document_printer_settings`, `document_print_jobs`,
`season_settings`, `employee_season_adjustments`, `inventory_rounds` und
`inventory_round_items` kommen damit die manuellen Druckaufträge und die
Reifenlauf-Bestenliste hinzu. Die Spalten `employees.deleted_at`,
`storage_claims.notes`, `storage_releases.notes` und
`storage_details.without_rims` bleiben erhalten. Hinweise sind optional und auf
2000 Zeichen begrenzt; `without_rims` kennzeichnet einen Satz aus vier losen
Reifen ohne Felgen.

SQLite verwendet WAL, Fremdschlüssel, einen Busy-Timeout, `synchronous=NORMAL`,
einen 32-MiB-Cache, `temp_store=MEMORY` und 64 MiB Memory-Mapping. Lesezugriffe
können über vier Verbindungen parallel laufen. `PRAGMA optimize` aktualisiert
die Planerstatistik beim Start und nach CSV-Importen. Versionierte
SQL-Migrationen liegen in `migrations/`. Eine neue Datenbank wird initialisiert;
ein bestehendes Schema wird beim Start geprüft. Erforderliche Upgrades müssen
explizit mit `-migrate` gestartet werden:

```sh
go run . -migrate
# Oder ausschließlich für Entwicklungsdaten:
go run . -dev -migrate
```

Vorher alle anderen Prozesse mit Zugriff auf die jeweilige Datenbank beenden.
Das Upgrade prüft die Integrität und erstellt mit `VACUUM INTO` ein konsistentes
Backup einschließlich noch im WAL befindlicher Änderungen. Die Sicherung liegt
neben der ursprünglichen Datei als `*.sqlite.backup-<UTC-Zeitstempel>`.
Bei einem Backupfehler findet keine Migration statt. Danach laufen die
Migrationen transaktional. Keine ältere App-Version auf dem aktualisierten
Schema starten und Datenbankdateien nicht als vermeintliche Fehlerbehebung löschen.

Daten, Sicherungen und lokale Konfigurationen sind ignoriert und gehören nicht
in Git. Für eine eigene Datensicherung ein konsistentes SQLite-Backup verwenden;
bei laufendem WAL-Betrieb nicht lediglich die einzelne Hauptdatei kopieren.

## Lagerregeln und Historie

Die folgenden Bereiche sind die Ausgangskonfiguration. Lagerorte und Nummernbereiche
sind über die [Lagerplatzverwaltung](lagerplaetze.md) im Adminbereich anpassbar.

| Bereich | Nummern |
| --- | --- |
| C1 | 1–200 |
| C2 | 201–400 |
| C3, C4, OL, OR | jeweils 1–60 |

Kennungen bestehen aus Bereich und Nummer, etwa `C1.2`. Aktive Belegungen und
Reservierungen verwenden gemeinsame Lageransprüche (`storage_claims`). Ein
partieller UNIQUE-Index verhindert mehrere aktive Ansprüche auf denselben Platz;
auch ein Radsatz darf nur einen aktiven Anspruch haben.

Eine Neueinlagerung darf eine Reservierung nur übernehmen, wenn Kundenname und
Kennzeichen beide übereinstimmen. Der Namensabgleich ignoriert Großschreibung und
verdichtet Leerzeichen; beim Kennzeichen werden zusätzlich Bindestriche ignoriert.
Eine nicht zugeordnete Altreservierung wird nicht automatisch übernommen.

Bei einer Auslagerung wird die aktive Belegung atomar freigegeben. Der Vorgang
bleibt als unveränderlicher Schnappschuss in der Suche erhalten. Nachträglich aus
Altbeständen erzeugte Historieneinträge können nur noch vorhandene Informationen
abbilden, keine bereits überschriebenen Werte rekonstruieren.

## HTTP-API

Die Werkstatt-Endpunkte benötigen derzeit keinen Login. Der Server bindet
standardmäßig an `127.0.0.1:8080`. Die Tabelle beschreibt die Routen als Überblick;
konkrete JSON-Strukturen und Validierungen stehen in `internal/handlers/` und
`internal/models/`.

| Methode und Pfad | Zweck |
| --- | --- |
| `GET /api/health` | Datenbankstatus und installierte Version; ohne Kundendaten |
| `GET /api/system-status` | Technischer Systemstatus: Uptime, RAM, CPU, Netzwerk und Druckerstatus; ohne Kundendaten |
| `GET/POST /api/admin/system-metrics` | Sichtbare Kennzahlen der Systemkachel lesen/speichern (Admin, CSRF) |
| `GET /api/dashboard` | Startseite gebündelt: Lagerplätze, Saison, Warnungs-, Bewegungs- und Druckzähler |
| `GET /api/label-jobs/{id}/pdf` | Gespeichertes Etikett eines Auftrags unabhängig vom Druckstatus öffnen |
| `GET /api/labels/{claim}/{operation}` | Manuelles 78 × 51-mm-Etikett für `storage` oder `wheel_change`; `operation` enthält `.pdf`; keine CUPS-Übergabe oder Auftragserstellung |
| `GET /api/document-print-jobs/{id}/pdf` | Gespeicherten A4-Beleg eines Druckauftrags öffnen |
| `GET /api/appearance` | Öffentliche Overlay-Farben; `Cache-Control: no-store`, bei Lesefehler Standardwerte |
| `GET/POST /api/admin/appearance` | Overlay-Farben lesen und mit Revision speichern (Admin, CSRF) |
| `GET /api/start-page` | Sichtbare Startseiten-Buttons in konfigurierter Reihenfolge; `Cache-Control: no-store`, bei Lesefehler Standardlayout |
| `GET/POST /api/admin/start-page` | Vollständige Button-Konfiguration lesen und mit Revision speichern (Admin, CSRF) |
| `GET /api/tire-run/leaderboard` | Bestenliste des optionalen Reifenlaufs je Mitarbeiter; persönliche Bestleistung und aktive/inaktive Kennzeichnung |
| `POST /api/tire-run/scores` | Persönliche Bestleistung eines aktiven Mitarbeiters speichern; niedrigere Werte überschreiben nichts |
| `GET /api/capacity` | Gesamtzahlen der Lagerplätze für die Startseite |
| `GET /api/capacity/places?kind=free\|reserved\|occupied` | Freie, reservierte oder belegte Plätze, nach Lagerort gruppiert und numerisch sortiert |
| `GET /api/places/context?area=...&number=...` | Aktuellen Status eines Platzes (frei, reserviert, belegt) inklusive Kunde, Kennzeichen, Fahrzeug und `claim_id` lesen |
| `GET /api/wheel-changes/context?area=...&number=...` | Aktuellen Radsatz und Fahrzeugdaten eines belegten Platzes für den interaktiven Radwechsel lesen |
| `GET /api/warnings?scope=active` | Reifenwarnungen (Profiltiefe oder Hinweis) seitenweise für aktuell eingelagerte Radsätze; `scope=all` umfasst die Historie |
| `GET /api/season` | Saison und Wechselstand des aktuellen Bestands; siehe [Saisonanzeige](saison.md) |
| `GET /api/season/unknown?cursor=...` | Unklare aktive Saisonbestände seitenweise mit Grund |
| `GET /api/history` | Vollständige Historie mit Filtern und Seitenwechsel; siehe [Historienanleitung](historie.md) |
| `GET /api/search?q=...&cursor=...` | Suche nach Kunde, Kennzeichen, Platz oder Vorgangsart; liefert 25 Treffer pro Seite |
| `GET /api/inactivity?summary=1` | Gesamtzähler für Plätze ohne Bewegung; ohne `summary` seitenweise Treffer |
| `GET /api/customers?q=...` | Bis zu 20 Namensvorschläge per Präfixsuche |
| `GET /api/employees` | Aktive Mitarbeiter für die Vorgangsformulare |
| `GET /api/employee-stats?period=season` | Vorgänge je Mitarbeiter in der aktuellen Saison; `period=all` für Allzeit; zusätzlich `achievements`, `achievement_count`, `adjustment` und `season_adjustment` |
| `GET /api/admin/employees` | Alle Mitarbeiter inklusive inaktiver; `?deleted=1` auch gelöschte (Admin) |
| `POST /api/admin/employees` | Mitarbeiter anlegen, inklusive `adjustment` und optional `season_adjustment` (Admin) |
| `POST /api/admin/employees/{id}` | Mitarbeiter umbenennen, deaktivieren, `adjustment` oder `season_adjustment` ändern (Admin) |
| `POST /api/admin/employees/{id}/delete` | Mitarbeiter soft-löschen; Vorgänge bleiben als **Nicht zugeordnet** (Admin, CSRF) |
| `POST /api/admin/employees/{id}/restore` | Gelöschten Mitarbeiter inaktiv wiederherstellen (Admin, CSRF) |
| `POST /api/admin/employees/{id}/achievements/reset` | Erfolgsfortschritt eines Mitarbeiters zurücksetzen (Admin, CSRF) |
| `GET /api/admin/employee-stats?period=all` | Auswertung je Mitarbeiter inklusive Erfolgen (Admin) |
| `GET /api/admin/achievements` | Alle Erfolge inklusive inaktiver (Admin) |
| `POST /api/admin/achievements` | Erfolg anlegen (Admin, CSRF) |
| `POST /api/admin/achievements/{id}` | Erfolg mit Revision bearbeiten (Admin, CSRF) |
| `DELETE /api/admin/achievements/{id}` | Erfolg mit Revision löschen (Admin, CSRF) |
| `POST /api/admin/achievements/restore-defaults` | Fehlende Standard-Erfolge ergänzen (Admin, CSRF) |
| `GET /api/storage/options` | Auswahlwerte und aktueller Lagerkatalog (`area`, `storage_areas`, konfigurierbare `brand`-Liste) |
| `POST /api/storage/check` | Lagerplatz für Einlagerung oder Reservierung prüfen |
| `POST /api/storage` | Neueinlagerung speichern |
| `GET /api/admin/stock-records` | Aktive Belegungen und Reservierungen zur Bearbeitung auflisten (Admin) |
| `GET/POST /api/admin/stock-records/{id}` | Einzelnen Bestand lesen oder mit Revision und Validierung korrigieren, inklusive Lagerplatzwechsel (Admin) |
| `POST /api/admin/stock-records/{id}/delete` | Aktiven Bestand nach Revision freigeben bzw. Reservierung stornieren (Admin) |
| `GET /api/admin/stock-corrections` | Letzte Admin-Korrekturen mit geänderten Bereichen anzeigen |
| `GET /api/admin/stock-deletions` | Letzte Bestandslöschungen mit Grund und Restore-Status anzeigen (Admin) |
| `POST /api/admin/stock-deletions/{id}/restore` | Eine Admin-Löschung rückgängig machen, sofern der Platz frei ist (Admin) |
| `POST /api/wheel-changes` | Radsatztausch auf dem bisherigen Kundenplatz oder erste Radwechsel-Einlagerung speichern |
| `POST /api/reservations` | Freien Platz reservieren |
| `POST /api/reservations/cancel` | Aktive Reservierung nach Bestätigung aufheben (Mitarbeiter erforderlich, kein Historieneintrag) |
| `POST /api/releases/check` | Aktuelle Belegung für eine Auslagerung ermitteln |
| `POST /api/releases` | Belegung nach ausdrücklicher Bestätigung freigeben |
| `GET /api/relocations/target?area=C1&number=12` | Zielplatz prüfen und bestehende Belegungen bzw. Reservierungen als Warnung anzeigen |
| `POST /api/relocations` | Belegten Radsatz nach Bestätigung auf einen Zielplatz umtragen; belegte Ziele erzeugen eine Doppelbelegung |
| `GET /api/receipts/{claim}/{operation}` | PDF eines gespeicherten Vorgangs abrufen; `operation` enthält die Endung `.pdf` |
| `GET /api/label-jobs/{id}` | Öffentlichen Status eines Etikettenauftrags nach einem Vorgang lesen |
| `POST /api/labels/events/{event}/print` | Manuellen Etikettenauftrag für einen Historieneintrag vormerken; benötigt eine konfigurierte lokale USB-Warteschlange |
| `POST /api/receipts/events/{event}/print` | Manuellen A4-Belegauftrag für einen Historieneintrag vormerken; nur bei aktiviertem manuellem Belegdruck und USB-Warteschlange |
| `GET /api/admin/updates` | Installierte und neueste stabile GitHub-Version prüfen (Admin) |
| `GET/POST /api/admin/updates/repository` | GitHub-Repository für stabile Releases lesen/speichern (Admin) |
| `POST /api/admin/updates` | Geprüftes Release nach Bestätigung an den Systemupdater übergeben (Admin) |
| `GET /api/admin/updates/status` | Status und Sicherungspfad des laufenden/letzten Updates (Admin) |
| `GET/POST /api/admin/areas` | Lagerorte und Nummernbereiche lesen oder mit Revision ändern (Admin) |
| `GET/POST /api/admin/inventory/rounds` | Inventurrunden auflisten oder Soll-Stand für einen Lagerort / alle aktiven Lagerorte aufnehmen |
| `GET /api/admin/inventory/rounds/{id}` | Inventurrunde samt Platzprüfungen lesen |
| `POST /api/admin/inventory/rounds/{id}/items/{itemID}` | Ergebnis und Hinweis für einen Lagerplatz speichern |
| `POST /api/admin/inventory/rounds/{id}/complete` | Vollständig geprüfte Inventurrunde abschließen |
| `GET /api/admin/inventory/rounds/{id}/pdf?view=checklist` oder `view=results` | Druckbare Soll-Checkliste oder Ergebnis-PDF erzeugen |

### Admin-Sitzung und weitere Endpunkte

Alle folgenden Admin-Endpunkte benötigen eine Admin-Sitzung; schreibende Aufrufe
zusätzlich `X-CSRF-Token`. Ausnahmen sind Login und die Sitzungsprüfung.
Ungültige Anmeldung liefert HTTP 401, fehlende Berechtigung HTTP 403, ein
Revisionskonflikt HTTP 409, ungültige Werte HTTP 422 und zu viele
Anmeldeversuche HTTP 429. Sitzung und CSRF sind in [PDF-Designer](pdf-designer.md)
und [Erste Anmeldung](erste-anmeldung.md) beschrieben.

| Methode und Pfad | Zweck |
| --- | --- |
| `POST /api/admin/login` | Anmelden und Sitzungscookie sowie CSRF-Wert erhalten |
| `GET /api/admin/session` | Aktuelle Sitzung und Passwortwechsel-Status prüfen |
| `POST /api/admin/logout` | Sitzung beenden (CSRF) |
| `POST /api/admin/password` | Passwort ändern; beim ersten Login ohne aktuelles Passwort (CSRF) |
| `GET/POST /api/admin/layout` | PDF-Vorlage je Vorgangsart lesen oder mit Revision speichern |
| `POST /api/admin/preview` | Echte A4-PDF für einen Layoutentwurf erzeugen |
| `GET /api/admin/fields` | Erlaubte Datenfelder des PDF-Designers |
| `GET /api/admin/values?operation=...` | Fiktive Vorschauwerte für eine Vorgangsart |
| `GET /api/admin/font` | Eingebettete PDF-Schrift abrufen |
| `GET/POST /api/admin/accessory-options` | Aufbewahrungsorte für Zubehör lesen oder speichern |
| `GET/POST /api/admin/vehicle-brands` | Fahrzeughersteller lesen oder mit Revision speichern |
| `GET/POST /api/admin/inactivity` | Frist für fehlende Lagerbewegung lesen oder speichern |
| `GET/POST /api/admin/season` | Festen Saisonbereich lesen oder mit Revision speichern (Admin, CSRF) |
| `GET /api/admin/backup/info` | Datenbankname und Schemaversion für die Sicherung |
| `POST /api/admin/backup` | Vollständiges ZIP-Backup erzeugen und herunterladen |
| `POST /api/admin/backup/restore` | Backup-ZIP für eine Neuinstallation vormerken |
| `GET /api/admin/imports` | Bisherige CSV-Importe auflisten |
| `POST /api/admin/imports/preview` | CSV-Datei prüfen, ohne zu speichern |
| `POST /api/admin/imports/commit` | Geprüfte CSV übernehmen |
| `POST /api/admin/imports/rebuild-stock/preview` | Fehlende CSV-Bestände und Zubehör prüfen |
| `POST /api/admin/imports/rebuild-stock/commit` | Fehlende CSV-Bestände und Zubehör ergänzen |
| `GET /api/admin/imports/{id}/original` | Gespeicherte CSV-Originaldatei herunterladen |
| `GET/POST /api/admin/labels/config` | Etikettenvorlage und Automatik lesen oder speichern |
| `GET /api/admin/labels/printers` | Lokale USB-CUPS-Warteschlangen und Status |
| `POST /api/admin/labels/preview` | Etiketten-PDF mit fiktiven Daten erzeugen |
| `POST /api/admin/labels/test` | Kalibrierungsetikett drucken |
| `GET /api/admin/labels/jobs` | Letzte Etikettenaufträge auflisten |
| `POST /api/admin/labels/jobs/{id}` | Ausstehenden Etikettenauftrag abbrechen oder erneut versuchen |
| `GET/POST /api/admin/document-print/config` | A4-Belegdruck-Einstellungen lesen oder mit Revision speichern (Admin, CSRF) |
| `GET /api/admin/document-print/printers` | Lokale USB-CUPS-Warteschlangen für A4-Belege auflisten; Netzwerkdrucker ausschließen |
| `POST /api/admin/document-print/test` | Fiktiven A4-Testbeleg nach Bestätigung vormerken |
| `GET /api/admin/document-print/jobs` | Letzte 100 Belegdruck-Aufträge auflisten |
| `POST /api/admin/document-print/jobs/{id}` | Belegdruck-Auftrag nach Bestätigung erneut versuchen oder abbrechen |

### Overlay-Farben

`GET /api/appearance` ist öffentlich und liefert die vier Farbwerte:
`search_latest_border`, `search_latest_background`, `place_text` und
`place_background`. Die Antwort verwendet `Cache-Control: no-store`; bei einem
Lesefehler gelten die Standardwerte. `GET /api/admin/appearance` liefert dieselben
Werte zusätzlich mit `revision`. `POST /api/admin/appearance` erwartet alle vier
Farben und die zuletzt gelesene `revision` und benötigt Admin-Sitzung sowie
CSRF-Token. Ungültige Farbwerte werden mit HTTP 422 abgewiesen, eine veraltete
Revision mit HTTP 409; die Antwort enthält die neue Revision. Bedienung und
Standardwerte: [Overlay-Farben](overlay-farben.md).

Die beiden Platz-Farben gelten für die kanonische Kennzeichnung `.place-badge` mit
einheitlichem Radius und Padding. Sie wirken in der Suche, im Kapazitätsdialog, auf
der Seite des interaktiven Radwechsels, bei Ein- und Auslagerung, in der Historie
und im Saison-Dialog „Unklare Saisonbestände“. PDF-Belege und Admin-Tabellen bleiben
unverändert.

### Startseiten-Konfiguration

`GET /api/start-page` ist öffentlich und liefert die sichtbaren Buttons in der
gespeicherten Reihenfolge. Die Antwort verwendet `Cache-Control: no-store`. Bei
einem Lesefehler liefert der Endpunkt das Standardlayout; die Startseite behält
zusätzlich statisches Fallback-Markup.

`GET /api/admin/start-page` liefert die vollständige Konfiguration inklusive
unsichtbarer Buttons und der aktuellen `revision`. `POST /api/admin/start-page`
speichert die vollständige Button-Liste und benötigt Admin-Sitzung, CSRF-Token und
die zuletzt gelesene Revision. Ein Button hat diese Form:

```json
{
  "key": "wheel_change",
  "label": "Radwechsel",
  "icon": "wheel",
  "kind": "builtin",
  "action": "wheel_change",
  "url": "",
  "visible": true
}
```

Regeln: maximal 24 Buttons, mindestens ein sichtbarer Button, genau eine Zielart
(`kind=builtin` mit erlaubter `action` oder `kind=custom` mit `url`), keine doppelten
eingebauten Aktionen, Beschriftung mit 1–40 Zeichen und ein Icon aus der festen
Liste. Erlaubte Aktionen sind `storage`, `wheel_change`, `interactive_wheel_change`,
`release`, `reservation` und `history`. Die frühere Aktion `admin` entfällt; alte
Layouts werden beim Laden bereinigt und die Administration ist über die
Systemkachel erreichbar. `interactive_wheel_change` gilt
nur als Altbestand und wird auf `wheel_change` normalisiert; die Aktion
`wheel_change` öffnet `/wheel-change.html`. Eigene URLs sind nur mit `http://`,
`https://` oder als interner Pfad ab `/` zulässig. Ungültige Werte werden mit
HTTP 422 abgewiesen, eine veraltete Revision mit HTTP 409.
Bedienung: [Startseite konfigurieren](startseite-konfigurieren.md).

### Systemstatus

`GET /api/system-status` ist öffentlich und liefert ausschließlich technische
Betriebsdaten ohne Kunden- oder Werkstattdaten: `uptime_seconds`, `ram`, `cpu`,
`network` und `printers`. `printers` enthält je Etiketten- und A4-Belegdrucker
`configured`, `enabled`, `available`, `queue`, `state` und `message`. Fehlende
Messwerte oder Druckerprobleme stehen zusätzlich unter `errors`. Die Antwort
verwendet `Cache-Control: no-store`; der Druckerstatus wird kurzzeitig
zwischengespeichert, damit die Startseite CUPS nicht bei jedem Aufruf belastet.

Die Startseite verlinkt die Kachel auf `/admin.html`. Der Endpunkt selbst ist
nicht admin-geschützt, liefert aber keine personenbezogenen Daten. Welche
Kennzahlen die Kachel anzeigt, wird über
`GET/POST /api/admin/system-metrics` als `system_metrics` mit `uptime`, `ram`,
`cpu` und `printers` in den Startseiten-Einstellungen gespeichert. Mindestens
eine Kennzahl bleibt sichtbar. Die CPU-Last (Load Average) wird nicht mehr
angezeigt. A4-Belege werden über einen eigenen Druckdienst verarbeitet;
Einrichtung und Aufträge: [Belegdrucker](belegdrucker.md).

### Erfolge

`GET /api/admin/achievements` liefert alle Erfolge inklusive inaktiver. Neue
Erfolge werden mit `POST /api/admin/achievements` angelegt, Änderungen mit
`POST /api/admin/achievements/{id}` und die gelesene Revision gespeichert.
`DELETE /api/admin/achievements/{id}` löscht einen Erfolg; die Revision wird im
JSON-Body als `{"revision": 1}` übergeben. `POST /api/admin/achievements/restore-defaults`
ergänzt fehlende Standard-Erfolge, ohne eigene Erfolge zu löschen oder namensgleiche
Einträge zu überschreiben.

Ein Erfolg wird mit diesen Feldern angelegt oder geändert:

```json
{
  "name": "Saisonprofi",
  "description": "Fünfzig Radwechsel durchführen.",
  "icon": "trophy",
  "metric": "wheel_change",
  "threshold": 50,
  "sort_order": 30,
  "active": true,
  "revision": 1
}
```

`revision` ist beim Anlegen optional und beim Ändern die zuletzt gelesene Revision.
Erlaubte Metriken sind `total`, `storage`, `wheel_change`, `reservation`, `release`
und `relocation`; die Schwelle liegt zwischen 1 und 1.000.000. Die Auswertung
verwendet ausschließlich echte Allzeit-Vorgänge; manuelle Mitarbeiter-Korrekturen
zählen nicht mit. Wurde für einen Mitarbeiter ein Erfolgs-Reset gespeichert, wird
die gespeicherte Basis von den Zählern abgezogen; negative Differenzen zählen als
null. Alle schreibenden Aufrufe benötigen Admin-Sitzung und CSRF-Token;
ungültige Werte liefern HTTP 422, Revisionskonflikte HTTP 409. Details:
[Erfolge](erfolge.md).

### Kapazitätslisten

`GET /api/capacity/places?kind=free|reserved|occupied` liefert alle aktivierten
Plätze der gewählten Art, serverseitig nach Lagerort gruppiert und innerhalb des
Lagerorts numerisch sortiert (`OL.1`, `OL.2`, `OL.10`). Ein ungültiges `kind` wird
mit HTTP 422 abgewiesen. Die Antwort enthält `kind`, `total` und `groups` mit
`area`, `first_number`, `last_number`, `count` und `places` beziehungsweise
`items`. Bei `kind=reserved` und `kind=occupied` enthält jeder Eintrag `place`,
`claim_id`, `name`, `plate` und `car`; Reservierungen zusätzlich `reserved_at`,
Belegungen zusätzlich `tire_type`. Die Listen werden aus den vorhandenen
Lagerplätzen, Belegungen und Reservierungen gelesen; deaktivierte Plätze und
historische Ansprüche werden nicht berücksichtigt. Die Zähler der Startseite und
die Listen verwenden dieselbe Grundlage. Bedienung:
[Lagerplätze](lagerplaetze.md).

### Platzstatus und Reservierung aufheben

`GET /api/places/context?area=C1&number=12` liefert den aktuellen Status eines
Platzes ohne Kunden- und Kennzeichenfilter. Die Antwort enthält `place`, `status`
(`free`, `reserved` oder `occupied`), `message` und bei aktiven Ansprüchen
`claim_id`, `name`, `plate`, `car`, `brand`, `model`, `tire_type` sowie bei
Reservierungen `reserved_at`. Mit dem optionalen Parameter `claim_id` wird genau
dieser aktive Bestand beschrieben; das ist nach einer bewussten Doppelbelegung
wichtig. Ein ungültiger oder deaktivierter Platz liefert HTTP 422. Der Endpunkt
liest nur.

`POST /api/reservations/cancel` hebt eine aktive Reservierung nach ausdrücklicher
Bestätigung auf. Erwartet werden `area`, `number`, `claim_id`, `employee_id`,
`confirmed: true` und optional `reason`. Der Mitarbeiter muss aktiv sein; fehlende
oder ungültige Angaben liefern HTTP 422, eine nicht mehr aktive oder geänderte
Reservierung HTTP 409. Der Platz wird frei, die Reservierung wird mit Zeitpunkt,
Mitarbeiter und Grund in `reservation_cancellations` protokolliert. Es entsteht
**kein** Historieneintrag, **kein** PDF-Beleg und **kein** Erfolgszuwachs; die
bestehende Historie bleibt unverändert.

### Umlagerung

`GET /api/relocations/target?area=C1&number=12` prüft einen Zielplatz und liefert
`place`, `status` (`free`, `occupied` oder `reserved`), `message` sowie die
aktiven `claims` mit `claim_id`, `kind`, Kunde, Kennzeichen, Fahrzeug und
Reifenart. Ungültige oder deaktivierte Plätze liefern HTTP 422.

`POST /api/relocations` trägt einen aktiven Bestand direkt auf einen Zielplatz um.
Erwartet werden `claim_id`, `from_area`, `from_number`, `to_area`, `to_number`,
`employee_id` und `confirmed: true`. Der Mitarbeiter muss aktiv sein. Der
Quellbestand wird gegen die angegebene bisherige Platznummer geprüft; eine
zwischenzeitliche Änderung liefert HTTP 409. Ein belegter oder reservierter
Zielplatz wird **nicht** abgewiesen, sondern erzeugt eine Doppelbelegung. Die
Antwort enthält `from_place`, `to_place`, `target_status` und `double_booked`.
Die Bewegung erscheint als `relocation` in der Historie; es entsteht kein
PDF-Beleg. Die Auflösung der Doppelbelegung erfolgt im Adminbereich durch
Löschen eines der aktiven Bestandseinträge.

### Radwechsel-Kontext

`GET /api/wheel-changes/context?area=C1&number=12` liest den aktuell eingelagerten
Radsatz eines Platzes für den interaktiven Radwechsel. Die Antwort enthält unter
anderem `place`, `name`, `plate`, `car`, Reifen- und Felgenart, die Größen und
Profiltiefen beider Achsen sowie das Zubehör. Ein ungültiger Platz liefert HTTP 422,
ein freier Platz HTTP 404, ein reservierter oder mehrfach belegter Platz HTTP 409. Fehlen verwertbare
Belegungsdetails, liefert der Endpunkt die vorhandenen Kunden- und Fahrzeugdaten mit
leeren Reifenfeldern; der Assistent zeigt diese Lücke an und verlangt die neuen
Radsatzdaten vollständig. Der Endpunkt liest
nur; gespeichert wird anschließend über `POST /api/wheel-changes`. Die Seite
`/wheel-change.html` übernimmt `area` und `number` aus dem Suchtreffer oder aus
einem Deep-Link `?area=...&number=...`; eine manuelle Eingabe von Lagerbereich und
Nummer im Formular gibt es nicht. Ablauf und Fehlerfälle:
[Interaktiver Radwechsel](interaktiver-radwechsel.md).

Die Fahrzeughersteller werden im Adminbereich unter **Fahrzeuge** gepflegt. Die
geschützten Endpunkte `GET` und `POST /api/admin/vehicle-brands` lesen bzw.
speichern die Liste mit Revisionsprüfung. Eine Änderung wird in neu geöffneten
Formularen für Neueinlagerung und Radwechsel verwendet. Reservierungen benötigen
keine Fahrzeugauswahl. Modelle
bleiben Freitext; vorhandene Vorgangs- und Historieneinträge werden nicht verändert.

Mitarbeiter werden im Adminbereich unter **Mitarbeiter** gepflegt. Jeder neue
Vorgang verlangt einen aktiven Mitarbeiter (`employee_id`). Inaktive Mitarbeiter
bleiben in bestehenden Vorgängen sichtbar, stehen für neue Vorgänge aber nicht
zur Auswahl. Gelöschte Mitarbeiter sind soft-deleted (`deleted_at`) und
verschwinden aus Auswahl und namentlicher Statistik; ihre Vorgänge zählen als
**Nicht zugeordnet**. Die Historie bleibt erhalten.
`GET /api/admin/employees?deleted=1` liefert auch gelöschte Einträge,
`POST /api/admin/employees/{id}/delete` und `.../restore` ändern den Status nach
Bestätigung und Revision. Ein wiederhergestellter Mitarbeiter kommt inaktiv
zurück. Mindestens ein aktiver Mitarbeiter muss erhalten bleiben; Namen sind
eindeutig. Die Vorgänge speichern nur die Mitarbeiternummer, die Historie
zeigt den aktuellen Namen. Optional lässt sich je Mitarbeiter eine Anzeigefarbe
(`color`, leer oder `#RRGGBB`) für das Startseiten- und Admin-Diagramm speichern.
Create und Update akzeptieren außerdem `adjustment` sowie optional
`season_adjustment` für den aktuellen Saisonzeitraum. Der Saisonwert wird je
Mitarbeiter und Saison in `employee_season_adjustments` gespeichert und verändert
nur die angezeigte Saisonsumme. `recorded_total` ist die Summe der erfassten
Vorgänge. In der Allzeit-Auswertung ergibt sich `total` aus
`recorded_total + adjustment`. Die
Oberfläche setzt die gewünschte Gesamtzahl und speichert intern die Differenz als
`adjustment`. Der Wert wirkt nur auf die Allzeit-Gesamtzahl im Adminbereich;
erfasste Einzelzahlen, Saisonkarte, Rangliste und Erfolge bleiben unverändert.
`GET /api/employee-stats` liefert mit `period=season` die aktuelle Saison (Felder
`scope`, `season`, `unassigned`, `color` je Mitarbeiter), mit `period=all` die
Allzeitwerte. Zusätzlich enthält jeder Mitarbeiter `adjustment`,
`season_adjustment`, `recorded_total`, `total`, `achievements`,
`achievement_count` und `achievement_reset_at`; die Erfolge werden immer aus den
echten Allzeit-Vorgängen
abzüglich einer gespeicherten Reset-Basis berechnet. Admin-Korrekturen und
CSV-/Altbestände zählen nicht in die Vorgangssumme. Weitere Details:
[Mitarbeiter](mitarbeiter.md), [Erfolge](erfolge.md).

`POST /api/admin/employees/{id}/achievements/reset` speichert die aktuellen
Allzeit-Zähler des Mitarbeiters als neue Basis in `employee_achievement_resets`.
Danach zählt der Erfolgsfortschritt nur noch Vorgänge nach diesem Zeitpunkt; alle
Erfolge sind wieder gesperrt. Statistik, Historie, Saisonwerte und Belege bleiben
unverändert. Der Aufruf benötigt Admin-Sitzung und CSRF-Token und antwortet mit
`employee_id`, `reset_at` und `message`.

**Bestand bearbeiten** erlaubt Administratoren Korrekturen an aktiven Belegungen
und Reservierungen. Die Liste ist nach Lagerort und Nummer numerisch sortiert.
Lagerort und Lagernummer können dabei geändert werden. Der
Zielplatz muss existieren, aktiv sein und frei sein; belegte oder reservierte
Ziele werden abgewiesen, es findet kein automatischer Tausch statt. Ein
Platzwechsel wird innerhalb einer Transaktion als eigener Historieneintrag vom
Typ **Umlagerung** mit Quell- und Ziellagerplatz gespeichert. Kunde, Kennzeichen,
Fahrzeug, Reifen-/Felgendaten, Profiltiefen, Zubehör, Mitarbeiter und Hinweise
werden mit denselben Regeln wie bei der normalen Erfassung validiert. Ein früher
erfasster Monteur-Text bleibt unverändert. Jede Anfrage enthält die gelesene
`revision`; gleichzeitige oder inzwischen erfolgte Änderungen werden mit HTTP 409
abgewiesen. `admin_stock_corrections` speichert Zeitpunkt, geänderte Bereiche
sowie vollständige Vorher-/Nachher-Snapshots. Die ursprüngliche Historie und
CSV-Originale bleiben unverändert.

Ein Eintrag kann im Bestand ausdrücklich gelöscht werden. Belegungen werden dabei
freigegeben, Reservierungen storniert; der Lagerplatz wird frei. Kunden,
Fahrzeuge, Reifendaten und die unveränderliche Historie bleiben erhalten. Die
Löschung wird mit vollständigem Snapshot, Zeitpunkt und optionalem Grund in
`admin_stock_deletions` protokolliert und ist nicht als normaler Auslagerungsvorgang
in der Historie zu sehen. Solange der Platz nicht erneut belegt ist und der
Reifensatz nicht anderweitig aktiv ist, lässt sich die Löschung über
`POST /api/admin/stock-deletions/{id}/restore` rückgängig machen. Dabei werden
Claim, Revision und Audit-Status wiederhergestellt; Historie und Stammdaten bleiben
unverändert.

Der Softwareupdater verwendet stabile GitHub-Releases. Das Repository lässt sich im
Adminbereich einstellen; Standard ist `karst3nl/reifenapp-2`. Erlaubt sind öffentliche
Repositories als `owner/repository` oder HTTPS-URL von `github.com`; das Release muss
ein `vMAJOR.MINOR.PATCH`-Tag und das Asset `reifenapp-linux-arm64` bereitstellen.
Der Adminbereich stößt nach einer ausdrücklichen Bestätigung den lokalen systemd-
Updater an. Dieser lädt nur das festgelegte ARM64-Asset, prüft den GitHub-SHA-256-
Digest, erstellt vor der Migration ein vollständiges Backup und startet den Dienst
nach erfolgreicher Versions- und Health-Prüfung neu. Werkstatt-Endpunkte sind davon
nicht betroffen; während des Updates ist der Dienst kurz nicht verfügbar.
Die Ein-Befehl-Installation richtet dafür einen separaten root-systemd-Dienst und
einen Path-Trigger ein. Die App selbst kann weder Binärdatei noch systemd-Unit ersetzen.

### Suche

Eine leere Suchanfrage liefert `items: []`; mehr als 200 Zeichen werden mit HTTP 400
abgewiesen. Antworten enthalten `items`, `has_more` und bei Folgeseiten `next_cursor`.
Der Cursor wird unverändert an die nächste Anfrage angehängt. Die Suche ignoriert
Groß-/Kleinschreibung einschließlich Umlauten
sowie Leerzeichen und Bindestriche. Sie findet auch `Radkappen`, `Radschrauben`
und `Felgenschloss`, deren Aufbewahrungsorte sowie CSV-Originalwerte.
Ergebnisse enthalten unter anderem `place`, `name`, `plate`, `car`, `date`,
`operation`, `status`, `active` und `pdf_url`. Bei positiver Claim-ID erhalten
nicht aus CSV stammende Neueinlagerungen und Radwechsel zusätzlich `label_url` für
das manuelle Etiketten-PDF. Reservierungen, Auslagerungen, Umlagerungen und
CSV-Einträge haben eine leere `label_url`. Abgeschlossene Vorgänge bleiben
auffindbar, auch wenn der Platz wieder frei ist.

Der erste Treffer ist der neueste, weil die Suche nach Datum und ID absteigend
sortiert. Die Startseite hebt ihn mit einer umrandeten Karte hervor; beim Nachladen
weiterer Seiten bleibt die Markierung erhalten. Teilen sich mehrere Treffer das
neueste Datum, erscheint zusätzlich das Badge **Neuester Treffer**. Umrandung und
Hintergrund sowie Schrift und Hintergrund der Lagerplatz-Kennzeichnung lassen sich
im Adminbereich unter **Overlay** ändern; die Werte werden beim Laden der Startseite
über `/api/appearance` abgerufen.

`details` enthält die damaligen Angaben zu Marke/Modell, Reifen-/Felgenart,
`without_rims`, Reifengrößen und Profiltiefen beider Achsen, Zubehör samt
Aufbewahrungsorten sowie `notes` und `release_notes`. Die Daten stammen aus dem
unveränderlichen Vorgangsschnappschuss, nicht aus einer späteren Belegung
desselben Platzes. Bei Reservierungen und Altbeständen werden nicht erfasste
Angaben nicht ergänzt. Ein separater **Monteur** wird bei neuen Vorgängen nicht
mehr erfasst; frühere Werte können in alten Historieneinträgen und PDFs weiterhin
enthalten sein.

Die Ergebniskarte zeigt die **Reifenart** bereits in der Kopfzeile, ohne dass die
Details aufgeklappt werden müssen. Bei felgenlosen Sätzen erscheint dort und in
den Details **Ohne Felgen**. Auf der Startseite lassen sich die Ergebniskarten
per Pfeil oder mit der Tastatur aufklappen. Hinweise erscheinen bereits in der
geschlossenen Karte gelb/orange mit Warnsymbol und zählen als Reifenwarnung.
Hinweise zur Auslagerung werden getrennt angezeigt. Für die Profiltiefe gelten die
festgelegten App-Warnschwellen: **Sommer ≤ 3 mm**, **Winter/Ganzjahr ≤ 4 mm**,
jeweils getrennt für VA und HA. Die Karte nennt Messwert und Warnschwelle.
Fehlende Messwerte oder unbekannte Reifenarten lösen keine erfundene
Verschleißbewertung aus. Historische Warnungen beziehen sich auf den Messwert
des jeweiligen Vorgangs; sie sind keine neue Messung.


### Schreiben und Platzprüfung

JSON-Anfragen verwenden `area` und `number` für den Platz, `name` und `plate`
für die Zuordnung. Einlagerung und Radwechsel benötigen außerdem Marke, Modell,
Reifen-/Felgenart sowie vollständige Reifendaten und Profiltiefen beider Achsen.
Profiltiefen sind von 0 bis 10 mm in Schritten von 0,5 mm zulässig.
Zubehör ist optional; als vorhanden markiertes Zubehör benötigt einen Lagerort.
`without_rims: true` kennzeichnet einen Satz aus vier losen Reifen: Die
Felgenart entfällt, und Radkappen, Radschrauben sowie Felgenschloss werden
serverseitig als nicht vorhanden gespeichert. Dasselbe Feld unterstützt auch die
Bestandskorrektur im Adminbereich. Optionales `notes` wird bei Neueinlagerung und
Radwechsel in den Vorgangsdetails gespeichert, bei Reservierungen am Anspruch und
bei Auslagerungen am Auslagerungsvorgang; maximal 2000 Zeichen, nie Pflicht.
Reservierungen benötigen nur Lagerplatz, Kunde und Kennzeichen. Eine Fahrzeugauswahl
ist dafür nicht erforderlich; Hersteller und Modell können leer bleiben.
Alle schreibenden Vorgänge benötigen außerdem `employee_id` eines aktiven
Mitarbeiters. Fehlt oder deaktiviert die Angabe, antwortet der Server mit
HTTP 422 und dem Feld `employee_id`.

`/api/storage/check` unterscheidet über `purpose` zwischen `storage` und
`reservation` und meldet freie, belegte oder reservierte Plätze. Eine Vorprüfung
ersetzt nicht die transaktionale Kontrolle beim Speichern. Im Radwechselformular
entfällt die laufende Vorabprüfung einschließlich „Erneut prüfen“. Die bestehenden
serverseitigen Regeln gegen doppelte Belegung und fremde Reservierungen gelten
beim Speichern weiterhin. Bei einem Radwechsel auf einem belegten Platz müssen
Kundenname und Kennzeichen zur bisherigen Belegung passen. Dann werden alter Satz
und neuer Satz atomar getauscht: Die bisherige Belegung wird intern abgelöst,
die neue Belegung und genau ein Radwechsel-Schnappschuss werden zusammen gespeichert.
Es entsteht weder ein Eintrag in `storage_releases` noch ein Auslagerungsvorgang
oder Auslagerungsbeleg. Eine Auslagerung erfolgt nur über das dafür vorgesehene
Formular. Frühere Historienschnappschüsse bleiben unverändert. Das Formular erfasst
die Daten des **neu eingelagerten** Radsatzes. Derselbe bereits eingelagerte
Reifentyp wird als Konflikt zurückgewiesen, auch bei doppeltem Absenden. Bereits
bekannte Sommer-/Wintersätze desselben Fahrzeugs und Platzes werden bei ihrer
Rückkehr wiederverwendet. Bei einem Fehler bleibt die alte Belegung unverändert.
Bei einer Auslagerung müssen `claim_id` der zuvor ermittelten Belegung und
`confirmed: true` mitgesendet werden. So wird keine inzwischen geänderte Belegung
versehentlich freigegeben. Reservierungen werden darüber nicht storniert.

## PDF-Belege und Firmenkopf

Erfolgreiche Vorgänge liefern `pdf_url`. Die Oberfläche öffnet den Beleg in einem
neuen Tab; blockiert der Browser Popups, steht ein Ersatzlink bereit. Ausdruck
über die PDF-Ansicht beziehungsweise Strg+P. Nachdruck ist über Suchtreffer
möglich. Optional kann der Server denselben A4-Beleg automatisch über eine eigene
CUPS-Warteschlange drucken; die Einstellungen gelten je Vorgangsart und sind
standardmäßig aus. Fehlgeschlagene oder unklare Druckaufträge erscheinen auf der
Startseite und lassen sich in der Admin-Auftragsliste als PDF öffnen. Details:
[Belegdrucker](belegdrucker.md).

PDF-Vorgänge heißen `storage`, `wheel_change`, `reservation` und `release`.
Umlagerungen (`relocation`) erscheinen nur in der Historie und erzeugen keinen
PDF-Beleg. PDFs entstehen lokal im Speicher aus dem gespeicherten
Historienschnappschuss,
werden mit eingebetteten Schriften auf einer A4-Seite ausgegeben und nicht als
zusätzliche Kundendateien im Repository gespeichert. Abrufe verwenden
`Content-Disposition: inline` und `Cache-Control: private, no-store`.
Die aktive Gestaltungsvorlage gilt auch für Nachdrucke; die Vorgangsdaten bleiben
unverändert. Optionale Hinweise erscheinen im Standardlayout als **Hinweise**;
bei einer Auslagerung wird zusätzlich **Hinweise zur Auslagerung** ausgegeben.
Bei überlaufenden eigenen Layouts dient das Standardlayout als Rückfall.

Der Firmenkopf des Standardlayouts kann über die ignorierte Datei
`local/receipt-header.json` konfiguriert werden. Beispiel ausschließlich mit
fiktiven Angaben:

```json
{
  "company": "Werkstatt Muster GmbH (fiktiv)",
  "street": "Musterstraße 1",
  "city": "00000 Musterstadt",
  "phone": "0000/12345"
}
```

Danach Server neu starten. Ohne Datei wird der neutrale Kopf „Reifenapp 2.0“
verwendet. Maximal 100 Zeichen je Zeile; ein abweichender Pfad ist mit
`-receipt-config /pfad/zur/datei.json` möglich. Fehlerhafte Dateien werden gemeldet,
nicht überschrieben. Details zu eigenen Layouts und Passwörtern stehen in der
[Designer-Anleitung](pdf-designer.md).

## Manuelle Etiketten-PDFs

Erfolgreiche Antworten von `POST /api/storage` und `POST /api/wheel-changes`
enthalten neben `pdf_url` und dem bisherigen optionalen `label_job` auch
`label_url`. Der Erfolgsbereich zeigt dafür einen sichtbaren manuellen Link; nur
der bisherige Beleg-Tab kann automatisch geöffnet werden.

`GET /api/labels/{claim}/{operation}.pdf` ist wie die übrigen Werkstatt-PDFs ohne
Admin-Sitzung und CSRF öffentlich. Zulässig sind ausschließlich `storage` und
`wheel_change` mit positiver Claim-ID. Ungültige Pfade liefern HTTP 400, ein
fehlender Historienvorgang HTTP 404. Die Antwort ist eine einseitige 78 ×
51-mm-PDF mit `Content-Type: application/pdf`, `Content-Disposition: inline`,
`Cache-Control: private, no-store` und `X-Content-Type-Options: nosniff`.

Die Daten kommen aus dem historischen `Receipt`-Schnappschuss, das Layout aus den
aktuell gespeicherten `LabelSettings`. Der Abruf ist von `Enabled` und den
Automatik-Schaltern unabhängig, verwendet keine CUPS-Warteschlange und erstellt
oder verändert keinen Etikettenauftrag. Dadurch bleibt die vorhandene automatische
Auftragserstellung unverändert. Such- und Historienkarten zeigen den Link nur für
geeignete nicht-CSV-Neueinlagerungen und -Radwechsel. Weitere Einzelheiten:
[Etikettendrucker](etikettendrucker.md).

## LAN und Raspberry Pi

`-addr 0.0.0.0:8080` erlaubt das Lauschen auf allen Netzwerkschnittstellen.
Vor LAN-Betrieb Netz, Firewall und Zugriffsberechtigungen festlegen: Der Admin-Login
schützt nicht die übrigen Werkstatt-Endpunkte, und der Server stellt selbst kein
TLS bereit. Für den lokalen Standardstart ist diese Option nicht erforderlich.

Für einen lokalen Build auf dem Raspberry Pi werden Go und eine C-Toolchain
benötigt. Cross-Compiling mit CGO erfordert eine passende Cross-Toolchain; die
Release-Pipeline baut `reifenapp-linux-arm64` und `reifenapp-linux-amd64`.
Installation und Dauerbetrieb: [Raspberry Pi mit SSD und systemd](raspberry-pi.md).
Technischer Aufbau: [Technik](technik.md).

## Warnungsanzeige auf der Startseite

Oben rechts öffnet **Reifenwarnungen** eine Übersicht unabhängig von der Suche.
Der Zähler zählt aktuell eingelagerte Radsätze mit mindestens einer betroffenen
Achse oder einem erfassten Hinweis, nicht die Anzahl der Achsen. Zwei kritische
Achsen desselben Radsatzes zählen deshalb als ein Radsatz. Die Übersicht nennt
zusätzlich die Achsenzahl; Hinweise erhöhen diese Achsenzahl nicht.

**Aktuell eingelagert** zeigt aktive Einlagerungen und Radwechsel. Nach einer
Auslagerung entfällt der Vorgang im aktuellen Zähler. Die Warnungsanzeige wird
ausschließlich aus dem **aktuell bearbeitbaren Bestand** berechnet, nicht aus den
unveränderten Vorgangsschnappschüssen der Historie. Werden Profiltiefe oder
Hinweis unter **Bestand bearbeiten** korrigiert, verschwindet die Warnung sofort,
sofern keine kritischen Werte mehr vorliegen. Historische Vorgänge behalten ihre
damaligen Messwerte in der Historie, zählen aber nicht als aktuelle Warnung. Die
frühere Umschaltung **Alle Vorgänge inkl. Historie** entfällt in der
Warnungsübersicht; die Historie bietet dafür ihren eigenen Warnungsfilter.

Die Warnschwellen bleiben Sommer ≤ 3 mm und Winter/Ganzjahr ≤ 4 mm. Suchkarten und
Warnungsübersicht verwenden dieselbe Profilbewertung. Fehlende oder ungültige
Messwerte und unbekannte Reifenarten erzeugen keine Profilbewertung. Ein nichtleerer
Freitexthinweis im aktuellen Bestand zählt als eigene Reifenwarnung und wird in der
Übersicht mit aufgeführt.

Der Zähler lädt beim Seitenstart, nach erfolgreichen Formularvorgängen, bei
Rückkehr zum Browserfenster und auf sichtbaren Seiten alle fünf Minuten neu.
Öffnen und „Aktualisieren“ laden die Übersicht erneut. Bei Abruffehlern erscheint
`?` statt einer falschen Null; die Übersicht bietet eine Fehlermeldung und
erneutes Laden. Es werden keine neuen Warnungsdatensätze erzeugt und keine
Kundendaten verändert.

`GET /api/dashboard` bündelt Lagerplatzübersicht, Saisonstand, Warnungs- und
Bewegungszähler sowie `print_alerts` in einer Antwort. `print_alerts` enthält
fehlgeschlagene oder unklare Etiketten- und A4-Belegaufträge ohne vollständige
Belegdaten. Das Frontend nutzt diesen Endpunkt für die Startseite und fragt die
Einzelendpunkte nur noch für geöffnete Listen ab. Fällt ein Teilbereich aus,
bleiben die übrigen Werte erhalten und der Fehler steht unter `errors`; die
Antwort verwendet `Cache-Control: no-store`.

`GET /api/warnings` verwendet standardmäßig `scope=active` und liefert höchstens
25 Einträge pro Aufruf. Folgeseiten werden über `cursor` geladen; die Antwort enthält
`scope`, `count` und `axle_count` für die geladene Seite sowie `items`, `has_more`
und optional `next_cursor`. Jeder Eintrag enthält `tread_warnings` mit `axle`
(`VA`/`HA`), `depth` und `threshold`. Für den vollständigen Zähler der aktuell
eingelagerten Radsätze dient `GET /api/warnings?scope=active&summary=1`; dieser
liefert nur `count` und `axle_count`, keine Trefferliste. Ungültige Ansichten oder
Cursor liefern HTTP 400, Datenbankfehler HTTP 500. Antworten verwenden
`Cache-Control: no-store`.

Die Lagerbewegungsübersicht liefert ebenfalls höchstens 25 Plätze pro Seite.
`GET /api/inactivity?summary=1` gibt nur die Gesamtzähler `months`, `count` und
`unknown` zurück. Die Trefferliste wird mit `cursor` nachgeladen; der Zählerendpunkt
speichert keine Trefferobjekte im Speicher.
Für dieses Feature ist keine weitere Datenbankmigration nötig.
