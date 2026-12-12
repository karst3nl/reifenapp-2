-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (C) 2026 karst3nl and contributors

CREATE TABLE vehicle_brands (
 id INTEGER PRIMARY KEY CHECK(id=1),
 revision INTEGER NOT NULL DEFAULT 1,
 brands TEXT NOT NULL CHECK(json_valid(brands))
);
INSERT INTO vehicle_brands(id,brands) VALUES(1,
 '["Audi","BMW","Citroën","Dacia","Fiat","Ford","Honda","Hyundai","Kia","Mazda","Mercedes-Benz","MINI","Mitsubishi","Nissan","Opel","Peugeot","Renault","Seat","Škoda","Tesla","Toyota","Volvo","VW","Sonstige"]');
