package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"iot/backend/internal/domain"
)

type DeviceRepo struct{ pool *pgxpool.Pool }

func NewDeviceRepo(pool *pgxpool.Pool) *DeviceRepo { return &DeviceRepo{pool: pool} }

func (r *DeviceRepo) Upsert(ctx context.Context, d domain.Device) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO devices (device_id, latitude, longitude, first_seen, last_seen)
		VALUES ($1,$2,$3,$4,$5)
		ON CONFLICT (device_id) DO UPDATE SET
			latitude = EXCLUDED.latitude,
			longitude = EXCLUDED.longitude,
			first_seen = LEAST(devices.first_seen, EXCLUDED.first_seen),
			last_seen = GREATEST(devices.last_seen, EXCLUDED.last_seen)`,
		d.ID, d.Latitude, d.Longitude, d.FirstSeen, d.LastSeen)
	return err
}

func (r *DeviceRepo) Exists(ctx context.Context, id string) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM devices WHERE device_id=$1)`, id).Scan(&exists)
	return exists, err
}

func (r *DeviceRepo) ListWithLatest(ctx context.Context) ([]domain.DeviceSnapshot, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT d.device_id,d.latitude,d.longitude,d.first_seen,d.last_seen,
		       r.ts,r.temperature_c,r.humidity_pct
		FROM devices d
		LEFT JOIN LATERAL (
			SELECT ts,temperature_c,humidity_pct FROM readings
			WHERE device_id=d.device_id ORDER BY ts DESC LIMIT 1
		) r ON true
		ORDER BY d.device_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]domain.DeviceSnapshot, 0)
	for rows.Next() {
		var d domain.DeviceSnapshot
		var ts *time.Time
		var temperature *float64
		var humidity *float64
		if err := rows.Scan(&d.ID, &d.Latitude, &d.Longitude, &d.FirstSeen, &d.LastSeen, &ts, &temperature, &humidity); err != nil {
			return nil, err
		}
		if ts != nil && temperature != nil && humidity != nil {
			d.Latest = &domain.Reading{
				DeviceID: d.ID, Timestamp: *ts,
				TemperatureC: *temperature, HumidityPct: *humidity,
				Latitude: d.Latitude, Longitude: d.Longitude,
			}
		}
		result = append(result, d)
	}
	return result, rows.Err()
}
