-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 karst3nl and contributors

-- Link the latest CSV operation to the imported live claim. Older CSV rows keep
-- claim_id NULL and remain archive-only. The original event and payload stay
-- immutable; only the newly imported current state receives a claim reference.

ALTER TABLE csv_import_batches ADD COLUMN stock_count INTEGER NOT NULL DEFAULT 0;
ALTER TABLE csv_import_batches ADD COLUMN reservation_count INTEGER NOT NULL DEFAULT 0;
ALTER TABLE csv_import_batches ADD COLUMN conflict_count INTEGER NOT NULL DEFAULT 0;

DROP VIEW claim_history_snapshot;
DROP TRIGGER history_events_index_insert;
DROP TRIGGER history_events_no_update;
DROP TRIGGER history_events_no_delete;
DROP INDEX history_events_date;
DROP INDEX history_events_chronological;
DROP INDEX history_events_claim;
DROP INDEX history_events_source_operation;

CREATE TABLE history_events_new (
 id INTEGER PRIMARY KEY,
 claim_id INTEGER REFERENCES storage_claims(id),
 operation TEXT NOT NULL CHECK(operation IN ('storage','wheel_change','reservation','release','imported','relocation')),
 occurred_at TEXT NOT NULL,
 place TEXT NOT NULL,
 name TEXT NOT NULL,
 plate TEXT NOT NULL,
 car TEXT NOT NULL,
 payload TEXT NOT NULL CHECK(json_valid(payload)),
 source TEXT NOT NULL CHECK(source IN ('recorded','legacy','csv')),
 import_key TEXT UNIQUE,
 CHECK((source='csv' AND import_key IS NOT NULL) OR
       (source!='csv' AND claim_id IS NOT NULL AND import_key IS NULL)),
 CHECK(operation!='imported' OR source='csv')
);
INSERT INTO history_events_new(id,claim_id,operation,occurred_at,place,name,plate,car,payload,source,import_key)
 SELECT id,claim_id,operation,occurred_at,place,name,plate,car,payload,source,import_key FROM history_events;
DROP TABLE history_events;
ALTER TABLE history_events_new RENAME TO history_events;

CREATE INDEX history_events_date ON history_events(occurred_at DESC,id DESC);
CREATE INDEX history_events_chronological
 ON history_events(COALESCE(julianday(occurred_at),-1) DESC,id DESC);
CREATE INDEX history_events_claim ON history_events(claim_id,id);
CREATE INDEX history_events_source_operation ON history_events(source,operation,occurred_at DESC,id DESC);

CREATE VIEW claim_history_snapshot AS
 SELECT s.id AS claim_id,s.place_id AS place,COALESCE(c.name,'') AS name,
 COALESCE(v.plate,'') AS plate,COALESCE(v.car,'') AS car,s.updated_at AS initial_date,
 CASE WHEN s.kind='reservation' THEN 'reservation' ELSE COALESCE(d.operation,'storage') END AS operation,
 json_object('customer_id',c.id,'vehicle_id',v.id,'tire_set_id',t.id,
 'brand',v.brand,'model',v.model,'tire_type',d.tire_type,'rim_type',d.rim_type,
 'front',json(COALESCE(d.front_size,'{}')),'rear',json(COALESCE(d.rear_size,'{}')),
 'front_depth',d.front_depth,'rear_depth',d.rear_depth,
 'accessories',json(COALESCE(d.accessories,'{}')),'mechanic',d.mechanic,'notes',d.notes) AS payload
 FROM storage_claims s LEFT JOIN tire_sets t ON t.id=s.tire_set_id
 LEFT JOIN vehicles v ON v.id=t.vehicle_id LEFT JOIN customers c ON c.id=v.customer_id
 LEFT JOIN storage_details d ON d.claim_id=s.id;

CREATE TRIGGER history_events_no_update BEFORE UPDATE ON history_events
 WHEN NEW.operation IS NOT OLD.operation OR NEW.occurred_at IS NOT OLD.occurred_at
  OR NEW.place IS NOT OLD.place OR NEW.name IS NOT OLD.name OR NEW.plate IS NOT OLD.plate
  OR NEW.car IS NOT OLD.car OR NEW.payload IS NOT OLD.payload OR NEW.source IS NOT OLD.source
  OR NEW.import_key IS NOT OLD.import_key
 BEGIN SELECT RAISE(ABORT,'history events are immutable'); END;
