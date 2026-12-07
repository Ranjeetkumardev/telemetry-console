package device

import (
	"math/rand/v2"

	"iot/simulator/internal/config"
)

type Location struct {
	Latitude  float64
	Longitude float64
}

// RandomLocation picks a fixed point inside the bounding box, rounded to
// 4 decimals (about 11 m). Clamping guards against rounding past an edge.
func RandomLocation(rng *rand.Rand, box config.BoundingBox) Location {
	lat := box.MinLat + rng.Float64()*(box.MaxLat-box.MinLat)
	lon := box.MinLon + rng.Float64()*(box.MaxLon-box.MinLon)
	return Location{
		Latitude:  clamp(round(lat, 4), box.MinLat, box.MaxLat),
		Longitude: clamp(round(lon, 4), box.MinLon, box.MaxLon),
	}
}
