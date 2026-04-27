package repositories

import (
	repositoriesSensor "iot-timescaledb-demo/repositories/sensor"
)

type Registry struct {
}

type IRepositoryRegistry interface {
	GetSensor() repositoriesSensor.ISensorRepository
}

func NewRepositoryRegistry() IRepositoryRegistry {
	return &Registry{}
}

func (r *Registry) GetSensor() repositoriesSensor.ISensorRepository {
	return repositoriesSensor.NewSensorRepository()
}
