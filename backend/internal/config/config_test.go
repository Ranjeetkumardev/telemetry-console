package config

import (
	"strings"
	"testing"
)

// validEnv returns the smallest environment that passes validation.
func validEnv() map[string]string {
	return map[string]string{
		"DATABASE_URL":         "postgres://iot:secret@db:5432/iot?sslmode=disable",
		"MQTT_BROKER_URL":      "tcp://mosquitto:1883",
		"MQTT_TOPIC_NAMESPACE": "iot-assessment/test",
	}
}

func lookupFrom(m map[string]string) func(string) string {
	return func(key string) string { return m[key] }
}

// TestLoad_DefaultsAndNormalisation: Happy path: defaults are applied and messy input (extra slashes, spaces,
// trailing '/' on origins) is cleaned up.
func TestLoad_DefaultsAndNormalisation(t *testing.T) {
	env := validEnv()
	env["MQTT_TOPIC_NAMESPACE"] = "/iot-assessment/test/" // slashes must be trimmed
	env["ALLOWED_ORIGINS"] = " http://localhost:3000/ , https://app.example.com "

	cfg, err := load(lookupFrom(env))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.MQTTTopicNamespace != "iot-assessment/test" {
		t.Errorf("namespace = %q, want slashes trimmed", cfg.MQTTTopicNamespace)
	}
	if cfg.HTTPAddr != ":8080" || cfg.MQTTQoS != 1 || cfg.LogLevel != "info" {
		t.Errorf("defaults wrong: addr=%q qos=%d level=%q", cfg.HTTPAddr, cfg.MQTTQoS, cfg.LogLevel)
	}
	want := []string{"http://localhost:3000", "https://app.example.com"}
	if len(cfg.AllowedOrigins) != 2 || cfg.AllowedOrigins[0] != want[0] || cfg.AllowedOrigins[1] != want[1] {
		t.Errorf("origins = %v, want %v", cfg.AllowedOrigins, want)
	}
	if cfg.AuthEnabled() {
		t.Error("auth should be disabled when API_KEY is empty")
	}
}

// TestLoad_Invalid: One table row per validation rule, so a rule cannot be removed
// without a test failing.
func TestLoad_Invalid(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(env map[string]string)
		wantErr string
	}{
		{"missing database url", func(e map[string]string) { delete(e, "DATABASE_URL") }, "DATABASE_URL is required"},
		{"wrong database scheme", func(e map[string]string) { e["DATABASE_URL"] = "mysql://u:p@h/db" }, "DATABASE_URL must look like"},
		{"bad broker scheme", func(e map[string]string) { e["MQTT_BROKER_URL"] = "http://broker:1883" }, "MQTT_BROKER_URL must look like"},
		{"wildcard in namespace", func(e map[string]string) { e["MQTT_TOPIC_NAMESPACE"] = "iot/#" }, "wildcards"},
		{"qos out of range", func(e map[string]string) { e["MQTT_QOS"] = "3" }, "MQTT_QOS must be 0, 1 or 2"},
		{"qos not a number", func(e map[string]string) { e["MQTT_QOS"] = "high" }, "MQTT_QOS must be an integer"},
		{"bad http addr", func(e map[string]string) { e["HTTP_ADDR"] = "8080" }, "HTTP_ADDR must look like"},
		{"bad origin", func(e map[string]string) { e["ALLOWED_ORIGINS"] = "localhost:3000" }, "ALLOWED_ORIGINS entry"},
		{"bad log level", func(e map[string]string) { e["LOG_LEVEL"] = "loud" }, "LOG_LEVEL must be"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			env := validEnv()
			tc.mutate(env)

			_, err := load(lookupFrom(env))
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("error = %v, want it to contain %q", err, tc.wantErr)
			}
		})
	}
}

// TestLoad_ReportsAllErrorsAtOnce: Guards the "report every problem at once" behaviour of load.
func TestLoad_ReportsAllErrorsAtOnce(t *testing.T) {
	_, err := load(lookupFrom(map[string]string{})) // nothing set
	if err == nil {
		t.Fatal("expected errors")
	}
	for _, want := range []string{"DATABASE_URL", "MQTT_BROKER_URL", "MQTT_TOPIC_NAMESPACE"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not mention %s", err, want)
		}
	}
}

// TestLoad_ErrorsNeverLeakSecrets: Security regression test: a bad DATABASE_URL must not echo the password
// into the error text (and from there into the logs).
func TestLoad_ErrorsNeverLeakSecrets(t *testing.T) {
	env := validEnv()
	env["DATABASE_URL"] = "mysql://iot:topsecret@db/iot"

	_, err := load(lookupFrom(env))
	if err == nil || strings.Contains(err.Error(), "topsecret") {
		t.Fatalf("error must exist and must not contain the password, got %v", err)
	}
}
