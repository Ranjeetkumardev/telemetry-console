-- +goose Up
CREATE EXTENSION IF NOT EXISTS timescaledb;

CREATE TABLE readings (
    device_id     TEXT NOT NULL REFERENCES devices (device_id),
    ts            TIMESTAMPTZ NOT NULL,
    temperature_c DOUBLE PRECISION NOT NULL,
    humidity_pct  DOUBLE PRECISION NOT NULL,
    -- doubles as the dedupe key and the index for the 1-hour query
    PRIMARY KEY (device_id, ts)
);

SELECT create_hypertable('readings', 'ts', chunk_time_interval => INTERVAL '1 day');
SELECT add_retention_policy('readings', INTERVAL '7 days');

-- +goose Down
DROP TABLE readings;