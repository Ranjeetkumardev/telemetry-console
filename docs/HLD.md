# High-Level Design (HLD)

## IoT Telemetry Platform

| Document item | Value                                                   |
| ------------- | ------------------------------------------------------- |
| Product       | IoT Telemetry Platform                                  |
| Document type | High-Level Design                                       |
| Audience      | Engineering, DevOps, reviewers, architects              |
| Environment   | Docker Compose, local development, container deployment |
| Status        | Current implementation                                  |

## 1. Executive Summary

The IoT Telemetry Platform collects sensor readings, stores time-series data, exposes fleet and history APIs, distributes live updates, and presents operational information through a React dashboard.

The system uses these major components:

- simulator devices;
- MQTT broker;
- Go backend;
- PostgreSQL/TimescaleDB;
- React/Vite frontend;
- Docker Compose infrastructure;
- Prometheus-compatible metrics.

The architecture prioritizes clarity, local reproducibility, idempotency, separation of concerns, and incremental horizontal scaling.

## 2. Goals

### 2.1 Functional goals

- Generate and publish simulated sensor telemetry.
- Receive and validate MQTT messages.
- Store devices and readings.
- Prevent duplicate readings.
- Return the latest fleet state.
- Return historical readings for one sensor.
- Push new readings to connected browser clients.
- Display sensor status, location, temperature, humidity, and chart history.
- Export selected sensor history as CSV.

### 2.2 Non-functional goals

- Reproducible setup on Windows, macOS, and Linux.
- Strong separation between transport, business logic, and persistence.
- Graceful handling of malformed or replayed MQTT messages.
- Retention of historical data for a bounded period.
- Health and metrics endpoints for operations.
- Responsive dashboard experience.
- Deterministic and testable domain validation.

### 2.3 Out of scope

The current implementation does not provide:

- real hardware provisioning;
- device certificates;
- multi-region deployment;
- message authentication by device identity;
- a distributed message queue beyond MQTT;
- user login or role-based access control;
- alert rules or incident management;
- a complete third-party GIS tile server;
- production secrets management.

## 3. Stakeholders and Use Cases

| Stakeholder        | Primary use cases                                               |
| ------------------ | --------------------------------------------------------------- |
| Operations analyst | Monitor reporting sensors, inspect map locations, review values |
| Developer          | Run locally, inspect logs, test APIs, modify domain rules       |
| Platform reviewer  | Validate architecture and setup reproducibility                 |
| DevOps engineer    | Deploy containers, monitor health, reset or retain data         |

### Core use cases

1. The simulator starts and registers five Indian sensor locations.
2. The simulator publishes readings every configured interval.
3. The backend validates, stores, and broadcasts readings.
4. The frontend loads the device inventory.
5. A user selects a sensor on the map or directory.
6. The frontend requests historical readings.
7. The frontend renders chart data and allows CSV export.

## 4. System Context

```text
                         +-----------------------+
                         |  Operations / Analyst |
                         +----------+------------+
                                    | Browser
                                    v
                         +----------+------------+
                         |   React Dashboard     |
                         |   Nginx or Vite       |
                         +----+--------------+---+
                              | REST         | WebSocket
                              v              v
                         +----------+------------+
                         |      Go Backend       |
                         | API | MQTT | WS | SQL |
                         +----+----------+-------+
                              |          |
                              | SQL      | MQTT subscribe
                              v          v
                       +------+--+  +----+-----+
                       |TimeScale|  | Mosquitto|
                       |  DB     |  |  Broker  |
                       +---------+  +----+-----+
                                            ^ MQTT publish
                                            |
                                    +-------+-------+
                                    | Go Simulator  |
                                    +---------------+

 Docker Compose runs the dashboard, backend, broker, database,
 migration job, and simulator as reproducible containers.
```

The frontend is the operator-facing control plane. The backend is the application and integration plane. MQTT transports device events. PostgreSQL persists authoritative state.

## 5. Container and Component View

```text
Browser
  |
  v
Nginx or Vite Proxy
  |
  +----------------------+----------------------+
  | REST                 | WebSocket            |
  v                      v                      |
+---------------- Go HTTP / WebSocket Server ---+
|                                                |
|  +----------------+  +--------------------+   |
|  | MQTT subscriber|  | History service    |   |
|  +-------+--------+  +---------+----------+   |
|          |                     |              |
|          v                     v              |
|  +------------------ Device / Reading ------+ |
|  |              Repository interfaces       | |
|  +---------------------+--------------------+ |
+------------------------|----------------------+ |
                         v                        |
                  +------+------+                 |
                  |  TimescaleDB |                 |
                  | devices      |                 |
                  | readings     |                 |
                  +------+-------+                 |
                         ^                         |
                         | migration               |
                  +------+-------+                 |
                  |  Go migrator |                 |
                  +--------------+                 |
                                                   |
Go simulator --> Mosquitto --> MQTT subscriber     |
                                                  |
Prometheus <-- /metrics --------------------------+
```

