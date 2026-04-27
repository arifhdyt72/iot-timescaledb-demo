package controllers

import (
	"iot-timescaledb-demo/domain/dto"
	"iot-timescaledb-demo/services"

	"github.com/gin-gonic/gin"
)

type SensorController struct {
	services services.IServiceRegistry
}

type ISensorController interface {
	InsertSensor(*gin.Context)
	InsertBatchSensor(*gin.Context)
	GetAggregatedReadings(*gin.Context)
}

func NewSensorController(services services.IServiceRegistry) ISensorController {
	return &SensorController{
		services: services,
	}
}

func (c *SensorController) InsertSensor(ctx *gin.Context) {
	var req dto.SensorRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(400, gin.H{"error": err.Error()})
		return
	}

	result, err := c.services.GetSensor().InsertSensor(ctx, &req)
	if err != nil {
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(200, result)
}

func (c *SensorController) InsertBatchSensor(ctx *gin.Context) {
	var reqs []dto.SensorRequest
	if err := ctx.ShouldBindJSON(&reqs); err != nil {
		ctx.JSON(400, gin.H{"error": err.Error()})
		return
	}

	result, err := c.services.GetSensor().InsertBatchSensor(ctx, reqs)
	if err != nil {
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(200, result)
}

func (c *SensorController) GetAggregatedReadings(ctx *gin.Context) {
	deviceID := ctx.Param("device_id")
	result, err := c.services.GetSensor().GetAggregatedReadings(ctx, deviceID)
	if err != nil {
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(200, result)
}
