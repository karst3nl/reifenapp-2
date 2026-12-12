-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 karst3nl and contributors

CREATE TABLE employees (
 id INTEGER PRIMARY KEY,
 name TEXT NOT NULL,
 name_key TEXT NOT NULL UNIQUE,
 active INTEGER NOT NULL DEFAULT 1 CHECK(active IN (0,1)),
 revision INTEGER NOT NULL DEFAULT 1 CHECK(revision>0),
 created_at TEXT NOT NULL,
 updated_at TEXT NOT NULL
);

ALTER TABLE history_events ADD COLUMN employee_id INTEGER REFERENCES employees(id);
CREATE INDEX history_events_employee ON history_events(employee_id,id);
ALTER TABLE storage_details ADD COLUMN employee_id INTEGER REFERENCES employees(id);
ALTER TABLE admin_stock_corrections ADD COLUMN employee_id INTEGER REFERENCES employees(id);
CREATE INDEX admin_stock_corrections_employee ON admin_stock_corrections(employee_id,id);

DROP TRIGGER history_events_no_update;
CREATE TRIGGER history_events_no_update BEFORE UPDATE ON history_events
 WHEN NEW.operation IS NOT OLD.operation OR NEW.occurred_at IS NOT OLD.occurred_at
  OR NEW.place IS NOT OLD.place OR NEW.name IS NOT OLD.name OR NEW.plate IS NOT OLD.plate
  OR NEW.car IS NOT OLD.car OR NEW.payload IS NOT OLD.payload OR NEW.source IS NOT OLD.source
  OR NEW.import_key IS NOT OLD.import_key OR NEW.employee_id IS NOT OLD.employee_id
 BEGIN SELECT RAISE(ABORT,'history events are immutable'); END;