CREATE TRIGGER history_events_claim_immutable BEFORE UPDATE OF claim_id ON history_events
 WHEN OLD.claim_id IS NOT NULL OR NEW.claim_id IS NULL
 BEGIN SELECT RAISE(ABORT,'history claim link is immutable'); END;
CREATE TRIGGER history_events_no_delete BEFORE DELETE ON history_events
 BEGIN SELECT RAISE(ABORT,'history events are immutable'); END;

CREATE TRIGGER history_events_index_insert AFTER INSERT ON history_events
BEGIN
 INSERT INTO history_index(event_id,search_text,warning_count,occurred_ns)
 VALUES(new.id,
  replace(replace(replace(
   replace(replace(replace(replace(replace(lower(
    COALESCE(new.name,'') || '|' ||
    COALESCE(new.plate,'') || '|' ||
    COALESCE(new.place,'') || '|' ||
    COALESCE(new.car,'') || '|' ||
    CASE new.operation
     WHEN 'storage' THEN 'Neueinlagerung'
     WHEN 'wheel_change' THEN 'Radwechsel'
     WHEN 'reservation' THEN 'Reservierung'
     WHEN 'release' THEN 'Auslagerung'
     WHEN 'relocation' THEN 'Umlagerung'
     WHEN 'imported' THEN 'Altvorgang'
     ELSE '' END || '|' ||
    COALESCE(json_extract(new.payload,'$.notes'),'') || '|' ||
    COALESCE(json_extract(new.payload,'$.mechanic'),'') || '|' ||
    COALESCE(json_extract(new.payload,'$.relocation.from_place'),'') || '|' ||
    COALESCE(json_extract(new.payload,'$.relocation.to_place'),'') || '|' ||
    COALESCE(json_extract(new.payload,'$.import.operation'),'') || '|' ||
    COALESCE((SELECT group_concat(COALESCE(json_extract(value,'$.value'),''),'|')
      FROM json_each(new.payload,'$.import.fields')),'')
   ), ' ',''), '-',''), char(9),''), char(10),''), char(13),''),
   'Ä','ä'), 'Ö','ö'), 'Ü','ü'),
  CASE WHEN json_extract(new.payload,'$.tire_type') IN ('Sommer','Winter','Ganzjahr') THEN
   (CASE WHEN
     trim(replace(COALESCE(json_extract(new.payload,'$.front_depth'),''),',','.')) <> ''
     AND trim(replace(COALESCE(json_extract(new.payload,'$.front_depth'),''),',','.')) NOT GLOB '*[^0-9.]*'
     AND CAST(replace(COALESCE(json_extract(new.payload,'$.front_depth'),''),',','.') AS REAL) >= 0
     AND CAST(replace(COALESCE(json_extract(new.payload,'$.front_depth'),''),',','.') AS REAL)
       <= (CASE json_extract(new.payload,'$.tire_type') WHEN 'Sommer' THEN 3 ELSE 4 END)
    THEN 1 ELSE 0 END)
   + (CASE WHEN
     trim(replace(COALESCE(json_extract(new.payload,'$.rear_depth'),''),',','.')) <> ''
     AND trim(replace(COALESCE(json_extract(new.payload,'$.rear_depth'),''),',','.')) NOT GLOB '*[^0-9.]*'
     AND CAST(replace(COALESCE(json_extract(new.payload,'$.rear_depth'),''),',','.') AS REAL) >= 0
     AND CAST(replace(COALESCE(json_extract(new.payload,'$.rear_depth'),''),',','.') AS REAL)
       <= (CASE json_extract(new.payload,'$.tire_type') WHEN 'Sommer' THEN 3 ELSE 4 END)
    THEN 1 ELSE 0 END)
   ELSE 0 END,
  COALESCE(CAST((julianday(new.occurred_at)-2440587.5)*86400000000000 AS INTEGER),-1));
END;
