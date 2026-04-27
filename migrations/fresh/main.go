package main

import (
	"context"
	"iot-timescaledb-demo/config"
	"log"

	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
)

func init() {
	_ = godotenv.Load()
	config.InitLogger()
	config.Init()
	config.ConnectDatabase()
}

func main() {
	ctx := context.Background()

	// Enable TimescaleDB extension
	_, err := config.Pool.Exec(ctx, `CREATE EXTENSION IF NOT EXISTS timescaledb CASCADE`)
	if err != nil {
		logrus.Errorf("failed to enable timescaledb extension: %v", err)
	}

	// Create sensor_readings table
	_, err = config.Pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS sensor_readings (
			time        TIMESTAMPTZ       NOT NULL,
			device_id   TEXT              NOT NULL,
			temperature DOUBLE PRECISION  NOT NULL,
			humidity    DOUBLE PRECISION  NOT NULL
		)
	`)
	if err != nil {
		logrus.Errorf("failed to create sensor_readings table: %v", err)
	}

	// Convert to TimescaleDB hypertable (partitioned by time)
	_, err = config.Pool.Exec(ctx, `
		SELECT create_hypertable('sensor_readings', by_range('time'), if_not_exists => TRUE)
	`)
	if err != nil {
		logrus.Errorf("failed to create hypertable: %v", err)
	}

	// Index on device_id for fast per-device queries
	_, err = config.Pool.Exec(ctx, `
		CREATE INDEX IF NOT EXISTS idx_sensor_device_id 
		ON sensor_readings (device_id, time DESC)
	`)
	if err != nil {
		logrus.Errorf("failed to create index: %v", err)
	}

	log.Println("Database migration completed")
}
