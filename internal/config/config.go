package config

import (
	"fmt"
	"os"
	"strconv"
	"sync"
)

var (
	instance *Config
	once     sync.Once
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
}

type ServerConfig struct {
	Port string
	Mode string
}

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
	Migrate  bool
}

func GetConfig() *Config {
	once.Do(func() {
		cfg := &Config{
			Server: ServerConfig{
				Port: getEnv("SERVER_PORT", "8080"),
				Mode: getEnv("GIN_MODE", "debug"),
			},
			Database: DatabaseConfig{
				Host:     getEnv("DATABASE_HOST", "172.30.1.11"),
				Port:     getEnv("DATABASE_PORT", "30018"),
				User:     getEnv("DATABASE_USER", "postgres"),
				Password: getEnv("DATABASE_PASSWORD", ""),
				DBName:   getEnv("DATABASE_NAME", "ptp"),
				SSLMode:  getEnv("DATABASE_SSLMODE", "disable"),
				Migrate:  getEnv("DATABASE_MIGRATE", "true") == "true",
			},
		}

		if err := cfg.validate(); err != nil {
			panic(fmt.Errorf("config validation failed: %w", err))
		}
		instance = cfg
	})
	return instance
}

func (c *Config) validate() error {
	if c.Database.Password == "" {
		return fmt.Errorf("DATABASE_PASSWORD is required")
	}
	return nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if parsed, err := strconv.Atoi(value); err == nil {
			return parsed
		}
	}
	return defaultValue
}

var _ = getEnvInt
