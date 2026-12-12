-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 karst3nl and contributors

-- Audited cancellation of active reservations. History stays immutable; no new
-- history operation type is introduced and cancellations do not count as an
-- employee achievement operation.
CREATE TABLE reservation_cancellations (
  id INTEGER PRIMARY KEY,
  claim_id INTEGER NOT NULL UNIQUE REFERENCES storage_claims(id),
  employee_id INTEGER REFERENCES employees(id),
  cancelled_at TEXT NOT NULL,
  reason TEXT NOT NULL DEFAULT ''
);
CREATE INDEX reservation_cancellations_cancelled_at ON reservation_cancellations(cancelled_at DESC, id DESC);
