package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"iot/backend/internal/domain"
)

type ReadingRepo struct{ pool *pgxpool.Pool }

func NewReadingRepo(pool *pgxpool.Pool) *ReadingRepo { return &ReadingRepo{pool: pool} }

func (r *ReadingRepo) Insert(ctx context.Context, rd domain.Reading) (bool, error) {
	tag, err := r.pool.Exec(ctx, `
		INSERT INTO readings (device_id,ts,temperature_c,humidity_pct)
		VALUES ($1,$2,$3,$4)
		ON CONFLICT (device_id,ts) DO NOTHING`,
		rd.DeviceID, rd.Timestamp, rd.TemperatureC, rd.HumidityPct)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

func (r *ReadingRepo) Range(ctx context.Context, deviceID string, from, to time.Time, limit int) ([]domain.Reading, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT r.device_id,r.ts,r.temperature_c,r.humidity_pct,d.latitude,d.longitude
		FROM readings r JOIN devices d USING (device_id)
		WHERE r.device_id=$1 AND r.ts >= $2 AND r.ts <= $3
		ORDER BY r.ts ASC LIMIT $4`, deviceID, from, to, limit)
	if errors.Is(err, pgx.ErrNoRows) {
		return []domain.Reading{}, nil
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]domain.Reading, 0)
	for rows.Next() {
		var rd domain.Reading
		if err := rows.Scan(&rd.DeviceID, &rd.Timestamp, &rd.TemperatureC, &rd.HumidityPct, &rd.Latitude, &rd.Longitude); err != nil {
			return nil, err
		}
		result = append(result, rd)
	}
	return result, rows.Err()
}

func (r *ReadingRepo) GetLatest(ctx context.Context, deviceID string) (domain.Reading, error) {
	var rd domain.Reading
	err := r.pool.QueryRow(ctx, `
		SELECT device_id,ts,temperature_c,humidity_pct,latitude,longitude
		FROM readings r JOIN devices d USING (device_id)
		WHERE r.device_id=$1
		ORDER BY r.ts DESC LIMIT 1`, deviceID).Scan(&rd.DeviceID, &rd.Timestamp, &rd.TemperatureC, &rd.HumidityPct, &rd.Latitude, &rd.Longitude)
	if err != nil {
		if err.Error() == "no rows in result set" {
			return rd, nil
		}
		return rd, err
	}
	return rd, nil
}
