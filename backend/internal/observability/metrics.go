package observability

import (
	"github.com/prometheus/client_golang/prometheus"
)

type Metrics struct {
	MessagesReceived *prometheus.CounterVec
	ReadingsStored   *prometheus.CounterVec
	HistoryQueries   prometheus.Counter
}

func NewMetrics(reg prometheus.Registerer) *Metrics {
	m := &Metrics{
		MessagesReceived: prometheus.NewCounterVec(prometheus.CounterOpts{Name: "mqtt_messages_received_total", Help: "MQTT messages received"}, []string{"result"}),
		ReadingsStored:   prometheus.NewCounterVec(prometheus.CounterOpts{Name: "readings_stored_total", Help: "Telemetry readings stored"}, []string{"result"}),
		HistoryQueries:   prometheus.NewCounter(prometheus.CounterOpts{Name: "history_queries_total", Help: "Device history queries"}),
	}
	reg.MustRegister(m.MessagesReceived, m.ReadingsStored, m.HistoryQueries)
	return m
}
