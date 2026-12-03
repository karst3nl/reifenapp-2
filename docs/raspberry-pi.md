# Raspberry Pi: Werkstattbetrieb nur über SSH

Diese Anleitung installiert eine einzelne ARM64-Release-Datei als systemd-Dienst.
Der Pi startet die App automatisch und stellt sie im lokalen Werkstattnetz bereit.
Stabile GitHub-Updates werden im passwortgeschützten Adminbereich geprüft und nach
ausdrücklicher Bestätigung mit Backup installiert. Git und Go sind auf dem Pi nicht nötig.

Die Dateien sind für Raspberry Pi OS Lite mit systemd vorbereitet. Ein tatsächlicher
Pi-Neustart, die ARM64-Hardware und der USB-Drucker müssen vor Ort geprüft werden;
die Entwicklungsprüfungen ersetzen diesen Test nicht.

## 1. Pi und SSH vorbereiten

Ziel dieser Anleitung ist ein **Raspberry Pi 3 Model B oder B+ mit 1 GB RAM**,
Raspberry Pi OS Lite (64-bit) und zuverlässiger Stromversorgung. Ein USB-SSD-Laufwerk
oder eine hochwertige, ausdauernde Speicherkarte ist für Datenbank und Backups wichtig.
Desktopumgebung und Browser laufen auf den Werkstatt-PCs; der Pi betreibt nur den Server.
Pi 3 ist leistungsschwächer als Pi 4/5; Import, PDF-Designer und Backups können deshalb
langsamer sein. Die Installation begrenzt Go-Parallelität und hält Backup-Zwischendateien
auf dem Datenträger. Ein echter Hardware- und Dauertest bleibt erforderlich.
Auf einer neuen Speicherkarte Raspberry Pi Imager verwenden und dort vor dem ersten
Start konfigurieren:

- Eigenen SSH-Benutzer mit Passwort und/oder SSH-Schlüssel einrichten.
- SSH aktivieren, Hostname z. B. `reifenapp`.
- Bei WLAN die Werkstatt-Zugangsdaten konfigurieren; Ethernet ist für den Dauerbetrieb
  vorzuziehen. Ein vorhandenes eingerichtetes Betriebssystem nicht neu aufspielen.

Vom CachyOS-PC aus verbinden, dabei `werkstatt` durch deinen eingerichteten
SSH-Benutzernamen ersetzen:

```bash
ssh werkstatt@reifenapp.local
```

Falls `.local` nicht funktioniert, die IP-Adresse in der Geräteliste des Routers
nachsehen und `ssh werkstatt@192.168.1.50` verwenden. Alle weiteren Installations-
und Updatebefehle laufen in dieser SSH-Sitzung auf dem Pi. Die App selbst benötigt
keinen Desktop, Bildschirm oder dauerhaft geöffnetes Terminal.

```bash
uname -m
sudo apt update
sudo apt install -y curl ca-certificates avahi-daemon
sudo systemctl enable --now ssh avahi-daemon
```

Für die Release-Datei muss `uname -m` **aarch64** melden. Verwendet wird Raspberry
Pi OS Lite 64-bit auf Basis Bookworm oder neuer. Auf dem Pi müssen weder Go noch
Git, CGO oder ein C-Compiler installiert sein.

## 2. Feste Adresse im Werkstattnetz

Im Router für den verwendeten Netzwerkadapter eine **DHCP-Reservierung** einrichten.
So erhält der Pi nach jedem Neustart wieder dieselbe IP. Beispiele hier verwenden
`192.168.1.50`; deine tatsächliche Adresse kann anders sein.

```bash
hostname -I
ip -br link
```

Die MAC-Adresse des tatsächlich verwendeten Ethernet- oder WLAN-Adapters im Router
zuordnen. Der Hostname `reifenapp.local` ist zusätzlich bequem, funktioniert aber
nicht in jedem Netzwerksegment. Die reservierte IP ist der verlässliche Ersatz.
Beim Wechsel zwischen Ethernet und WLAN gelten unterschiedliche MAC-Adressen.
Nicht während der einzigen SSH-Verbindung unvorbereitet die Netzwerkkonfiguration
umschreiben. Eine Router-Reservierung benötigt keine solche Änderung am Pi.

