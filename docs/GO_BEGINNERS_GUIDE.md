# Go Beginner Guide for This Project

This guide explains Go in the context of this repository. You do not need to know Go deeply to run or modify the project, but understanding the basic flow makes debugging much easier.

## What Go is used for

This project uses Go for two runnable backend services:

- `backend/`: receives MQTT telemetry, stores readings in PostgreSQL, exposes REST/WebSocket endpoints, and publishes live events.
- `simulator/`: creates virtual sensors and sends readings to MQTT.

Both Go applications use modules. A module is a project dependency boundary. The module names are:

- `backend/go.mod`: `iot/backend`
- `simulator/go.mod`: `iot/simulator`

## Essential Go commands

Run these from the relevant directory.

| Command | Purpose |
|---|---|
| `go version` | Check the installed Go version |
| `go mod download` | Download dependencies from `go.mod` |
| `go test ./...` | Run every test package |
| `go run ./cmd/server` | Compile and run the backend server |
| `go run ./cmd/migrate` | Compile and run database migrations |
| `go run ./cmd/simulator` | Compile and run the sensor simulator |
| `gofmt -w <file.go>` | Format a Go source file |
| `go vet ./...` | Run basic static Go checks |

`./...` means all packages below the current directory.

## Go modules and dependencies

A Go module is declared by `go.mod`.

For the backend, `backend/go.mod` declares dependencies such as:

- `github.com/go-chi/chi/v5`: HTTP router
- `github.com/eclipse/paho.mqtt.golang`: MQTT client
- `github.com/jackc/pgx/v5`: PostgreSQL driver and connection pool
- `github.com/pressly/goose/v3`: database migration runner
- `github.com/prometheus/client_golang`: metrics

`go.sum` contains exact downloaded dependency checksums. Do not normally edit `go.sum` manually.

If dependencies are missing:

```bash
cd backend
go mod download
```

If imports change:

```bash
go mod tidy
```

## How a Go program starts

Every executable Go program has a `main` package and a `main()` function.

The backend entry point is:

```text
backend/cmd/server/main.go
```

The simulator entry point is:

```text
simulator/cmd/simulator/main.go
```

The migration entry point is:

```text
backend/cmd/migrate/main.go
```

Go runs `main()` first. In this project, `main()` calls a `run()` function and exits with an error if startup fails.

## Backend startup flow

The backend starts in this sequence:

1. `main()` calls `run()`.
2. `config.Load()` reads environment variables.
3. PostgreSQL is opened through `postgres.Open()`.
4. Device and reading repository objects are created.
5. The MQTT subscriber connects to Mosquitto.
6. The subscriber listens to the configured MQTT namespace.
7. The HTTP server registers health, metrics, REST, and WebSocket endpoints.
8. The server waits until the process is stopped.

The core sequence is in:

```text
backend/cmd/server/main.go
```

## Environment variables in the backend

Configuration loading is implemented in:

```text
backend/internal/config/config.go
```

Important variables:

| Variable | Meaning |
|---|---|
| `DATABASE_URL` | PostgreSQL connection string |
| `LOCAL_DATABASE_URL` | Host-machine database URL used by `go run` |
| `MQTT_BROKER_URL` | MQTT broker address |
| `LOCAL_MQTT_BROKER_URL` | Host-machine Mosquitto address |
| `MQTT_TOPIC_NAMESPACE` | MQTT topic prefix unique to this project |
| `MQTT_QOS` | MQTT delivery quality, normally `1` |
| `HTTP_ADDR` | HTTP listen address, normally `:8080` |
| `ALLOWED_ORIGINS` | Browser origins allowed by the application |
| `API_KEY` | Optional API authentication key |
| `LOG_LEVEL` | `debug`, `info`, `warn`, or `error` |

Local Go execution loads `.env` automatically through `LoadDotEnv()` in `config.go`. Docker Compose passes environment variables directly to containers.

Example local database URL:

```dotenv
LOCAL_DATABASE_URL=postgres://iot:change-me@127.0.0.1:5433/iot?sslmode=disable
```

This means:

- `iot`: database username
- `change-me`: password
- `127.0.0.1:5433`: host machine address and Docker-published PostgreSQL port
- `iot`: database name
- `sslmode=disable`: TLS is disabled for local development

## The backend folder structure

```text
backend/
  cmd/
    migrate/       Runs database migrations
    server/        Starts the HTTP, MQTT, and WebSocket backend
  db/migrations/   SQL table and TimescaleDB migrations
  internal/
    config/        Environment loading and validation
    domain/        Core business types and rules
    dto/           JSON request and response shapes
    mqtt/          MQTT connection and subscription
    observability/ Prometheus metrics
    repository/    Database interface implementations
    service/       Business operations
    transport/api/ HTTP routes and middleware
    transport/ws/  WebSocket hub
```

Packages in Go are folders. Files in the same folder normally belong to the same package.

## Interfaces, repositories, and services

This project separates responsibilities:

- **Domain:** defines the core sensor and reading types.
- **Repository:** communicates with PostgreSQL.
- **Service:** applies business logic.
- **MQTT subscriber:** receives external sensor messages.
- **HTTP/WS transport:** communicates with browsers and API clients.

The flow is:

```text
Simulator
  -> MQTT
  -> backend subscriber
  -> ingest service
  -> PostgreSQL repositories
  -> REST/WebSocket response
  -> React frontend
```

