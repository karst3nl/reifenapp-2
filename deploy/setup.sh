#!/usr/bin/env bash
set -Eeuo pipefail
umask 077

usage() {
  cat <<'USAGE'
Einfache Einrichtung der Reifenapp als systemd-Dienst auf Raspberry Pi OS.

Verwendung:
  sudo ./deploy/setup.sh --binary ./reifenapp-linux-arm64 --data-device /dev/sda1
  sudo ./deploy/setup.sh --binary ./reifenapp-linux-arm64 --data-mount /mnt/reifenapp-ssd
  sudo ./deploy/setup.sh --binary ./reifenapp-linux-arm64 --data-dir /mnt/reifenapp-ssd/reifenapp

Optionen:
  --binary PATH        Pfad zur ARM64-Release-Datei reifenapp-linux-arm64
  --data-device DEV    Blockgerät der externen SSD, z. B. /dev/sda1.
                       Wird nach /mnt/reifenapp-ssd gemountet und in /etc/fstab eingetragen.
  --data-mount PATH    Bereits gemountetes SSD-Verzeichnis (Standard: /mnt/reifenapp-ssd)
  --data-dir PATH      Datenverzeichnis auf der SSD (Standard: <data-mount>/reifenapp)
  --backup-dir PATH    Backup-Verzeichnis auf der SSD (Standard: <data-mount>/reifenapp-backups)
  --addr ADDR          Listen-Adresse (Standard: 0.0.0.0:8080)
  --no-fstab           Bei --data-device keinen fstab-Eintrag schreiben
  -h, --help           Hilfe anzeigen

Das Skript installiert/aktualisiert die Binärdatei über den eingebauten Installer,
legt Daten- und Backup-Verzeichnisse auf der SSD an, bind-mountet sie auf die
Standardpfade (/var/lib/reifenapp, /var/backups/reifenapp) und aktiviert den
systemd-Dienst. So bleiben Datenbank, lokale Dateien, Update-Status und Backups
bei einem Defekt der SD-Karte auf der externen SSD.
USAGE
}

log() { printf '\n==> %s\n' "$*"; }
warn() { printf '\nWARNUNG: %s\n' "$*" >&2; }
die() { printf '\nFEHLER: %s\n' "$*" >&2; exit 1; }

require_cmd() {
  command -v "$1" >/dev/null 2>&1 || die "Benötigter Befehl fehlt: $1"
}

confirm() {
  local prompt=$1
  if [[ ${REIFENAPP_SETUP_YES:-} == 1 ]]; then
    return 0
  fi
  read -r -p "$prompt [j/N] " answer
  [[ $answer == "j" || $answer == "J" || $answer == "ja" || $answer == "Ja" ]]
}

BINARY=""
DATA_DEVICE=""
DATA_MOUNT="/mnt/reifenapp-ssd"
DATA_DIR=""
BACKUP_DIR=""
ADDR="0.0.0.0:8080"
WRITE_FSTAB=1

while [[ $# -gt 0 ]]; do
  case "$1" in
    --binary) BINARY=${2:-}; shift 2 ;;
    --data-device) DATA_DEVICE=${2:-}; shift 2 ;;
    --data-mount) DATA_MOUNT=${2:-}; shift 2 ;;
    --data-dir) DATA_DIR=${2:-}; shift 2 ;;
    --backup-dir) BACKUP_DIR=${2:-}; shift 2 ;;
    --addr) ADDR=${2:-}; shift 2 ;;
    --no-fstab) WRITE_FSTAB=0; shift ;;
    -h|--help) usage; exit 0 ;;
    *) die "Unbekannte Option: $1" ;;
  esac
done

[[ $EUID -eq 0 ]] || die "Bitte mit sudo ausführen."
[[ -n $BINARY ]] || die "--binary fehlt. Beispiel: --binary ./reifenapp-linux-arm64"
[[ -f $BINARY ]] || die "Binärdatei nicht gefunden: $BINARY"

DATA_MOUNT=$(realpath -m "$DATA_MOUNT")
if [[ -z $DATA_DIR ]]; then DATA_DIR="$DATA_MOUNT/reifenapp"; fi
if [[ -z $BACKUP_DIR ]]; then BACKUP_DIR="$DATA_MOUNT/reifenapp-backups"; fi
DATA_DIR=$(realpath -m "$DATA_DIR")
BACKUP_DIR=$(realpath -m "$BACKUP_DIR")

