package device

import (
	"context"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"sync"
	"time"

	"iot/simulator/internal/config"
)

type Fleet struct {
	devices []*Device
}

// NewFleet creates count devices (sensor-001, sensor-002, ...). Each gets
// its own random source, because *rand.Rand is not goroutine-safe.
func NewFleet(count int, box config.BoundingBox, seed uint64) *Fleet {
	locations := []Location{
		{Latitude: 28.6139, Longitude: 77.2090}, // New Delhi
		{Latitude: 19.0760, Longitude: 72.8777}, // Mumbai
		{Latitude: 12.9716, Longitude: 77.5946}, // Bengaluru
		{Latitude: 13.0827, Longitude: 80.2707}, // Chennai
		{Latitude: 22.5726, Longitude: 88.3639}, // Kolkata
	}

	devices := make([]*Device, 0, count)
	for i := 1; i <= count; i++ {
		rng := rand.New(rand.NewPCG(seed, uint64(i)))
		id := fmt.Sprintf("sensor-%03d", i)
		location := RandomLocation(rng, box)
		if i <= len(locations) {
			location = locations[i-1]
		}
		devices = append(devices, New(id, location, NewModel(rng)))
	}
	return &Fleet{devices: devices}
}

func (f *Fleet) Devices() []*Device { return f.devices }

// Run starts one goroutine per device and blocks until ctx is cancelled and
// every goroutine has returned, so shutdown is clean.
func (f *Fleet) Run(ctx context.Context, interval time.Duration, publish PublishFunc, log *slog.Logger) {
	var wg sync.WaitGroup
	for _, d := range f.devices {
		wg.Add(1)
		go func(d *Device) {
			defer wg.Done()
			d.run(ctx, interval, publish, log)
		}(d)
	}
	wg.Wait()
}
