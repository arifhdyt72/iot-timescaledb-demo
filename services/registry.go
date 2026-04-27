package services

import (
	"iot-timescaledb-demo/repositories"
	servicesSensor "iot-timescaledb-demo/services/sensor"
)

type Registry struct {
	repository repositories.IRepositoryRegistry
}

type IServiceRegistry interface {
	GetSensor() servicesSensor.ISensorService
}

func NewServiceRegistry(repo repositories.IRepositoryRegistry) IServiceRegistry {
	return &Registry{
		repository: repo,
	}
}

func (r *Registry) GetSensor() servicesSensor.ISensorService {
	return servicesSensor.NewSensorService(r.repository)
}
