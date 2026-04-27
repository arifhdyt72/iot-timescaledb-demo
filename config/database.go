package config

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sirupsen/logrus"
)

var Pool *pgxpool.Pool

// Connect initializes the PostgreSQL connection pool
func ConnectDatabase() {
	loc, errorData := time.LoadLocation("Asia/Jakarta")
	if errorData != nil {
		logrus.Fatalf("failed to load timezone: %v", errorData)
	}
	time.Local = loc

	dsn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		Config.Database.Host,
		Config.Database.Port,
		Config.Database.Username,
		Config.Database.Password,
		Config.Database.Name,
	)

	sqlDB, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		logrus.Errorf("failed to parse db config: %v", err)
		panic(err)
	}

	sqlDB.MaxConns = 20
	sqlDB.MinConns = 5
	sqlDB.MaxConnLifetime = 1 * time.Hour
	sqlDB.MaxConnIdleTime = 30 * time.Minute

	pool, err := pgxpool.NewWithConfig(context.Background(), sqlDB)
	if err != nil {
		logrus.Errorf("failed to create connection pool: %v", err)
		panic(err)
	}

	// Verify connection
	if err := pool.Ping(context.Background()); err != nil {
		logrus.Errorf("failed to ping database: %v", err)
		panic(err)
	}

	Pool = pool
	log.Println("Database connected successfully")
}
