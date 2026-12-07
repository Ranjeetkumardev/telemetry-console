package device

import (
	"context"
	"log/slog"
	"math"
	"time"

	"iot/simulator/internal/dto"
)

// PublishFunc sends one reading to the broker.
type PublishFunc func(ctx context.Context, reading dto.Telemetry) error

type Device struct {
	ID       string
	Location Location
	model    *Model
}

func New(id string, loc Location, model *Model) *Device {
	return &Device{ID: id, Location: loc, model: model}
}

// Sample advances the model and builds the payload for time now.
// The timestamp is truncated to whole seconds (UTC), matching the
// assignment's example and keeping (device_id, timestamp) unique.
func (d *Device) Sample(now time.Time) dto.Telemetry {
	temp, hum := d.model.Next()
	return dto.Telemetry{
		DeviceID:     d.ID,
		Timestamp:    now.UTC().Truncate(time.Second),
		TemperatureC: round(temp, 2),
		HumidityPct:  round(hum, 2),
		Location: dto.Location{
			Latitude:  d.Location.Latitude,
			Longitude: d.Location.Longitude,
		},
	}
}

// run publishes once immediately (so the map fills without waiting a full
// interval), then on every tick until ctx is cancelled.
func (d *Device) run(ctx context.Context, interval time.Duration, publish PublishFunc, log *slog.Logger) {
	log = log.With("device_id", d.ID)
	d.publishOnce(ctx, publish, log)

	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			d.publishOnce(ctx, publish, log)
		}
	}
}

func (d *Device) publishOnce(ctx context.Context, publish PublishFunc, log *slog.Logger) {
	reading := d.Sample(time.Now())
	if err := publish(ctx, reading); err != nil {
		if ctx.Err() != nil {
			return // shutting down, not a real failure
		}
		log.Warn("publish failed", "error", err)
		return
	}
	log.Debug("published", "temperature_c", reading.TemperatureC, "humidity_pct", reading.HumidityPct)
}

func round(v float64, places int) float64 {
	p := math.Pow10(places)
	return math.Round(v*p) / p
}
