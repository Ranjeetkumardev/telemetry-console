# Low-Level Design (LLD)

## IoT Telemetry Platform

| Document item | Value                                                              |
| ------------- | ------------------------------------------------------------------ |
| Document type | Low-Level Design                                                   |
| Audience      | Backend, frontend, database, and DevOps engineers                  |
| Scope         | Implementation classes, SQL, APIs, state, interfaces, and behavior |

## 1. Purpose

This document describes how the current implementation works at code level. It complements the HLD and maps requirements to concrete packages, functions, tables, environment variables, and call flows.

## 2. Repository Structure

```text
backend/
  cmd/server/main.go
  cmd/migrate/main.go
  db/migrations/
  internal/
    config/
    domain/
    dto/
    logger/
    mqtt/
    observability/
    repository/
    service/
    transport/

simulator/
  cmd/simulator/main.go
  internal/
    config/
    device/
    dto/
    logger/
    publisher/

frontend/
  src/
    api/
    components/
    hooks/
    lib/
    store/
    types/

docker-compose.yml
.env.example
.env
```

```text
+----------------+       +----------------+       +----------------+
|   Simulator    |--MQTT-|   Mosquitto    |--MQTT-| Go Backend     |
+----------------+       +----------------+       +------+---------+
                                                         |
                         +-------------------------------+
                         |               |               |
                         v               v               v
                 +-------+------+ +------+-------+ +-----+----------+
                 | Ingest /     | | History      | | WebSocket Hub |
                 | validation   | | service      | | live events   |
                 +-------+------+ +------+-------+ +----------------+
                         |                |
                         +-------+--------+
                                 v
                         +-------+--------+
                         | Device / Reading|
                         | repositories    |
                         +-------+---------+
                                 | SQL
                                 v
                         +-------+---------+
                         |  TimescaleDB    |
                         +-----------------+
```

## 3. Backend Entry Point

File:

```text
backend/cmd/server/main.go
```

The executable first checks `-healthcheck`. The Docker health command calls `/healthz` on `127.0.0.1:8080`.

Startup pseudo-code:

```go
cfg := config.Load()
log := logger.New(cfg.LogLevel)
ctx := signal.NotifyContext(...)

pool := postgres.Open(ctx, cfg.DatabaseURL)
devices := postgres.NewDeviceRepo(pool)
readings := postgres.NewReadingRepo(pool)
history := service.NewHistoryService(devices, readings)
ingest := service.NewIngestService(devices, readings)
hub := ws.NewHub()
metrics := observability.NewMetrics(prometheus.DefaultRegisterer)

subscriber := mqtt.NewSubscriber(...)
subscriber.Connect(ctx)
subscriber.Subscribe(ctx)

router := chi.NewRouter()
router.Get("/healthz", ...)
router.Handle("/metrics", promhttp.Handler())
router.Handle("/ws", hub)
router.Get("/api/v1/devices", ...)
router.Get("/api/v1/devices/{id}/readings", ...)

http.ListenAndServe(cfg.HTTPAddr, router)
```

```text
Process startup
     |
     v
Load and validate config
     |
     v
Open PostgreSQL pool
     |
     v
Create repositories -> services -> metrics -> hub
     |
     v
Connect MQTT -> subscribe to telemetry namespace
     |
     v
Create Chi router -> register health, metrics, REST, and WebSocket
     |
     v
Listen for HTTP and handle context shutdown
```

## 4. Configuration LLD

File:

```text
backend/internal/config/config.go
```

### Config structure

```go
type Config struct {
    DatabaseURL        string
    MQTTBrokerURL      string
    MQTTTopicNamespace string
    MQTTQoS            byte
    HTTPAddr           string
    AllowedOrigins     []string
    APIKey             string
    LogLevel           string
}
```

### Loading order

For local `go run`:

1. identify whether `DATABASE_URL` and `MQTT_BROKER_URL` already came from the process;
2. search for `.env` in `.env`, `../.env`, and `../../.env`;
3. load key/value pairs;
4. set `LOCAL_DATABASE_URL` as `DATABASE_URL` if not explicitly supplied;
5. set `LOCAL_MQTT_BROKER_URL` as `MQTT_BROKER_URL` if not explicitly supplied;
6. validate all values.

For Docker:

- Compose supplies `DATABASE_URL` and `MQTT_BROKER_URL` directly;
- Docker container values take precedence over local `.env` mappings;
- the backend's explicit environment variables are protected by `envWasSet()` logic.

