package utils

import (
	"os"

	"go.uber.org/zap"
)

// NewLogger creates a new zap logger based on the environment
func NewLogger(level string, format string) (*zap.Logger, error) {
	var config zap.Config

	switch format {
	case "json":
		config = zap.NewProductionConfig()
	case "console":
		config = zap.NewDevelopmentConfig()
	default:
		config = zap.NewProductionConfig()
	}

	// Set log level
	switch level {
	case "debug":
		config.Level = zap.NewAtomicLevelAt(zap.DebugLevel)
	case "info":
		config.Level = zap.NewAtomicLevelAt(zap.InfoLevel)
	case "warn":
		config.Level = zap.NewAtomicLevelAt(zap.WarnLevel)
	case "error":
		config.Level = zap.NewAtomicLevelAt(zap.ErrorLevel)
	default:
		config.Level = zap.NewAtomicLevelAt(zap.InfoLevel)
	}

	// Build logger
	logger, err := config.Build()
	if err != nil {
		return nil, err
	}

	return logger, nil
}

// NewDevelopmentLogger creates a development logger
func NewDevelopmentLogger() *zap.Logger {
	logger, err := zap.NewDevelopment()
	if err != nil {
		// Fallback to a basic logger
		logger = zap.NewNop()
	}
	return logger
}

// NewProductionLogger creates a production logger
func NewProductionLogger() *zap.Logger {
	logger, err := zap.NewProduction()
	if err != nil {
		// Fallback to a basic logger
		logger = zap.NewNop()
	}
	return logger
}

// GetLoggerFromEnv creates a logger based on environment variables
func GetLoggerFromEnv() *zap.Logger {
	env := os.Getenv("ENV")
	logLevel := os.Getenv("LOG_LEVEL")
	logFormat := os.Getenv("LOG_FORMAT")

	if logLevel == "" {
		logLevel = "info"
	}
	if logFormat == "" {
		logFormat = "json"
	}

	logger, err := NewLogger(logLevel, logFormat)
	if err != nil {
		// Fallback based on environment
		if env == "development" || env == "dev" {
			return NewDevelopmentLogger()
		}
		return NewProductionLogger()
	}

	return logger
}
