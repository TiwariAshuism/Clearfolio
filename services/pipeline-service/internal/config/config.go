package config

import (
	"fmt"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	HTTPPort        string        `mapstructure:"HTTP_PORT"`
	DBHost          string        `mapstructure:"DB_HOST"`
	DBPort          string        `mapstructure:"DB_PORT"`
	DBUser          string        `mapstructure:"DB_USER"`
	DBPassword      string        `mapstructure:"DB_PASSWORD"`
	DBName          string        `mapstructure:"DB_NAME"`
	DBURL           string        `mapstructure:"DB_URL"`
	RedpandaBrokers string        `mapstructure:"REDPANDA_BROKERS"`
	USDINRRate      float64       `mapstructure:"USD_INR_RATE"`
	AssetINRRateJSON string       `mapstructure:"ASSET_INR_RATES_JSON"`
	UploadPort      string        `mapstructure:"UPLOAD_PORT"`
	OutboxBatchSize int           `mapstructure:"OUTBOX_BATCH_SIZE"`
	OutboxInterval  time.Duration `mapstructure:"OUTBOX_POLL_INTERVAL"`
}

func LoadConfig() (*Config, error) {
	viper.SetDefault("HTTP_PORT", "8083")
	viper.SetDefault("DB_HOST", "localhost")
	viper.SetDefault("DB_PORT", "5432")
	viper.SetDefault("DB_USER", "user")
	viper.SetDefault("DB_PASSWORD", "password")
	viper.SetDefault("DB_NAME", "crypto_db")
	viper.SetDefault("REDPANDA_BROKERS", "")
	viper.SetDefault("OUTBOX_BATCH_SIZE", 50)
	viper.SetDefault("OUTBOX_POLL_INTERVAL", "2s")
	viper.SetDefault("USD_INR_RATE", 83.0)
	viper.SetDefault("ASSET_INR_RATES_JSON", "")
	viper.SetDefault("UPLOAD_PORT", "8084")
	viper.AutomaticEnv()

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, err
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

