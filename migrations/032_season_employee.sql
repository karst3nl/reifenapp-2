-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 karst3nl and contributors

-- Fixed season period configured by the administrator. custom=0 keeps the
-- historical automatic April/October fallback until the first save.
CREATE TABLE season_settings (
 id INTEGER PRIMARY KEY CHECK(id=1),
 custom INTEGER NOT NULL DEFAULT 0 CHECK(custom IN (0,1)),
 label TEXT NOT NULL DEFAULT '',
 kind TEXT NOT NULL DEFAULT '' CHECK(kind IN ('','summer','winter')),
 starts_on TEXT NOT NULL DEFAULT '',
 ends_on TEXT NOT NULL DEFAULT '',
 revision INTEGER NOT NULL DEFAULT 1 CHECK(revision>0),
 updated_at TEXT NOT NULL
);
INSERT INTO season_settings(id,custom,label,kind,starts_on,ends_on,revision,updated_at)
 VALUES(1,0,'','','','',1,strftime('%Y-%m-%dT%H:%M:%fZ','now'));

-- Soft-deleted employees disappear from selection and named statistics while
-- their immutable history remains visible for audits.
ALTER TABLE employees ADD COLUMN deleted_at TEXT NOT NULL DEFAULT '';

CREATE TABLE employee_season_adjustments (
 employee_id INTEGER NOT NULL REFERENCES employees(id),
 season_key TEXT NOT NULL,
 adjustment INTEGER NOT NULL,
 revision INTEGER NOT NULL DEFAULT 1 CHECK(revision>0),
 updated_at TEXT NOT NULL,
 PRIMARY KEY(employee_id,season_key)
);
