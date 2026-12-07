package config

import (
	"strings"
	"testing"
	"time"
)

func env(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func validEnv() map[string]string {
	return map[string]string{
		"MQTT_BROKER_URL":      "tcp://localhost:1883",
		"MQTT_TOPIC_NAMESPACE": "iot-assessment/test",
	}
}

func TestLoadAppliesDefaults(t *testing.T) {
	cfg, err := load(env(validEnv()))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.DeviceCount != MaxDevices {
		t.Errorf("DeviceCount = %d, want %d", cfg.DeviceCount, MaxDevices)
	}
	if cfg.PublishInterval != 5*time.Second {
		t.Errorf("PublishInterval = %s, want 5s", cfg.PublishInterval)
	}
	if cfg.QoS != 1 {
		t.Errorf("QoS = %d, want 1", cfg.QoS)
	}
}

func TestLoadTrimsNamespaceSlashes(t *testing.T) {
	e := validEnv()
	e["MQTT_TOPIC_NAMESPACE"] = "/iot-assessment/test/"
	cfg, err := load(env(e))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.TopicNamespace != "iot-assessment/test" {
		t.Errorf("TopicNamespace = %q", cfg.TopicNamespace)
	}
}

func TestLoadRejectsInvalid(t *testing.T) {
	tests := []struct {
		name, key, value, wantErr string
	}{
		{"too many devices", "DEVICE_COUNT", "6", "DEVICE_COUNT"},
		{"zero devices", "DEVICE_COUNT", "0", "DEVICE_COUNT"},
		{"non numeric devices", "DEVICE_COUNT", "abc", "DEVICE_COUNT"},
		{"bad broker url", "MQTT_BROKER_URL", "localhost", "MQTT_BROKER_URL"},
		{"wildcard namespace", "MQTT_TOPIC_NAMESPACE", "iot/#", "wildcards"},
		{"bad qos", "MQTT_QOS", "3", "MQTT_QOS"},
		{"negative interval", "PUBLISH_INTERVAL", "-5s", "PUBLISH_INTERVAL"},
		{"unparseable interval", "PUBLISH_INTERVAL", "fast", "PUBLISH_INTERVAL"},
		{"inverted bounding box", "GEO_MIN_LAT", "50", "bounding box"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			e := validEnv()
			e[tc.key] = tc.value
			_, err := load(env(e))
			if err == nil {
				t.Fatalf("expected an error for %s=%s", tc.key, tc.value)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("error %q does not mention %q", err, tc.wantErr)
			}
		})
	}
}

func TestLoadReportsAllProblemsAtOnce(t *testing.T) {
	_, err := load(env(map[string]string{}))
	if err == nil {
		t.Fatal("expected an error")
	}
	for _, want := range []string{"MQTT_BROKER_URL", "MQTT_TOPIC_NAMESPACE"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q should mention %s", err, want)
		}
	}
}
