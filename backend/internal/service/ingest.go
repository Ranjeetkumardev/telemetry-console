package service

import (
	"context"
	"time"

	"iot/backend/internal/domain"
	"iot/backend/internal/repository"
)

type IngestService struct {
	devices  repository.DeviceRepository
	readings repository.ReadingRepository
}

func NewIngestService(devices repository.DeviceRepository, readings repository.ReadingRepository) *IngestService {
	return &IngestService{devices: devices, readings: readings}
}

func (s *IngestService) Ingest(ctx context.Context, topicDeviceID string, r domain.Reading, now time.Time) (inserted bool, err error) {
	if err := r.Validate(now); err != nil {
		return false, err
	}
	if r.DeviceID != topicDeviceID {
		return false, domain.ErrInvalidReading
	}

	device := domain.Device{
		ID:        r.DeviceID,
		Latitude:  r.Latitude,
		Longitude: r.Longitude,
		FirstSeen: r.Timestamp,
		LastSeen:  r.Timestamp,
	}
	if err := s.devices.Upsert(ctx, device); err != nil {
		return false, err
	}
	return s.readings.Insert(ctx, r)
}
