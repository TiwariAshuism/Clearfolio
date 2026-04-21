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
	viper.SetDefault("PORT", "8080")
	viper.SetDefault("DB_HOST", "localhost")
	viper.SetDefault("DB_PORT", "5432")
	viper.SetDefault("DB_USER", "user")
	viper.SetDefault("DB_PASSWORD", "password")
	viper.SetDefault("DB_NAME", "crypto_db")
	viper.SetDefault("JWT_EXPIRATION", "24h")
	viper.SetDefault("AUTH_RATE_LIMIT_RPS", 15.0)
	viper.SetDefault("AUTH_RATE_LIMIT_BURST", 30)
	viper.AutomaticEnv()

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, err
	}

	if config.DBURL == "" {
		config.DBURL = fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
			config.DBUser, config.DBPassword, config.DBHost, config.DBPort, config.DBName)
	}

	return &config, nil
}
