// Package repository defines the persistence contracts the services depend on.
//
// Only interfaces live here. The PostgreSQL implementations are in the
// postgres sub-package, and tests use small in-memory fakes. Because the
// services see only these interfaces, swapping the database (or faking it
// in a unit test) never touches business logic.
package repository

import (
	"context"
	"time"

	"iot/backend/internal/domain"
)

// DeviceRepository stores and reads devices.
type DeviceRepository interface {
	// Upsert creates the device or updates it, and is safe to call for
	// every incoming message (so it must be cheap and idempotent).
	//
	// Merge rules when the device already exists:
	//   - location is replaced with the latest one received,
	//   - FirstSeen keeps the EARLIEST value ever seen,
	//   - LastSeen keeps the LATEST value ever seen.
	// Using earliest/latest (not "whatever arrived last") means a late or
	// out-of-order message can never move these timestamps the wrong way.
	Upsert(ctx context.Context, d domain.Device) error

	// ListWithLatest returns every device with its newest reading, ordered
	// by device id so the result is stable between calls.
	// Latest is nil for a device that has no reading in the retention window.
	ListWithLatest(ctx context.Context) ([]domain.DeviceSnapshot, error)

	// Exists reports whether a device id is known. The history endpoint
	// uses it to tell "unknown device" (404) apart from "no data yet" (empty list).
	Exists(ctx context.Context, id string) (bool, error)
}

// ReadingRepository stores and reads telemetry readings.
type ReadingRepository interface {
	// Insert stores one reading. It is idempotent on (device_id, timestamp):
	// MQTT QoS 1 can deliver the same message twice, and the second copy
	// must not create a second row.
	//
	// inserted is false when the row already existed. Callers use it to
	// avoid pushing a duplicate to live clients.
	Insert(ctx context.Context, r domain.Reading) (inserted bool, err error)

	// Range returns the readings of one device with from <= timestamp <= to,
	// ordered oldest first, and at most limit rows.
	// No rows is not an error: it returns an empty slice.
	Range(ctx context.Context, deviceID string, from, to time.Time, limit int) ([]domain.Reading, error)
}
