package mqtt

import (
	"errors"
	"strings"
	"testing"

	"iot/backend/internal/domain"
)

// testNamespace has a slash on purpose: the real namespace looks like
// "iot-assessment/<uuid>", so the parser must handle a multi-level prefix.
const testNamespace = "iot-assessment/a7f3c91e"

// TestTelemetryFilter: The filter is what we subscribe to, so its exact text
// matters. "+" must sit where the device id goes, and nowhere else.
func TestTelemetryFilter(t *testing.T) {
	got := TelemetryFilter(testNamespace)
	want := "iot-assessment/a7f3c91e/devices/+/telemetry"
	if got != want {
		t.Fatalf("TelemetryFilter() = %q, want %q", got, want)
	}
}

// TestParseDeviceID_OK: Normal ids come back unchanged, including the
// shapes the validator allows (upper case, digits, '_', '-').
func TestParseDeviceID_OK(t *testing.T) {
	for _, id := range []string{"sensor-001", "sensor-005", "Sensor_9", "a", strings.Repeat("x", domain.MaxDeviceIDLen)} {
		t.Run(id, func(t *testing.T) {
			topic := testNamespace + "/devices/" + id + "/telemetry"
			got, err := ParseDeviceID(testNamespace, topic)
			if err != nil {
				t.Fatalf("ParseDeviceID(%q) error: %v", topic, err)
			}
			if got != id {
				t.Fatalf("ParseDeviceID(%q) = %q, want %q", topic, got, id)
			}
		})
	}
}

// TestParseDeviceID_Invalid: Every row is a topic we must refuse. All of them
// must wrap ErrUnexpectedTopic, so the caller has one error to check.
func TestParseDeviceID_Invalid(t *testing.T) {
	tests := []struct {
		name  string
		topic string
	}{
		{"empty topic", ""},
		{"other namespace", "someone-else/devices/sensor-001/telemetry"},
		{"namespace is only a prefix of another", "iot-assessment/a7f3c91e2/devices/sensor-001/telemetry"},
		{"missing devices segment", testNamespace + "/sensor-001/telemetry"},
		{"wrong last segment", testNamespace + "/devices/sensor-001/status"},
		{"trailing slash", testNamespace + "/devices/sensor-001/telemetry/"},
		{"empty id", testNamespace + "/devices//telemetry"},
		{"nested id", testNamespace + "/devices/a/b/telemetry"},
		{"single-level wildcard as id", testNamespace + "/devices/+/telemetry"},
		{"multi-level wildcard as id", testNamespace + "/devices/#/telemetry"},
		{"id with space", testNamespace + "/devices/sensor 001/telemetry"},
		{"id with non-ASCII letter", testNamespace + "/devices/sensör/telemetry"},
		{"id too long", testNamespace + "/devices/" + strings.Repeat("x", domain.MaxDeviceIDLen+1) + "/telemetry"},
		// Regression: prefix and suffix overlap in this topic. Naive slicing
		// (topic[len(prefix):len(topic)-len(suffix)]) panics on it.
		{"prefix and suffix overlap", testNamespace + "/devices/telemetry"},
		{"namespace only", testNamespace},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			id, err := ParseDeviceID(testNamespace, tc.topic)
			if err == nil {
				t.Fatalf("ParseDeviceID(%q) = %q, want an error", tc.topic, id)
			}
			if !errors.Is(err, ErrUnexpectedTopic) {
				t.Fatalf("error %q does not wrap ErrUnexpectedTopic", err)
			}
			if id != "" {
				t.Fatalf("returned id %q together with an error", id)
			}
		})
	}
}

// TestParseDeviceID_InvalidIDKeepsCause: When the id is the problem, the error
// also wraps domain.ErrInvalidDeviceID, so logs and metrics can tell a bad id
// apart from a wrong topic shape.
func TestParseDeviceID_InvalidIDKeepsCause(t *testing.T) {
	_, err := ParseDeviceID(testNamespace, testNamespace+"/devices/a b/telemetry")
	if !errors.Is(err, domain.ErrInvalidDeviceID) {
		t.Fatalf("error %q does not wrap domain.ErrInvalidDeviceID", err)
	}
}

// TestParseDeviceID_NeverEchoesTopic: The topic is attacker-controlled, so it
// must not leak into the error text (log bloat, log injection).
func TestParseDeviceID_NeverEchoesTopic(t *testing.T) {
	const marker = "ATTACKER-CONTROLLED"
	for _, topic := range []string{
		marker + "/devices/x/telemetry",
		testNamespace + "/devices/x/" + marker,
		testNamespace + "/devices/" + marker + "!/telemetry",
	} {
		_, err := ParseDeviceID(testNamespace, topic)
		if err == nil {
			t.Fatalf("ParseDeviceID(%q) succeeded, want an error", topic)
		}
		if strings.Contains(err.Error(), marker) {
			t.Fatalf("error %q repeats attacker input", err)
		}
	}
}

// TestFilterAndParseAgree: The filter and the parser must describe the same
// layout. Fill the filter's "+" with an id and the parser must give it back.
// This fails if someone changes one function and forgets the other.
func TestFilterAndParseAgree(t *testing.T) {
	const id = "sensor-042"
	topic := strings.Replace(TelemetryFilter(testNamespace), "+", id, 1)

	got, err := ParseDeviceID(testNamespace, topic)
	if err != nil {
		t.Fatalf("ParseDeviceID(%q) error: %v", topic, err)
	}
	if got != id {
		t.Fatalf("ParseDeviceID(%q) = %q, want %q", topic, got, id)
	}
}
