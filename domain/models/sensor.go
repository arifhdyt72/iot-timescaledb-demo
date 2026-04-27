package models

import "time"

type SensorReading struct {
	DeviceID    string    `json:"device_id"`
	Temperature float64   `json:"temperature"`
	Humidity    float64   `json:"humidity"`
	Timestamp   time.Time `json:"timestamp"`
}

type AggregatedReading struct {
	Bucket      time.Time `json:"bucket"`
	DeviceID    string    `json:"device_id"`
	AvgTemp     float64   `json:"avg_temperature"`
	AvgHumidity float64   `json:"avg_humidity"`
	MaxTemp     float64   `json:"max_temperature"`
	MinTemp     float64   `json:"min_temperature"`
	TotalCount  int       `json:"total_count"`
}