### Validation rules

- database URL: PostgreSQL scheme and host required;
- MQTT URL: valid supported MQTT scheme and host required;
- topic namespace: non-empty and free of `#` and `+` wildcards;
- QoS: integer 0, 1, or 2;
- HTTP address: `host:port` or `:port` format;
- origins: valid HTTP/HTTPS URL;
- log level: recognized `slog` level.

Validation collects errors rather than stopping at the first one.

## 5. Domain LLD

### 5.1 Device

File:

```text
backend/internal/domain/device.go
```

```go
type Device struct {
    ID        string
    Latitude  float64
    Longitude float64
    FirstSeen time.Time
    LastSeen  time.Time
}

type DeviceSnapshot struct {
    Device
    Latest *Reading
}
```

The embedded `Device` means callers can use `snapshot.ID`, `snapshot.Latitude`, and other fields directly.

### 5.2 Device ID validation

Allowed characters:

- ASCII letters;
- digits;
- hyphen;
- underscore.

Maximum length:

- 64 characters.

Rejected characters include `/`, `+`, `#`, spaces, and punctuation.

### 5.3 Reading

File:

```text
backend/internal/domain/reading.go
```

```go
type Reading struct {
    DeviceID     string
    Timestamp    time.Time
    TemperatureC float64
    HumidityPct  float64
    Latitude     float64
    Longitude    float64
}
```

### 5.4 Reading validation pseudocode

```text
ValidateDeviceID(device_id)

if timestamp is zero:
    reject

if timestamp is more than 5 minutes in the future:
    reject

if timestamp is older than 7 days:
    reject

if temperature is not in [-90, 150]:
    reject

if humidity is not in [0, 100]:
    reject

if latitude is not in [-90, 90]:
    reject

if longitude is not in [-180, 180]:
    reject

return valid
```

The validation call receives `now` as a parameter so tests do not depend on wall-clock time.

## 6. DTO LLD

Files:

```text
backend/internal/dto/telemetry.go
backend/internal/dto/rest.go
backend/internal/dto/liveevent.go
```

### Telemetry payload

Conceptual JSON:

```json
{
  "device_id": "sensor-001",
  "timestamp": "2026-12-07T08:30:00Z",
  "temperature_c": 28.5,
  "humidity_pct": 61.2,
  "location": {
    "latitude": 28.6139,
    "longitude": 77.209
  }
}
```

DTO decoding converts strings and JSON numbers into domain types and parses timestamps.

### REST response

Device inventory response contains a device array.

Reading history response contains:

- device ID;
- requested `from`;
- requested `to`;
- reading array.

### Live event

The live event is:

```text
{ "type": "reading", "data": telemetry }
```

## 7. MQTT Topic LLD

File:

```text
backend/internal/mqtt/topic.go
```

The backend and simulator must use the same namespace.

Conceptual topic:

```text
<namespace>/devices/<device_id>/readings
```

For example:

```text
iot-assessment/test/devices/sensor-001/readings
```

`TelemetryFilter(namespace)` creates the wildcard subscription for the namespace.

`ParseDeviceID(namespace, topic)`:

1. checks whether the topic belongs to the namespace;
2. extracts the device ID segment;
3. validates it;
4. returns the ID or a parse error.

A mismatch in topic namespace means simulator publications are never received.

## 8. MQTT Subscriber LLD

File:

```text
backend/internal/mqtt/subscriber.go
```

### Fields

```go
type Subscriber struct {
    client    paho.Client
    namespace string
    qos       byte
    ingest    *service.IngestService
    hub       *ws.Hub
    metrics   *observability.Metrics
    log       *slog.Logger
}
```

### Connect sequence

1. create Paho client options;
2. add broker URL;
3. set client ID `iot-backend`;
4. enable auto reconnect;
5. call Connect();
6. wait for connection token or context cancellation.

### Subscribe sequence

1. subscribe to `TelemetryFilter(namespace)`;
2. call the callback for every delivered message;
3. parse and validate topic;
4. decode JSON;
5. call ingest service;
6. store duplicate metrics or broadcast live event;
7. count accepted/rejected messages.

### Ingestion callback pseudocode

```text
parse topic device ID
if parse failed:
    increment bad_topic
    log warning
    return

decode payload
if decode failed:
    increment invalid_payload
    log warning
    return

inserted = ingest.Ingest(topic ID, reading, time.Now())
if ingest failed:
    increment rejected
    log warning
    return

if inserted:
    increment stored
    marshal live event
    hub.Broadcast(event)
else:
    increment duplicate

increment accepted
```

