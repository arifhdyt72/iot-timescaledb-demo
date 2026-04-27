package repositories

import (
	"context"
	"iot-timescaledb-demo/config"
	"iot-timescaledb-demo/domain/models"
)

type repository struct{}

type ISensorRepository interface {
	InsertSensor(context.Context, *models.SensorReading) (*models.SensorReading, error)
	InsertBatchSensor(context.Context, []models.SensorReading) ([]models.SensorReading, error)
	GetAggregatedReadings(context.Context, string) ([]*models.AggregatedReading, error)
}

func NewSensorRepository() ISensorRepository {
	return &repository{}
}

func (r *repository) InsertSensor(ctx context.Context, reading *models.SensorReading) (*models.SensorReading, error) {
	_, err := config.Pool.Exec(ctx, `
		INSERT INTO sensor_readings (time, device_id, temperature, humidity)
		VALUES ($1, $2, $3, $4)
	`, reading.Timestamp, reading.DeviceID, reading.Temperature, reading.Humidity)

	if err != nil {
		return nil, err
	}

	return reading, nil
}

func (r *repository) InsertBatchSensor(ctx context.Context, readings []models.SensorReading) ([]models.SensorReading, error) {
	tx, err := config.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}

	for _, reading := range readings {
		_, err := tx.Exec(ctx, `
			INSERT INTO sensor_readings (time, device_id, temperature, humidity)
			VALUES ($1, $2, $3, $4)
		`, reading.Timestamp, reading.DeviceID, reading.Temperature, reading.Humidity)
		if err != nil {
			tx.Rollback(ctx)
			return nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return readings, nil
}

func (r *repository) GetAggregatedReadings(ctx context.Context, deviceID string) ([]*models.AggregatedReading, error) {
	rows, err := config.Pool.Query(ctx, `
		SELECT time_bucket('1 minute', time) AS bucket,
		device_id,
		AVG(temperature) AS avg_temperature,
		AVG(humidity) AS avg_humidity,
		MAX(temperature) AS max_temperature,
		MIN(temperature) AS min_temperature,
		COUNT(*) AS total_count
		FROM sensor_readings
		WHERE device_id = $1
		GROUP BY bucket, device_id
		ORDER BY bucket DESC
		LIMIT 100
	`, deviceID)
	if err != nil {
		return nil, err
	}

	var results []*models.AggregatedReading
	for rows.Next() {
		var r models.AggregatedReading
		if err := rows.Scan(&r.Bucket, &r.DeviceID, &r.AvgTemp, &r.AvgHumidity, &r.MaxTemp, &r.MinTemp, &r.TotalCount); err != nil {
			return nil, err
		}
		results = append(results, &r)
	}

	return results, nil
}
