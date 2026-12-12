-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 karst3nl and contributors

-- Editable achievement definitions. Progress is always computed live from the
-- real recorded operations; manual employee adjustments are ignored.
CREATE TABLE employee_achievements (
  id INTEGER PRIMARY KEY,
  name TEXT NOT NULL,
  name_key TEXT NOT NULL UNIQUE,
  description TEXT NOT NULL,
  icon TEXT NOT NULL,
  metric TEXT NOT NULL CHECK(metric IN ('total','storage','wheel_change','reservation','release','relocation')),
  threshold INTEGER NOT NULL CHECK(threshold BETWEEN 1 AND 1000000),
  sort_order INTEGER NOT NULL DEFAULT 0,
  active INTEGER NOT NULL DEFAULT 1 CHECK(active IN (0,1)),
  revision INTEGER NOT NULL DEFAULT 1 CHECK(revision>0),
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);
INSERT INTO employee_achievements(name,name_key,description,icon,metric,threshold,sort_order,active,revision,created_at,updated_at) VALUES
 ('Erster Vorgang','erster vorgang','Den ersten erfassten Vorgang abschließen.','star','total',1,10,1,1,strftime('%Y-%m-%dT%H:%M:%fZ','now'),strftime('%Y-%m-%dT%H:%M:%fZ','now')),
 ('Rädertauscher','rädertauscher','Zehn Radwechsel durchführen.','wheel','wheel_change',10,20,1,1,strftime('%Y-%m-%dT%H:%M:%fZ','now'),strftime('%Y-%m-%dT%H:%M:%fZ','now')),
 ('Saisonprofi','saisonprofi','Fünfzig Radwechsel durchführen.','trophy','wheel_change',50,30,1,1,strftime('%Y-%m-%dT%H:%M:%fZ','now'),strftime('%Y-%m-%dT%H:%M:%fZ','now')),
 ('Einlagerer','einlagerer','Fünfundzwanzig Neueinlagerungen durchführen.','box','storage',25,40,1,1,strftime('%Y-%m-%dT%H:%M:%fZ','now'),strftime('%Y-%m-%dT%H:%M:%fZ','now')),
 ('Reservierungsprofi','reservierungsprofi','Zehn Reservierungen anlegen.','calendar','reservation',10,50,1,1,strftime('%Y-%m-%dT%H:%M:%fZ','now'),strftime('%Y-%m-%dT%H:%M:%fZ','now')),
 ('Auslagerungsprofi','auslagerungsprofi','Fünfundzwanzig Auslagerungen durchführen.','release','release',25,60,1,1,strftime('%Y-%m-%dT%H:%M:%fZ','now'),strftime('%Y-%m-%dT%H:%M:%fZ','now')),
 ('Allrounder','allrounder','Einhundert Vorgänge insgesamt abschließen.','medal','total',100,70,1,1,strftime('%Y-%m-%dT%H:%M:%fZ','now'),strftime('%Y-%m-%dT%H:%M:%fZ','now')),
 ('Lagermeister','lagermeister','Fünfhundert Vorgänge insgesamt abschließen.','crown','total',500,80,1,1,strftime('%Y-%m-%dT%H:%M:%fZ','now'),strftime('%Y-%m-%dT%H:%M:%fZ','now'));