## 6. Docker Compose Runtime

The `docker-compose.yml` defines:

- `db`: TimescaleDB/PostgreSQL;
- `mosquitto`: MQTT broker;
- `migrate`: one-shot schema migration job;
- `backend`: Go REST, MQTT, and WebSocket application;
- `simulator`: Go telemetry publisher;
- `frontend`: React/Nginx application;
- `pgdata18`: PostgreSQL persistent volume.

Dependency rules ensure:

1. the database starts and becomes healthy;
2. migrations complete;
3. the backend starts;
4. the backend must become healthy;
5. the simulator starts.

Backend container database host: `db:5432`.

Host local Go database host: `127.0.0.1:5433`, mapped to container port `5432`.

## 7. Data Flow

### 7.1 Telemetry ingestion flow

```text
Simulator --> Mosquitto --> MQTT Subscriber --> Ingest Service
                                                      |
                                                      v
                                              Validate reading
                                                      |
                                    +-----------------+-----------------+
                                    v                                   v
                            Device Repository                     Reading Repository
                                    |                                   |
                                    v                                   v
                             devices table                         readings table
                                    |                                   |
                                    +-----------------+-----------------+
                                                      |
                                                      v
                                             Reading inserted?
                                           /                     \
                                         Yes                     No
                                          |                       |
                                          v                       v
                                  WebSocket Hub           Count duplicate
                                          |                    metric
                                          v
                                    Browser client
```

### 7.2 Inventory retrieval flow

```text
Browser
  |
  | Open dashboard
  v
React Dashboard --GET /api/v1/devices--> Go Backend
                                             |
                                             v
                                       History Service
                                             |
                                             v
                                      Device Repository
                                             |
                                             | JOIN devices + latest readings
                                             v
                                         TimescaleDB
                                             |
                                             | Device snapshots
                                             v
                                        React Dashboard
                                             |
                                             v
                                  Render map and directory
```

### 7.3 History retrieval flow

```text
Browser
  |
  | Select sensor and time window
  v
React Dashboard
  |
  | GET /api/v1/devices/{id}/readings
  v
Go Backend --> History Service --> Device / Reading Repositories
                                        |
                                        | Validate and range query
                                        v
                                    TimescaleDB
                                        |
                                        | Ordered readings
                                        v
                                  History Service
                                        |
                                        v
                                  React Dashboard
                                        |
                                        v
                                    Render chart
```

## 8. API Contract

### 8.1 Health endpoint

`GET /healthz`

Success: HTTP 200, body `ok`.

Used by Docker health checks and manual operations.

### 8.2 Metrics endpoint

`GET /metrics`

Exposes Prometheus metrics:

- `mqtt_messages_received_total`;
- `readings_stored_total`;
- `history_queries_total`.

### 8.3 Device inventory

`GET /api/v1/devices`

Returns registered devices and latest readings.

Example conceptual response:

```json
{
  "devices": [
    {
      "device_id": "sensor-001",
      "location": { "latitude": 28.6139, "longitude": 77.209 },
      "first_seen": "2026-12-07T08:30:00Z",
      "last_seen": "2026-12-07T08:31:00Z",
      "latest": {
        "timestamp": "2026-12-07T08:31:00Z",
        "temperature_c": 28.5,
        "humidity_pct": 61.2
      }
    }
  ]
}
```

### 8.4 Reading history

`GET /api/v1/devices/{id}/readings?from=RFC3339&to=RFC3339&limit=100`

The backend validates:

- device ID;
- `from` timestamp;
- `to` timestamp;
- range ordering;
- positive limit;
- device existence.

Typical status codes:

- 200: successful history response;
- 400: invalid ID, timestamp, or range;
- 404: unknown device;
- 500: database or internal failure.

### 8.5 WebSocket

`GET /ws`

Upgrades to a WebSocket connection and broadcasts newly inserted readings as live events.

Conceptual event:

```json
{
  "type": "reading",
  "data": {
    "device_id": "sensor-001",
    "timestamp": "2026-12-07T08:31:00Z",
    "temperature_c": 28.5,
    "humidity_pct": 61.2,
    "location": { "latitude": 28.6139, "longitude": 77.209 }
  }
}
```