```text
MQTT delivery
     |
     v
Parse and validate topic
     |                      \
  invalid                    valid
     |                         |
     v                         v
metric: bad_topic        Decode JSON payload
                              |
                              v
                         Decode succeeds?
                         /             \
                      No               Yes
                       |                |
                       v                v
             metric: invalid_payload  Ingest reading
                                           |
                                           v
                                      Valid and stored?
                                      /             \
                                  No                 Yes
                                   |                   |
                                   v                   v
                        metric: rejected         Broadcast live event
                                                  or count duplicate
```

## 9. Ingest Service LLD

File:

```text
backend/internal/service/ingest.go
```

### Ingest pseudocode

```text
reading.Validate(now)

if reading.device_id != topic_device_id:
    reject with ErrInvalidReading

device = Device{
    ID: reading.device_id,
    Latitude: reading.latitude,
    Longitude: reading.longitude,
    FirstSeen: reading.timestamp,
    LastSeen: reading.timestamp,
}

devices.Upsert(device)
readings.Insert(reading)

return inserted status
```

The service writes the device before the reading. If reading insertion fails after device upsert, the device can remain registered but the reading is absent.

A transaction could make this atomic in a future implementation.

## 10. Repository Interface LLD

File:

```text
backend/internal/repository/repository.go
```

### DeviceRepository

```text
Upsert(device)
ListWithLatest()
Exists(deviceID)
```

### ReadingRepository

```text
Insert(reading) -> inserted, error
Range(deviceID, from, to, limit)
```

Service code depends on interfaces, not SQL implementations. This allows tests and future database implementations.

## 11. PostgreSQL Connection LLD

File:

```text
backend/internal/repository/postgres/db.go
```

Uses:

```text
pgxpool.Pool
```

### Open behavior

1. call `pgxpool.New()`;
2. ping PostgreSQL;
3. close the pool if ping fails;
4. return pool or error.

A pool is reused across requests and telemetry deliveries.

## 12. Device Repository LLD

File:

```text
backend/internal/repository/postgres/device_repo.go
```

### Upsert SQL

```sql
INSERT INTO devices (
  device_id, latitude, longitude, first_seen, last_seen
)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (device_id) DO UPDATE SET
  latitude = EXCLUDED.latitude,
  longitude = EXCLUDED.longitude,
  first_seen = LEAST(devices.first_seen, EXCLUDED.first_seen),
  last_seen = GREATEST(devices.last_seen, EXCLUDED.last_seen);
```

Parameters:

1. device ID;
2. latitude;
3. longitude;
4. first seen;
5. last seen.

Merge behavior:

- location becomes latest location;
- first seen becomes earliest timestamp;
- last seen becomes latest timestamp.

### Exists SQL

```sql
SELECT EXISTS(
  SELECT 1 FROM devices WHERE device_id = $1
);
```

### List latest SQL

The implementation joins devices with a lateral subquery that selects the latest reading:

```sql
SELECT d.device_id,
       d.latitude,
       d.longitude,
       d.first_seen,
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

It allocates a `DeviceSnapshot` per row. SQL `NULL` values become Go pointers. The latest reading is set only if timestamp, temperature, and humidity are all present.

## 13. Reading Repository LLD

File:

```text
backend/internal/repository/postgres/reading_repo.go
```

### Insert SQL

```sql
INSERT INTO readings (
  device_id, ts, temperature_c, humidity_pct
)
VALUES ($1, $2, $3, $4)
ON CONFLICT (device_id, ts) DO NOTHING;
```

`tag.RowsAffected()` determines whether this delivery inserted a row.

### Range SQL

```sql
SELECT r.device_id,
       r.ts,
       r.temperature_c,
       r.humidity_pct,
       d.latitude,
       d.longitude
FROM readings r
JOIN devices d USING (device_id)
WHERE r.device_id = $1
  AND r.ts >= $2
  AND r.ts <= $3
ORDER BY r.ts ASC
LIMIT $4;
```

No rows are not an error. The result is an empty slice.

```text
READINGS                         DEVICES
+--------------------------+     +--------------------------+
| device_id (FK)           |     | device_id (PK)          |
| ts                       |     | latitude                |
| temperature_c            |     | longitude               |
| humidity_pct             |     | first_seen              |
+--------------------------+     | last_seen               |
       |
       | JOIN USING device_id
       v
