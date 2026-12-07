package domain

import (
	"fmt"
	"time"
)

// MaxDeviceIDLen keeps ids short enough for topics, logs and URLs.
const MaxDeviceIDLen = 64

// Device is a sensor that has reported at least once.
// Location is fixed per device, so we keep the most recent one we saw.
type Device struct {
	ID        string
	Latitude  float64
	Longitude float64
	FirstSeen time.Time
	LastSeen  time.Time
}

// DeviceSnapshot is a device together with its newest reading.
// It is what the map needs to draw a marker and its bubble.
// Latest is nil when the device has no reading in the retention window.
type DeviceSnapshot struct {
	Device // embedded: snapshot.ID, snapshot.Latitude, ... work directly
	Latest *Reading
}

// ValidateDeviceID allows letters, digits, '-' and '_' only.
//
// The id travels inside an MQTT topic and a URL path, so characters such
// as '/', '+' and '#' must never be accepted: they would break topic
// parsing or let a payload address another topic.
// The returned error wraps ErrInvalidDeviceID.
func ValidateDeviceID(id string) error {
	// Length check first: it is cheap and also rejects the empty string.
	if id == "" || len(id) > MaxDeviceIDLen {
		return fmt.Errorf("%w: must be 1-%d characters", ErrInvalidDeviceID, MaxDeviceIDLen)
	}

	// An allow-list (what is permitted) is safer than a deny-list
	// (what is forbidden): new dangerous characters are rejected by default.
	for _, c := range id {
		isAllowed := (c >= 'a' && c <= 'z') ||
			(c >= 'A' && c <= 'Z') ||
			(c >= '0' && c <= '9') ||
			c == '-' || c == '_'
		if !isAllowed {
			return fmt.Errorf("%w: only letters, digits, '-' and '_' are allowed", ErrInvalidDeviceID)
		}
	}
	return nil
}
