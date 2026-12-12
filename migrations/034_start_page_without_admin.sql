-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 karst3nl and contributors

-- Administration is reached through the start-page system status tile. Remove
-- the old built-in admin button from saved layouts and bump the revision so the
-- admin editor reloads the normalized configuration.
UPDATE start_page_settings
SET layout = json_object('buttons', json((
  SELECT COALESCE(json_group_array(value), '[]')
  FROM json_each(start_page_settings.layout, '$.buttons')
  WHERE NOT (
    COALESCE(json_extract(value, '$.kind'), '') = 'builtin'
    AND COALESCE(json_extract(value, '$.action'), '') = 'admin'
  )
))),
revision = revision + 1,
updated_at = strftime('%Y-%m-%dT%H:%M:%fZ','now')
WHERE EXISTS (
  SELECT 1 FROM json_each(start_page_settings.layout, '$.buttons')
  WHERE COALESCE(json_extract(value, '$.kind'), '') = 'builtin'
    AND COALESCE(json_extract(value, '$.action'), '') = 'admin'
);
