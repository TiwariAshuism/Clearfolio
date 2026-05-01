package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	HTTPPort string
	MetricsPort string

	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBURL      string

	KafkaBrokers []string
	ConsumerGroup string

	JWTSecret   string
	JWTIssuer   string
	JWTAudience string
}

func LoadConfig() (Config, error) {
	v := viper.New()

	v.SetDefault("HTTP_PORT", "8086")
	v.SetDefault("METRICS_PORT", "2122")
	v.SetDefault("DB_HOST", "localhost")
	v.SetDefault("DB_PORT", "5432")
	v.SetDefault("DB_USER", "user")
	v.SetDefault("DB_PASSWORD", "password")
	v.SetDefault("DB_NAME", "crypto_db")
	v.SetDefault("KAFKA_BROKERS", "localhost:9092")
	v.SetDefault("CONSUMER_GROUP", "notification-service")
	v.SetDefault("JWT_ISSUER", "crypto-app")

	v.AutomaticEnv()

	brokersStr := v.GetString("KAFKA_BROKERS")
	brokers := strings.Split(brokersStr, ",")

	cfg := Config{
		HTTPPort: v.GetString("HTTP_PORT"),
		MetricsPort: v.GetString("METRICS_PORT"),

		DBHost:     v.GetString("DB_HOST"),
		DBPort:     v.GetString("DB_PORT"),
		DBUser:     v.GetString("DB_USER"),
		DBPassword: v.GetString("DB_PASSWORD"),
		DBName:     v.GetString("DB_NAME"),
		DBURL:      v.GetString("DB_URL"),

		KafkaBrokers:  brokers,
		ConsumerGroup: v.GetString("CONSUMER_GROUP"),

		JWTSecret:   v.GetString("JWT_SECRET"),
		JWTIssuer:   v.GetString("JWT_ISSUER"),
		JWTAudience: v.GetString("JWT_AUDIENCE"),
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

	if strings.TrimSpace(cfg.JWTSecret) == "" {
		return Config{}, fmt.Errorf(
			"JWT_SECRET is required (use the same value as user-service for inbox Bearer validation)",
		)
	}

	return cfg, nil
}
