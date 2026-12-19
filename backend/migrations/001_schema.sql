CREATE TABLE IF NOT EXISTS factories (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    region TEXT,
    timezone TEXT DEFAULT 'UTC'
);

CREATE TABLE IF NOT EXISTS machines (
    id SERIAL PRIMARY KEY,
    factory_id INT REFERENCES factories(id),
    code TEXT NOT NULL,
    name TEXT,
    rated_kw NUMERIC NOT NULL,
    has_energy_meter BOOL DEFAULT false,
    has_water_meter BOOL DEFAULT false,
    UNIQUE (factory_id, code)
);

CREATE TABLE IF NOT EXISTS products (
    id SERIAL PRIMARY KEY,
    code TEXT UNIQUE NOT NULL,
    name TEXT,
    unit TEXT DEFAULT 'unit'
);

CREATE TABLE IF NOT EXISTS production_batches (
    id SERIAL PRIMARY KEY,
    factory_id INT REFERENCES factories(id),
    batch_code TEXT UNIQUE NOT NULL,
    product_id INT REFERENCES products(id),
    quantity NUMERIC NOT NULL,
    start_ts TIMESTAMPTZ NOT NULL,
    end_ts TIMESTAMPTZ NOT NULL,
    flexible BOOL DEFAULT false,
    window_start TIMESTAMPTZ,
    window_end TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS batch_machine_usage (
    id SERIAL PRIMARY KEY,
    batch_id INT REFERENCES production_batches(id) ON DELETE CASCADE,
    machine_id INT REFERENCES machines(id),
    start_ts TIMESTAMPTZ NOT NULL,
    end_ts TIMESTAMPTZ NOT NULL,
    weight NUMERIC DEFAULT 1,
    UNIQUE (batch_id, machine_id, start_ts)
);

CREATE TABLE IF NOT EXISTS meter_readings (
    id BIGSERIAL PRIMARY KEY,
    factory_id INT REFERENCES factories(id),
    machine_id INT REFERENCES machines(id), -- NULL = factory-level meter
    resource TEXT CHECK (resource IN ('electricity','water','gas')),
    ts TIMESTAMPTZ NOT NULL,
    value NUMERIC NOT NULL,
    unit TEXT NOT NULL,
    quality TEXT DEFAULT 'measured' CHECK (quality IN ('measured','estimated')),
    UNIQUE NULLS NOT DISTINCT (factory_id, machine_id, resource, ts)
);

CREATE TABLE IF NOT EXISTS emission_factors (
    id SERIAL PRIMARY KEY,
    resource TEXT NOT NULL,
    scope INT NOT NULL,
    region TEXT NOT NULL,
    value NUMERIC NOT NULL,
    unit TEXT NOT NULL,
    source TEXT NOT NULL,
    version TEXT NOT NULL,
    valid_from DATE,
    valid_to DATE,
    UNIQUE (resource, region, version, valid_from)
);

CREATE TABLE IF NOT EXISTS grid_intensity_profile (
    hour_of_day INT PRIMARY KEY CHECK (hour_of_day >= 0 AND hour_of_day <= 23),
    multiplier NUMERIC NOT NULL,
    note TEXT
);

CREATE TABLE IF NOT EXISTS data_quality_flags (
    id SERIAL PRIMARY KEY,
    factory_id INT,
    machine_id INT,
    ts TIMESTAMPTZ,
    kind TEXT NOT NULL,
    detail TEXT NOT NULL,
    created_at TIMESTAMPTZ DEFAULT now()
);

CREATE TABLE IF NOT EXISTS calculation_runs (
    id SERIAL PRIMARY KEY,
    started_at TIMESTAMPTZ DEFAULT now(),
    method_version TEXT NOT NULL,
    params JSONB,
    range_start TIMESTAMPTZ NOT NULL,
    range_end TIMESTAMPTZ NOT NULL,
    prev_hash TEXT,
    hash TEXT,
    status TEXT NOT NULL DEFAULT 'completed',
    conservation_passed BOOL NOT NULL DEFAULT true,
    conservation_max_diff NUMERIC DEFAULT 0
);

CREATE TABLE IF NOT EXISTS allocation_slices (
    id BIGSERIAL PRIMARY KEY,
    run_id INT REFERENCES calculation_runs(id) ON DELETE CASCADE,
    batch_id INT, -- NULL for idle / overhead rows
    machine_id INT,
    resource TEXT NOT NULL,
    slice_start TIMESTAMPTZ NOT NULL,
    slice_end TIMESTAMPTZ NOT NULL,
    amount NUMERIC NOT NULL,
    category TEXT CHECK (category IN ('batch','idle','overhead')),
    level TEXT CHECK (level IN ('measured','allocated','estimated'))
);

CREATE TABLE IF NOT EXISTS batch_footprints (
    id SERIAL PRIMARY KEY,
    run_id INT REFERENCES calculation_runs(id) ON DELETE CASCADE,
    batch_id INT REFERENCES production_batches(id),
    energy_kwh NUMERIC NOT NULL DEFAULT 0,
    water_l NUMERIC NOT NULL DEFAULT 0,
    gas_m3 NUMERIC NOT NULL DEFAULT 0,
    co2e_kg NUMERIC NOT NULL DEFAULT 0,
    energy_per_unit NUMERIC NOT NULL DEFAULT 0,
    water_per_unit NUMERIC NOT NULL DEFAULT 0,
    co2e_per_unit NUMERIC NOT NULL DEFAULT 0,
    measured_share NUMERIC NOT NULL DEFAULT 0,
    emission_factor_id INT REFERENCES emission_factors(id)
);

CREATE TABLE IF NOT EXISTS anomaly_records (
    id SERIAL PRIMARY KEY,
    run_id INT REFERENCES calculation_runs(id) ON DELETE CASCADE,
    batch_id INT REFERENCES production_batches(id),
    metric TEXT NOT NULL,
    expected NUMERIC NOT NULL,
    actual NUMERIC NOT NULL,
    z_score NUMERIC NOT NULL,
    severity TEXT NOT NULL,
    explanation JSONB NOT NULL
);

CREATE TABLE IF NOT EXISTS recommendations (
    id SERIAL PRIMARY KEY,
    run_id INT REFERENCES calculation_runs(id) ON DELETE CASCADE,
    batch_id INT REFERENCES production_batches(id),
    current_start TIMESTAMPTZ NOT NULL,
    suggested_start TIMESTAMPTZ NOT NULL,
    energy_kwh NUMERIC NOT NULL,
    saving_co2e_kg NUMERIC NOT NULL,
    saving_low NUMERIC NOT NULL,
    saving_high NUMERIC NOT NULL,
    note TEXT
);

CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    email TEXT UNIQUE NOT NULL,
    password_hash TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_meter_readings_resource_ts ON meter_readings (resource, ts);
CREATE INDEX IF NOT EXISTS idx_allocation_slices_run_batch ON allocation_slices (run_id, batch_id);
CREATE INDEX IF NOT EXISTS idx_batch_footprints_run ON batch_footprints (run_id);
CREATE INDEX IF NOT EXISTS idx_data_quality_flags_ts ON data_quality_flags (ts);
