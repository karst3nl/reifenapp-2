-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 karst3nl and contributors

-- One persistent personal best per employee for the optional start-page game.
CREATE TABLE tire_run_scores (
 employee_id INTEGER PRIMARY KEY REFERENCES employees(id) ON DELETE CASCADE,
 score INTEGER NOT NULL CHECK(score BETWEEN 1 AND 1000000),
 achieved_at TEXT NOT NULL
);
CREATE INDEX tire_run_scores_ranking ON tire_run_scores(score DESC,employee_id);
