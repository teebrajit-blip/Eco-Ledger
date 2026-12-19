-- Seed default factory, machines, products, emission factors, hourly grid profile, and demo user

INSERT INTO factories (id, name, region, timezone)
VALUES (1, 'EcoLedger Demo Plant', 'IN-SOUTH', 'UTC')
ON CONFLICT (id) DO NOTHING;

SELECT setval('factories_id_seq', GREATEST(1, (SELECT MAX(id) FROM factories)));

INSERT INTO machines (factory_id, code, name, rated_kw, has_energy_meter, has_water_meter)
VALUES
    (1, 'M1', 'Hydraulic Press M1', 30.0, true, false),
    (1, 'M2', 'Curing Oven M2', 45.0, true, false),
    (1, 'M3', 'Automated Packing M3', 12.0, false, false)
ON CONFLICT (factory_id, code) DO NOTHING;

INSERT INTO products (code, name, unit)
VALUES
    ('WIDGET-A', 'Precision Widget A', 'unit'),
    ('WIDGET-B', 'Thermal Widget B', 'unit'),
    ('GASKET-C', 'Composite Gasket C', 'unit'),
    ('HOUSING-D', 'Molded Housing D', 'unit')
ON CONFLICT (code) DO NOTHING;

INSERT INTO emission_factors (resource, scope, region, value, unit, source, version, valid_from, valid_to)
VALUES
    ('electricity', 2, 'IN-SOUTH', 0.70, 'kgCO2e/kWh', 'Illustrative Grid Factor (Replace with CEA/EPA official release)', 'v2026.1-illustrative', '2026-01-01', '2026-12-31'),
    ('gas', 1, 'IN-SOUTH', 2.00, 'kgCO2e/m3', 'Illustrative Natural Gas Factor (Replace with IPCC/DEFRA official release)', 'v2026.1-illustrative', '2026-01-01', '2026-12-31')
ON CONFLICT (resource, region, version, valid_from) DO NOTHING;

-- Illustrative 24-hour grid carbon intensity profile (averages ~1.0)
-- Night (00-05): 1.05, Morning ramp (06-09): 1.10, Midday solar dip (10-14): 0.80,
-- Afternoon (15-17): 0.85, Evening peak (18-21): 1.20, Late evening (22-23): 1.05
INSERT INTO grid_intensity_profile (hour_of_day, multiplier, note)
VALUES
    (0,  1.05, 'Illustrative profile: night baseload'),
    (1,  1.05, 'Illustrative profile: night baseload'),
    (2,  1.05, 'Illustrative profile: night baseload'),
    (3,  1.05, 'Illustrative profile: night baseload'),
    (4,  1.05, 'Illustrative profile: night baseload'),
    (5,  1.05, 'Illustrative profile: night baseload'),
    (6,  1.10, 'Illustrative profile: morning ramp'),
    (7,  1.10, 'Illustrative profile: morning ramp'),
    (8,  1.10, 'Illustrative profile: morning ramp'),
    (9,  1.10, 'Illustrative profile: morning ramp'),
    (10, 0.80, 'Illustrative profile: midday solar dip'),
    (11, 0.80, 'Illustrative profile: midday solar dip'),
    (12, 0.80, 'Illustrative profile: midday solar dip'),
    (13, 0.80, 'Illustrative profile: midday solar dip'),
    (14, 0.80, 'Illustrative profile: midday solar dip'),
    (15, 0.85, 'Illustrative profile: afternoon'),
    (16, 0.85, 'Illustrative profile: afternoon'),
    (17, 0.85, 'Illustrative profile: afternoon'),
    (18, 1.20, 'Illustrative profile: evening peak'),
    (19, 1.20, 'Illustrative profile: evening peak'),
    (20, 1.20, 'Illustrative profile: evening peak'),
    (21, 1.20, 'Illustrative profile: evening peak'),
    (22, 1.05, 'Illustrative profile: late evening'),
    (23, 1.05, 'Illustrative profile: late evening')
ON CONFLICT (hour_of_day) DO NOTHING;

-- Default user (demo@ecoledger.local) is seeded by the API on startup with a bcrypt password hash
-- so no plaintext credentials are ever written to the database.
