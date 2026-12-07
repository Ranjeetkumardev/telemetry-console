package dto

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"iot/backend/internal/domain"
)

// specPayload is the exact example from the assignment.
const specPayload = `{
  "device_id": "sensor-001",
  "timestamp": "2026-12-01T09:15:00Z",
  "temperature_c": 24.6,
  "humidity_pct": 58.2,
  "location": {"latitude": 12.9716, "longitude": 77.5946}
}`

// TestDecodeTelemetry_SpecPayload: The example payload from the assignment must decode exactly.
func TestDecodeTelemetry_SpecPayload(t *testing.T) {
	got, err := DecodeTelemetry([]byte(specPayload))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := domain.Reading{
		DeviceID:     "sensor-001",
		Timestamp:    time.Date(2026, 12, 1, 9, 15, 0, 0, time.UTC),
		TemperatureC: 24.6,
		HumidityPct:  58.2,
		Latitude:     12.9716,
		Longitude:    77.5946,
	}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

// TestDecodeTelemetry_AcceptsZeroValuesAndExtraFields: Regression test for the pointer fields: 0 is a value, not "missing".
func TestDecodeTelemetry_AcceptsZeroValuesAndExtraFields(t *testing.T) {
	// 0 °C, 0 % and (0, 0) are real values and must not be mistaken for "missing".
	payload := `{"device_id":"s1","timestamp":"2026-12-01T09:15:00Z",
		"temperature_c":0,"humidity_pct":0,"location":{"latitude":0,"longitude":0},
		"battery_pct":87}`

	got, err := DecodeTelemetry([]byte(payload))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.TemperatureC != 0 || got.HumidityPct != 0 || got.Latitude != 0 || got.Longitude != 0 {
		t.Errorf("zero values were not preserved: %+v", got)
	}
}

// TestDecodeTelemetry_NormalisesTimestampToUTC: A device may send a local offset; the system always stores UTC.
func TestDecodeTelemetry_NormalisesTimestampToUTC(t *testing.T) {
	payload := strings.Replace(specPayload, "2026-12-01T09:15:00Z", "2026-12-01T14:45:00+05:30", 1)

	got, err := DecodeTelemetry([]byte(payload))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Timestamp.Location() != time.UTC || got.Timestamp.Hour() != 9 || got.Timestamp.Minute() != 15 {
		t.Errorf("timestamp = %v, want 09:15 UTC", got.Timestamp)
	}
}

// TestDecodeTelemetry_Invalid: Every way a payload can be broken must produce an error that wraps
// ErrInvalidReading (so the subscriber can count and drop it).
func TestDecodeTelemetry_Invalid(t *testing.T) {
	tests := []struct {
		name    string
		payload string
		wantMsg string
	}{
		{"empty payload", ``, "malformed JSON"},
		{"not json", `hello`, "malformed JSON"},
		{"json null", `null`, "temperature_c is required"},
		{"wrong type", `{"temperature_c":"hot"}`, "malformed JSON"},
		{"bad timestamp format", strings.Replace(specPayload, "2026-12-01T09:15:00Z", "yesterday", 1), "malformed JSON"},
		{"missing temperature", `{"humidity_pct":50,"location":{"latitude":1,"longitude":1}}`, "temperature_c is required"},
		{"null temperature", `{"temperature_c":null,"humidity_pct":50,"location":{"latitude":1,"longitude":1}}`, "temperature_c is required"},
		{"missing humidity", `{"temperature_c":20,"location":{"latitude":1,"longitude":1}}`, "humidity_pct is required"},
		{"missing location", `{"temperature_c":20,"humidity_pct":50}`, "location"},
		{"missing longitude", `{"temperature_c":20,"humidity_pct":50,"location":{"latitude":1}}`, "location"},
		{"payload too large", `{"device_id":"` + strings.Repeat("a", MaxTelemetryBytes) + `"}`, "larger than"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := DecodeTelemetry([]byte(tc.payload))
			if !errors.Is(err, domain.ErrInvalidReading) {
				t.Fatalf("error = %v, want it to wrap ErrInvalidReading", err)
			}
			if !strings.Contains(err.Error(), tc.wantMsg) {
				t.Errorf("error = %q, want it to mention %q", err, tc.wantMsg)
			}
		})
	}
}

// The tests below pin the exact JSON the frontend will depend on.

func TestNewLiveEvent_JSONShape(t *testing.T) {
	reading := domain.Reading{
		DeviceID:     "sensor-001",
		Timestamp:    time.Date(2026, 12, 1, 9, 15, 0, 0, time.UTC),
		TemperatureC: 24.6,
		HumidityPct:  58.2,
		Latitude:     12.9716,
		Longitude:    77.5946,
	}

	got, err := json.Marshal(NewLiveEvent(reading))
	if err != nil {
		t.Fatal(err)
	}

	want := `{"type":"reading","data":{"device_id":"sensor-001","timestamp":"2026-12-01T09:15:00Z",` +
		`"temperature_c":24.6,"humidity_pct":58.2,"location":{"latitude":12.9716,"longitude":77.5946}}}`
	if string(got) != want {
		t.Errorf("live event JSON =\n%s\nwant\n%s", got, want)
	}
}

// TestNewDevicesResponse: Pins the exact REST JSON, including "latest": null for a device
// without a recent reading.
func TestNewDevicesResponse(t *testing.T) {
	seen := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	latest := domain.Reading{
		DeviceID:     "sensor-001",
		Timestamp:    seen.Add(time.Minute),
		TemperatureC: 21.5,
		HumidityPct:  60,
	}
	snapshots := []domain.DeviceSnapshot{
		{
			Device: domain.Device{ID: "sensor-001", Latitude: 12.9, Longitude: 77.5, FirstSeen: seen, LastSeen: seen.Add(time.Minute)},
			Latest: &latest,
		},
		{
			Device: domain.Device{ID: "sensor-002", Latitude: 28.6, Longitude: 77.2, FirstSeen: seen, LastSeen: seen},
			Latest: nil, // no reading inside the retention window
		},
	}

	got, err := json.Marshal(NewDevicesResponse(snapshots))
	if err != nil {
		t.Fatal(err)
	}

	want := `{"devices":[` +
		`{"device_id":"sensor-001","location":{"latitude":12.9,"longitude":77.5},` +
		`"first_seen":"2026-12-01T09:00:00Z","last_seen":"2026-12-01T09:01:00Z",` +
		`"latest":{"timestamp":"2026-12-01T09:01:00Z","temperature_c":21.5,"humidity_pct":60}},` +
		`{"device_id":"sensor-002","location":{"latitude":28.6,"longitude":77.2},` +
		`"first_seen":"2026-12-01T09:00:00Z","last_seen":"2026-12-01T09:00:00Z","latest":null}]}`
	if string(got) != want {
		t.Errorf("devices JSON =\n%s\nwant\n%s", got, want)
	}
}

// TestEmptyCollectionsMarshalAsArrays: An empty list must be [] and not null, or frontend .map() calls break.
func TestEmptyCollectionsMarshalAsArrays(t *testing.T) {
	devices, _ := json.Marshal(NewDevicesResponse(nil))
	if string(devices) != `{"devices":[]}` {
		t.Errorf("empty devices = %s, want an empty array, not null", devices)
	}

	from := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	readings, _ := json.Marshal(NewReadingsResponse("sensor-001", from, from.Add(time.Hour), nil))
	want := `{"device_id":"sensor-001","from":"2026-12-01T09:00:00Z","to":"2026-12-01T10:00:00Z","readings":[]}`
	if string(readings) != want {
		t.Errorf("empty readings = %s, want %s", readings, want)
	}
}
