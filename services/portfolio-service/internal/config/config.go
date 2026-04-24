package config

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	HTTPPort string `mapstructure:"HTTP_PORT"`

	DBHost     string `mapstructure:"DB_HOST"`
	DBPort     string `mapstructure:"DB_PORT"`
	DBUser     string `mapstructure:"DB_USER"`
	DBPassword string `mapstructure:"DB_PASSWORD"`
	DBName     string `mapstructure:"DB_NAME"`
	DBURL      string `mapstructure:"DB_URL"`

	RedisHost     string `mapstructure:"REDIS_HOST"`
	RedisPort     string `mapstructure:"REDIS_PORT"`
	RedisAddr     string `mapstructure:"REDIS_ADDR"`
	RedisPassword string `mapstructure:"REDIS_PASSWORD"`
	RedisDB       int    `mapstructure:"REDIS_DB"`

	RedpandaBrokers string `mapstructure:"REDPANDA_BROKERS"`
	ConsumerGroup   string `mapstructure:"CONSUMER_GROUP"`

	JWTSecret     string        `mapstructure:"JWT_SECRET"`
	JWTIssuer     string        `mapstructure:"JWT_ISSUER"`
	JWTAudience   string        `mapstructure:"JWT_AUDIENCE"`
	JWTExpiration time.Duration `mapstructure:"JWT_EXPIRATION"`

	AssetINRRateJSON string `mapstructure:"ASSET_INR_RATES_JSON"`

	SnapshotInterval time.Duration `mapstructure:"SNAPSHOT_INTERVAL"`
}

func LoadConfig() (*Config, error) {
	viper.SetDefault("HTTP_PORT", "8088")
	viper.SetDefault("DB_HOST", "localhost")
	viper.SetDefault("DB_PORT", "5432")
	viper.SetDefault("DB_USER", "user")
	viper.SetDefault("DB_PASSWORD", "password")
	viper.SetDefault("DB_NAME", "crypto_db")
	viper.SetDefault("REDIS_PORT", "6379")
	viper.SetDefault("JWT_EXPIRATION", "24h")
	viper.SetDefault("CONSUMER_GROUP", "portfolio-service")
	viper.SetDefault("ASSET_INR_RATES_JSON", "")
	viper.SetDefault("SNAPSHOT_INTERVAL", "5m")
	viper.AutomaticEnv()

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	// Viper's AutomaticEnv does not reliably populate Unmarshal for env-only
	// values unless they were also set in the internal settings map. Read the
	// auth-critical fields explicitly.
	if cfg.JWTSecret == "" {
		cfg.JWTSecret = viper.GetString("JWT_SECRET")
	}
	if cfg.JWTIssuer == "" {
		cfg.JWTIssuer = viper.GetString("JWT_ISSUER")
	}
	if cfg.JWTAudience == "" {
		cfg.JWTAudience = viper.GetString("JWT_AUDIENCE")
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

	if cfg.RedisAddr == "" && cfg.RedisHost != "" {
		cfg.RedisAddr = fmt.Sprintf("%s:%s", cfg.RedisHost, cfg.RedisPort)
	}

	if cfg.JWTSecret == "" || cfg.JWTIssuer == "" {
		return nil, fmt.Errorf("JWT_SECRET and JWT_ISSUER are required")
	}

	if cfg.AssetINRRateJSON != "" {
		var tmp map[string]float64
		if err := json.Unmarshal([]byte(cfg.AssetINRRateJSON), &tmp); err != nil {
			return nil, fmt.Errorf("invalid ASSET_INR_RATES_JSON: %w", err)
		}
	}

	return &cfg, nil
}
