// Package config provides configuration management for the webhook server.
package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

// Config holds all configuration for the application.
type Config struct {
	Server   ServerConfig
	LINE     LINEConfig
	Database DatabaseConfig
}

// DatabaseConfig holds database configuration.
type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	Enabled  bool
}

// ServerConfig holds HTTP server configuration.
type ServerConfig struct {
	Host         string
	Port         int
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

// LINEConfig holds LINE Messaging API configuration.
type LINEConfig struct {
	ChannelSecret string
	ChannelToken  string
}

// Load loads configuration from environment variables.
func Load() (*Config, error) {
	channelSecret := os.Getenv("LINE_CHANNEL_SECRET")
	if channelSecret == "" {
		return nil, fmt.Errorf("LINE_CHANNEL_SECRET is required")
	}

	channelToken := os.Getenv("LINE_CHANNEL_TOKEN")
	if channelToken == "" {
		return nil, fmt.Errorf("LINE_CHANNEL_TOKEN is required")
	}

	port := 8080
	if portStr := os.Getenv("SERVER_PORT"); portStr != "" {
		var err error
		port, err = strconv.Atoi(portStr)
		if err != nil {
			return nil, fmt.Errorf("invalid SERVER_PORT: %w", err)
		}
	}

	host := os.Getenv("SERVER_HOST")
	if host == "" {
		host = "0.0.0.0"
	}

	readTimeout := 10 * time.Second
	if rtStr := os.Getenv("SERVER_READ_TIMEOUT"); rtStr != "" {
		var err error
		readTimeout, err = time.ParseDuration(rtStr)
		if err != nil {
			return nil, fmt.Errorf("invalid SERVER_READ_TIMEOUT: %w", err)
		}
	}

	writeTimeout := 10 * time.Second
	if wtStr := os.Getenv("SERVER_WRITE_TIMEOUT"); wtStr != "" {
		var err error
		writeTimeout, err = time.ParseDuration(wtStr)
		if err != nil {
			return nil, fmt.Errorf("invalid SERVER_WRITE_TIMEOUT: %w", err)
		}
	}

	// Database config (optional)
	dbEnabled := os.Getenv("DB_ENABLED") == "true"

	return &Config{
		Server: ServerConfig{
			Host:         host,
			Port:         port,
			ReadTimeout:  readTimeout,
			WriteTimeout: writeTimeout,
		},
		LINE: LINEConfig{
			ChannelSecret: channelSecret,
			ChannelToken:  channelToken,
		},
		Database: DatabaseConfig{
			Host:     getEnvOrDefault("DB_HOST", "localhost"),
			Port:     getEnvOrDefault("DB_PORT", "3306"),
			User:     getEnvOrDefault("DB_USER", "root"),
			Password: os.Getenv("DB_PASSWORD"),
			DBName:   getEnvOrDefault("DB_NAME", "food_webhook"),
			Enabled:  dbEnabled,
		},
	}, nil
}

// getEnvOrDefault gets environment variable with default value.
func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// Address returns the server address string.
func (c *ServerConfig) Address() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}
