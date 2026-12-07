# PostgreSQL Beginner Guide for This Project

This guide explains PostgreSQL and TimescaleDB using the real database structure and commands in this project.

## What PostgreSQL does here

PostgreSQL is the persistent database. It remembers:

- registered sensor devices;
- sensor locations;
- the first and latest sensor activity;
- temperature and humidity readings;
- historical readings used by charts and CSV exports.

Docker runs PostgreSQL from this service:

```yaml
services:
  db:
    image: timescale/timescaledb:latest-pg18
```

The image is TimescaleDB for PostgreSQL. TimescaleDB adds time-series features such as hypertables and retention policies.

## Database service names

Inside Docker Compose:

- service name: `db`
- PostgreSQL host for containers: `db`
- container port: `5432`
- host port used by this project: `127.0.0.1:5433`

This difference is important:

- Container-to-container: `db:5432`
- Host Go process: `127.0.0.1:5433`

The host mapping is configured in:

```text
docker-compose.yml
```

## Database credentials

The credentials come from `.env`:

```dotenv
POSTGRES_USER=iot
POSTGRES_PASSWORD=change-me
POSTGRES_DB=iot
```

Example:

- username: `iot`
- password: `change-me`
- database name: `iot`

Never commit a real production password to Git.

## Database URL

Applications connect using a PostgreSQL URL:

```text
postgres://USER:PASSWORD@HOST:PORT/DATABASE?sslmode=disable
```

For Docker containers, the Compose configuration uses:

```text
postgres://iot:change-me@db:5432/iot?sslmode=disable
```

For a Go process on the host computer, use:

```text
postgres://iot:change-me@127.0.0.1:5433/iot?sslmode=disable
```

The host URL is defined as `LOCAL_DATABASE_URL` in `.env`.

The backend reads this value in:

```text
backend/internal/config/config.go
```

## Tables in this project

### `devices`

Created by:

```text
backend/db/migrations/00001_create_devices.sql
```

Columns:

| Column | Meaning |
|---|---|
| `device_id` | Unique sensor identifier, such as `sensor-001` |
| `latitude` | Device latitude |
| `longitude` | Device longitude |
| `first_seen` | First time the device appeared |
| `last_seen` | Most recent device activity |

`device_id` is the primary key, so a sensor ID can appear only once in this table.

### `readings`

Created by:

```text
backend/db/migrations/00002_create_readings.sql
```

Columns:

| Column | Meaning |
|---|---|
| `device_id` | Sensor that produced the reading |
| `ts` | UTC reading timestamp |
| `temperature_c` | Temperature in Celsius |
| `humidity_pct` | Humidity percentage |

The primary key is `(device_id, ts)`. This prevents duplicate readings for the same sensor at the same timestamp.

## Relationships

A reading belongs to a device:

```text
devices.device_id
    1 ---- many ---- readings.device_id
```

The `readings` table uses a foreign key:

```sql
device_id TEXT NOT NULL REFERENCES devices (device_id)
```

This means PostgreSQL does not allow a reading unless its matching device exists.

## TimescaleDB hypertable

`readings` becomes a TimescaleDB hypertable:

```sql
SELECT create_hypertable(
  'readings',
  'ts',
  chunk_time_interval => INTERVAL '1 day'
);
```

A hypertable stores readings partitioned by time. This makes large time ranges easier to manage and query.

The project creates one-day chunks.

## Retention policy

The database automatically removes readings older than seven days:

```sql
SELECT add_retention_policy('readings', INTERVAL '7 days');
```

Therefore, after seven days, old historical readings may disappear.

Device records are not automatically removed by this policy.

## Migrations

A migration is a versioned SQL change.

The migration files are:

```text
backend/db/migrations/00001_create_devices.sql
backend/db/migrations/00002_create_readings.sql
```

The migration runner is:

```text
backend/cmd/migrate/main.go
```

It uses Goose and the pgx PostgreSQL driver.

Docker starts migrations through:

```yaml
migrate:
  build: ./backend
  entrypoint: ["/app/migrate"]
```

The migrate container receives:

```dotenv
DATABASE_URL=postgres://USER:PASSWORD@db:5432/DATABASE?sslmode=disable
```

