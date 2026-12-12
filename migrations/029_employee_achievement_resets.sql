-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 karst3nl and contributors

-- Baselines for per-employee achievement resets. The reset stores the current
-- all-time counts; achievement progress is calculated from current minus
-- baseline without touching statistics, history or the achievement definitions.
CREATE TABLE employee_achievement_resets (
  employee_id INTEGER PRIMARY KEY REFERENCES employees(id) ON DELETE CASCADE,
  storage INTEGER NOT NULL DEFAULT 0 CHECK(storage >= 0),
  wheel_change INTEGER NOT NULL DEFAULT 0 CHECK(wheel_change >= 0),
  reservation INTEGER NOT NULL DEFAULT 0 CHECK(reservation >= 0),
  release INTEGER NOT NULL DEFAULT 0 CHECK(release >= 0),
  relocation INTEGER NOT NULL DEFAULT 0 CHECK(relocation >= 0),
  reset_at TEXT NOT NULL
);
