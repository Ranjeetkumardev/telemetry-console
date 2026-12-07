package domain

import (
	"fmt"
	"time"
)

const (
	// RetentionWindow must match the retention policy in migration 00002.
	// Older readings would be dropped by the database anyway, so we reject
	// them up front instead of storing data that disappears at once.
	RetentionWindow = 7 * 24 * time.Hour

	// MaxFutureSkew tolerates small clock differences between a device
	// and the server, but rejects timestamps from the far future.
	MaxFutureSkew = 5 * time.Minute
)

// Limits for the values we accept. The temperature range is wide on
// purpose: it catches garbage (unit mix-ups, corrupted payloads), not
// real weather. Humidity, latitude and longitude are physical bounds.
const (
	minTemperatureC = -90.0
	maxTemperatureC = 150.0
	maxHumidityPct  = 100.0
	maxLatitude     = 90.0
	maxLongitude    = 180.0
)

// Reading is one telemetry sample from a device.
type Reading struct {
	DeviceID     string
	Timestamp    time.Time
	TemperatureC float64
	HumidityPct  float64
	Latitude     float64
	Longitude    float64
}

// Validate checks every field and returns the first problem found.
// The error always wraps ErrInvalidReading. The current time is passed in
// (instead of calling time.Now here) so tests are deterministic.
func (r Reading) Validate(now time.Time) error {
	// Identity first: a reading without a valid device id is meaningless.
	if err := ValidateDeviceID(r.DeviceID); err != nil {
		// Both sentinels stay matchable with errors.Is.
		return fmt.Errorf("%w: %w", ErrInvalidReading, err)
	}

	// --- Timestamp rules ---
	// A zero time means the field was missing in the payload.
	if r.Timestamp.IsZero() {
		return fmt.Errorf("%w: timestamp is required", ErrInvalidReading)
	}
	// Too far in the future: broken device clock (or a spoofed message).
	if r.Timestamp.After(now.Add(MaxFutureSkew)) {
		return fmt.Errorf("%w: timestamp is in the future", ErrInvalidReading)
	}
	// Too old: the database retention policy would delete it immediately.
	if r.Timestamp.Before(now.Add(-RetentionWindow)) {
		return fmt.Errorf("%w: timestamp is older than the retention window", ErrInvalidReading)
	}

	// --- Value rules ---
	if !within(r.TemperatureC, minTemperatureC, maxTemperatureC) {
		return fmt.Errorf("%w: temperature_c must be between %.0f and %.0f", ErrInvalidReading, minTemperatureC, maxTemperatureC)
	}
	if !within(r.HumidityPct, 0, maxHumidityPct) {
		return fmt.Errorf("%w: humidity_pct must be between 0 and %.0f", ErrInvalidReading, maxHumidityPct)
	}
	if !within(r.Latitude, -maxLatitude, maxLatitude) {
		return fmt.Errorf("%w: latitude must be between -%.0f and %.0f", ErrInvalidReading, maxLatitude, maxLatitude)
	}
	if !within(r.Longitude, -maxLongitude, maxLongitude) {
		return fmt.Errorf("%w: longitude must be between -%.0f and %.0f", ErrInvalidReading, maxLongitude, maxLongitude)
	}
	return nil
}

// within reports whether v is in the closed range [lo, hi].
// Every comparison with NaN is false, so NaN is rejected automatically,
// and so are the infinities. No separate math.IsNaN/IsInf checks needed.
func within(v, lo, hi float64) bool {
	return v >= lo && v <= hi
}
