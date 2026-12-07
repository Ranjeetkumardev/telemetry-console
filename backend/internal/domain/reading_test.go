package domain

import (
	"errors"
	"math"
	"strings"
	"testing"
	"time"
)

// fixedNow is the test clock, so the timestamp rules are deterministic.
var fixedNow = time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)

// validReading returns a reading that passes every rule.
func validReading() Reading {
	return Reading{
		DeviceID:     "sensor-001",
		Timestamp:    fixedNow,
		TemperatureC: 24.6,
		HumidityPct:  58.2,
		Latitude:     12.9716,
		Longitude:    77.5946,
	}
}

// TestReading_Validate_OK: Baseline: a well-formed reading passes. If this fails, every other
// result in this file is suspect.
func TestReading_Validate_OK(t *testing.T) {
	if err := validReading().Validate(fixedNow); err != nil {
		t.Fatalf("valid reading rejected: %v", err)
	}
}

// TestReading_Validate_Invalid: Each row breaks exactly one rule of an otherwise valid reading, so a
// failing row points at exactly one rule.
func TestReading_Validate_Invalid(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(r *Reading)
		wantMsg string
	}{
		{"empty device id", func(r *Reading) { r.DeviceID = "" }, "device id"},
		{"device id with slash", func(r *Reading) { r.DeviceID = "a/b" }, "device id"},
		{"device id with wildcard", func(r *Reading) { r.DeviceID = "sensor-#" }, "device id"},
		{"device id too long", func(r *Reading) { r.DeviceID = strings.Repeat("a", MaxDeviceIDLen+1) }, "device id"},
		{"zero timestamp", func(r *Reading) { r.Timestamp = time.Time{} }, "timestamp is required"},
		{"future timestamp", func(r *Reading) { r.Timestamp = fixedNow.Add(MaxFutureSkew + time.Minute) }, "future"},
		{"too old timestamp", func(r *Reading) { r.Timestamp = fixedNow.Add(-RetentionWindow - time.Minute) }, "retention"},
		{"temperature too high", func(r *Reading) { r.TemperatureC = 151 }, "temperature_c"},
		{"temperature NaN", func(r *Reading) { r.TemperatureC = math.NaN() }, "temperature_c"},
		{"temperature infinite", func(r *Reading) { r.TemperatureC = math.Inf(1) }, "temperature_c"},
		{"humidity negative", func(r *Reading) { r.HumidityPct = -0.1 }, "humidity_pct"},
		{"humidity over 100", func(r *Reading) { r.HumidityPct = 100.1 }, "humidity_pct"},
		{"latitude out of range", func(r *Reading) { r.Latitude = 91 }, "latitude"},
		{"longitude out of range", func(r *Reading) { r.Longitude = -181 }, "longitude"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := validReading()
			tc.mutate(&r)

			err := r.Validate(fixedNow)
			if !errors.Is(err, ErrInvalidReading) {
				t.Fatalf("error = %v, want it to wrap ErrInvalidReading", err)
			}
			if !strings.Contains(err.Error(), tc.wantMsg) {
				t.Errorf("error = %q, want it to mention %q", err, tc.wantMsg)
			}
		})
	}
}

// TestReading_Validate_BoundariesAreInclusive: Off-by-one guard: values exactly on a limit are valid.
func TestReading_Validate_BoundariesAreInclusive(t *testing.T) {
	r := validReading()
	r.TemperatureC = minTemperatureC
	r.HumidityPct = maxHumidityPct
	r.Latitude = -maxLatitude
	r.Longitude = maxLongitude
	r.Timestamp = fixedNow.Add(MaxFutureSkew)

	if err := r.Validate(fixedNow); err != nil {
		t.Fatalf("boundary values must be accepted, got: %v", err)
	}
}

// TestValidateDeviceID: Allowed ids pass; an id with '/' is rejected with ErrInvalidDeviceID.
func TestValidateDeviceID(t *testing.T) {
	for _, id := range []string{"sensor-001", "A_b-9", strings.Repeat("x", MaxDeviceIDLen)} {
		if err := ValidateDeviceID(id); err != nil {
			t.Errorf("ValidateDeviceID(%q) = %v, want nil", id, err)
		}
	}

	err := ValidateDeviceID("bad/id")
	if !errors.Is(err, ErrInvalidDeviceID) {
		t.Fatalf("error = %v, want ErrInvalidDeviceID", err)
	}
	// Used on its own (e.g. a URL path), it must not claim a reading is bad.
	if errors.Is(err, ErrInvalidReading) {
		t.Error("ValidateDeviceID alone must not wrap ErrInvalidReading")
	}
}

// TestReading_Validate_BadDeviceIDWrapsBothSentinels: A bad id inside a reading must match both sentinels, so callers can
// handle it either as a bad reading or as a bad id.
func TestReading_Validate_BadDeviceIDWrapsBothSentinels(t *testing.T) {
	r := validReading()
	r.DeviceID = "bad/id"

	err := r.Validate(fixedNow)
	if !errors.Is(err, ErrInvalidReading) || !errors.Is(err, ErrInvalidDeviceID) {
		t.Fatalf("error = %v, want it to match both ErrInvalidReading and ErrInvalidDeviceID", err)
	}
}
