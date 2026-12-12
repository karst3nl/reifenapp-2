-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 karst3nl and contributors

-- Manual correction for the all-time operation total shown in the admin area.
-- The value range is validated in Go (SaveEmployee); individual operation
-- counts and the season statistics stay untouched.
ALTER TABLE employees ADD COLUMN adjustment INTEGER NOT NULL DEFAULT 0;