Die App hört auf `0.0.0.0:8080`, also auf allen IPv4-Schnittstellen. Sie bleibt auch
bei späterem Netzwerkaufbau oder erneutem Verbinden erreichbar, sobald der Pi wieder
im Netz ist. Stromausfall, ausgefallenes Netzwerk oder ein voller Datenträger können
natürlich keine Software-Einstellung ausgleichen.

## 3. Einzeldatei installieren

Die GitHub-Stable-Releases enthalten die Datei `reifenapp-linux-arm64`. Sie ist für
Raspberry Pi OS Lite 64-bit (Bookworm oder neuer) gebaut und enthält Webdateien,
Migrationen, PDF-Schriften und die Installationsvorlagen. Go, Git, C-Compiler und ein
separates Frontend-Setup sind auf dem Pi nicht erforderlich.
Ein stabiler Release wird aus einem Commit von `main` mit einem Tag `vMAJOR.MINOR.PATCH`
gebaut und auf der GitHub-Seite **Releases** veröffentlicht.

```bash
curl --fail --location \
  https://github.com/karst3nl/reifenapp-2/releases/latest/download/reifenapp-linux-arm64 \
  --output "$HOME/reifenapp-linux-arm64"
chmod 0755 "$HOME/reifenapp-linux-arm64"
sudo "$HOME/reifenapp-linux-arm64" --install
```

Der Ein-Befehl-Installer prüft `linux/arm64`, legt den eingeschränkten Dienstbenutzer
`reifenapp`, Daten- und Backupverzeichnisse sowie systemd-Dienst und geschützten
Softwareupdate-Helfer an. Er initialisiert die Produktionsdatenbank und startet den
Dienst. Vorhandene Installationen unter `/opt/reifenapp/bin/reifenapp` werden nicht
überschrieben. Die Webdateien und SQL-Migrationen sind in der einen Binärdatei enthalten;
Betriebsdaten bleiben getrennt davon:

| Ort | Inhalt / Eigentümer |
| --- | --- |
| `/opt/reifenapp/bin/reifenapp` | Installierte Binärdatei, root-eigen |
| `/var/lib/reifenapp/data/reifenapp.sqlite` | Produktionsdatenbank, Dienstbenutzer `reifenapp` |
| `/var/lib/reifenapp/local/` | Optionaler Firmenkopf und lokale Dateien |
| `/var/lib/reifenapp/update/` | Update-Anforderung und Status |
| `/etc/reifenapp/reifenapp.env` | Lokale Listen-Adresse / Port |
| `/var/backups/reifenapp/` | Geschützte Update- und Datenbanksicherungen |

Der Dienst wird automatisch aktiviert. Status und Versionsprüfung:

```bash
sudo systemctl status reifenapp.service --no-pager
sudo systemctl status reifenapp-update.path --no-pager
curl --fail http://127.0.0.1:8080/api/health
/opt/reifenapp/bin/reifenapp -version
```

Erwartet: `active (running)` und Health-JSON mit `status: "ok"`. Vom Werkstatt-PC
öffnen: `http://reifenapp.local:8080` oder die reservierte IP. Bei einer neuen
Datenbank sofort Administration öffnen und das Startpasswort durch ein eigenes
Passwort ersetzen. Der Dienst läuft ohne Desktop oder dauerhaft offene SSH-Sitzung.

### Bestehende Quellcode-Installation auf die Einzeldatei umstellen

Eine vorhandene Installation wird nicht überschrieben. Vorher über den alten
Adminbereich ein Backup auf einen anderen Rechner laden und den Dienst stoppen.
Die bisherige Binärdatei aufbewahren; Datenbank, `local/` und Environment-Datei bleiben
am selben Ort:

```bash
sudo systemctl stop reifenapp.service
sudo install -d -m 0700 /var/backups/reifenapp
sudo mv /opt/reifenapp/bin/reifenapp /var/backups/reifenapp/reifenapp.before-single-file
sudo "$HOME/reifenapp-linux-arm64" --install
```

Der Installer übernimmt die vorhandenen Daten und führt Schemaänderungen transaktional
mit Backup aus. Scheitert die Datenbankmigration, bleibt das alte Schema erhalten und
die alte Binärdatei kann wiederhergestellt werden:

