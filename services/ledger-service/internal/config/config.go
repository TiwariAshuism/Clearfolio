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
	JWTSecret     string        `mapstructure:"JWT_SECRET"`
	JWTIssuer     string        `mapstructure:"JWT_ISSUER"`
	JWTAudience   string        `mapstructure:"JWT_AUDIENCE"`
	JWTExpiration time.Duration `mapstructure:"JWT_EXPIRATION"`
	RedpandaBrokers string       `mapstructure:"REDPANDA_BROKERS"`
	ConsumerGroup   string       `mapstructure:"CONSUMER_GROUP"`
}

func LoadConfig() (*Config, error) {
	viper.SetDefault("HTTP_PORT", "8082")
	viper.SetDefault("DB_HOST", "localhost")
	viper.SetDefault("DB_PORT", "5432")
	viper.SetDefault("DB_USER", "user")
	viper.SetDefault("DB_PASSWORD", "password")
	viper.SetDefault("DB_NAME", "crypto_db")
	viper.SetDefault("JWT_EXPIRATION", "24h")
	viper.SetDefault("REDPANDA_BROKERS", "")
	viper.SetDefault("CONSUMER_GROUP", "ledger-service")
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

