-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 karst3nl and contributors

-- Migration 034 wrapped the rebuilt button array as a JSON string on SQLite
-- versions where json_object() does not preserve the JSON subtype of a
-- subquery. Normalize such layouts back into a real JSON array.
UPDATE start_page_settings
SET layout = json_set(layout, '$.buttons', json(json_extract(layout, '$.buttons'))),
    revision = revision + 1,
    updated_at = strftime('%Y-%m-%dT%H:%M:%fZ','now')
WHERE json_type(layout, '$.buttons') = 'text'
  AND json_valid(json_extract(layout, '$.buttons'));