```bash
sudo mv /var/backups/reifenapp/reifenapp.before-single-file /opt/reifenapp/bin/reifenapp
sudo systemctl start reifenapp.service
```

Scheitert die Einrichtung erst nach erfolgreicher Migration, nicht die alte Binärdatei
allein starten: denselben Installer erneut ausführen oder den passenden Vor-Update-
Backupstand gemeinsam mit der alten Binärdatei wiederherstellen.

### Vorhandene Werkstattdaten vom PC übernehmen

Vor dem ersten produktiven Eintrag am Pi im bisherigen System über **Administration →
Backup** ein vollständiges Backup herunterladen. Danach den Pi-Dienst beenden und die
entpackte `datenbank.sqlite` per SSH übertragen:

```bash
sudo systemctl stop reifenapp.service
scp /pfad/zur/datenbank.sqlite werkstatt@reifenapp.local:~/reifenapp-uebernahme.sqlite
```

Die bereits initialisierte leere Datenbank als vollständigen Ordner aufbewahren. Nicht
Haupt-, WAL- und SHM-Dateien mischen:

```bash
sudo mv /var/lib/reifenapp/data /var/lib/reifenapp/data-vor-uebernahme
sudo install -d -m 0700 -o reifenapp -g reifenapp /var/lib/reifenapp/data
sudo install -m 0600 -o reifenapp -g reifenapp "$HOME/reifenapp-uebernahme.sqlite" /var/lib/reifenapp/data/reifenapp.sqlite
sudo -u reifenapp /opt/reifenapp/bin/reifenapp -migrate-only
sudo systemctl start reifenapp.service
```

Das Backup enthält Historie, Vorlagen, Logos, Admin-Passwort, CSV-Archiv und
Etikettenkonfiguration. Ein optionaler `receipt-header.json` wird nach
`/var/lib/reifenapp/local/receipt-header.json` kopiert und mit Eigentümer `reifenapp`
und Modus 0600 geschützt. Quelle und bisherige Daten unverändert aufbewahren. Vor dem
Anschließen des Druckers ausstehende Etikettenaufträge prüfen.

## 4. systemd-Betrieb und Neustart prüfen

Der Installer richtet automatischen Start, Neustart bei Fehlern und den Update-Helper
bereits ein. Für Logs und Status:

```bash
sudo systemctl status reifenapp.service --no-pager
sudo journalctl -u reifenapp.service -n 100 --no-pager
sudo journalctl -u reifenapp-update.service -n 100 --no-pager
systemctl is-enabled reifenapp.service reifenapp-update.path
systemctl is-active reifenapp.service
free -h
df -h
```

Der Dienst begrenzt Go-Parallelität auf zwei Prozesse und verwendet ein weiches
Go-Heap-Limit von `384MiB`; temporäre Backups liegen auf dem Datenträger. Das ist
kein hartes Speicherlimit. Vor dem Werkstatteinsatz Neustart, Suche, Historie,
Backup, CSV-Vorschau und Etikettendruck mit realistischem Datenbestand prüfen. Große
Backups benötigen zusätzlich freien Datenträgerplatz.

**Neustart prüfen**, wenn keine Buchungen oder Druckübergaben laufen:

```bash
sudo reboot
```

Nach dem Boot erneut verbinden und `systemctl is-active reifenapp.service` sowie
`curl --fail http://127.0.0.1:8080/api/health` prüfen. Die App startet unabhängig von
SSH und speichert lokale Daten getrennt von der heruntergeladenen Binärdatei.

## 5. Stabile GitHub-Updates im Adminbereich

1. Im Adminbereich **Softwareupdate** das öffentliche GitHub-Repository einstellen
   (Standard `karst3nl/reifenapp-2`) und **Version prüfen** wählen. Geprüft werden
   stabile `vMAJOR.MINOR.PATCH`-Releases; Beta-Commits werden nicht angeboten.
2. **Backup erstellen und Update installieren** bestätigen. Der Admin-Dienst legt eine
   Update-Anforderung an; ein separater root-systemd-Helfer lädt ausschließlich das
   offizielle `reifenapp-linux-arm64`-Release und prüft dessen SHA-256-Digest gegen
   GitHub-Metadaten.
