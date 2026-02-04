package config

import (
	"os"
	"testing"
)

func TestLoad(t *testing.T) {
	tests := []struct {
		name        string
		envVars     map[string]string
		expectError bool
		validate    func(*Config) bool
	}{
		{
			name: "valid configuration",
			envVars: map[string]string{
				"LINE_CHANNEL_SECRET": "test_secret",
				"LINE_CHANNEL_TOKEN":  "test_token",
			},
			expectError: false,
			validate: func(cfg *Config) bool {
				return cfg.LINE.ChannelSecret == "test_secret" &&
					cfg.LINE.ChannelToken == "test_token" &&
					cfg.Server.Port == 8080 &&
					cfg.Server.Host == "0.0.0.0"
			},
		},
		{
			name: "missing channel secret",
			envVars: map[string]string{
				"LINE_CHANNEL_TOKEN": "test_token",
			},
			expectError: true,
		},
		{
			name: "missing channel token",
			envVars: map[string]string{
				"LINE_CHANNEL_SECRET": "test_secret",
			},
			expectError: true,
		},
		{
			name: "custom port",
			envVars: map[string]string{
				"LINE_CHANNEL_SECRET": "test_secret",
				"LINE_CHANNEL_TOKEN":  "test_token",
				"SERVER_PORT":         "3000",
			},
			expectError: false,
			validate: func(cfg *Config) bool {
				return cfg.Server.Port == 3000
			},
		},
		{
			name: "invalid port",
			envVars: map[string]string{
				"LINE_CHANNEL_SECRET": "test_secret",
				"LINE_CHANNEL_TOKEN":  "test_token",
				"SERVER_PORT":         "invalid",
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Clear relevant env vars
			os.Unsetenv("LINE_CHANNEL_SECRET")
			os.Unsetenv("LINE_CHANNEL_TOKEN")
			os.Unsetenv("SERVER_PORT")
			os.Unsetenv("SERVER_HOST")

			// Set test env vars
			for k, v := range tt.envVars {
				os.Setenv(k, v)
			}

			cfg, err := Load()

			if tt.expectError {
				if err == nil {
					t.Error("expected error but got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if tt.validate != nil && !tt.validate(cfg) {
				t.Error("validation failed")
			}
		})
	}
}

func TestServerConfigAddress(t *testing.T) {
	tests := []struct {
		name     string
		config   ServerConfig
		expected string
	}{
		{
			name:     "default address",
			config:   ServerConfig{Host: "0.0.0.0", Port: 8080},
			expected: "0.0.0.0:8080",
		},
		{
			name:     "localhost with custom port",
			config:   ServerConfig{Host: "localhost", Port: 3000},
			expected: "localhost:3000",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.config.Address()
			if result != tt.expected {
				t.Errorf("expected %s, got %s", tt.expected, result)
			}
		})
	}
}
