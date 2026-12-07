package publisher

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"

	"iot/simulator/internal/dto"
)

const publishTimeout = 4 * time.Second

// Publisher owns one MQTT connection shared by all devices
// (the paho client is safe for concurrent use).
type Publisher struct {
	client    mqtt.Client
	namespace string
	qos       byte
}

func New(brokerURL, namespace string, qos byte, log *slog.Logger) *Publisher {
	opts := mqtt.NewClientOptions().
		AddBroker(brokerURL).
		// Public brokers drop a client when another uses the same ID,
		// so the ID gets a random suffix.
		SetClientID(fmt.Sprintf("iot-simulator-%08x", rand.Uint32())).
		SetCleanSession(true).
		SetKeepAlive(30 * time.Second).
		SetAutoReconnect(true).
		SetConnectRetry(true). // keep trying if the broker is not up yet
		SetConnectRetryInterval(3 * time.Second).
		SetMaxReconnectInterval(15 * time.Second).
		SetOnConnectHandler(func(mqtt.Client) {
			log.Info("mqtt connected", "broker", brokerURL)
		}).
		SetConnectionLostHandler(func(_ mqtt.Client, err error) {
			log.Warn("mqtt connection lost", "error", err)
		})

	return &Publisher{client: mqtt.NewClient(opts), namespace: namespace, qos: qos}
}

// Connect blocks until connected or ctx is cancelled. Because of
// SetConnectRetry it keeps retrying while the broker is unavailable.
func (p *Publisher) Connect(ctx context.Context) error {
	token := p.client.Connect()
	select {
	case <-token.Done():
		return token.Error()
	case <-ctx.Done():
		p.client.Disconnect(0)
		return ctx.Err()
	}
}

// Publish sends one reading to <namespace>/devices/<device_id>/telemetry.
func (p *Publisher) Publish(ctx context.Context, reading dto.Telemetry) error {
	payload, err := json.Marshal(reading)
	if err != nil {
		return fmt.Errorf("marshal telemetry: %w", err)
	}

	topic := p.topicFor(reading.DeviceID)
	token := p.client.Publish(topic, p.qos, false, payload)

	timer := time.NewTimer(publishTimeout)
	defer timer.Stop()

	select {
	case <-token.Done():
		if err := token.Error(); err != nil {
			return fmt.Errorf("publish to %s: %w", topic, err)
		}
		return nil
	case <-timer.C:
		return fmt.Errorf("publish to %s: not acknowledged within %s", topic, publishTimeout)
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (p *Publisher) topicFor(deviceID string) string {
	return fmt.Sprintf("%s/devices/%s/telemetry", p.namespace, deviceID)
}

// Close waits briefly for in-flight messages, then disconnects.
func (p *Publisher) Close() {
	p.client.Disconnect(250)
}
