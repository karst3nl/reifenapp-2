-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 karst3nl and contributors

-- Optimistic concurrency for administrator edits plus an immutable audit log.
ALTER TABLE storage_claims ADD COLUMN revision INTEGER NOT NULL DEFAULT 1 CHECK(revision>0);

CREATE TABLE admin_stock_corrections (
 id INTEGER PRIMARY KEY,
 claim_id INTEGER NOT NULL REFERENCES storage_claims(id),
 admin_account_id INTEGER NOT NULL REFERENCES admin_account(id),
 corrected_at TEXT NOT NULL,
 summary TEXT NOT NULL,
 before_json TEXT NOT NULL CHECK(json_valid(before_json)),
 after_json TEXT NOT NULL CHECK(json_valid(after_json))
);
CREATE INDEX admin_stock_corrections_claim
 ON admin_stock_corrections(claim_id,corrected_at DESC,id DESC);
