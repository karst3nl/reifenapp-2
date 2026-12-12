-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 karst3nl and contributors

-- Restore marker for administrator stock deletions. NULL while the deletion is
-- still active; the original snapshot remains the source for restoring stock.
ALTER TABLE admin_stock_deletions ADD COLUMN restored_at TEXT;
ALTER TABLE admin_stock_deletions ADD COLUMN restored_by_admin_account_id INTEGER REFERENCES admin_account(id);
CREATE INDEX admin_stock_deletions_restored
 ON admin_stock_deletions(restored_at,id);

-- Optional display colour for employees, empty means no colour configured.
ALTER TABLE employees ADD COLUMN color TEXT NOT NULL DEFAULT '';
