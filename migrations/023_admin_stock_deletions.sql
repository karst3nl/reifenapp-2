-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 karst3nl and contributors

-- Administrator deletions of active stock records with a complete snapshot.
-- Deleting frees the place by switching the claim status; history stays intact.
CREATE TABLE admin_stock_deletions (
 id INTEGER PRIMARY KEY,
 claim_id INTEGER NOT NULL REFERENCES storage_claims(id),
 admin_account_id INTEGER NOT NULL REFERENCES admin_account(id),
 deleted_at TEXT NOT NULL,
 reason TEXT NOT NULL DEFAULT '' CHECK(length(reason)<=500),
 snapshot_json TEXT NOT NULL CHECK(json_valid(snapshot_json))
);
CREATE INDEX admin_stock_deletions_deleted
 ON admin_stock_deletions(deleted_at DESC,id DESC);
