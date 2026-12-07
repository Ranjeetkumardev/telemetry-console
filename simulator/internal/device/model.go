package device

import (
	"math"
	"math/rand/v2"
)

// Mean-reverting random walk (a discretised Ornstein-Uhlenbeck process).
// Each step moves a little, with a pull back toward a per-device baseline,
// so values drift smoothly instead of jumping between unrelated randoms.
const (
	tempReversion   = 0.02 // pull toward the baseline per step
	tempNoise       = 0.12 // std dev of the random push, in degrees C
	humReversion    = 0.02
	humNoise        = 0.30 // std dev of the random push, in % RH
	humTempCoupling = 1.5  // humidity falls when temperature rises
)

// Model holds the state of one sensor. It is NOT safe for concurrent use:
// each device owns its model and its own *rand.Rand.
type Model struct {
	rng      *rand.Rand
	temp     float64
	hum      float64
	tempMean float64
	humMean  float64
}

func NewModel(rng *rand.Rand) *Model {
	tempMean := 18 + rng.Float64()*14 // 18..32 C
	humMean := 40 + rng.Float64()*30  // 40..70 %
	return &Model{
		rng:      rng,
		temp:     tempMean,
		hum:      humMean,
		tempMean: tempMean,
		humMean:  humMean,
	}
}

// Next advances the model one step and returns temperature (C) and
// relative humidity (%).
func (m *Model) Next() (tempC, humidityPct float64) {
	prev := m.temp
	m.temp += tempReversion*(m.tempMean-m.temp) + tempNoise*m.rng.NormFloat64()
	dTemp := m.temp - prev

	m.hum += humReversion*(m.humMean-m.hum) + humNoise*m.rng.NormFloat64() - humTempCoupling*dTemp
	m.hum = clamp(m.hum, 0, 100)

	return m.temp, m.hum
}

func clamp(v, lo, hi float64) float64 {
	return math.Min(math.Max(v, lo), hi)
}
