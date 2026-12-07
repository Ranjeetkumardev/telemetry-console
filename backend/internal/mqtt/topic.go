// Package mqtt connects the backend to the MQTT broker.
//
// topic.go defines the topic layout and how to read a device id out of a
// topic. subscriber.go owns the broker connection.
package mqtt

import (
	"errors"
	"fmt"
	"strings"

	"iot/backend/internal/domain"
)

// Topic layout, shared with the simulator:
//
//	<namespace>/devices/<device_id>/telemetry
//
// The namespace is unique per user (public brokers are shared worldwide),
// so it comes from configuration and is not a constant here.
const (
	topicDevicesSegment  = "/devices/"
	topicTelemetrySuffix = "/telemetry"
)

// ErrUnexpectedTopic means a message arrived on a topic that does not match
// our layout. The broker should never deliver one, because we subscribe with
// a precise filter, so seeing it points to a bug or a hostile publisher.
//
// The error text never repeats the topic: it is attacker-controlled input.
// Callers log the topic themselves, as a structured field.
var ErrUnexpectedTopic = errors.New("unexpected topic")

// TelemetryFilter returns the subscription filter that matches the telemetry
// topic of every device in the namespace.
//
// "+" is MQTT's single-level wildcard: it matches exactly one topic segment,
// so this filter can never match "<namespace>/devices/a/b/telemetry".
func TelemetryFilter(namespace string) string {
	return namespace + topicDevicesSegment + "+" + topicTelemetrySuffix
}

// ParseDeviceID returns the device id carried in a telemetry topic.
//
// The id is untrusted: anyone who knows the namespace can publish to it. So
// it must pass the same format check as every other device id (no '/', '+'
// or '#'). The ingest service later compares it with the id inside the
// payload, so one device cannot write readings on behalf of another.
//
// The returned error wraps ErrUnexpectedTopic.
func ParseDeviceID(namespace, topic string) (string, error) {
	// The slash after the namespace is part of the prefix. Without it,
	// namespace "iot" would also match a topic that starts with "iot2/".
	prefix := namespace + topicDevicesSegment

	// CutPrefix / CutSuffix avoid manual slicing. With slicing, a short
	// topic like "<namespace>/devices/telemetry" would have the prefix and
	// the suffix overlap, and topic[len(prefix):len(topic)-len(suffix)]
	// would panic with "slice bounds out of range".
	rest, ok := strings.CutPrefix(topic, prefix)
	if !ok {
		return "", fmt.Errorf("%w: outside the %q namespace", ErrUnexpectedTopic, namespace)
	}
	id, ok := strings.CutSuffix(rest, topicTelemetrySuffix)
	if !ok {
		return "", fmt.Errorf("%w: not a telemetry topic", ErrUnexpectedTopic)
	}

	// Whatever sits between the two parts is the id. ValidateDeviceID rejects
	// the empty string, a nested path ("a/b") and the wildcards '+' and '#'.
	if err := domain.ValidateDeviceID(id); err != nil {
		return "", fmt.Errorf("%w: %w", ErrUnexpectedTopic, err)
	}
	return id, nil
}
