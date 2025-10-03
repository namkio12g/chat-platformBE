package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type server struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
}

type database struct {
	DSN string `yaml:"dsn"`
}

type Config struct {
	HTTP    server  `yaml:"http"`
	GRPC    server  `yaml:"grpc"`
	Database database `yaml:"database"`
}

func Load() (*Config, error) {
	configPath := os.Getenv("APP_CONFIG")
	if configPath == "" {
		configPath = filepath.Join("config", "config.yaml")
	}

	b, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(b, &cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}

	// Env overrides
	overrideFromEnv(&cfg)

	return &cfg, nil
}

func (c *Config) validate() error {
	if c.HTTP.Port == 0 || c.GRPC.Port == 0 {
		return errors.New("invalid config: ports must be set")
	}
	return nil
}

func overrideFromEnv(cfg *Config) {
	if v := os.Getenv("HTTP_HOST"); v != "" {
		cfg.HTTP.Host = v
	}
	if v := os.Getenv("HTTP_PORT"); v != "" {
		fmt.Sscanf(v, "%d", &cfg.HTTP.Port)
	}
	if v := os.Getenv("GRPC_HOST"); v != "" {
		cfg.GRPC.Host = v
	}
	if v := os.Getenv("GRPC_PORT"); v != "" {
		fmt.Sscanf(v, "%d", &cfg.GRPC.Port)
	}
	if v := os.Getenv("DATABASE_DSN"); v != "" {
		cfg.Database.DSN = os.ExpandEnv(v)
	}
}


