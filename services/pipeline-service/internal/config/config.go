package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	HTTPPort        string        `mapstructure:"HTTP_PORT"`
	MetricsPort     string        `mapstructure:"METRICS_PORT"`
	DBHost          string        `mapstructure:"DB_HOST"`
	DBPort          string        `mapstructure:"DB_PORT"`
	DBUser          string        `mapstructure:"DB_USER"`
	DBPassword      string        `mapstructure:"DB_PASSWORD"`
	DBName          string        `mapstructure:"DB_NAME"`
	DBURL           string        `mapstructure:"DB_URL"`
	RedpandaBrokers string        `mapstructure:"REDPANDA_BROKERS"`
	JWTSecret       string        `mapstructure:"JWT_SECRET"`
	JWTIssuer       string        `mapstructure:"JWT_ISSUER"`
	JWTAudience     string        `mapstructure:"JWT_AUDIENCE"`
	JWTExpiration   time.Duration `mapstructure:"JWT_EXPIRATION"`
	USDINRRate      float64       `mapstructure:"USD_INR_RATE"`
	AssetINRRateJSON string       `mapstructure:"ASSET_INR_RATES_JSON"`
	UploadPort      string        `mapstructure:"UPLOAD_PORT"`
	OutboxBatchSize int           `mapstructure:"OUTBOX_BATCH_SIZE"`
	OutboxInterval  time.Duration `mapstructure:"OUTBOX_POLL_INTERVAL"`
}

func LoadConfig() (*Config, error) {
	v := viper.New()

	sanitizeEnvString := func(s string) string {
		s = strings.TrimSpace(s)
		return strings.Map(func(r rune) rune {
			// Drop control characters (incl. CR/LF/TAB/NUL).
			if r < 32 || r == 127 {
				return -1
			}
			return r
		}, s)
	}

	v.SetDefault("HTTP_PORT", "8083")
	v.SetDefault("METRICS_PORT", "2123")
	v.SetDefault("DB_HOST", "localhost")
	v.SetDefault("DB_PORT", "5432")
	v.SetDefault("DB_USER", "user")
	v.SetDefault("DB_PASSWORD", "password")
	v.SetDefault("DB_NAME", "crypto_db")
	v.SetDefault("REDPANDA_BROKERS", "")
	v.SetDefault("OUTBOX_BATCH_SIZE", 50)
	v.SetDefault("OUTBOX_POLL_INTERVAL", "2s")
	v.SetDefault("JWT_SECRET", "")
	v.SetDefault("JWT_ISSUER", "")
	v.SetDefault("JWT_AUDIENCE", "")
	v.SetDefault("JWT_EXPIRATION", "24h")
	v.SetDefault("USD_INR_RATE", 83.0)
	v.SetDefault("ASSET_INR_RATES_JSON", "")
	v.SetDefault("UPLOAD_PORT", "8084")

	v.AutomaticEnv()

	outboxInterval, err := time.ParseDuration(v.GetString("OUTBOX_POLL_INTERVAL"))
	if err != nil {
		return nil, fmt.Errorf("parse OUTBOX_POLL_INTERVAL: %w", err)
	}
	jwtExp, err := time.ParseDuration(v.GetString("JWT_EXPIRATION"))
	if err != nil {
		return nil, fmt.Errorf("parse JWT_EXPIRATION: %w", err)
	}

	cfg := Config{
		HTTPPort: sanitizeEnvString(v.GetString("HTTP_PORT")),
		MetricsPort: sanitizeEnvString(v.GetString("METRICS_PORT")),
		DBHost:   sanitizeEnvString(v.GetString("DB_HOST")),
		DBPort:   sanitizeEnvString(v.GetString("DB_PORT")),
		DBUser:   sanitizeEnvString(v.GetString("DB_USER")),
		DBPassword: sanitizeEnvString(v.GetString("DB_PASSWORD")),
		DBName:   sanitizeEnvString(v.GetString("DB_NAME")),
		DBURL:    sanitizeEnvString(v.GetString("DB_URL")),

		RedpandaBrokers: sanitizeEnvString(v.GetString("REDPANDA_BROKERS")),

		JWTSecret:     sanitizeEnvString(v.GetString("JWT_SECRET")),
		JWTIssuer:     sanitizeEnvString(v.GetString("JWT_ISSUER")),
		JWTAudience:   sanitizeEnvString(v.GetString("JWT_AUDIENCE")),
		JWTExpiration: jwtExp,

		USDINRRate:       v.GetFloat64("USD_INR_RATE"),
		AssetINRRateJSON: sanitizeEnvString(v.GetString("ASSET_INR_RATES_JSON")),
		UploadPort:       sanitizeEnvString(v.GetString("UPLOAD_PORT")),
		OutboxBatchSize:  v.GetInt("OUTBOX_BATCH_SIZE"),
		OutboxInterval:   outboxInterval,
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

