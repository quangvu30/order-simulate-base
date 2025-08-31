package config

import (
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// Config holds all configuration for the application
type Config struct {
	Server    ServerConfig    `json:"server"`
	Database  DatabaseConfig  `json:"database"`
	WebSocket WebSocketConfig `json:"websocket"`
	Binance   BinanceConfig   `json:"binance"`
	Logging   LoggingConfig   `json:"logging"`
}

// ServerConfig holds server configuration
type ServerConfig struct {
	Host         string `json:"host"`
	Port         string `json:"port"`
	ReadTimeout  int    `json:"read_timeout"`
	WriteTimeout int    `json:"write_timeout"`
	IdleTimeout  int    `json:"idle_timeout"`
}

// DatabaseConfig holds database configuration
type DatabaseConfig struct {
	Type string `json:"type"`
	DSN  string `json:"dsn"`
}

// WebSocketConfig holds WebSocket configuration
type WebSocketConfig struct {
	ReadBufferSize  int  `json:"read_buffer_size"`
	WriteBufferSize int  `json:"write_buffer_size"`
	CheckOrigin     bool `json:"check_origin"`
}

// BinanceConfig holds Binance WebSocket configuration
type BinanceConfig struct {
	Enabled              bool     `json:"enabled"`
	WSBaseURL            string   `json:"ws_base_url"`
	ReconnectDelay       int      `json:"reconnect_delay_seconds"`
	MaxReconnectAttempts int      `json:"max_reconnect_attempts"`
	Symbols              []string `json:"symbols"`
}

// LoggingConfig holds logging configuration
type LoggingConfig struct {
	Level      string `json:"level"`
	Format     string `json:"format"`
	OutputPath string `json:"output_path"`
}

// Load loads configuration from environment variables
func Load() (*Config, error) {
	// Load .env file if it exists
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		return nil, err
	}

	config := &Config{
		Server: ServerConfig{
			Host:         getEnv("SERVER_HOST", "localhost"),
			Port:         getEnv("SERVER_PORT", "8080"),
			ReadTimeout:  getEnvAsInt("SERVER_READ_TIMEOUT", 30),
			WriteTimeout: getEnvAsInt("SERVER_WRITE_TIMEOUT", 30),
			IdleTimeout:  getEnvAsInt("SERVER_IDLE_TIMEOUT", 120),
		},
		Database: DatabaseConfig{
			Type: getEnv("DATABASE_TYPE", "memory"),
			DSN:  getEnv("DATABASE_DSN", ""),
		},
		WebSocket: WebSocketConfig{
			ReadBufferSize:  getEnvAsInt("WEBSOCKET_READ_BUFFER_SIZE", 1024),
			WriteBufferSize: getEnvAsInt("WEBSOCKET_WRITE_BUFFER_SIZE", 1024),
			CheckOrigin:     getEnvAsBool("WEBSOCKET_CHECK_ORIGIN", false),
		},
		Binance: BinanceConfig{
			Enabled:              getEnvAsBool("BINANCE_ENABLED", true),
			WSBaseURL:            getEnv("BINANCE_WS_BASE_URL", "wss://stream.binance.com:9443/ws"),
			ReconnectDelay:       getEnvAsInt("BINANCE_RECONNECT_DELAY", 5),
			MaxReconnectAttempts: getEnvAsInt("BINANCE_MAX_RECONNECT_ATTEMPTS", 10),
			Symbols:              getEnvAsSlice("BINANCE_SYMBOLS", []string{"BTCUSDT"}, ","),
		},
		Logging: LoggingConfig{
			Level:      getEnv("LOG_LEVEL", "info"),
			Format:     getEnv("LOG_FORMAT", "json"),
			OutputPath: getEnv("LOG_OUTPUT_PATH", "stdout"),
		},
	}

	return config, nil
}

// getEnv gets an environment variable with a fallback value
func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

// getEnvAsInt gets an environment variable as integer with a fallback value
func getEnvAsInt(key string, fallback int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return fallback
}

// getEnvAsBool gets an environment variable as boolean with a fallback value
func getEnvAsBool(key string, fallback bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolVal, err := strconv.ParseBool(value); err == nil {
			return boolVal
		}
	}
	return fallback
}

// getEnvAsSlice gets an environment variable as string slice with a fallback value
func getEnvAsSlice(key string, fallback []string, sep string) []string {
	if value := os.Getenv(key); value != "" {
		return strings.Split(value, sep)
	}
	return fallback
}
