-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 karst3nl and contributors

-- Optional notes for reservations and releases, plus rimless wheel sets.
-- Storage/wheel-change notes stay in storage_details.notes; reservations use
-- storage_claims.notes and releases use storage_releases.notes. The immutable
-- history snapshot copies the active values for each event.

ALTER TABLE storage_claims ADD COLUMN notes TEXT NOT NULL DEFAULT '';
ALTER TABLE storage_releases ADD COLUMN notes TEXT NOT NULL DEFAULT '';
ALTER TABLE storage_details ADD COLUMN without_rims INTEGER NOT NULL DEFAULT 0
 CHECK (without_rims IN (0,1));

DROP VIEW claim_history_snapshot;
CREATE VIEW claim_history_snapshot AS
 SELECT s.id AS claim_id,s.place_id AS place,COALESCE(c.name,'') AS name,
 COALESCE(v.plate,'') AS plate,COALESCE(v.car,'') AS car,s.updated_at AS initial_date,
 CASE WHEN s.kind='reservation' THEN 'reservation' ELSE COALESCE(d.operation,'storage') END AS operation,
 json_object('customer_id',c.id,'vehicle_id',v.id,'tire_set_id',t.id,
 'brand',v.brand,'model',v.model,'tire_type',d.tire_type,'rim_type',d.rim_type,
 'without_rims',COALESCE(d.without_rims,0),
 'front',json(COALESCE(d.front_size,'{}')),'rear',json(COALESCE(d.rear_size,'{}')),
 'front_depth',d.front_depth,'rear_depth',d.rear_depth,
 'accessories',json(COALESCE(d.accessories,'{}')),'mechanic',d.mechanic,
 'notes',CASE WHEN d.claim_id IS NULL THEN s.notes ELSE d.notes END,
 'release_notes',COALESCE(r.notes,'')) AS payload
 FROM storage_claims s LEFT JOIN tire_sets t ON t.id=s.tire_set_id
 LEFT JOIN vehicles v ON v.id=t.vehicle_id LEFT JOIN customers c ON c.id=v.customer_id
 LEFT JOIN storage_details d ON d.claim_id=s.id
 LEFT JOIN storage_releases r ON r.claim_id=s.id;
