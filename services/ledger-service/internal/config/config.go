package config

import (
	"fmt"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	HTTPPort      string        `mapstructure:"HTTP_PORT"`
	DBHost        string        `mapstructure:"DB_HOST"`
	DBPort        string        `mapstructure:"DB_PORT"`
	DBUser        string        `mapstructure:"DB_USER"`
	DBPassword    string        `mapstructure:"DB_PASSWORD"`
	DBName        string        `mapstructure:"DB_NAME"`
	DBURL         string        `mapstructure:"DB_URL"`
	RedisHost     string        `mapstructure:"REDIS_HOST"`
	RedisPort     string        `mapstructure:"REDIS_PORT"`
	RedisPassword string        `mapstructure:"REDIS_PASSWORD"`
	RedisDB       int           `mapstructure:"REDIS_DB"`
	RedisAddr     string        `mapstructure:"REDIS_ADDR"`
	JWTSecret     string        `mapstructure:"JWT_SECRET"`
	JWTIssuer     string        `mapstructure:"JWT_ISSUER"`
	JWTAudience   string        `mapstructure:"JWT_AUDIENCE"`
	JWTExpiration time.Duration `mapstructure:"JWT_EXPIRATION"`
	RedpandaBrokers string       `mapstructure:"REDPANDA_BROKERS"`
	ConsumerGroup   string       `mapstructure:"CONSUMER_GROUP"`
}

func LoadConfig() (*Config, error) {
	v := viper.New()

	v.SetDefault("HTTP_PORT", "8082")
	v.SetDefault("DB_HOST", "localhost")
	v.SetDefault("DB_PORT", "5432")
	v.SetDefault("DB_USER", "user")
	v.SetDefault("DB_PASSWORD", "password")
	v.SetDefault("DB_NAME", "crypto_db")
	v.SetDefault("REDIS_HOST", "")
	v.SetDefault("REDIS_PORT", "6379")
	v.SetDefault("REDIS_PASSWORD", "")
	v.SetDefault("REDIS_DB", 0)
	v.SetDefault("REDIS_ADDR", "")
	v.SetDefault("JWT_EXPIRATION", "24h")
	v.SetDefault("REDPANDA_BROKERS", "")
	v.SetDefault("CONSUMER_GROUP", "ledger-service")
	v.AutomaticEnv()

	jwtExp, err := time.ParseDuration(v.GetString("JWT_EXPIRATION"))
	if err != nil {
		return nil, fmt.Errorf("parse JWT_EXPIRATION: %w", err)
	}

	cfg := Config{
		HTTPPort: v.GetString("HTTP_PORT"),
		DBHost:   v.GetString("DB_HOST"),
		DBPort:   v.GetString("DB_PORT"),
		DBUser:   v.GetString("DB_USER"),
		DBPassword: v.GetString("DB_PASSWORD"),
		DBName:   v.GetString("DB_NAME"),
		DBURL:    v.GetString("DB_URL"),
		RedisHost:     v.GetString("REDIS_HOST"),
		RedisPort:     v.GetString("REDIS_PORT"),
		RedisPassword: v.GetString("REDIS_PASSWORD"),
		RedisDB:       v.GetInt("REDIS_DB"),
		RedisAddr:     v.GetString("REDIS_ADDR"),
		JWTSecret: v.GetString("JWT_SECRET"),
		JWTIssuer: v.GetString("JWT_ISSUER"),
		JWTAudience: v.GetString("JWT_AUDIENCE"),
		JWTExpiration: jwtExp,
		RedpandaBrokers: v.GetString("REDPANDA_BROKERS"),
		ConsumerGroup:   v.GetString("CONSUMER_GROUP"),
	}

	if cfg.DBURL == "" {
		cfg.DBURL = fmt.Sprintf(
			"postgres://%s:%s@%s:%s/%s?sslmode=disable",
			cfg.DBUser,
			cfg.DBPassword,
			cfg.DBHost,
			cfg.DBPort,
			cfg.DBName,
		)
	}

	return &cfg, nil
}

