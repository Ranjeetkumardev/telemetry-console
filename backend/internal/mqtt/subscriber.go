package mqtt

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	paho "github.com/eclipse/paho.mqtt.golang"

	"iot/backend/internal/dto"
	"iot/backend/internal/observability"
	"iot/backend/internal/service"
	"iot/backend/internal/transport/ws"
)

type Subscriber struct {
	client    paho.Client
	namespace string
	qos       byte
	ingest    *service.IngestService
	hub       *ws.Hub
	metrics   *observability.Metrics
	log       *slog.Logger
}

func NewSubscriber(brokerURL, namespace string, qos byte, ingest *service.IngestService, hub *ws.Hub, metrics *observability.Metrics, log *slog.Logger) *Subscriber {
	opts := paho.NewClientOptions().AddBroker(brokerURL).SetClientID("iot-backend").SetAutoReconnect(true)
	return &Subscriber{client: paho.NewClient(opts), namespace: namespace, qos: qos, ingest: ingest, hub: hub, metrics: metrics, log: log}
}

func (s *Subscriber) Connect(ctx context.Context) error {
	token := s.client.Connect()
	select {
	case <-token.Done():
		return token.Error()
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *Subscriber) Subscribe(ctx context.Context) error {
	token := s.client.Subscribe(TelemetryFilter(s.namespace), s.qos, func(_ paho.Client, msg paho.Message) {
		topicID, err := ParseDeviceID(s.namespace, msg.Topic())
		if err != nil {
			s.metrics.MessagesReceived.WithLabelValues("bad_topic").Inc()
			s.log.Warn("unexpected mqtt topic")
			return
		}
		reading, err := dto.DecodeTelemetry(msg.Payload())
		if err != nil {
			s.metrics.MessagesReceived.WithLabelValues("invalid_payload").Inc()
			s.log.Warn("invalid telemetry", "error", err)
			return
		}
		inserted, err := s.ingest.Ingest(ctx, topicID, reading, time.Now())
		if err != nil {
			s.metrics.MessagesReceived.WithLabelValues("rejected").Inc()
			s.log.Warn("telemetry rejected", "error", err)
			return
		}
		if inserted {
			s.metrics.ReadingsStored.WithLabelValues("stored").Inc()
			payload, _ := json.Marshal(dto.NewLiveEvent(reading))
			s.hub.Broadcast(payload)
		} else {
			s.metrics.ReadingsStored.WithLabelValues("duplicate").Inc()
		}
		s.metrics.MessagesReceived.WithLabelValues("accepted").Inc()
	})
	select {
	case <-token.Done():
		return token.Error()
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *Subscriber) Close() { s.client.Disconnect(250) }
