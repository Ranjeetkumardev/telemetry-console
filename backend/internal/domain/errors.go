// Package domain holds the core types and business rules.
// It imports nothing from the rest of the project (no HTTP, MQTT or SQL),
// so every other layer can depend on it without creating cycles.
package domain

import "errors"

// Sentinel errors. Callers check them with errors.Is, which lets the
// transport layer translate a business failure into the right response
// (HTTP status, log level, metric label) without parsing error text.
var (
	// ErrInvalidDeviceID means a device id has a bad format. It is separate
	// from ErrInvalidReading because ids also arrive outside readings
	// (for example in a URL path), where "invalid reading" would mislead.
	ErrInvalidDeviceID = errors.New("invalid device id")

	// ErrInvalidReading wraps every validation failure of a reading.
	ErrInvalidReading = errors.New("invalid reading")

	// ErrDeviceNotFound means the requested device id has never reported.
	ErrDeviceNotFound = errors.New("device not found")

	// ErrInvalidRange means a bad time range was requested for history.
	ErrInvalidRange = errors.New("invalid time range")
)