3. Der Helfer stoppt den Dienst, erstellt unter `/var/backups/reifenapp/` ein
   vollständiges ZIP-Backup, führt nötige Migrationen mit der neuen Binärdatei aus,
   tauscht sie atomar aus und prüft nach dem Neustart `/api/health` samt Zielversion.
4. Bei einem Fehler vor der Migration wird die installierte Version wieder gestartet.
   Scheitert der Healthcheck nach der Migration, versucht der Helfer Binärdatei und
   Datenbank aus dem Vor-Update-Backup wiederherzustellen. Sicherungen werden nicht
   automatisch gelöscht.

Während Backup, Migration und Neustart ist die App kurz nicht erreichbar. Die
Administrationsseite wartet auf die neue Version und lädt danach neu; anschließend
erneut anmelden. Für Update-Prüfung und Download braucht der Pi ausgehendes HTTPS zu
`api.github.com` und `github.com`. Ein GitHub-Konto oder Token ist für das öffentliche
Repository nicht nötig. Für eine manuelle Prüfung der Update-Logs:

```bash
sudo journalctl -u reifenapp-update.service -n 150 --no-pager
sudo ls -lh /var/backups/reifenapp
```

Falls die Update-Anforderung nach einem abgebrochenen Helfer noch wartet, kann der
root-eigene Helfer erneut gestartet werden:

```bash
sudo systemctl reset-failed reifenapp-update.service
sudo systemctl start reifenapp-update.service
```

Update-Anforderung und Wartungsmarker nicht manuell löschen. Sobald der Helfer die
Wartungsphase beginnt, blockiert der Marker Schreibvorgänge, bis Update oder Rückfall
abgeschlossen ist.

Updates laufen nur nach ausdrücklicher Bestätigung, nicht automatisch beim Boot.
## 6. Betrieb, Logs und Portänderung

```bash
sudo systemctl status reifenapp.service --no-pager
sudo journalctl -u reifenapp.service -n 100 --no-pager
sudo journalctl -u reifenapp.service -f
sudo systemctl restart reifenapp.service
sudo systemctl stop reifenapp.service
sudo systemctl start reifenapp.service
/opt/reifenapp/bin/reifenapp -version
df -h
```

Zum Ändern der Adresse oder des Ports:

```bash
sudo nano /etc/reifenapp/reifenapp.env
sudo systemctl restart reifenapp.service
```

Beispiel: `REIFENAPP_ADDR=0.0.0.0:8090`. Der Softwareupdater übernimmt den
eingestellten Port automatisch für seinen Healthcheck.

Wenn eine Firewall aktiv ist, Port 8080 bzw. deinen gewählten Port nur für das
Werkstattnetz freigeben. SSH-Zugang nicht versehentlich sperren. Keine Router-
Portweiterleitung ins Internet einrichten. Der Adminbereich hat einen Login,
die normalen Werkstattfunktionen derzeit nicht; der Zugriff gehört ins vertraute
Werkstattnetz. CUPS muss nicht im LAN freigegeben werden.

Wenn der lokale `curl`-Aufruf funktioniert, die App am Werkstatt-PC aber nicht
erreichbar ist, zuerst die reservierte IP, dasselbe LAN, Firewall und eine mögliche
Gastnetz-/Client-Isolation am WLAN-Router prüfen. Ein `.local`-Namensproblem mit der
direkten IP ausschließen.

## 7. Etikettendruck auf dem Pi über SSH einrichten

```bash
sudo apt install -y cups cups-filters
sudo systemctl enable --now cups.service
lpstat -h localhost -v
```

Den zum Pi-OS passenden **ARM64-Treiber** des Argox verwenden, nicht den x86-Treiber.
Der Drucker muss per USB am **Pi** hängen. Danach die Schritte unter
[Etikettendrucker](etikettendrucker.md) für Warteschlange, 78 × 51 mm, Kalibrierung
und Testdruck ausführen. In jener Anleitung gelten die `pacman`-Befehle nur für
CachyOS; auf dem Pi werden die oben genannten `apt`-Pakete verwendet.

Eine grafische CUPS-Weboberfläche lässt sich bei Bedarf ohne Pi-Desktop per SSH-Tunnel
am Werkstatt-PC öffnen. Auf dem PC eine weitere SSH-Verbindung starten:

