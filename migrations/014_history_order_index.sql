CREATE INDEX history_events_chronological
 ON history_events(COALESCE(julianday(occurred_at),-1) DESC,id DESC);
