-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 karst3nl and contributors

-- Derived search text and tread-warning count for history events.
-- Keeping this beside the immutable history table lets history/search filter
-- in SQL instead of unmarshalling every JSON payload in Go.

CREATE TABLE history_index (
 event_id INTEGER PRIMARY KEY REFERENCES history_events(id) ON DELETE CASCADE,
 search_text TEXT NOT NULL,
 warning_count INTEGER NOT NULL DEFAULT 0 CHECK(warning_count BETWEEN 0 AND 2),
 occurred_ns INTEGER NOT NULL
);

CREATE INDEX history_index_time ON history_index(occurred_ns DESC,event_id DESC);
CREATE INDEX history_events_claim ON history_events(claim_id,id);
CREATE INDEX history_events_source_operation ON history_events(source,operation,occurred_at DESC,id DESC);
CREATE INDEX storage_claims_status_kind_place ON storage_claims(status,kind,place_id);

-- Normalised text: lowercase, remove spaces/hyphens/tabs/newlines, fold
-- uppercase umlauts that SQLite lower() leaves untouched. Fields are joined
-- with '|' so a query cannot match across two unrelated fields.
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

INSERT INTO history_index(event_id,search_text,warning_count,occurred_ns)
SELECT id,
 replace(replace(replace(
  replace(replace(replace(replace(replace(lower(
   COALESCE(name,'') || '|' ||
   COALESCE(plate,'') || '|' ||
   COALESCE(place,'') || '|' ||
   COALESCE(car,'') || '|' ||
   CASE operation
    WHEN 'storage' THEN 'Neueinlagerung'
    WHEN 'wheel_change' THEN 'Radwechsel'
    WHEN 'reservation' THEN 'Reservierung'
    WHEN 'release' THEN 'Auslagerung'
    WHEN 'relocation' THEN 'Umlagerung'
    WHEN 'imported' THEN 'Altvorgang'
    ELSE '' END || '|' ||
   COALESCE(json_extract(payload,'$.notes'),'') || '|' ||
   COALESCE(json_extract(payload,'$.mechanic'),'') || '|' ||
   COALESCE(json_extract(payload,'$.relocation.from_place'),'') || '|' ||
   COALESCE(json_extract(payload,'$.relocation.to_place'),'') || '|' ||
   COALESCE(json_extract(payload,'$.import.operation'),'') || '|' ||
   COALESCE((SELECT group_concat(COALESCE(json_extract(value,'$.value'),''),'|')
     FROM json_each(payload,'$.import.fields')),'')
  ), ' ',''), '-',''), char(9),''), char(10),''), char(13),''),
  'Ä','ä'), 'Ö','ö'), 'Ü','ü'),
 CASE WHEN json_extract(payload,'$.tire_type') IN ('Sommer','Winter','Ganzjahr') THEN
  (CASE WHEN
    trim(replace(COALESCE(json_extract(payload,'$.front_depth'),''),',','.')) <> ''
    AND trim(replace(COALESCE(json_extract(payload,'$.front_depth'),''),',','.')) NOT GLOB '*[^0-9.]*'
    AND CAST(replace(COALESCE(json_extract(payload,'$.front_depth'),''),',','.') AS REAL) >= 0
    AND CAST(replace(COALESCE(json_extract(payload,'$.front_depth'),''),',','.') AS REAL)
      <= (CASE json_extract(payload,'$.tire_type') WHEN 'Sommer' THEN 3 ELSE 4 END)
   THEN 1 ELSE 0 END)
  + (CASE WHEN
    trim(replace(COALESCE(json_extract(payload,'$.rear_depth'),''),',','.')) <> ''
    AND trim(replace(COALESCE(json_extract(payload,'$.rear_depth'),''),',','.')) NOT GLOB '*[^0-9.]*'
    AND CAST(replace(COALESCE(json_extract(payload,'$.rear_depth'),''),',','.') AS REAL) >= 0
    AND CAST(replace(COALESCE(json_extract(payload,'$.rear_depth'),''),',','.') AS REAL)
      <= (CASE json_extract(payload,'$.tire_type') WHEN 'Sommer' THEN 3 ELSE 4 END)
   THEN 1 ELSE 0 END)
  ELSE 0 END,
 COALESCE(CAST((julianday(occurred_at)-2440587.5)*86400000000000 AS INTEGER),-1)
FROM history_events;
