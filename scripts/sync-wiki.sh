#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 karst3nl and contributors
# Synchronisiert docs/ in das GitHub-Wiki. Details: docs/wiki-sync.md
set -euo pipefail
exec python3 "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/wiki_sync.py" "$@"
