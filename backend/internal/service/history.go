package service

import (
	"context"
	"time"

	"iot/backend/internal/domain"
	"iot/backend/internal/repository"
)

type HistoryService struct {
	devices  repository.DeviceRepository
	readings repository.ReadingRepository
}

func NewHistoryService(devices repository.DeviceRepository, readings repository.ReadingRepository) *HistoryService {
	return &HistoryService{devices: devices, readings: readings}
}

func (s *HistoryService) ListDevices(ctx context.Context) ([]domain.DeviceSnapshot, error) {
	return s.devices.ListWithLatest(ctx)
}

func (s *HistoryService) Range(ctx context.Context, id string, from, to time.Time, limit int) ([]domain.Reading, error) {
	if err := domain.ValidateDeviceID(id); err != nil {
		return nil, err
	}
	if to.Before(from) || limit <= 0 {
		return nil, domain.ErrInvalidRange
	}
	exists, err := s.devices.Exists(ctx, id)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, domain.ErrDeviceNotFound
	}
	return s.readings.Range(ctx, id, from, to, limit)
}
