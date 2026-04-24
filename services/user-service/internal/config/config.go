package config

import (
	"fmt"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	Port             string        `mapstructure:"PORT"`
	DBHost           string        `mapstructure:"DB_HOST"`
	DBPort           string        `mapstructure:"DB_PORT"`
	DBUser           string        `mapstructure:"DB_USER"`
	DBPassword       string        `mapstructure:"DB_PASSWORD"`
	DBName           string        `mapstructure:"DB_NAME"`
	DBURL            string        `mapstructure:"DB_URL"`
	JWTSecret        string        `mapstructure:"JWT_SECRET"`
	JWTIssuer        string        `mapstructure:"JWT_ISSUER"`
	JWTAudience      string        `mapstructure:"JWT_AUDIENCE"`
	JWTExpiration    time.Duration `mapstructure:"JWT_EXPIRATION"`
	RedpandaBrokers  string        `mapstructure:"REDPANDA_BROKERS"`
	AuthRatePerSec   float64       `mapstructure:"AUTH_RATE_LIMIT_RPS"`
	AuthRateBurst    int           `mapstructure:"AUTH_RATE_LIMIT_BURST"`
}

func LoadConfig() (*Config, error) {
	v := viper.New()

	v.SetDefault("PORT", "8080")
	v.SetDefault("DB_HOST", "localhost")
	v.SetDefault("DB_PORT", "5432")
	v.SetDefault("DB_USER", "user")
	v.SetDefault("DB_PASSWORD", "password")
	v.SetDefault("DB_NAME", "crypto_db")
	v.SetDefault("JWT_EXPIRATION", "24h")
	v.SetDefault("AUTH_RATE_LIMIT_RPS", 15.0)
	v.SetDefault("AUTH_RATE_LIMIT_BURST", 30)
	v.AutomaticEnv()

	jwtExp, err := time.ParseDuration(v.GetString("JWT_EXPIRATION"))
	if err != nil {
		return nil, fmt.Errorf("parse JWT_EXPIRATION: %w", err)
	}

	cfg := Config{
		Port:        v.GetString("PORT"),
		DBHost:      v.GetString("DB_HOST"),
		DBPort:      v.GetString("DB_PORT"),
		DBUser:      v.GetString("DB_USER"),
		DBPassword:  v.GetString("DB_PASSWORD"),
		DBName:      v.GetString("DB_NAME"),
		DBURL:       v.GetString("DB_URL"),
		JWTSecret:   v.GetString("JWT_SECRET"),
		JWTIssuer:   v.GetString("JWT_ISSUER"),
		JWTAudience: v.GetString("JWT_AUDIENCE"),
		JWTExpiration: jwtExp,
		RedpandaBrokers: v.GetString("REDPANDA_BROKERS"),
		AuthRatePerSec:  v.GetFloat64("AUTH_RATE_LIMIT_RPS"),
		AuthRateBurst:   v.GetInt("AUTH_RATE_LIMIT_BURST"),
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