## 9. Domain Model

### 9.1 Device

Fields:

- ID;
- latitude;
- longitude;
- first seen;
- last seen.

### 9.2 Reading

Fields:

- device ID;
- timestamp;
- temperature;
- humidity;
- latitude;
- longitude.

### 9.3 Validation rules

- valid device ID characters: letters, digits, `-`, `_`;
- maximum device ID length: 64;
- temperature: -90 to 150 Celsius;
- humidity: 0 to 100 percent;
- latitude: -90 to 90;
- longitude: -180 to 180;
- timestamp not older than seven days;
- timestamp no more than five minutes in the future;
- payload device ID must match MQTT topic device ID.

## 10. Data Storage Design

```text
+--------------------------+       +-----------------------------+
| DEVICES                  |       | READINGS                    |
+--------------------------+       +-----------------------------+
| device_id (PK)           |<------| device_id (PK, FK)          |
| latitude                 |   1:N | ts (PK)                     |
| longitude                |       | temperature_c               |
| first_seen               |       | humidity_pct                |
| last_seen                |       +-----------------------------+
+--------------------------+

One device can have many readings. The composite key
(device_id, ts) prevents duplicate sensor samples.
```

### Device table purpose

Stores stable sensor inventory and location metadata.

### Reading table purpose

Stores one immutable telemetry sample per sensor and timestamp.

### Retention

Readings are a seven-day TimescaleDB hypertable.

Devices remain registered unless explicitly deleted or the database volume is reset.

## 11. Frontend Architecture

The frontend uses:

- React 19;
- Vite;
- Tailwind and CSS;
- Zustand;
- React Leaflet;
- Recharts;
- native WebSocket;
- REST fetch API.

Key areas:

- `src/App.tsx`: dashboard composition;
- `src/store/dashboardStore.ts`: shared application state;
- `src/hooks/useTelemetryStream.ts`: WebSocket connection;
- `src/hooks/useDeviceHistory.ts`: REST polling and history loading;
- `src/components/map/`: map and sensors;
- `src/components/fleet/`: metrics and directory;
- `src/components/history/`: chart and CSV export.

## 12. Deployment Architecture

### Full Docker deployment

```text
Browser User
     |
     | Host port 3000
     v
+------------------+
| Frontend / Nginx |
+--------+---------+
         |
         | Internal port 8080
         v
+--------+---------+          1883          +-------------+
| Go Backend       +------------------------> | Mosquitto   |
+----+-------------+                        +------+------+
     |                                             ^
     | 5432                                      1883
     v                                             |
+----+-------------+                         +------+------+
| TimescaleDB      |                         | Go Simulator|
+------------------+                         +-------------+

PostgreSQL host port: 127.0.0.1:5433 -> container port 5432
```

Host ports:

- frontend: `${FRONTEND_PORT:-3000}`;
- Mosquitto: `1883`;
- backend development port: `8080`;
- PostgreSQL host port: `127.0.0.1:5433`.

PostgreSQL port `5433` avoids conflict with a separate local PostgreSQL installation.

## 13. Security Considerations

The current project is suitable for local development and demonstrations.

### Existing controls

- database credentials from environment variables;
- MQTT wildcard namespace restrictions;
- strict device ID allow-list;
- origin configuration field;
- optional API key configuration;
- validation of values and timestamps;
- SQL parameterization through pgx;
- no credentials in safe logging output.

### Missing for production

- TLS for MQTT and PostgreSQL;
- strong frontend/backend authentication;
- secret manager integration;
- per-device certificates or tokens;
- broker ACLs;
- row-level tenant isolation;
- rate limiting;
- API audit logging;
- CSRF controls if cookie authentication is later introduced;
- network policy and private service networking.

## 14. Reliability and Failure Handling

| Failure                    | Handling                                            |
| -------------------------- | --------------------------------------------------- |
| Database unavailable       | Backend fails fast or retries based startup context |
| MQTT disconnected          | Paho configured for auto reconnect                  |
| Duplicate MQTT delivery    | database primary key deduplication                  |
| Invalid payload            | message counted and rejected/logged                 |
| Topic mismatch             | message rejected                                    |
| Database duplicate reading | not broadcast as live event                         |
| Frontend REST failure      | store enters error state and supports retry         |
| WebSocket disconnected     | frontend reconnects with exponential backoff        |
| Old readings               | retention removes records older than seven days     |
| Backend shutdown           | graceful context and HTTP shutdown handling         |

## 15. Scalability

### Current scaling profile

