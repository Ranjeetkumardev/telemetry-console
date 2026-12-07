package device

import (
	"math/rand/v2"
	"testing"

	"iot/simulator/internal/config"
)

var testBox = config.BoundingBox{MinLat: 8.4, MaxLat: 35.5, MinLon: 68.7, MaxLon: 97.25}

func TestRandomLocationStaysInsideBox(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	for i := 0; i < 10_000; i++ {
		loc := RandomLocation(rng, testBox)
		if loc.Latitude < testBox.MinLat || loc.Latitude > testBox.MaxLat ||
			loc.Longitude < testBox.MinLon || loc.Longitude > testBox.MaxLon {
			t.Fatalf("location %+v outside box %+v", loc, testBox)
		}
	}
}

func TestRandomLocationIsDeterministicForSeed(t *testing.T) {
	a := RandomLocation(rand.New(rand.NewPCG(5, 5)), testBox)
	b := RandomLocation(rand.New(rand.NewPCG(5, 5)), testBox)
	if a != b {
		t.Fatalf("same seed gave different locations: %+v vs %+v", a, b)
	}
}
