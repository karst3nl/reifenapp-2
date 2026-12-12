#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 karst3nl and contributors
# Startet oder aktualisiert eine löschbare Reifenapp-Testumgebung.
set -euo pipefail

REPO="${REIFENAPP_REPO:-karst3nl/reifenapp-2}"
UPDATE=0
RESET=0
PASSTHROUGH=()

usage() {
  cat <<'EOF'
Reifenapp-Testumgebung

  ./test-reifenapp.sh                 Testordner anlegen und Server starten
  ./test-reifenapp.sh --update        neueste Release-Datei laden und starten
  ./test-reifenapp.sh --dir PFAD      anderen Testordner verwenden
  ./test-reifenapp.sh --reset         Testordner löschen (Server muss gestoppt sein)
  ./test-reifenapp.sh -- --addr ...   weitere Optionen an Reifenapp weiterreichen

Der Testordner enthält Programm und Daten und kann nach dem Test komplett
gelöscht werden. Standard ist ./reifenapp-test.
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --update)
      UPDATE=1
      shift
      ;;
    --dir)
      [[ $# -ge 2 ]] || { echo "--dir benötigt einen Pfad" >&2; exit 1; }
      TEST_DIR="$2"
      shift 2
      ;;
    --reset)
      RESET=1
      shift
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    --)
      shift
      PASSTHROUGH+=("$@")
      break
      ;;
    *)
      PASSTHROUGH+=("$1")
      shift
      ;;
  esac
done

# Standard: ./reifenapp-test. Wird das Skript bereits aus einem Testordner
# gestartet, wird dieser Ordner verwendet.
if [[ -d "$PWD/daten" && -f "$PWD/reifenapp" && "$(basename "$PWD")" == *reifenapp* ]]; then
  DEFAULT_DIR="$PWD"
else
  DEFAULT_DIR="$PWD/reifenapp-test"
fi
TEST_DIR="${TEST_DIR:-$DEFAULT_DIR}"
case "$TEST_DIR" in
  /*) ;;
  *) TEST_DIR="$PWD/$TEST_DIR" ;;
esac
TEST_DIR="$(realpath -m "$TEST_DIR")"

running() {
  pgrep -x reifenapp >/dev/null 2>&1
}

if [[ $RESET -eq 1 ]]; then
  case "$TEST_DIR" in
    /|"$HOME")
      echo "Unsicherer Testordner: $TEST_DIR" >&2
      exit 1
      ;;
  esac
  if [[ "$(basename "$TEST_DIR")" != *reifenapp* ]]; then
    echo "Zum Löschen muss der Ordnername 'reifenapp' enthalten: $TEST_DIR" >&2
    exit 1
  fi
  if running; then
    echo "Der Testserver läuft noch. Bitte zuerst mit Strg+C beenden." >&2
    exit 1
  fi
  rm -rf -- "$TEST_DIR"
  echo "Testordner gelöscht: $TEST_DIR"
  exit 0
fi

if running; then
  echo "Der Testserver läuft bereits. Bitte zuerst mit Strg+C beenden." >&2
  exit 1
fi

if ! command -v curl >/dev/null 2>&1; then
  echo "curl wird benötigt." >&2
  exit 1
fi

case "$(uname -m)" in
  x86_64|amd64) ASSET="reifenapp-linux-amd64" ;;
  aarch64|arm64) ASSET="reifenapp-linux-arm64" ;;
  *)
    echo "Nicht unterstützte Architektur: $(uname -m)" >&2
    exit 1
    ;;
esac

BIN="$TEST_DIR/reifenapp"
DATA="$TEST_DIR/daten"
DOWNLOAD="$TEST_DIR/reifenapp.download"
URL="https://github.com/$REPO/releases/latest/download/$ASSET"

mkdir -p "$TEST_DIR"

if [[ ! -x "$BIN" || $UPDATE -eq 1 ]]; then
  echo "Lade: $URL"
  rm -f "$DOWNLOAD"
  trap 'rm -f "$DOWNLOAD"' EXIT INT TERM
  curl --fail --location --progress-bar "$URL" --output "$DOWNLOAD"
  chmod +x "$DOWNLOAD"

  VERSION="$("$DOWNLOAD" -version)"
  echo "Version: $VERSION"

  mkdir -p "$DATA"
  "$DOWNLOAD" --data-dir "$DATA" -migrate-only

  if [[ -f "$BIN" ]]; then
    mv -f "$BIN" "$TEST_DIR/reifenapp.previous"
  fi
  mv "$DOWNLOAD" "$BIN"
  trap - EXIT INT TERM
fi

mkdir -p "$DATA"
echo "Starte Reifenapp ..."
exec "$BIN" --data-dir "$DATA" ${PASSTHROUGH[@]+"${PASSTHROUGH[@]}"}
