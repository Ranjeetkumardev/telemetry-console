// Package config reads and validates the backend's environment variables.
//
// It follows the same approach as the simulator's config: validate
// everything, then report ALL problems at once, so a bad deployment is
// fixed in one round trip instead of one error per restart.
package config

import (
	"bufio"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Defaults used when an optional variable is not set.
const (
	defaultHTTPAddr = ":8080"
	defaultQoS      = "1" // kept as a string: it goes through the same parsing path as a real env value
	defaultLogLevel = "info"
)

// Config is the validated, ready-to-use backend configuration.
// Once Load returns without error, no other package needs to re-validate
// these values.
type Config struct {
	DatabaseURL        string   // postgres://user:pass@host:5432/db
	MQTTBrokerURL      string   // tcp://host:1883
	MQTTTopicNamespace string   // no leading/trailing slash, no wildcards
	MQTTQoS            byte     // 0, 1 or 2
	HTTPAddr           string   // listen address, e.g. ":8080"
	AllowedOrigins     []string // browser origins for CORS and WebSocket
	APIKey             string   // empty = auth disabled
	LogLevel           string   // debug | info | warn | error
}

// AuthEnabled reports whether API-key auth should be enforced.
// Having one method for this keeps the "empty key = no auth" rule in one place.
func (c Config) AuthEnabled() bool { return c.APIKey != "" }

// LogValue makes slog print a safe summary of the config. Without this,
// logging the struct would leak the DB password and the API key.
// slog calls this method automatically for any type that implements
// slog.LogValuer.
func (c Config) LogValue() slog.Value {
	return slog.GroupValue(
		// Only the host part of each URL: credentials stay out of the logs.
		slog.String("database_host", hostOf(c.DatabaseURL)),
		slog.String("mqtt_broker_host", hostOf(c.MQTTBrokerURL)),
		slog.String("mqtt_topic_namespace", c.MQTTTopicNamespace),
		slog.Int("mqtt_qos", int(c.MQTTQoS)),
		slog.String("http_addr", c.HTTPAddr),
		slog.Any("allowed_origins", c.AllowedOrigins),
		// Log whether auth is on, never the key itself.
		slog.Bool("auth_enabled", c.AuthEnabled()),
		slog.String("log_level", c.LogLevel),
	)
}

// Load reads configuration from environment variables and validates it.
func Load() (Config, error) {
	databaseExplicit := envWasSet("DATABASE_URL")
	mqttExplicit := envWasSet("MQTT_BROKER_URL")

	if err := LoadDotEnv(); err != nil {
		return Config{}, fmt.Errorf("load .env: %w", err)
	}

	if !databaseExplicit {
		if local, ok := os.LookupEnv("LOCAL_DATABASE_URL"); ok {
			_ = os.Setenv("DATABASE_URL", local)
		}
	}
	if !mqttExplicit {
		if local, ok := os.LookupEnv("LOCAL_MQTT_BROKER_URL"); ok {
			_ = os.Setenv("MQTT_BROKER_URL", local)
		}
	}
	return load(os.Getenv)
}

func envWasSet(key string) bool {
	value, exists := os.LookupEnv(key)
	return exists && strings.TrimSpace(value) != ""
}

// load takes the variable lookup as a parameter so tests can pass a map
// instead of touching the real process environment.
func load(lookup func(string) string) (Config, error) {
	// Every problem is appended here instead of returning at the first one.
	var errs []error
	fail := func(format string, args ...any) {
		errs = append(errs, fmt.Errorf(format, args...))
	}
	// env returns the trimmed value, or def when it is empty.
	// Trimming protects against stray spaces from .env files.
	env := func(key, def string) string {
		if v := strings.TrimSpace(lookup(key)); v != "" {
			return v
		}
		return def
	}

	cfg := Config{
		DatabaseURL:   env("DATABASE_URL", ""),
		MQTTBrokerURL: env("MQTT_BROKER_URL", ""),
		// Slashes are trimmed so "a/b/" and "/a/b" both become "a/b";
		// otherwise we would build topics like "a/b//devices/...".
		MQTTTopicNamespace: strings.Trim(env("MQTT_TOPIC_NAMESPACE", ""), "/"),
		HTTPAddr:           env("HTTP_ADDR", defaultHTTPAddr),
		APIKey:             env("API_KEY", ""),
		LogLevel:           strings.ToLower(env("LOG_LEVEL", defaultLogLevel)),
	}

	// --- Database URL ---
	// The messages below never print the offending URL: it may contain a
	// password, and error text ends up in logs.
	if cfg.DatabaseURL == "" {
		fail("DATABASE_URL is required")
	} else if u, err := url.Parse(cfg.DatabaseURL); err != nil || u.Host == "" ||
		(u.Scheme != "postgres" && u.Scheme != "postgresql") {
		fail("DATABASE_URL must look like postgres://user:pass@host:5432/dbname")
	}

	// --- MQTT broker URL ---
	if cfg.MQTTBrokerURL == "" {
		fail("MQTT_BROKER_URL is required")
	} else if u, err := url.Parse(cfg.MQTTBrokerURL); err != nil || u.Host == "" || !validMQTTScheme(u.Scheme) {
		fail("MQTT_BROKER_URL must look like tcp://host:1883")
	}

	// --- Topic namespace ---
	if cfg.MQTTTopicNamespace == "" {
		fail("MQTT_TOPIC_NAMESPACE is required")
	} else if strings.ContainsAny(cfg.MQTTTopicNamespace, "#+") {
		// Wildcards in the namespace would widen our subscription to
		// other people's topics on a shared public broker.
		fail("MQTT_TOPIC_NAMESPACE must not contain MQTT wildcards (# or +)")
	}

	// --- QoS ---
	// 0 = at most once, 1 = at least once, 2 = exactly once (MQTT spec).
	rawQoS := env("MQTT_QOS", defaultQoS)
	if qos, err := strconv.Atoi(rawQoS); err != nil {
		fail("MQTT_QOS must be an integer, got %q", rawQoS)
	} else if qos < 0 || qos > 2 {
		fail("MQTT_QOS must be 0, 1 or 2, got %d", qos)
	} else {
		cfg.MQTTQoS = byte(qos) // safe: range-checked above
	}

	// --- HTTP listen address ---
	// SplitHostPort rejects values without a port such as "8080" (a common typo).
	if _, port, err := net.SplitHostPort(cfg.HTTPAddr); err != nil {
		fail("HTTP_ADDR must look like :8080 or 0.0.0.0:8080, got %q", cfg.HTTPAddr)
	} else if p, err := strconv.Atoi(port); err != nil || p < 1 || p > 65535 {
		fail("HTTP_ADDR has an invalid port, got %q", cfg.HTTPAddr)
	}

	// --- Allowed browser origins ---
	origins, originErrs := parseOrigins(env("ALLOWED_ORIGINS", ""))
	cfg.AllowedOrigins = origins
	errs = append(errs, originErrs...)

	// --- Log level ---
	// We reuse slog's own parser, so we accept exactly the names slog knows.
	var lvl slog.Level
	if err := lvl.UnmarshalText([]byte(cfg.LogLevel)); err != nil {
		fail("LOG_LEVEL must be debug, info, warn or error, got %q", cfg.LogLevel)
	}

	// errors.Join returns nil when errs is empty, so this single return
	// covers both the success and the failure case.
	return cfg, errors.Join(errs...)
}

// LoadDotEnv loads the nearest project .env file into the process environment.
// Values already supplied by the process take precedence.
func LoadDotEnv() error {
	for _, candidate := range []string{".env", "../.env", filepath.Join("..", "..", ".env")} {
		file, err := os.Open(candidate)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}

		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			key, value, ok := strings.Cut(line, "=")
			if !ok {
				continue
			}
			key = strings.TrimSpace(key)
			value = strings.TrimSpace(value)
			value = strings.Trim(value, `"'`)
			if key != "" {
				if _, exists := os.LookupEnv(key); !exists {
					_ = os.Setenv(key, value)
				}
			}
		}
		err = scanner.Err()
		closeErr := file.Close()
		if err != nil {
			return err
		}
		if closeErr != nil {
			return closeErr
		}

		if _, exists := os.LookupEnv("DATABASE_URL"); !exists {
			if local, exists := os.LookupEnv("LOCAL_DATABASE_URL"); exists {
				_ = os.Setenv("DATABASE_URL", local)
			}
		}
		if _, exists := os.LookupEnv("MQTT_BROKER_URL"); !exists {
			if local, exists := os.LookupEnv("LOCAL_MQTT_BROKER_URL"); exists {
				_ = os.Setenv("MQTT_BROKER_URL", local)
			}
		}
		return nil
	}
	return nil
}

// parseOrigins splits a comma-separated list of origins and normalises
// each one (no trailing slash), because browsers send the Origin header
// without one and we compare strings later.
// An empty list is valid: it means "no cross-origin access".
func parseOrigins(raw string) ([]string, []error) {
	var (
		origins []string
		errs    []error
	)
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue // tolerate "a,,b" and a trailing comma
		}
		u, err := url.Parse(part)
		if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
			errs = append(errs, fmt.Errorf("ALLOWED_ORIGINS entry %q must look like http://localhost:3000", part))
			continue
		}
		// Rebuild from scheme + host so any path or trailing slash is dropped.
		origins = append(origins, u.Scheme+"://"+u.Host)
	}
	return origins, errs
}

// validMQTTScheme lists the URL schemes the paho client understands.
func validMQTTScheme(s string) bool {
	switch s {
	case "tcp", "ssl", "tls", "mqtt", "mqtts", "ws", "wss":
		return true
	}
	return false
}

// hostOf returns only the host part of a URL, for safe logging.
// An unparsable URL gives "" instead of an error: this is logging
// helper code and must never fail.
func hostOf(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return u.Host
}
