// Command migrate applies the embedded SQL migrations to the database.
//
// docker-compose runs it as a one-shot service. The backend starts only
// after it exits successfully, so the server can assume the schema exists.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"iot/backend/internal/config"
	"iot/backend/internal/domain"
	"iot/backend/internal/dto"
	"iot/backend/internal/logger"
	mqttpkg "iot/backend/internal/mqtt"
	"iot/backend/internal/observability"
	"iot/backend/internal/repository/postgres"
	"iot/backend/internal/service"
	"iot/backend/internal/transport/ws"
)

const (
	// dbWaitTimeout is how long we keep retrying while the database
	// is still starting up. Compose already waits for the db healthcheck,
	// but this makes the tool safe to run in any other setup too.
	dbWaitTimeout = 30 * time.Second

	// migrationTimeout bounds the whole run, so a stuck lock or an
	// unreachable database can never hang a deployment forever.
	migrationTimeout = 2 * time.Minute
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "-healthcheck" {
		resp, err := http.Get("http://127.0.0.1:8080/healthz")
		if err == nil {
			resp.Body.Close()
		}
		if err != nil || resp.StatusCode != http.StatusOK {
			os.Exit(1)
		}
		return
	}
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "server:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("invalid configuration: %w", err)
	}
	log := logger.New(cfg.LogLevel)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := postgres.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer pool.Close()

	devices := postgres.NewDeviceRepo(pool)
	readings := postgres.NewReadingRepo(pool)
	history := service.NewHistoryService(devices, readings)
	hub := ws.NewHub()
	metrics := observability.NewMetrics(prometheus.DefaultRegisterer)
	ingest := service.NewIngestService(devices, readings)

	subscriber := mqttpkg.NewSubscriber(cfg.MQTTBrokerURL, cfg.MQTTTopicNamespace, cfg.MQTTQoS, ingest, hub, metrics, log)
	defer subscriber.Close()
	if err := subscriber.Connect(ctx); err != nil {
		return fmt.Errorf("connect mqtt: %w", err)
	}
	if err := subscriber.Subscribe(ctx); err != nil {
		return fmt.Errorf("subscribe mqtt: %w", err)
	}

	r := chi.NewRouter()
	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	r.Handle("/metrics", promhttp.Handler())
	r.Handle("/ws", hub)
	r.Get("/api/v1/devices", func(w http.ResponseWriter, r *http.Request) {
		items, err := history.ListDevices(r.Context())
		if err != nil {
			http.Error(w, "internal error", 500)
			return
		}
		writeJSON(w, http.StatusOK, dto.NewDevicesResponse(items))
	})
	r.Get("/api/v1/devices/{id}/readings", func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		from, err := time.Parse(time.RFC3339, r.URL.Query().Get("from"))
		if err != nil {
			http.Error(w, "invalid from", 400)
			return
		}
		to, err := time.Parse(time.RFC3339, r.URL.Query().Get("to"))
		if err != nil {
			http.Error(w, "invalid to", 400)
			return
		}
		limit := 100
		if v := r.URL.Query().Get("limit"); v != "" {
			if n, e := strconv.Atoi(v); e == nil {
				limit = n
			}
		}
		items, err := history.Range(r.Context(), id, from, to, limit)
		if errors.Is(err, domain.ErrDeviceNotFound) {
			http.Error(w, "device not found", 404)
			return
		}
		if errors.Is(err, domain.ErrInvalidRange) || errors.Is(err, domain.ErrInvalidDeviceID) {
			http.Error(w, "invalid request", 400)
			return
		}
		if err != nil {
			http.Error(w, "internal error", 500)
			return
		}
		metrics.HistoryQueries.Inc()
		writeJSON(w, http.StatusOK, dto.NewReadingsResponse(id, from, to, items))
	})

	server := &http.Server{Addr: cfg.HTTPAddr, Handler: r}
	go func() {
		<-ctx.Done()
		shutdown, _ := context.WithTimeout(context.Background(), 10*time.Second)
		_ = server.Shutdown(shutdown)
	}()
	log.Info("backend started", "http_addr", cfg.HTTPAddr)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
