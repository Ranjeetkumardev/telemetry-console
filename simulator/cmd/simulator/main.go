package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"iot/simulator/internal/config"
	"iot/simulator/internal/device"
	"iot/simulator/internal/logger"
	"iot/simulator/internal/publisher"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "simulator:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("invalid configuration: %w", err)
	}
	log := logger.New(cfg.LogLevel)

	// Ctrl+C or `docker stop` cancels ctx, which stops everything cleanly.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pub := publisher.New(cfg.BrokerURL, cfg.TopicNamespace, cfg.QoS, log)
	defer pub.Close()

	if err := pub.Connect(ctx); err != nil {
		if errors.Is(err, context.Canceled) {
			return nil
		}
		return fmt.Errorf("connect to broker: %w", err)
	}

	fleet := device.NewFleet(cfg.DeviceCount, cfg.Box, uint64(time.Now().UnixNano()))
	for _, d := range fleet.Devices() {
		log.Info("device ready", "device_id", d.ID,
			"latitude", d.Location.Latitude, "longitude", d.Location.Longitude)
	}

	log.Info("simulator started", "devices", cfg.DeviceCount,
		"interval", cfg.PublishInterval.String(), "namespace", cfg.TopicNamespace)
	fleet.Run(ctx, cfg.PublishInterval, pub.Publish, log)
	log.Info("simulator stopped")
	return nil
}
