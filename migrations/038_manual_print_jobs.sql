-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 karst3nl and contributors

-- Keep automatic jobs idempotent while allowing explicit manual reprints of
-- the same historical event.
CREATE TABLE label_print_jobs_manual_migration (
	id INTEGER PRIMARY KEY,
	event_id INTEGER REFERENCES history_events(id),
	manual INTEGER NOT NULL DEFAULT 0 CHECK(manual IN (0,1)),
	receipt TEXT NOT NULL CHECK(json_valid(receipt)),
	config TEXT NOT NULL CHECK(json_valid(config)),
	status TEXT NOT NULL CHECK(status IN ('pending','processing','submitted','failed','uncertain','cancelled')),
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL,
	cups_id TEXT NOT NULL DEFAULT '',
	message TEXT NOT NULL DEFAULT '',
	attempts INTEGER NOT NULL DEFAULT 0
);
INSERT INTO label_print_jobs_manual_migration(id,event_id,manual,receipt,config,status,created_at,updated_at,cups_id,message,attempts)
	SELECT id,event_id,0,receipt,config,status,created_at,updated_at,cups_id,message,attempts FROM label_print_jobs;
DROP TABLE label_print_jobs;
ALTER TABLE label_print_jobs_manual_migration RENAME TO label_print_jobs;
CREATE UNIQUE INDEX label_jobs_auto_event ON label_print_jobs(event_id) WHERE event_id IS NOT NULL AND manual=0;
CREATE INDEX label_jobs_status ON label_print_jobs(status,id);

CREATE TABLE document_print_jobs_manual_migration (
	id INTEGER PRIMARY KEY,
	event_id INTEGER REFERENCES history_events(id),
	manual INTEGER NOT NULL DEFAULT 0 CHECK(manual IN (0,1)),
	receipt TEXT NOT NULL CHECK(json_valid(receipt)),
	config TEXT NOT NULL CHECK(json_valid(config)),
	status TEXT NOT NULL CHECK(status IN ('pending','processing','submitted','failed','uncertain','cancelled')),
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL,
	cups_id TEXT NOT NULL DEFAULT '',
	message TEXT NOT NULL DEFAULT '',
	attempts INTEGER NOT NULL DEFAULT 0
);
INSERT INTO document_print_jobs_manual_migration(id,event_id,manual,receipt,config,status,created_at,updated_at,cups_id,message,attempts)
	SELECT id,event_id,0,receipt,config,status,created_at,updated_at,cups_id,message,attempts FROM document_print_jobs;
DROP TABLE document_print_jobs;
ALTER TABLE document_print_jobs_manual_migration RENAME TO document_print_jobs;
CREATE UNIQUE INDEX document_jobs_auto_event ON document_print_jobs(event_id) WHERE event_id IS NOT NULL AND manual=0;
CREATE INDEX document_jobs_status ON document_print_jobs(status,id);
