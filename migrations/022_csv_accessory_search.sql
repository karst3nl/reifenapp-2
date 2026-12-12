-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 karst3nl and contributors

-- Make native accessories and the original CSV accessory columns searchable.
-- Native values are indexed as "<Bezeichnung> <Ort>" only when an accessory is
-- present or a location is stored. CSV originals keep their column name so the
-- search finds both "Radkappen" and values such as "noch kein Wechsel".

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
      FROM json_each(new.payload,'$.import.fields')),'') ||
    substr(
     CASE WHEN COALESCE(json_extract(new.payload,'$.accessories.hubcaps.present'),0)=1
        OR trim(COALESCE(json_extract(new.payload,'$.accessories.hubcaps.location'),'')) <> ''
      THEN '|Radkappen ' || COALESCE(json_extract(new.payload,'$.accessories.hubcaps.location'),'')
      ELSE '' END ||
     CASE WHEN COALESCE(json_extract(new.payload,'$.accessories.bolts.present'),0)=1
        OR trim(COALESCE(json_extract(new.payload,'$.accessories.bolts.location'),'')) <> ''
      THEN '|Radschrauben ' || COALESCE(json_extract(new.payload,'$.accessories.bolts.location'),'')
      ELSE '' END ||
     CASE WHEN COALESCE(json_extract(new.payload,'$.accessories.lock.present'),0)=1
        OR trim(COALESCE(json_extract(new.payload,'$.accessories.lock.location'),'')) <> ''
      THEN '|Felgenschloss ' || COALESCE(json_extract(new.payload,'$.accessories.lock.location'),'')
      ELSE '' END ||
     COALESCE((SELECT CASE WHEN trim(COALESCE(json_extract(value,'$.value'),'')) <> ''
        THEN '|RADSCHRAUBEN ' || json_extract(value,'$.value') ELSE '' END
      FROM json_each(new.payload,'$.import.fields')
      WHERE replace(replace(replace(upper(trim(COALESCE(json_extract(value,'$.column'),''))),' ',''),'_',''),'-','')='RADSCHRAUBEN'
      LIMIT 1),'') ||
     COALESCE((SELECT CASE WHEN trim(COALESCE(json_extract(value,'$.value'),'')) <> ''
        THEN '|FELGENSCHLOSS ' || json_extract(value,'$.value') ELSE '' END
      FROM json_each(new.payload,'$.import.fields')
      WHERE replace(replace(replace(upper(trim(COALESCE(json_extract(value,'$.column'),''))),' ',''),'_',''),'-','')='FELGENSCHLOSS'
      LIMIT 1),'') ||
     COALESCE((SELECT CASE WHEN trim(COALESCE(json_extract(value,'$.value'),'')) <> ''
        THEN '|RADKAPPEN ' || json_extract(value,'$.value') ELSE '' END
      FROM json_each(new.payload,'$.import.fields')
      WHERE replace(replace(replace(upper(trim(COALESCE(json_extract(value,'$.column'),''))),' ',''),'_',''),'-','')='RADKAPPEN'
      LIMIT 1),''),
    2)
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

-- Append the accessory text to already indexed events. Only search_text grows;
-- timestamps and warning counters stay untouched.
WITH accessories AS (
 SELECT id,
  substr(
   CASE WHEN COALESCE(json_extract(payload,'$.accessories.hubcaps.present'),0)=1
      OR trim(COALESCE(json_extract(payload,'$.accessories.hubcaps.location'),'')) <> ''
    THEN '|Radkappen ' || COALESCE(json_extract(payload,'$.accessories.hubcaps.location'),'')
    ELSE '' END ||
   CASE WHEN COALESCE(json_extract(payload,'$.accessories.bolts.present'),0)=1
      OR trim(COALESCE(json_extract(payload,'$.accessories.bolts.location'),'')) <> ''
    THEN '|Radschrauben ' || COALESCE(json_extract(payload,'$.accessories.bolts.location'),'')
    ELSE '' END ||
   CASE WHEN COALESCE(json_extract(payload,'$.accessories.lock.present'),0)=1
      OR trim(COALESCE(json_extract(payload,'$.accessories.lock.location'),'')) <> ''
    THEN '|Felgenschloss ' || COALESCE(json_extract(payload,'$.accessories.lock.location'),'')
    ELSE '' END ||
   COALESCE((SELECT CASE WHEN trim(COALESCE(json_extract(value,'$.value'),'')) <> ''
      THEN '|RADSCHRAUBEN ' || json_extract(value,'$.value') ELSE '' END
    FROM json_each(payload,'$.import.fields')
    WHERE replace(replace(replace(upper(trim(COALESCE(json_extract(value,'$.column'),''))),' ',''),'_',''),'-','')='RADSCHRAUBEN'
    LIMIT 1),'') ||
   COALESCE((SELECT CASE WHEN trim(COALESCE(json_extract(value,'$.value'),'')) <> ''
      THEN '|FELGENSCHLOSS ' || json_extract(value,'$.value') ELSE '' END
    FROM json_each(payload,'$.import.fields')
    WHERE replace(replace(replace(upper(trim(COALESCE(json_extract(value,'$.column'),''))),' ',''),'_',''),'-','')='FELGENSCHLOSS'
    LIMIT 1),'') ||
   COALESCE((SELECT CASE WHEN trim(COALESCE(json_extract(value,'$.value'),'')) <> ''
      THEN '|RADKAPPEN ' || json_extract(value,'$.value') ELSE '' END
    FROM json_each(payload,'$.import.fields')
    WHERE replace(replace(replace(upper(trim(COALESCE(json_extract(value,'$.column'),''))),' ',''),'_',''),'-','')='RADKAPPEN'
    LIMIT 1),''),
  2) AS raw
 FROM history_events
)
UPDATE history_index
SET search_text = search_text || '|' || replace(replace(replace(
  replace(replace(replace(replace(replace(lower(accessories.raw),
  ' ',''),'-',''),char(9),''),char(10),''),char(13),''),
  'Ä','ä'),'Ö','ö'),'Ü','ü')
FROM accessories
WHERE accessories.id = history_index.event_id AND trim(accessories.raw) <> '';