+--------------------------+
| device_id | ts | values  |
| latitude  | longitude    |
+--------------------------+
```

## 14. History Service LLD

File:

```text
backend/internal/service/history.go
```

`Range()` performs:

1. validate device ID;
2. reject reversed ranges;
3. reject limits below 1;
4. confirm device exists;
5. execute reading range query.

Error mapping:

| Domain error         | HTTP status |
| -------------------- | ----------- |
| `ErrInvalidDeviceID` | 400         |
| `ErrInvalidRange`    | 400         |
| `ErrDeviceNotFound`  | 404         |
| database failure     | 500         |

## 15. HTTP Router LLD

File:

```text
backend/cmd/server/main.go
```

Router library:

```text
github.com/go-chi/chi/v5
```

### `/healthz`

- method: GET;
- success status: 200;
- body: `ok`.

### `/metrics`

- served by Prometheus HTTP handler;
- no authentication in current implementation.

### `/ws`

- handed to `ws.Hub`;
- upgraded by WebSocket implementation;
- broadcasts live events.

### `/api/v1/devices`

Flow:

```text
HistoryService.ListDevices()
DTO.NewDevicesResponse(items)
write JSON with status 200
```

### `/api/v1/devices/{id}/readings`

Flow:

1. read `{id}` with Chi path parameter;
2. parse `from` and `to` with RFC3339;
3. parse optional positive-looking limit;
4. default limit is 100;
5. call history range;
6. map domain error to HTTP status;
7. return DTO.

The frontend requests limit `1000`.

## 16. WebSocket Hub LLD

File:

```text
backend/internal/transport/ws/hub.go
```

The hub maintains connected client state in memory.

Inbound live event behavior:

```text
subscriber stores reading
subscriber creates live JSON event
hub.Broadcast(payload)
```

The hub sends to currently connected clients. It does not persist live events for clients that connect later.

REST inventory and history act as replay/backfill mechanisms.

## 17. Frontend State LLD

File:

```text
frontend/src/store/dashboardStore.ts
```

### State fields

- devices;
- selected device ID;
- readings;
- WebSocket connection state;
- fleet load state;
- history load state;
- refresh revision.

### Merge behavior

When a fleet response arrives:

- merge incoming devices with existing devices;
- preserve newer device timestamps;
- select the first device only if no device is selected;
- set fleet status to ready.

When a live reading arrives:

- add/update the device;
- set selected ID if it is not selected;
- merge the point into chart readings only for the selected sensor.

When history arrives:

- merge historical and live points;
- deduplicate by timestamp;
- sort oldest to newest.

## 18. Frontend API LLD

Files:

```text
frontend/src/api/client.ts
frontend/src/api/telemetryApi.ts
```

All relative API paths use Vite/Nginx proxying:

- `/api/v1/devices`;
- `/api/v1/devices/{id}/readings`;
- `/ws`.

### Request timeout

The API client combines:

- caller cancellation;
- a 12-second timeout.

The browser rejects non-2xx HTTP responses.

## 19. Frontend Vite Proxy LLD

File:

```text
frontend/vite.config.ts
```

```text
/api -> http://localhost:8080
/ws  -> ws://localhost:8080, with WebSocket upgrade
```

This allows the browser to remain on port `5173` while REST and WebSocket traffic reach port `8080`.

Docker production uses Nginx instead:

```text
frontend/nginx.conf
```

- `/api/` proxies to `backend:8080`;
- `/ws` proxies to `backend:8080` with upgrade headers;
- unknown routes fall back to `index.html`.

## 20. Map LLD

Files:

```text
frontend/src/components/map/DeviceMap.tsx
frontend/src/components/map/DeviceMarker.tsx
frontend/src/components/map/Atlas.tsx
frontend/src/components/map/labelLayout.ts
```

### Map behavior

- Leaflet map container;
- OpenStreetMap Street tile mode;
- simple Atlas fallback mode;
- drag, touch, wheel, box, and keyboard navigation;
- custom sensor markers;
- custom sensor labels;
- fullscreen mode;
- fleet fit button;
- selected sensor fly-to behavior.

### Device marker calculation

For each device:

1. convert latitude/longitude to map container coordinates;
2. filter markers outside the viewport;
3. calculate labels to reduce collision;
4. render pin and sensor bubble;
5. add reporting/silent visual state;
6. add selected visual state.

### Initial fleet fitting

The map fits the full fleet once when the first device list arrives. Later live readings do not reset pan and zoom.

### Sensor selection

When `selectedId` changes:

1. locate the selected device;
2. call `map.flyTo(latLng, 10 or 12, duration)`;
3. update the history panel;
4. update the selected marker state.

## 21. Chart LLD

Files:

```text
frontend/src/components/history/DeviceHistoryPanel.tsx
frontend/src/components/history/TemperatureChart.tsx
```

The history panel filters readings by:

```text
now - selected_minutes
```

Window options:

- 15 minutes;
- 30 minutes;
- 60 minutes.

Recharts receives oldest-to-newest readings and an x-axis range.

## 22. CSV LLD

File:

```text
frontend/src/lib/csv.ts
```

The CSV contains:

- sensor ID;
- latitude;
- longitude;
- first seen;
- last seen;
- reading timestamp;
- temperature;
- humidity.

It uses quoted fields and doubles embedded quote characters:

```text
"${String(value).replace(/"/g, '""')}"
```

It prepends a UTF-8 BOM so spreadsheet applications recognize special characters.

Filename format:

```text
<sensor-id>-<window>m-<YYYY-MM-DD>.csv
```

## 23. Simulator LLD

### Simulator configuration

File:

```text
simulator/internal/config/config.go
```

Variables:

- `MQTT_BROKER_URL`;
- `MQTT_TOPIC_NAMESPACE`;
- `MQTT_QOS`;
- `DEVICE_COUNT`;
- `PUBLISH_INTERVAL`;
- `GEO_MIN_LAT`;
- `GEO_MAX_LAT`;
- `GEO_MIN_LON`;
- `GEO_MAX_LON`;
- `LOG_LEVEL`.

### Device fleet

File:

```text
simulator/internal/device/fleet.go
```

The current fixed locations are:

| Sensor     | Latitude | Longitude | City      |
| ---------- | -------: | --------: | --------- |
| sensor-001 |  28.6139 |   77.2090 | New Delhi |
| sensor-002 |  19.0760 |   72.8777 | Mumbai    |
| sensor-003 |  12.9716 |   77.5946 | Bengaluru |
| sensor-004 |  13.0827 |   80.2707 | Chennai   |
| sensor-005 |  22.5726 |   88.3639 | Kolkata   |

The fleet generates one independent random model per sensor.

### Publishing loop

Each device:

1. publishes once immediately;
2. creates a ticker;
3. publishes at the configured interval;
4. stops through context cancellation.

## 24. Database LLD

### Migration 00001

File:

```text
backend/db/migrations/00001_create_devices.sql
```

Creates:

```sql
CREATE TABLE devices (
  device_id TEXT PRIMARY KEY,
  latitude DOUBLE PRECISION NOT NULL,
  longitude DOUBLE PRECISION NOT NULL,
  first_seen TIMESTAMPTZ NOT NULL DEFAULT now(),
  last_seen TIMESTAMPTZ NOT NULL DEFAULT now()
);
```

### Migration 00002

File:

```text
backend/db/migrations/00002_create_readings.sql
```

Creates:

- TimescaleDB extension;
- readings table;
- composite primary key;
- device foreign key;
- hypertable;
- seven-day retention policy.

### Composite key

```text
PRIMARY KEY (device_id, ts)
```

Prevents the same reading timestamp from being stored twice for one sensor.

## 25. Migration Runner LLD

File:

```text
backend/cmd/migrate/main.go
```

Behavior:

1. read `DATABASE_URL`;
2. open SQL connection;
3. retry ping for up to 30 seconds;
4. create Goose provider;
5. apply migrations;
6. log already-up-to-date or applied state;
7. exit success or failure.

Embedded SQL:

```text
backend/db/migrations/embed.go
```

## 26. Metrics LLD

File:

```text
backend/internal/observability/metrics.go
```

```text
mqtt_messages_received_total{result=...}
readings_stored_total{result=...}
history_queries_total
```

MQTT result labels:

- `bad_topic`;
- `invalid_payload`;
- `rejected`;
- `accepted`;
- `stored`;
- `duplicate`.

The metrics are registered with the default Prometheus registerer.

## 27. Logging LLD

File:

```text
backend/internal/logger/logger.go
```

Logging uses structured `slog` fields.

Sensitive fields are not included in config log values. `Config.LogValue()` exposes:

- database host only;
- MQTT host only;
- namespace;
- QoS;
- HTTP address;
- origins;
- auth-enabled flag;
- log level.

The database password and API key are never printed.

## 28. HTTP JSON Helpers

File:

```text
backend/cmd/server/main.go
```

`writeJSON()`:

1. sets `Content-Type: application/json`;
2. writes status code;
3. encodes JSON;
4. ignores encoding error after response start.

## 29. Error Mapping

Sentinel errors:

```text
ErrInvalidReading
ErrInvalidDeviceID
ErrInvalidRange
ErrDeviceNotFound
ErrInvalidLocation
```

HTTP mapping:

- invalid DTO or range: 400;
- unknown device: 404;
- internal database/service failure: 500.

## 30. Startup and Shutdown LLD

Backend startup context responds to:

- `SIGINT`;
- `SIGTERM`;
- operating-system interrupt.

On cancellation:

1. MQTT subscriber closes;
2. HTTP server begins shutdown;
3. database pool closes;
4. process exits.

HTTP shutdown timeout:

- 10 seconds.

```text
Backend process
     |
     | SIGINT or SIGTERM
     v
