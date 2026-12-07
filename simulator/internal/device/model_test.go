package device

import (
	"math"
	"math/rand/v2"
	"testing"
)

func TestModelChangesSmoothly(t *testing.T) {
	m := NewModel(rand.New(rand.NewPCG(42, 1)))
	prevTemp, prevHum := m.Next()
	for i := 0; i < 10_000; i++ {
		temp, hum := m.Next()
		if d := math.Abs(temp - prevTemp); d > 1.5 {
			t.Fatalf("step %d: temperature jumped %.2f C", i, d)
		}
		if d := math.Abs(hum - prevHum); d > 5 {
			t.Fatalf("step %d: humidity jumped %.2f %%", i, d)
		}
		prevTemp, prevHum = temp, hum
	}
}

func TestModelHumidityStaysInRange(t *testing.T) {
	m := NewModel(rand.New(rand.NewPCG(9, 9)))
	for i := 0; i < 50_000; i++ {
		if _, hum := m.Next(); hum < 0 || hum > 100 {
			t.Fatalf("step %d: humidity %.2f out of range", i, hum)
		}
	}
}

func TestModelRevertsToMean(t *testing.T) {
	m := NewModel(rand.New(rand.NewPCG(3, 3)))
	m.temp = m.tempMean + 15 // force it far from the baseline
	for i := 0; i < 2000; i++ {
		m.Next()
	}
	if d := math.Abs(m.temp - m.tempMean); d > 4 {
		t.Fatalf("temperature still %.2f C from its mean after 2000 steps", d)
	}
}

func TestModelIsDeterministicForSeed(t *testing.T) {
	a := NewModel(rand.New(rand.NewPCG(7, 7)))
	b := NewModel(rand.New(rand.NewPCG(7, 7)))
	for i := 0; i < 100; i++ {
		at, ah := a.Next()
		bt, bh := b.Next()
		if at != bt || ah != bh {
			t.Fatalf("step %d diverged for identical seeds", i)
		}
	}
}
