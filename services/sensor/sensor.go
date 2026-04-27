package services

import (
	"context"
	"iot-timescaledb-demo/domain/dto"
	"iot-timescaledb-demo/domain/models"
	"iot-timescaledb-demo/repositories"
	"time"
)

type SensorService struct {
	repository repositories.IRepositoryRegistry
}

type ISensorService interface {
	InsertSensor(context.Context, *dto.SensorRequest) (*models.SensorReading, error)
	InsertBatchSensor(context.Context, []dto.SensorRequest) ([]models.SensorReading, error)
	GetAggregatedReadings(context.Context, string) ([]*models.AggregatedReading, error)
}

func NewSensorService(repo repositories.IRepositoryRegistry) ISensorService {
	return &SensorService{
		repository: repo,
	}
}

func (s *SensorService) InsertSensor(ctx context.Context, req *dto.SensorRequest) (*models.SensorReading, error) {
	reading := &models.SensorReading{
		DeviceID:    req.DeviceID,
		Temperature: req.Temperature,
		Humidity:    req.Humidity,
		Timestamp:   time.Now(),
	}
	return s.repository.GetSensor().InsertSensor(ctx, reading)
}

func (s *SensorService) InsertBatchSensor(ctx context.Context, reqs []dto.SensorRequest) ([]models.SensorReading, error) {
	var readings []models.SensorReading
	for _, req := range reqs {
		readings = append(readings, models.SensorReading{
			DeviceID:    req.DeviceID,
			Temperature: req.Temperature,
			Humidity:    req.Humidity,
			Timestamp:   time.Now(),
		})
	}

	return s.repository.GetSensor().InsertBatchSensor(ctx, readings)
}

func (s *SensorService) GetAggregatedReadings(ctx context.Context, deviceID string) ([]*models.AggregatedReading, error) {
	return s.repository.GetSensor().GetAggregatedReadings(ctx, deviceID)
}