Docker waits for migrations before starting the backend.

## Starting and migrating PostgreSQL

Start database, MQTT, and migrations:

```bash
docker compose up -d db mosquitto migrate
```

Reset everything, including database data:

```bash
docker compose down -v
docker compose up -d db mosquitto migrate
```

Use `down -v` only when you are sure old data should be deleted.

## Starting the database service only

```bash
docker compose up -d db
```

Check status:

```bash
docker compose ps
```

Open database logs:

```bash
docker compose logs -f db
```

## Connecting with psql

`psql` is PostgreSQL's command-line client.

It may be available inside Docker even when it is not installed on the host.

Connect inside the container:

```bash
docker compose exec db psql -U iot -d iot
```

Using the example password is not required for local socket/container authentication in this command.

Connect from a host terminal:

```bash
psql "postgres://iot:change-me@127.0.0.1:5433/iot?sslmode=disable"
```

PowerShell variable example:

```powershell
$env:PGPASSWORD='change-me'
psql -h 127.0.0.1 -p 5433 -U iot -d iot
```

Exit psql:

```text
\q
```

## Useful psql commands

| Command | Purpose |
|---|---|
| `\l` | List databases |
| `\dt` | List tables |
| `\d devices` | Describe the devices table |
| `\d readings` | Describe the readings table |
| `\q` | Exit psql |

## Useful SQL queries

List all devices:

```sql
SELECT * FROM devices ORDER BY device_id;
```

Count devices:

```sql
SELECT COUNT(*) FROM devices;
```

List all readings:

```sql
SELECT * FROM readings ORDER BY ts DESC LIMIT 100;
```

Count readings per sensor:

```sql
SELECT device_id, COUNT(*) AS reading_count
FROM readings
GROUP BY device_id
ORDER BY device_id;
```

Show each device and latest reading:

```sql
SELECT d.device_id,
       d.latitude,
       d.longitude,
       d.last_seen,
       r.ts,
       r.temperature_c,
       r.humidity_pct
FROM devices d
LEFT JOIN LATERAL (
  SELECT ts, temperature_c, humidity_pct
  FROM readings
  WHERE device_id = d.device_id
  ORDER BY ts DESC
  LIMIT 1
) r ON true
ORDER BY d.device_id;
```

Show readings for one sensor:

```sql
SELECT ts, temperature_c, humidity_pct
FROM readings
WHERE device_id = 'sensor-001'
ORDER BY ts DESC
LIMIT 100;
```

Show readings in the last hour:

```sql
SELECT ts, temperature_c, humidity_pct
FROM readings
WHERE device_id = 'sensor-001'
  AND ts >= now() - INTERVAL '1 hour'
ORDER BY ts ASC;
```

Delete test readings only:

```sql
DELETE FROM readings;
```

Then inspect devices:

```sql
SELECT * FROM devices;
```

Reset a device and its readings:

```sql
DELETE FROM readings WHERE device_id = 'sensor-001';
DELETE FROM devices WHERE device_id = 'sensor-001';
```

## How backend writes data

A simulator publishes MQTT JSON such as:

```json
{
  "device_id": "sensor-001",
  "timestamp": "2026-12-07T08:30:00Z",
  "temperature_c": 28.5,
  "humidity_pct": 61.2,
  "location": {
    "latitude": 28.6139,
    "longitude": 77.2090
  }
}
```

The MQTT subscriber receives it in:

```text
backend/internal/mqtt/subscriber.go
```

The ingest service validates it in:

```text
backend/internal/service/ingest.go
```

The repositories write it to PostgreSQL:

- `device_repo.go` upserts the device;
- `reading_repo.go` inserts the reading.

## UPSERT explained

A normal insert would fail if the device already exists.

The device repository uses `INSERT ... ON CONFLICT`:

```sql
INSERT INTO devices (...)
VALUES (...)
ON CONFLICT (device_id) DO UPDATE SET
  latitude = EXCLUDED.latitude,
  longitude = EXCLUDED.longitude,
  first_seen = LEAST(devices.first_seen, EXCLUDED.first_seen),
  last_seen = GREATEST(devices.last_seen, EXCLUDED.last_seen);
```

This means:

