package dto

import "iot/backend/internal/domain"

// EventTypeReading marks a live event that carries a new reading.
// The "type" field lets the frontend add more event kinds later without
// breaking existing clients.
const EventTypeReading = "reading"

// LiveReading is the payload of a live event. It embeds ReadingPoint, so
// its fields appear flat in the JSON, in the same shape a device publishes.
type LiveReading struct {
	DeviceID     string   `json:"device_id"`
	ReadingPoint          // embedded: timestamp, temperature_c, humidity_pct
	Location     Location `json:"location"`
}

// LiveEvent is one message pushed over the WebSocket.
type LiveEvent struct {
	Type string      `json:"type"`
	Data LiveReading `json:"data"`
}

// NewLiveEvent wraps a freshly stored reading for the WebSocket.
// The hub marshals the event once and sends the same bytes to every client.
func NewLiveEvent(r domain.Reading) LiveEvent {
	return LiveEvent{
		Type: EventTypeReading,
		Data: LiveReading{
			DeviceID:     r.DeviceID,
			ReadingPoint: newReadingPoint(r),
			Location:     Location{Latitude: r.Latitude, Longitude: r.Longitude},
		},
	}
}
