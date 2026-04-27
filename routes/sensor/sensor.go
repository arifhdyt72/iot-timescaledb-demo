package sensor

import (
	"iot-timescaledb-demo/controllers"
	"iot-timescaledb-demo/middleware"

	"github.com/gin-gonic/gin"
)

type SensorRoute struct {
	controller controllers.IControllerRegistry
	group      *gin.RouterGroup
}

type ISensorRoute interface {
	Run()
}

func NewSensorRoute(controller controllers.IControllerRegistry, group *gin.RouterGroup) ISensorRoute {
	return &SensorRoute{
		controller: controller,
		group:      group,
	}
}

func (r *SensorRoute) Run() {
	group := r.group.Group("/sensor")
	group.POST("/insert", middleware.Authenticate(), r.controller.GetSensor().InsertSensor)
	group.POST("/insert-batch", r.controller.GetSensor().InsertBatchSensor)
	group.GET("/aggregated/:device_id", r.controller.GetSensor().GetAggregatedReadings)
}