- insert if the sensor is new;
- update if the sensor already exists;
- keep the earliest `first_seen`;
- keep the latest `last_seen`.

## Duplicate reading prevention

The reading insert uses:

```sql
ON CONFLICT (device_id, ts) DO NOTHING
```

This prevents duplicate MQTT deliveries from creating duplicate readings.

The Go repository returns whether a row was inserted:

```text
backend/internal/repository/postgres/reading_repo.go
```

## Connection pooling

The backend opens a pool in:

```text
backend/internal/repository/postgres/db.go
```

A pool keeps reusable database connections instead of opening a new connection for every request.

It uses:

```text
github.com/jackc/pgx/v5/pgxpool
```

The pool is opened once in `cmd/server/main.go` and closed when the server stops.

## How REST data is retrieved

The frontend requests:

```text
/api/v1/devices
/api/v1/devices/{device_id}/readings
```

The backend history service calls:

- `ListWithLatest()` for inventory and latest readings;
- `Range()` for chart history.

Relevant files:

- `backend/internal/service/history.go`
- `backend/internal/repository/postgres/device_repo.go`
- `backend/internal/repository/postgres/reading_repo.go`
- `backend/cmd/server/main.go`

## Docker volume and persistence

The database container uses:

```yaml
volumes:
  - pgdata18:/var/lib/postgresql
```

A Docker volume persists database data across normal container restarts.

Normal stop:

```bash
docker compose down
```

keeps the volume.

Full reset:

```bash
docker compose down -v
```

deletes the volume and all database records.

## PostgreSQL host-port conflict

If Windows already runs PostgreSQL on port `5432`, this project publishes Docker PostgreSQL on `127.0.0.1:5433`:

```yaml
ports:
  - "127.0.0.1:5433:5432"
```

The mapping format is:

```text
HOST_PORT:CONTAINER_PORT
```

Therefore:

- host machine: `5433`
- PostgreSQL container: `5432`

## Password authentication failures

If the host reports `password authentication failed`, check:

1. `.env` contains the same password used in the Docker container.
2. Docker PostgreSQL volume was reset after changing the password.
3. `LOCAL_DATABASE_URL` points to port `5433`.
4. No local Windows PostgreSQL process is intercepting port `5432`.

The safe reset after credential changes:

```bash
docker compose down -v
docker compose up -d db mosquitto migrate
```

## Migration troubleshooting

Check migration service logs:

```bash
docker compose logs migrate
```

Check database logs:

```bash
docker compose logs db
```

Check status:

```bash
docker compose ps
```

If migrations appear complete but tables are missing, the database volume may contain an old or incomplete initialization. Reset only if losing local test data is acceptable:

```bash
docker compose down -v
docker compose up -d db mosquitto migrate
```

## TimescaleDB troubleshooting

The database image is:

```text
timescale/timescaledb:latest-pg18
```

The migration enables TimescaleDB:

```sql
CREATE EXTENSION IF NOT EXISTS timescaledb;
```

Verify it is enabled:

```sql
SELECT extname FROM pg_extension WHERE extname = 'timescaledb';
```

Verify the readings hypertable:

```sql
SELECT * FROM timescaledb_information.hypertables;
```

## Database inspection flow

Use this sequence when data is missing:

1. Confirm Docker database is healthy:

```bash
docker compose ps
```

2. Confirm migrations completed:

```bash
docker compose logs migrate
```

3. Connect to PostgreSQL:

```bash
docker compose exec db psql -U iot -d iot
```

4. Check devices:

```sql
SELECT * FROM devices;
```

5. Check readings:

```sql
SELECT * FROM readings ORDER BY ts DESC LIMIT 20;
```

6. Check backend REST endpoint:

```text
http://localhost:8080/api/v1/devices
```

## Quick command summary

```bash
# Start database infrastructure
docker compose up -d db mosquitto migrate

# Database status
docker compose ps

# Database shell
docker compose exec db psql -U iot -d iot

# Database logs
docker compose logs -f db

# Migration logs
docker compose logs -f migrate

# Stop containers but keep database data
docker compose down

# Delete database data and start fresh
docker compose down -v
docker compose up -d db mosquitto migrate
```