Important files:

- `internal/service/ingest.go`: validates and stores incoming readings.
- `internal/repository/postgres/device_repo.go`: inserts/updates devices and finds latest data.
- `internal/repository/postgres/reading_repo.go`: inserts readings and queries history.
- `internal/mqtt/subscriber.go`: receives MQTT messages and broadcasts live updates.
- `internal/transport/ws/hub.go`: manages connected browser WebSocket clients.

## HTTP routes

Routes are registered in:

```text
backend/cmd/server/main.go
```

| Route | Purpose |
|---|---|
| `GET /healthz` | Simple backend health response |
| `GET /metrics` | Prometheus metrics |
| `GET /ws` | WebSocket live telemetry stream |
| `GET /api/v1/devices` | Return registered devices |
| `GET /api/v1/devices/{id}/readings` | Return sensor history |

Example:

```bash
curl http://localhost:8080/healthz
curl http://localhost:8080/api/v1/devices
```

## Context

Go uses `context.Context` for deadlines and cancellation.

In this project, it is used to:

- cancel database operations when the process stops;
- stop MQTT connections;
- stop HTTP shutdown cleanly;
- prevent workers from continuing after termination;
- set database and migration operation scopes.

The backend creates a cancellation context in `main.go` from operating-system interrupt signals.

## Goroutines and concurrency

A goroutine is a lightweight concurrent task. Go starts one with:

```go
go functionName()
```

The backend uses goroutines for:

- HTTP server shutdown waiting;
- HTTP server execution;
- simulator publishing loops;
- WebSocket client management.

Do not assume goroutines finish at a predictable order. Use context cancellation and wait groups where required.

## Errors

Go generally returns errors rather than throwing exceptions:

```go
value, err := function()
if err != nil {
    return err
}
```

The backend wraps errors with context:

```go
return fmt.Errorf("open database: %w", err)
```

This makes logs explain both the operation and the underlying error.

## JSON and DTOs

DTO means Data Transfer Object.

JSON must match the Go struct fields or JSON tags. DTO files convert MQTT/HTTP data into domain objects and API responses.

Relevant files:

- `internal/dto/telemetry.go`
- `internal/dto/rest.go`
- `internal/dto/liveevent.go`

## Migrations

Migrations create or change the database schema.

Run with Docker using:

```bash
docker compose up -d db mosquitto migrate
```

Or run manually after a local database is reachable:

```bash
cd backend
go run ./cmd/migrate
```

The migration entry point is:

```text
backend/cmd/migrate/main.go
```

It uses Goose and embedded SQL in:

```text
backend/db/migrations/
backend/db/migrations/embed.go
```

SQL migration files use `-- +goose Up` and `-- +goose Down` sections.

## MQTT in the backend

MQTT is a publish/subscribe message protocol.

- Simulator publishes readings.
- Backend subscribes to a topic.
- Mosquitto routes the message.
- The backend validates and stores the reading.

The backend subscribes using:

```text
backend/internal/mqtt/topic.go
backend/internal/mqtt/subscriber.go
```

The topic namespace is configured by `MQTT_TOPIC_NAMESPACE`.

If simulator and backend namespaces differ, the backend will not receive readings.

## Testing

Tests end with `_test.go`.

Run all backend tests:

```bash
cd backend
go test ./...
```

With race detection:

```bash
go test ./... -race
```

Test packages are located beside the code they test, for example:

- `internal/config/config_test.go`
- `internal/domain/reading_test.go`
- `internal/service/ingest_test.go`
- `internal/transport/ws/hub_test.go`

## Adding a new backend route

Typical steps:

1. Add a domain or DTO type if needed.
2. Add a repository method for database access.
3. Add a service method for business logic.
4. Register the route in `cmd/server/main.go`.
5. Add tests.
6. Restart the backend.

Example route location:

```text
backend/cmd/server/main.go
```

## Adding a database table

1. Create a new Goose SQL migration file in `backend/db/migrations/`.
2. Give it a sequential number.
3. Write Up and Down sections.
4. Reset or apply migrations.
5. Update repositories and domain types.

Reset local Docker data:

```bash
docker compose down -v
docker compose up -d db mosquitto migrate
```

## Local run commands

From the project root:

```bash
cd backend
go mod download
go run ./cmd/server
```

From the backend directory, the server should be visible at:

```text
http://localhost:8080/healthz
```

## Common beginner errors

### `go: cannot find main module`

Run the command from `backend/` or `simulator/`, not the repository root.

### `database URL is required`

Set `DATABASE_URL` or `LOCAL_DATABASE_URL`, and make sure `.env` exists at the project root.

### `password authentication failed`

Check:

- `.env` database password;
- PostgreSQL container environment;
- whether Docker and Windows PostgreSQL are competing for ports;
- whether the database volume contains old credentials.

### `address already in use`

Another process is already listening on port `8080`. Stop the duplicate server and run only one instance.

### `connect mqtt`

Confirm Mosquitto is running:

```bash
docker compose ps
```

Then confirm the broker URL and MQTT namespace match the simulator and backend.

## Daily workflow

1. Start Docker infrastructure.
2. Start the backend.
3. Start the simulator.
4. Start the frontend.
5. Open http://localhost:5173.
6. Change Go files.
7. Stop the Go process and restart it.
8. Run tests.
