-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 karst3nl and contributors

-- Treat every non-empty free-text note as a tire warning. The profile depth
-- warning count stays untouched (0..2) so axle_count keeps its meaning; the
-- separate flag lets filters count a set once even when both signals apply.

ALTER TABLE history_index ADD COLUMN note_warning INTEGER NOT NULL DEFAULT 0 CHECK(note_warning IN (0,1));

UPDATE history_index SET note_warning = CASE WHEN trim(COALESCE(
 json_extract((SELECT payload FROM history_events e WHERE e.id=history_index.event_id),'$.notes'),'')) <> ''
 THEN 1 ELSE 0 END;

DROP TRIGGER history_events_index_insert;
CREATE TRIGGER history_events_index_insert AFTER INSERT ON history_events
BEGIN
 INSERT INTO history_index(event_id,search_text,warning_count,occurred_ns,note_warning)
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
  COALESCE(CAST((julianday(new.occurred_at)-2440587.5)*86400000000000 AS INTEGER),-1),
  CASE WHEN trim(COALESCE(json_extract(new.payload,'$.notes'),'')) <> '' THEN 1 ELSE 0 END);
END;