Suitable for one backend process and one broker in local or small deployments.

The WebSocket hub is in-memory and broadcast only within one backend process.

### Horizontal scaling considerations

Before multiple backend replicas:

- introduce shared MQTT durable subscriptions or broker load distribution;
- use an external shared live-event fanout mechanism if WebSocket sessions span replicas;
- add Redis or a broker-backed pub/sub bridge;
- add load balancer sticky or WebSocket-aware routing;
- add connection limits and backpressure.

Database scaling options:

- TimescaleDB compression;
- continuous aggregates;
- read replicas;
- partition and retention tuning;
- batched ingestion;
- rate-limited bulk inserts.

## 16. Observability

The backend exposes `/metrics` and structured logs.

Metrics cover:

- received MQTT messages grouped by result;
- stored or duplicate readings;
- history query count.

Recommended production additions:

- HTTP request duration;
- HTTP status counts;
- database pool usage;
- database query duration;
- MQTT connection state;
- WebSocket client count;
- end-to-end ingestion lag;
- process CPU and memory;
- distributed traces.

## 17. Testing Strategy

Backend unit tests cover:

- configuration validation;
- device validation;
- reading validation;
- ingestion behavior;
- history behavior;
- MQTT topics;
- WebSocket hub behavior;
- API DTOs.

Simulator tests cover:

- configuration;
- device location;
- models;
- fleet behavior.

Frontend tests cover:

- reading merge behavior;
- utility behavior.

Recommended CI stages:

1. format check;
2. Go tests;
3. frontend build;
4. frontend tests;
5. Docker Compose startup;
6. migration and health verification;
7. smoke REST/WebSocket test.

## 18. Deployment Procedure

1. Clone repository.
2. Copy `.env.example` to `.env`.
3. Set a unique MQTT namespace.
4. Set a strong database password.
5. Run `docker compose up --build`.
6. Verify `/healthz`.
7. Verify `/api/v1/devices`.
8. Verify frontend.
9. Confirm simulator readings appear.

## 19. Recovery Procedure

| Situation                  | Procedure                                  |
| -------------------------- | ------------------------------------------ |
| Backend no longer responds | restart backend container/process          |
| Database unavailable       | check DB container and logs                |
| Old credentials            | reset volume and recreate migration        |
| Simulator not publishing   | verify Mosquitto and namespace             |
| Frontend missing data      | verify backend, WebSocket, REST, and proxy |
| Corrupt local test data    | `docker compose down -v`, then restart     |

## 20. Key Design Decisions

| Decision               | Rationale                                      |
| ---------------------- | ---------------------------------------------- |
| Go backend             | strong concurrency and compiled service binary |
| PostgreSQL/TimescaleDB | durable relational and time-series storage     |
| MQTT                   | asynchronous sensor-style transport            |
| REST                   | simple inventory and history APIs              |
| WebSocket              | low-latency browser live updates               |
| Repository interfaces  | testability and separation                     |
| Docker Compose         | reproducible local environment                 |
| React/Vite             | responsive operator dashboard                  |
| Goose migrations       | controlled SQL schema evolution                |

## 21. Risks and Mitigations

| Risk                            | Mitigation                                     |
| ------------------------------- | ---------------------------------------------- |
| Public MQTT namespace collision | require unique namespace                       |
| Duplicate messages              | composite primary key and conflict handling    |
| Invalid sensor data             | domain validation                              |
| Stale frontend readings         | 15-second reporting threshold and REST refresh |
| WebSocket loss                  | reconnect behavior and REST backfill           |
| Database growth                 | seven-day retention policy                     |
| Credential exposure             | environment variables and safe log fields      |
| Port conflicts                  | host port `5433` for local PostgreSQL          |
| Single-process WebSocket state  | external pub/sub before horizontal scale       |

## 22. Traceability Matrix

| Requirement               | Implementation                       |
| ------------------------- | ------------------------------------ |
| Register sensors          | `DeviceRepo.Upsert`                  |
| Store readings            | `ReadingRepo.Insert`                 |
| Prevent duplicates        | `(device_id, ts)` primary key        |
| Query inventory           | `DeviceRepo.ListWithLatest`          |
| Query history             | `ReadingRepo.Range`                  |
| Live updates              | MQTT subscriber and WebSocket hub    |
| Health                    | `/healthz`                           |
| Metrics                   | `/metrics`                           |
| CSV export                | `frontend/src/lib/csv.ts`            |
| Sensor map                | `frontend/src/components/map/`       |
| India simulator locations | `simulator/internal/device/fleet.go` |
