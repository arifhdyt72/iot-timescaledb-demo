package config

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	rotatelogs "github.com/lestrrat-go/file-rotatelogs"
	"github.com/sirupsen/logrus"
)

func InitLogger() {
	loc, errorData := time.LoadLocation("Asia/Jakarta")
	if errorData != nil {
		logrus.Fatalf("failed to load timezone: %v", errorData)
	}
	time.Local = loc

	exePath, err := os.Getwd()
	if err != nil {
		logrus.Fatalf("Failed to get working directory: %v", err)
	}

	logDir := filepath.Join(exePath, "logs")
	if _, err := os.Stat(logDir); os.IsNotExist(err) {
		if err := os.MkdirAll(logDir, 0755); err != nil {
			logrus.Fatalf("Failed to create log directory: %v", err)
		}
	}

	// File log akan dibuat dengan nama seperti logs/api-2025-05-08.log
	writer, err := rotatelogs.New(
		filepath.Join(logDir, "api-%Y-%m-%d.log"),
		rotatelogs.WithLinkName(filepath.Join(logDir, "api.log")), // simbolik link ke log terbaru
		rotatelogs.WithMaxAge(7*24*time.Hour),                     // simpan log selama 7 hari
		rotatelogs.WithRotationTime(24*time.Hour),                 // rotasi setiap hari
	)
	if err != nil {
		logrus.Fatalf("Failed to initialize log file rotator: %v", err)
	}

	logrus.SetFormatter(&logrus.TextFormatter{
		FullTimestamp:   true,
		TimestampFormat: "2006-01-02 15:04:05",
	})
	logrus.SetOutput(writer)
	logrus.SetLevel(logrus.InfoLevel)

	fmt.Println("Logger initialized successfully.")
}
