CREATE TABLE software_update_settings (
 id INTEGER PRIMARY KEY CHECK(id=1),
 revision INTEGER NOT NULL DEFAULT 1,
 repository TEXT NOT NULL
);
INSERT INTO software_update_settings(id,revision,repository)
 VALUES(1,1,'karst3nl/reifenapp-2');
