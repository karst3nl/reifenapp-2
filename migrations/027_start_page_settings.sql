-- Single-row layout for the configurable start page buttons. Button order is
-- the JSON array order; at least one visible button must remain.
CREATE TABLE start_page_settings (
  id INTEGER PRIMARY KEY CHECK(id=1),
  layout TEXT NOT NULL CHECK(json_valid(layout)),
  revision INTEGER NOT NULL DEFAULT 1 CHECK(revision>0),
  updated_at TEXT NOT NULL
);
INSERT INTO start_page_settings VALUES (
  1,
  '{"buttons":[{"key":"wheel_change","label":"Radwechsel","icon":"wheel","kind":"builtin","action":"wheel_change","url":"","visible":true},{"key":"interactive_wheel_change","label":"Interaktive Radwechsel","icon":"interactive","kind":"builtin","action":"interactive_wheel_change","url":"","visible":true},{"key":"storage","label":"Neueinlagerung","icon":"box","kind":"builtin","action":"storage","url":"","visible":true},{"key":"release","label":"Auslagerung","icon":"release","kind":"builtin","action":"release","url":"","visible":true},{"key":"reservation","label":"Reservierung","icon":"calendar","kind":"builtin","action":"reservation","url":"","visible":true},{"key":"history","label":"Historie","icon":"history","kind":"builtin","action":"history","url":"","visible":true},{"key":"admin","label":"Administration","icon":"admin","kind":"builtin","action":"admin","url":"","visible":true}]}',
  1,
  strftime('%Y-%m-%dT%H:%M:%fZ','now')
);