```bash
ssh -N -L 8631:localhost:631 werkstatt@reifenapp.local
```

Dann am PC `http://localhost:8631` öffnen. Das ist die lokale CUPS-Oberfläche des Pi.
Druckerinstallation bzw. Geräteverwaltung benötigt die passenden CUPS-Administratorrechte;
dafür den SSH-Benutzer nach CUPS-/Treiberanleitung berechtigen, nicht den App-Dienst.

Die Druckberechtigung des App-Benutzers prüfen:

```bash
sudo -u reifenapp -- lpstat -h localhost -p Argox_USB -l
```

Zum Testen den Testdruck im Adminbereich verwenden. Der systemd-Dienst darf `lp` und
`lpstat` ausführen und erreicht lokales CUPS. Die Automatik erst nach einem erfolgreichen
physischen Test aktivieren. Fehlende Drucker dürfen den App-Start nicht verhindern.

## 8. Fehler und kontrollierter Rückfall

Der Updater versucht bei einem fehlgeschlagenen Healthcheck automatisch, vorherige
Binärdatei und Datenbank gemeinsam wiederherzustellen. Logs und Update-Sicherungen
prüfen:

```bash
sudo journalctl -u reifenapp-update.service -n 200 --no-pager
sudo ls -lh /var/backups/reifenapp
```

Falls ein manueller Rückfall nötig ist, nur mit gestopptem Dienst und einer passenden
Vor-Update-Sicherung fortfahren. Ein Rückfall verwirft alle Buchungen seit diesem Backup;
den aktuellen Datenordner daher zuerst separat aufbewahren.

```bash
sudo systemctl stop reifenapp.service
sudo apt install -y unzip sqlite3
sudo ls -lh /var/backups/reifenapp
```

Den Zeitstempelordner anhand der Update-Logs auswählen und die alte Binärdatei sowie
die Datenbank daraus wiederherstellen:

```bash
# Den Zeitstempel durch den richtigen Ordner aus "ls" ersetzen.
UPDATE_BACKUP=/var/backups/reifenapp/update-20261202T120000.000000000Z
sudo mv /var/lib/reifenapp/data /var/lib/reifenapp/data-vor-rueckfall
sudo install -d -m 0700 -o reifenapp -g reifenapp /var/lib/reifenapp/data
sudo unzip -p "$UPDATE_BACKUP/reifenapp-backup.zip" '*/datenbank.sqlite' | sudo tee /var/lib/reifenapp/data/reifenapp.restore.sqlite >/dev/null
sudo chown reifenapp:reifenapp /var/lib/reifenapp/data/reifenapp.restore.sqlite
sudo chmod 0600 /var/lib/reifenapp/data/reifenapp.restore.sqlite
sudo sqlite3 -readonly /var/lib/reifenapp/data/reifenapp.restore.sqlite 'PRAGMA integrity_check;'
sudo mv /var/lib/reifenapp/data/reifenapp.restore.sqlite /var/lib/reifenapp/data/reifenapp.sqlite
sudo install -m 0755 "$UPDATE_BACKUP/reifenapp.previous" /opt/reifenapp/bin/reifenapp.restore
sudo mv -T /opt/reifenapp/bin/reifenapp.restore /opt/reifenapp/bin/reifenapp
sudo systemctl start reifenapp.service
sudo systemctl status reifenapp.service --no-pager
curl --fail http://127.0.0.1:8080/api/health
```

Nur fortfahren, wenn `integrity_check` `ok` meldet. Der vorherige Datenordner bleibt als
`data-vor-rueckfall` erhalten. Druckaufträge seit dem Backup sowie CUPS und vorhandene
Etiketten vor erneutem Drucken prüfen.

## Offizielle Referenzen

- [Raspberry Pi: Headless-Installation mit Imager](https://www.raspberrypi.com/documentation/computers/getting-started.html)
- [Raspberry Pi: SSH-Zugriff](https://www.raspberrypi.com/documentation/computers/remote-access.html)
- [systemd-Dienst und Neustartverhalten](https://www.freedesktop.org/software/systemd/man/latest/systemd.service.html)
- [GitHub Releases](https://docs.github.com/repositories/releasing-projects-on-github/about-releases)
