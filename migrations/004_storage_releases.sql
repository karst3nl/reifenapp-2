-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 karst3nl and contributors

CREATE TABLE storage_releases (
 id INTEGER PRIMARY KEY,
 claim_id INTEGER NOT NULL UNIQUE REFERENCES storage_claims(id),
 released_at TEXT NOT NULL
);
