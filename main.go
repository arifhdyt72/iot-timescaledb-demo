package main

import (
	"fmt"
	"iot-timescaledb-demo/config"
	"iot-timescaledb-demo/controllers"
	"iot-timescaledb-demo/middleware"
	"iot-timescaledb-demo/repositories"
	"iot-timescaledb-demo/routes"
	"iot-timescaledb-demo/services"
	"math/rand"
	"net/http"
	"time"

	"github.com/didip/tollbooth"
	"github.com/didip/tollbooth/limiter"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func init() {
	_ = godotenv.Load()
	config.InitLogger()
	config.Init()
	config.ConnectDatabase()
}

func main() {
	rand.Seed(time.Now().UnixNano())

	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		panic(err)
	}
	time.Local = loc

	repository := repositories.NewRepositoryRegistry()
	service := services.NewServiceRegistry(repository)
	controller := controllers.NewControllerRegistry(service)

	router := gin.Default()
	// router.Use(middleware.HandlePanic())
	router.NoRoute(func(ctx *gin.Context) {
		message := fmt.Sprintf("Path %s not found", ctx.Request.URL.Path)
		ctx.JSON(http.StatusOK, gin.H{
			"status":  "error",
			"message": message,
		})
	})

	router.GET("/", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"status":  "success",
			"message": "welcome to sensor service",
		})
	})

	router.Use(middleware.CORSMiddleware())

	lmt := tollbooth.NewLimiter(
		float64(config.Config.RateLimiterMaxRequest),
		&limiter.ExpirableOptions{
			DefaultExpirationTTL: time.Duration(config.Config.RateLimiterTimeSecond) * time.Second,
		})
	router.Use(middleware.RateLimiter(lmt))

	group := router.Group("api/v1")
	route := routes.NewRouteRegistry(controller, group)
	route.Serve()
	serveListen := fmt.Sprintf("0.0.0.0:%d", config.Config.Port)
	router.Run(serveListen)
}
