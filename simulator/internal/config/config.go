package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// MaxDevices is the upper bound set by the assignment.
const MaxDevices = 5

type BoundingBox struct {
	MinLat, MaxLat float64
	MinLon, MaxLon float64
}

type Config struct {
	BrokerURL       string
	TopicNamespace  string
	QoS             byte
	DeviceCount     int
	PublishInterval time.Duration
	Box             BoundingBox
	LogLevel        string
}

// Load reads configuration from environment variables and validates it.
// It reports every problem at once instead of stopping at the first one.
func Load() (Config, error) {
	return load(os.Getenv)
}

func load(get func(string) string) (Config, error) {
	var errs []error
	fail := func(format string, args ...any) {
		errs = append(errs, fmt.Errorf(format, args...))
	}

	cfg := Config{
		BrokerURL:      get("MQTT_BROKER_URL"),
		TopicNamespace: strings.Trim(get("MQTT_TOPIC_NAMESPACE"), "/"),
		LogLevel:       get("LOG_LEVEL"),
	}
	if cfg.LogLevel == "" {
		cfg.LogLevel = "info"
	}

	if cfg.BrokerURL == "" {
		fail("MQTT_BROKER_URL is required")
	} else if u, err := url.Parse(cfg.BrokerURL); err != nil || u.Host == "" || !validScheme(u.Scheme) {
		fail("MQTT_BROKER_URL must look like tcp://host:1883, got %q", cfg.BrokerURL)
	}

	if cfg.TopicNamespace == "" {
		fail("MQTT_TOPIC_NAMESPACE is required")
	}
	if strings.ContainsAny(cfg.TopicNamespace, "#+") {
		fail("MQTT_TOPIC_NAMESPACE must not contain MQTT wildcards (# or +)")
	}

	if qos, err := intVar(get, "MQTT_QOS", 1); err != nil {
		errs = append(errs, err)
	} else if qos < 0 || qos > 2 {
		fail("MQTT_QOS must be 0, 1 or 2, got %d", qos)
	} else {
		cfg.QoS = byte(qos)
	}

	if n, err := intVar(get, "DEVICE_COUNT", MaxDevices); err != nil {
		errs = append(errs, err)
	} else if n < 1 || n > MaxDevices {
		fail("DEVICE_COUNT must be between 1 and %d, got %d", MaxDevices, n)
	} else {
		cfg.DeviceCount = n
	}

	if d, err := durationVar(get, "PUBLISH_INTERVAL", 5*time.Second); err != nil {
		errs = append(errs, err)
	} else if d <= 0 {
		fail("PUBLISH_INTERVAL must be positive, got %s", d)
	} else {
		cfg.PublishInterval = d
	}

	var boxInvalid bool
	parse := func(key string, def float64) float64 {
		v, err := floatVar(get, key, def)
		if err != nil {
			errs = append(errs, err)
			boxInvalid = true
		}
		return v
	}
	box := BoundingBox{
		MinLat: parse("GEO_MIN_LAT", 8.4),
		MaxLat: parse("GEO_MAX_LAT", 35.5),
		MinLon: parse("GEO_MIN_LON", 68.7),
		MaxLon: parse("GEO_MAX_LON", 97.25),
	}
	if !boxInvalid {
		if box.MinLat >= box.MaxLat || box.MinLon >= box.MaxLon {
			fail("bounding box minimums must be smaller than maximums")
		}
		if box.MinLat < -90 || box.MaxLat > 90 {
			fail("latitude must be within -90..90")
		}
		if box.MinLon < -180 || box.MaxLon > 180 {
			fail("longitude must be within -180..180")
		}
	}
	cfg.Box = box

	return cfg, errors.Join(errs...)
}

func validScheme(s string) bool {
	switch s {
	case "tcp", "ssl", "tls", "mqtt", "mqtts", "ws", "wss":
		return true
	}
	return false
}

func intVar(get func(string) string, key string, def int) (int, error) {
	raw := get(key)
	if raw == "" {
		return def, nil
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer, got %q", key, raw)
	}
	return v, nil
}

func floatVar(get func(string) string, key string, def float64) (float64, error) {
	raw := get(key)
	if raw == "" {
		return def, nil
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return 0, fmt.Errorf("%s must be a number, got %q", key, raw)
	}
	return v, nil
}

func durationVar(get func(string) string, key string, def time.Duration) (time.Duration, error) {
	raw := get(key)
	if raw == "" {
		return def, nil
	}
	v, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("%s must be a duration like 5s, got %q", key, raw)
	}
	return v, nil
}
