-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 karst3nl and contributors

-- Umlagerungen dürfen einen bereits belegten Ziellagerplatz vorübergehend
-- doppelt belegen. Der eindeutige Index pro aktivem Platz wird deshalb durch
-- einen normalen Suchindex ersetzt; aufgelöst wird die Doppelbelegung später
-- durch das Löschen eines der beiden Bestandseinträge in der Administration.
DROP INDEX IF EXISTS one_active_claim_per_place;
CREATE INDEX IF NOT EXISTS active_claims_by_place ON storage_claims(place_id) WHERE status='active';
-- Reservierungen bleiben weiterhin eindeutig. Nur Belegungen dürfen sich durch
-- eine bewusste Umlagerung vorübergehend einen Platz teilen.
CREATE UNIQUE INDEX IF NOT EXISTS one_active_reservation_per_place ON storage_claims(place_id) WHERE status='active' AND kind='reservation';

-- Die Umlagerung ist wieder ein eigener Vorgang für alle Werkstattseiten.
-- Bestehende Startseiten-Konfigurationen erhalten den Button einmalig; wird er
-- später ausgeblendet oder entfernt, bleibt diese Entscheidung erhalten.
UPDATE start_page_settings
SET layout = json_set(layout, '$.buttons', json_insert(
  COALESCE(json_extract(layout, '$.buttons'), json('[]')),
  '$[#]',
  json_object(
    'key', 'relocation',
    'label', 'Umlagerung',
    'icon', 'relocation',
    'kind', 'builtin',
    'action', 'relocation',
    'url', '',
    'visible', json('true')
  )
)),
revision = revision + 1,
updated_at = strftime('%Y-%m-%dT%H:%M:%fZ','now')
WHERE json_valid(layout)
  AND json_type(layout, '$.buttons') = 'array'
  AND NOT EXISTS (
    SELECT 1 FROM json_each(layout, '$.buttons')
    WHERE json_extract(value, '$.action') = 'relocation'
  );
