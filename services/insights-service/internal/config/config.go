package config

import (
	"fmt"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	HTTPPort string

	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBURL      string

	RedisHost     string
	RedisPort     string
	RedisAddr     string
	RedisPassword string
	RedisDB       int

	RedpandaBrokers string
	ConsumerGroup   string

	JWTSecret     string
	JWTIssuer     string
	JWTAudience   string
	JWTExpiration time.Duration

	InsightMaxPerDay int
	InsightCooldown  time.Duration
}

func LoadConfig() (Config, error) {
	v := viper.New()

	v.SetDefault("HTTP_PORT", "8085")
	v.SetDefault("DB_HOST", "localhost")
	v.SetDefault("DB_PORT", "5432")
	v.SetDefault("DB_USER", "user")
	v.SetDefault("DB_PASSWORD", "password")
	v.SetDefault("DB_NAME", "crypto_db")
	v.SetDefault("REDIS_PORT", "6379")
	v.SetDefault("CONSUMER_GROUP", "insights-service")
	v.SetDefault("JWT_EXPIRATION", "24h")
	v.SetDefault("INSIGHT_MAX_PER_DAY", 3)
	v.SetDefault("INSIGHT_COOLDOWN", "24h")

	v.AutomaticEnv()

	cfg := Config{
		HTTPPort: v.GetString("HTTP_PORT"),

		DBHost:     v.GetString("DB_HOST"),
		DBPort:     v.GetString("DB_PORT"),
		DBUser:     v.GetString("DB_USER"),
		DBPassword: v.GetString("DB_PASSWORD"),
		DBName:     v.GetString("DB_NAME"),
		DBURL:      v.GetString("DB_URL"),

		RedisHost:     v.GetString("REDIS_HOST"),
		RedisPort:     v.GetString("REDIS_PORT"),
		RedisAddr:     v.GetString("REDIS_ADDR"),
		RedisPassword: v.GetString("REDIS_PASSWORD"),
		RedisDB:       v.GetInt("REDIS_DB"),

		RedpandaBrokers: v.GetString("REDPANDA_BROKERS"),
		ConsumerGroup:   v.GetString("CONSUMER_GROUP"),

		JWTSecret:   v.GetString("JWT_SECRET"),
		JWTIssuer:   v.GetString("JWT_ISSUER"),
		JWTAudience: v.GetString("JWT_AUDIENCE"),

		InsightMaxPerDay: v.GetInt("INSIGHT_MAX_PER_DAY"),
	}

	exp, err := time.ParseDuration(v.GetString("JWT_EXPIRATION"))
	if err != nil {
		return Config{}, fmt.Errorf("parse JWT_EXPIRATION: %w", err)
	}
	cfg.JWTExpiration = exp

	cd, err := time.ParseDuration(v.GetString("INSIGHT_COOLDOWN"))
	if err != nil {
		return Config{}, fmt.Errorf("parse INSIGHT_COOLDOWN: %w", err)
	}
	cfg.InsightCooldown = cd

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

	if cfg.RedisAddr == "" && cfg.RedisHost != "" {
		cfg.RedisAddr = fmt.Sprintf("%s:%s", cfg.RedisHost, cfg.RedisPort)
	}
	if cfg.JWTSecret == "" || cfg.JWTIssuer == "" {
		return Config{}, fmt.Errorf("JWT_SECRET and JWT_ISSUER are required")
	}

	return cfg, nil
}
