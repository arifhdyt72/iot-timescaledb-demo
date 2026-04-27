package controllers

import (
	sensorController "iot-timescaledb-demo/controllers/sensor"
	"iot-timescaledb-demo/services"
)

type Registry struct {
	service services.IServiceRegistry
}

type IControllerRegistry interface {
	GetSensor() sensorController.ISensorController
}

func NewControllerRegistry(service services.IServiceRegistry) IControllerRegistry {
	return &Registry{
		service: service,
	}
}

func (r *Registry) GetSensor() sensorController.ISensorController {
	return sensorController.NewSensorController(r.service)
}
