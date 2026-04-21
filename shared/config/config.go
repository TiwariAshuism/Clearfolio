package config

import (
	"fmt"
	"os"
	"strconv"
)

type InfraConfig struct {
	DBHost          string
	DBPort          string
	DBUser          string
	DBPassword      string
	DBName          string
	DBURL           string
	RedisHost       string
	RedisPort       string
	RedisPassword   string
	RedisDB         int
	RedpandaBrokers string
}

func LoadInfraConfig() InfraConfig {
	cfg := InfraConfig{
		DBHost:          envOrDefault("DB_HOST", "localhost"),
		DBPort:          envOrDefault("DB_PORT", "5432"),
		DBUser:          envOrDefault("DB_USER", "user"),
		DBPassword:      envOrDefault("DB_PASSWORD", "password"),
		DBName:          envOrDefault("DB_NAME", "crypto_db"),
		RedisHost:       envOrDefault("REDIS_HOST", "localhost"),
		RedisPort:       envOrDefault("REDIS_PORT", "6379"),
		RedisPassword:   envOrDefault("REDIS_PASSWORD", ""),
		RedisDB:         envOrDefaultInt("REDIS_DB", 0),
		RedpandaBrokers: envOrDefault("REDPANDA_BROKERS", "localhost:9092"),
	}

	cfg.DBURL = envOrDefault("DB_URL", cfg.defaultDBURL())

	return cfg
}

func (c InfraConfig) defaultDBURL() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		c.DBUser,
		c.DBPassword,
		c.DBHost,
		c.DBPort,
		c.DBName,
	)
}

func (c InfraConfig) RedisAddr() string {
	return c.RedisHost + ":" + c.RedisPort
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}

func envOrDefaultInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}

	return parsed
}
