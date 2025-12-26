package config

import (
	"encoding/json"
	"os"
	"time"
)

type LogLevel string

const (
	LogLevelInfo    LogLevel = "info"
	LogLevelError   LogLevel = "error"
	LogLevelWarning LogLevel = "warning"
)

type BackendConfig struct {
	URL            string        `json:"url"`
	Weight         int           `json:"weight"`
	MaxConnections int           `json:"max_connections"`
	HealtCheck     time.Duration `json:"healt_check_interval"`
}

type Config struct {
	Port         int             `json:"port"`
	ReadTimeout  time.Duration   `json:"read_timeout"`
	WriteTimeout time.Duration   `json:"write_timeout"`
	Backends     []BackendConfig `json:"backends"`
	LogLevel     LogLevel        `json:"log_level"`
}

func LoadConfig(path string) (*Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	cfg := &Config{
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		LogLevel:     LogLevelInfo,
	}

	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}