Cancel application context
     |
     +--> Close MQTT subscriber
     |
     +--> Shutdown HTTP server (10-second timeout)
     |
     +--> Close PostgreSQL pool
     |
     v
Process exits
```

## 31. Docker LLD

### Database

```yaml
image: timescale/timescaledb:latest-pg18
ports:
  - "127.0.0.1:5433:5432"
volumes:
  - pgdata18:/var/lib/postgresql
```

### Mosquitto

```yaml
image: eclipse-mosquitto:2
ports:
  - "1883:1883"
command: ["mosquitto", "-c", "/mosquitto-no-auth.conf"]
```

### Backend

Receives:

- internal PostgreSQL URL;
- broker address;
- namespace;
- QoS;
- HTTP address;
- origins;
- API key;
- log level.

### Health check

Docker calls the backend binary with `-healthcheck`, which performs an HTTP request to `127.0.0.1:8080/healthz`.

```text
Host Browser
    |
    | 3000
    v
Frontend container <-- 8080 --> Backend container
                                     |
                       +-------------+-------------+
                       |                           |
                    1883/TCP                    5432/TCP
                       |                           |
                       v                           v
                 Mosquitto container       TimescaleDB container
                       ^                           ^
                       |                           |
                 1883/TCP                   migration job
                       |                           |
                 Simulator container ---------> migrate schema

