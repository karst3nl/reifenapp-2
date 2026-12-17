-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 karst3nl and contributors

CREATE TABLE IF NOT EXISTS inventory_rounds (
 id INTEGER PRIMARY KEY,
 area TEXT NOT NULL DEFAULT '',
 status TEXT NOT NULL DEFAULT 'in_progress' CHECK(status IN ('in_progress','completed')),
 employee_id INTEGER NOT NULL REFERENCES employees(id),
 employee_name TEXT NOT NULL,
 created_at TEXT NOT NULL,
 completed_at TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS inventory_round_items (
 id INTEGER PRIMARY KEY,
 round_id INTEGER NOT NULL REFERENCES inventory_rounds(id) ON DELETE CASCADE,
 place_id TEXT NOT NULL REFERENCES storage_places(id),
 expected_kind TEXT NOT NULL CHECK(expected_kind IN ('occupied','reserved','free')),
 expected_json TEXT NOT NULL DEFAULT '[]' CHECK(json_valid(expected_json)),
 result TEXT NOT NULL DEFAULT '' CHECK(result IN ('','matches','missing','wrong_set','damaged','unexpected','reservation_issue','blocked','other')),
 notes TEXT NOT NULL DEFAULT '',
 checked_at TEXT NOT NULL DEFAULT '',
 conflict INTEGER NOT NULL DEFAULT 0 CHECK(conflict IN (0,1)),
 UNIQUE(round_id,place_id),
 CHECK((result='' AND checked_at='') OR (result<>'' AND checked_at<>''))
);

CREATE INDEX IF NOT EXISTS inventory_rounds_recent ON inventory_rounds(created_at DESC,id DESC);
CREATE INDEX IF NOT EXISTS inventory_round_items_round_place ON inventory_round_items(round_id,place_id);
