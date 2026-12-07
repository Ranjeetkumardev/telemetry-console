// Package dto holds the wire formats: the JSON we receive from devices
// over MQTT and the JSON we send to browsers (REST and WebSocket).
//
// Keeping these separate from the domain types means a change to the
// public JSON contract never forces a change to the business model.
package dto

import (
	"encoding/json"
	"fmt"
	"time"

	"iot/backend/internal/domain"
)

// MaxTelemetryBytes caps the payload we are willing to parse. A real
// reading is about 150 bytes; anything this large is a bug or an attack.
const MaxTelemetryBytes = 4 * 1024

// telemetryPayload is the JSON a device publishes (see the assignment spec).
//
// The numeric fields are pointers on purpose. With plain float64, a missing
// "temperature_c" decodes to 0 and would be stored as a real 0 °C reading.
// A nil pointer lets us tell "missing" apart from "zero". The same applies
// to location: (0, 0) is a valid coordinate, so a missing one must not
// silently become it.
type telemetryPayload struct {
	DeviceID     string           `json:"device_id"`
	Timestamp    time.Time        `json:"timestamp"` // zero value = missing; domain.Validate rejects it
	TemperatureC *float64         `json:"temperature_c"`
	HumidityPct  *float64         `json:"humidity_pct"`
	Location     *locationPayload `json:"location"`
}

type locationPayload struct {
	Latitude  *float64 `json:"latitude"`
	Longitude *float64 `json:"longitude"`
}

// DecodeTelemetry parses one MQTT payload into a domain.Reading.
//
// It checks the SHAPE only: valid JSON, size limit, required fields present.
// The VALUE rules (ranges, timestamp window, id format) live in
// domain.Reading.Validate, so they exist in exactly one place.
//
// Unknown extra fields are ignored: the spec says "at minimum" these fields,
// so a device may send more. Every returned error wraps
// domain.ErrInvalidReading.
func DecodeTelemetry(data []byte) (domain.Reading, error) {
	// Check the size BEFORE parsing, so an oversized message
	// never costs us any parsing work.
	if len(data) > MaxTelemetryBytes {
		return domain.Reading{}, invalid(fmt.Sprintf("payload larger than %d bytes", MaxTelemetryBytes))
	}

	// json.Unmarshal also rejects trailing garbage after the JSON value,
	// and a wrong type (e.g. "temperature_c": "hot") or a timestamp that is
	// not RFC 3339 fails right here.
	var p telemetryPayload
	if err := json.Unmarshal(data, &p); err != nil {
		return domain.Reading{}, invalid("malformed JSON: " + err.Error())
	}

	// Required-field checks. A nil pointer means the field was absent
	// or explicitly null in the payload.
	switch {
	case p.TemperatureC == nil:
		return domain.Reading{}, invalid("temperature_c is required")
	case p.HumidityPct == nil:
		return domain.Reading{}, invalid("humidity_pct is required")
	case p.Location == nil || p.Location.Latitude == nil || p.Location.Longitude == nil:
		return domain.Reading{}, invalid("location.latitude and location.longitude are required")
	}

	// Safe to dereference now: every pointer was checked above.
	return domain.Reading{
		DeviceID: p.DeviceID,
		// Normalise to UTC so the rest of the system never has to think
		// about time zones (a device may send "+05:30").
		Timestamp:    p.Timestamp.UTC(),
		TemperatureC: *p.TemperatureC,
		HumidityPct:  *p.HumidityPct,
		Latitude:     *p.Location.Latitude,
		Longitude:    *p.Location.Longitude,
	}, nil
}

// invalid builds an error that wraps domain.ErrInvalidReading, so callers
// can classify it with errors.Is without matching on text.
func invalid(msg string) error {
	return fmt.Errorf("%w: %s", domain.ErrInvalidReading, msg)
}