Persistent volume: pgdata18 mounted at /var/lib/postgresql
```

## 32. LLD Test Matrix

| Unit                   | Test focus                                               |
| ---------------------- | -------------------------------------------------------- |
| Config                 | missing variables, invalid URLs, QoS, origins, defaults  |
| Domain                 | device ID, timestamps, ranges, NaN and infinities        |
| Ingest                 | device/reading mismatch, validation, upsert/insert calls |
| History                | range validation, unknown devices, repository calls      |
| MQTT topic             | parsing, wildcard namespace handling                     |
| WebSocket hub          | registration, removal, broadcast                         |
| Device repository      | SQL upsert and latest selection                          |
| Reading repository     | insert and range behavior                                |
| Frontend merge utility | deduplicate and sort readings                            |

## 33. Recommended Future LLD Changes

### Device ingestion transaction

Use one PostgreSQL transaction for:

- device upsert;
- reading insert.

This removes temporary device-only states if a reading insert fails.

### Outbox live events

Store live-event outbox records in PostgreSQL before WebSocket broadcast. This supports reliable worker fanout.

### Shared pub/sub

Replace process-local WebSocket broadcasting with Redis or MQTT fanout if backend replicas are added.

### Authentication

Add middleware-provided identity to REST and WebSocket routes.

### Broker ACL

Restrict each simulator identity to its own MQTT topic namespace.

### API pagination

Keep `limit` and add cursor-based offsets for very large sensor history ranges.

### Compression and aggregation

Configure TimescaleDB compression and continuous aggregates for long-term chart queries.

## 34. Implementation Checklist

- [x] Docker Compose infrastructure
- [x] TimescaleDB migrations
- [x] Go backend
- [x] MQTT subscriber
- [x] Device and reading repositories
- [x] REST inventory/history APIs
- [x] WebSocket live events
- [x] React dashboard
- [x] CSV export with sensor metadata
- [x] Simulator with Indian locations
- [x] Metrics endpoint
- [ ] Authentication in production
- [ ] TLS in production
- [ ] Multi-replica fanout
- [ ] Alerting rules
