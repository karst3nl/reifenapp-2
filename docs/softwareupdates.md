# Softwareupdates

Aktueller Stand: **v0.12.0** mit **Schema 30**.

## Pi-Installation mit systemd-Updater

Der geführte Installer aus [Raspberry Pi mit SSD und systemd](raspberry-pi.md)
richtet neben dem App-Dienst den geschützten Updater ein:

- `reifenapp-update.path` beobachtet `update/request.json` und eine
  Wartungsmarkierung.
- `reifenapp-update.service` führt die Binärdatei mit `-apply-update` als
  root-Dienst aus.
- Die App selbst darf weder die Binärdatei noch die systemd-Unit ersetzen.

## Ablauf im Adminbereich

1. **Administration → Softwareupdate** öffnen.
2. Repository prüfen; Standard ist `karst3nl/reifenapp-2`.
3. **Version prüfen** und die Release-Hinweise lesen.
4. **Backup erstellen und Update installieren** nach ausdrücklicher Bestätigung.

Der Updater führt anschließend aus:

1. Anforderung und Status in `update/` schreiben.
2. Dienst für Sicherung und Migration anhalten.
3. Vollständiges Backup nach `/var/backups/reifenapp/update-<Zeitstempel>/`
   erstellen; dort liegen `reifenapp-backup.zip` und `reifenapp.previous`.
4. Nur das festgelegte Asset `reifenapp-linux-arm64` laden und den
   GitHub-SHA-256-Digest prüfen.
5. Neue Binärdatei aktivieren und die Datenbank mit der neuen Version migrieren.
6. Dienst starten, Version und Healthcheck über `/api/health` prüfen.

Bei einem Fehler vor oder während der Migration versucht der Updater, die
vorherige Binärdatei und die gesicherte Datenbank wiederherzustellen. Der
beobachtbare Status steht im Adminbereich und im Journal:

```bash
sudo journalctl -u reifenapp-update.service -n 150 --no-pager
sudo journalctl -u reifenapp.service -n 100 --no-pager
sudo ls -lh /var/backups/reifenapp
```

Während des Updates ist die App kurz nicht erreichbar. Werkstattvorgänge nicht
genau in diesem Zeitraum starten. Nach dem Update Startseite, Suche, Historie,
einen PDF-Beleg und – falls verwendet – den Etikettendruck prüfen. Diagnosewerte
stehen unter [Performance und Diagnose](performance.md).

## Direktstart ohne Updater

Beim Start mit eigenem Datenordner oder als einzelne Testdatei ist der
systemd-Updater nicht aktiv. Dann die Programmdatei manuell ersetzen:

1. **Administration → Backup** herunterladen und außerhalb des Geräts ablegen.
2. App kontrolliert beenden.
3. Neue passende Release-Datei herunterladen.
4. Alte Binärdatei ersetzen.
5. Bei einem Schema-Upgrade einmal mit `-migrate` starten, danach normal starten.

Beispiel für einen eigenen Datenordner:

```bash
./reifenapp --data-dir /pfad/zum/datenordner -migrate
./reifenapp --data-dir /pfad/zum/datenordner
```

Es gibt in diesem Betrieb keinen automatischen Rückfall. Für einen manuellen
Rückfall die vorherige Binärdatei und das passende Datenbankbackup gemeinsam
verwenden; Haupt-, WAL- und SHM-Dateien nicht aus verschiedenen Zeitpunkten
mischen. Details: [Direktstart ohne systemd](einfacher-start.md),
[Backups](backups.md) und [Betrieb und HTTP-API](betrieb-und-api.md).