[[ $DATA_DIR == "$DATA_MOUNT"/* ]] || warn "DATA_DIR liegt nicht unter DATA_MOUNT; Bind-Mounts zeigen trotzdem auf DATA_DIR/BACKUP_DIR."
[[ $BACKUP_DIR == "$DATA_MOUNT"/* ]] || warn "BACKUP_DIR liegt nicht unter DATA_MOUNT; Bind-Mounts zeigen trotzdem auf DATA_DIR/BACKUP_DIR."

require_cmd systemctl
require_cmd findmnt
require_cmd blkid
require_cmd install
require_cmd awk
require_cmd sed

if [[ -n $DATA_DEVICE ]]; then
  [[ -b $DATA_DEVICE ]] || die "Blockgerät nicht gefunden: $DATA_DEVICE"
fi

log "Prüfe System"
uname -m | grep -qx 'aarch64' || warn "Dieses Skript ist für Raspberry Pi OS ARM64 gedacht (uname -m=$(uname -m))."

if [[ -n $DATA_DEVICE ]]; then
  log "Bereite SSD-Mount vor"
  mkdir -p "$DATA_MOUNT"
  UUID=$(blkid -s UUID -o value "$DATA_DEVICE")
  FSTYPE=$(blkid -s TYPE -o value "$DATA_DEVICE")
  [[ -n $UUID ]] || die "Keine UUID für $DATA_DEVICE gefunden. Dateisystem prüfen."
  [[ -n $FSTYPE ]] || die "Kein Dateisystemtyp für $DATA_DEVICE gefunden."
  case "$FSTYPE" in
    ext4|ext3|ext2) MOUNT_OPTS="defaults,nofail,x-systemd.device-timeout=10s" ;;
    vfat|exfat) MOUNT_OPTS="defaults,nofail,uid=0,gid=0,umask=077,x-systemd.device-timeout=10s" ;;
    *) MOUNT_OPTS="defaults,nofail,x-systemd.device-timeout=10s"; warn "Ungewöhnlicher Dateisystemtyp $FSTYPE; bitte Mount-Optionen prüfen." ;;
  esac

  if ! findmnt -rn "$DATA_MOUNT" >/dev/null; then
    mount -U "$UUID" "$DATA_MOUNT"
  fi
  findmnt -rn "$DATA_MOUNT" >/dev/null || die "SSD konnte nicht nach $DATA_MOUNT gemountet werden."

  if [[ $WRITE_FSTAB -eq 1 ]]; then
    FSTAB_LINE="UUID=$UUID $DATA_MOUNT $FSTYPE $MOUNT_OPTS 0 2"
    if grep -qF "UUID=$UUID" /etc/fstab; then
      log "fstab enthält bereits einen Eintrag für UUID=$UUID"
    else
      cp /etc/fstab "/etc/fstab.reifenapp.bak.$(date +%Y%m%d%H%M%S)"
      printf '%s\n' "$FSTAB_LINE" >> /etc/fstab
      log "fstab-Eintrag hinzugefügt"
    fi
  fi
fi

if ! findmnt -rn "$DATA_MOUNT" >/dev/null; then
  die "Daten-Mount $DATA_MOUNT ist nicht gemountet. SSD mounten oder --data-device verwenden."
fi

log "Lege Datenverzeichnisse auf der SSD an"
mkdir -p "$DATA_DIR/data" "$DATA_DIR/local" "$DATA_DIR/update" "$BACKUP_DIR"
chown root:root "$BACKUP_DIR"
chmod 0700 "$BACKUP_DIR"
# Service user may not exist yet; installer creates it. Permissions are finalized after install.

log "Installiere/prüfe Reifenapp"
chmod 0755 "$BINARY"
INSTALL_OUT=0
if "$BINARY" --install; then
  INSTALL_OUT=0
else
  rc=$?
  # Installer refuses when same version already installed or service active in some cases; handle carefully.
  if [[ $rc -ne 0 ]]; then
    warn "Installer meldete Fehlercode $rc. Prüfe, ob bereits eine passende Installation vorhanden ist."
    if [[ -x /opt/reifenapp/bin/reifenapp ]]; then
      log "Bestehende Installation gefunden: $(/opt/reifenapp/bin/reifenapp -version 2>/dev/null || echo unbekannt)"
    else
      exit $rc
    fi
  fi
fi

id -u reifenapp >/dev/null 2>&1 || die "Dienstbenutzer reifenapp fehlt nach Installation."
REIFENAPP_UID=$(id -u reifenapp)
REIFENAPP_GID=$(id -g reifenapp)

log "Setze Besitzrechte auf SSD-Daten"
chown -R "$REIFENAPP_UID:$REIFENAPP_GID" "$DATA_DIR"
chmod 0700 "$DATA_DIR" "$DATA_DIR/data" "$DATA_DIR/local"
chmod 0750 "$DATA_DIR/update"
chown root:root "$BACKUP_DIR"
chmod 0700 "$BACKUP_DIR"

log "Stoppe Dienst für sichere Umstellung"
systemctl stop reifenapp.service || true
systemctl stop reifenapp-update.path || true
systemctl stop reifenapp-update.service || true

migrate_dir() {
  local src=$1 dst=$2 owner=$3 mode=$4
  mkdir -p "$dst"
  if [[ -d $src ]] && [[ ! -L $src ]]; then
    if find "$src" -mindepth 1 -maxdepth 1 -print -quit | grep -q .; then
      if find "$dst" -mindepth 1 -maxdepth 1 -print -quit | grep -q .; then
        warn "$dst ist nicht leer; überspringe automatische Migration von $src. Bitte manuell prüfen."
      else
        log "Migriere Daten von $src nach $dst"
        cp -a "$src"/. "$dst"/
      fi
    fi
  fi
  chown -R "$owner" "$dst"
  chmod "$mode" "$dst"
}

migrate_dir /var/lib/reifenapp "$DATA_DIR" "$REIFENAPP_UID:$REIFENAPP_GID" 0700
chown -R "$REIFENAPP_UID:$REIFENAPP_GID" "$DATA_DIR"
chmod 0700 "$DATA_DIR" "$DATA_DIR/data" "$DATA_DIR/local"
chmod 0750 "$DATA_DIR/update"
migrate_dir /var/backups/reifenapp "$BACKUP_DIR" root:root 0700
chown root:root "$BACKUP_DIR"
chmod 0700 "$BACKUP_DIR"

log "Richte Bind-Mounts auf Standardpfade ein"
mkdir -p /var/lib/reifenapp /var/backups/reifenapp

add_fstab_bind() {
  local src=$1 dst=$2
  local line="$src $dst none bind,nofail,x-systemd.requires-mounts-for=$DATA_MOUNT 0 0"
  if grep -qE "[[:space:]]$dst[[:space:]]" /etc/fstab; then
    log "fstab enthält bereits einen Eintrag für $dst"
  else
    cp /etc/fstab "/etc/fstab.reifenapp.bak.$(date +%Y%m%d%H%M%S)"
    printf '%s\n' "$line" >> /etc/fstab
    log "fstab-Bind-Mount hinzugefügt: $dst"
  fi
}

add_fstab_bind "$DATA_DIR" /var/lib/reifenapp
add_fstab_bind "$BACKUP_DIR" /var/backups/reifenapp

if ! findmnt -rn /var/lib/reifenapp >/dev/null; then
  mount --bind "$DATA_DIR" /var/lib/reifenapp
fi
if ! findmnt -rn /var/backups/reifenapp >/dev/null; then
  mount --bind "$BACKUP_DIR" /var/backups/reifenapp
fi

log "Schreibe systemd-Override für SSD-Pfade"
mkdir -p /etc/systemd/system/reifenapp.service.d
cat > /etc/systemd/system/reifenapp.service.d/ssd.conf <<OVERRIDE
[Unit]
RequiresMountsFor=/var/lib/reifenapp /var/backups/reifenapp $DATA_MOUNT
After=local-fs.target

[Service]
ReadWritePaths=/var/lib/reifenapp /var/backups/reifenapp $DATA_DIR $BACKUP_DIR $DATA_MOUNT
OVERRIDE

mkdir -p /etc/systemd/system/reifenapp-update.service.d
cat > /etc/systemd/system/reifenapp-update.service.d/ssd.conf <<OVERRIDE
[Unit]
RequiresMountsFor=/var/lib/reifenapp /var/backups/reifenapp $DATA_MOUNT
After=local-fs.target

[Service]
ReadWritePaths=/var/lib/reifenapp /opt/reifenapp/bin /var/backups/reifenapp $DATA_DIR $BACKUP_DIR $DATA_MOUNT
OVERRIDE

if [[ -n $ADDR ]]; then
  mkdir -p /etc/reifenapp
  if [[ -f /etc/reifenapp/reifenapp.env ]]; then
    if grep -q '^REIFENAPP_ADDR=' /etc/reifenapp/reifenapp.env; then
      sed -i "s|^REIFENAPP_ADDR=.*|REIFENAPP_ADDR=$ADDR|" /etc/reifenapp/reifenapp.env
    else
      printf '\nREIFENAPP_ADDR=%s\n' "$ADDR" >> /etc/reifenapp/reifenapp.env
    fi
  else
    printf 'REIFENAPP_ADDR=%s\n' "$ADDR" > /etc/reifenapp/reifenapp.env
  fi
fi

log "Aktiviere Dienste"
systemctl daemon-reload
systemctl enable reifenapp.service reifenapp-update.path
systemctl start reifenapp.service
systemctl start reifenapp-update.path

log "Prüfung"
systemctl --no-pager --full status reifenapp.service | sed -n '1,20p' || true
if command -v curl >/dev/null 2>&1; then
  for i in $(seq 1 20); do
    if curl -fsS "http://127.0.0.1:${ADDR##*:}/api/health" >/dev/null; then
      log "Healthcheck OK"
      break
    fi
    sleep 1
  done
fi

cat <<SUMMARY

Fertig. Wichtige Pfade:
  Datenbank:    /var/lib/reifenapp/data/reifenapp.sqlite
  Lokale Dateien: /var/lib/reifenapp/local/
  Backups:      /var/backups/reifenapp/
  SSD-Daten:    $DATA_DIR
  SSD-Backups:  $BACKUP_DIR

Die Standardpfade sind auf die SSD gebunden. Bei SD-Karten-Defekt bleiben die Daten
auf der SSD. Vor dem Werkstatteinsatz Neustart testen und prüfen:
  findmnt /var/lib/reifenapp /var/backups/reifenapp
  sudo systemctl status reifenapp.service
  curl -fsS http://127.0.0.1:${ADDR##*:}/api/health
SUMMARY
