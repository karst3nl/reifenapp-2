-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 karst3nl and contributors

-- Single-row overlay appearance settings shared by start page and admin UI.
CREATE TABLE overlay_settings (
  id INTEGER PRIMARY KEY CHECK(id=1),
  search_latest_border TEXT NOT NULL,
  search_latest_background TEXT NOT NULL,
  place_text TEXT NOT NULL,
  place_background TEXT NOT NULL,
  revision INTEGER NOT NULL DEFAULT 1 CHECK(revision>0),
  updated_at TEXT NOT NULL
);
INSERT INTO overlay_settings VALUES (
  1,'#a84308','#fff7ef','#a84308','#fff0e3',1,strftime('%Y-%m-%dT%H:%M:%fZ','now')
);
