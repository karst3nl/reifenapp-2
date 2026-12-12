-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 karst3nl and contributors

-- Existing records were created through the Neueinlagerung workflow.
ALTER TABLE storage_details ADD COLUMN operation TEXT NOT NULL DEFAULT 'storage'
 CHECK (operation IN ('storage','wheel_change'));
