package dto

import (
	"time"

	"iot/backend/internal/domain"
)

// Location is a GPS position in the JSON we send out.
type Location struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// ReadingPoint is one sample without the device id: the shape used inside
// history lists, where the device is already known from the response.
type ReadingPoint struct {
	Timestamp    time.Time `json:"timestamp"`
	TemperatureC float64   `json:"temperature_c"`
	HumidityPct  float64   `json:"humidity_pct"`
}

// DeviceResponse is one device with its newest reading (for the map).
// Latest is null in JSON when the device has no reading in the window.
type DeviceResponse struct {
	DeviceID  string        `json:"device_id"`
	Location  Location      `json:"location"`
	FirstSeen time.Time     `json:"first_seen"`
	LastSeen  time.Time     `json:"last_seen"`
	Latest    *ReadingPoint `json:"latest"` // pointer so "no reading" becomes JSON null
}

// DevicesResponse is the body of GET /api/v1/devices.
type DevicesResponse struct {
	Devices []DeviceResponse `json:"devices"`
}

// ReadingsResponse is the body of GET /api/v1/devices/{id}/readings.
// Readings are ordered oldest first, which is what a line chart wants.
type ReadingsResponse struct {
	DeviceID string         `json:"device_id"`
	From     time.Time      `json:"from"`
	To       time.Time      `json:"to"`
	Readings []ReadingPoint `json:"readings"`
}

// NewDevicesResponse converts domain snapshots to the REST body.
// The slice is always allocated, so an empty result is "[]" and not "null"
// (frontend code can call .map() on it without a nil check).
func NewDevicesResponse(snapshots []domain.DeviceSnapshot) DevicesResponse {
	// Pre-size the slice: we know the final length, so no re-allocation.
	devices := make([]DeviceResponse, 0, len(snapshots))
	for _, s := range snapshots {
		d := DeviceResponse{
			DeviceID: s.ID,
			Location: Location{Latitude: s.Latitude, Longitude: s.Longitude},
			// The database may hand back local-zone times; the API always speaks UTC.
			FirstSeen: s.FirstSeen.UTC(),
			LastSeen:  s.LastSeen.UTC(),
		}
		// Latest stays nil (JSON null) for a device with no recent reading.
		if s.Latest != nil {
			point := newReadingPoint(*s.Latest)
			d.Latest = &point
		}
		devices = append(devices, d)
	}
	return DevicesResponse{Devices: devices}
}

// NewReadingsResponse converts a history query result to the REST body.
// from and to echo the window that was actually queried, so the chart
// can set its x-axis without guessing.
func NewReadingsResponse(deviceID string, from, to time.Time, readings []domain.Reading) ReadingsResponse {
	points := make([]ReadingPoint, 0, len(readings)) // never nil, see NewDevicesResponse
	for _, r := range readings {
		points = append(points, newReadingPoint(r))
	}
	return ReadingsResponse{
		DeviceID: deviceID,
		From:     from.UTC(),
		To:       to.UTC(),
		Readings: points,
	}
}

// newReadingPoint is shared by the REST and live-event mappers, so a
// reading is rendered the same way everywhere.
func newReadingPoint(r domain.Reading) ReadingPoint {
	return ReadingPoint{
		Timestamp:    r.Timestamp.UTC(),
		TemperatureC: r.TemperatureC,
		HumidityPct:  r.HumidityPct,
	}
}
