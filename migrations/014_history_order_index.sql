-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 karst3nl and contributors

CREATE INDEX history_events_chronological
 ON history_events(COALESCE(julianday(occurred_at),-1) DESC,id DESC);
