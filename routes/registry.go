package routes

import (
	"iot-timescaledb-demo/controllers"
	routesSensor "iot-timescaledb-demo/routes/sensor"

	"github.com/gin-gonic/gin"
)

type Registry struct {
	controller controllers.IControllerRegistry
	group      *gin.RouterGroup
}

type IRouteRegistry interface {
	Serve()
}

func NewRouteRegistry(controller controllers.IControllerRegistry, group *gin.RouterGroup) IRouteRegistry {
	return &Registry{
		controller: controller,
		group:      group,
	}
}

func (r *Registry) Serve() {
	// Initialize routes
	r.routesSensor().Run()
}

func (r *Registry) routesSensor() routesSensor.ISensorRoute {
	return routesSensor.NewSensorRoute(r.controller, r.group)
}
