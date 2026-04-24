package config

import (
	"fmt"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	HTTPPort string

	RedisHost     string
	RedisPort     string
	RedisAddr     string
	RedisPassword string
	RedisDB       int

	RedpandaBrokers string
	PriceUpdatedTopic string
	EnablePriceUpdatedEvents bool

	PriceTTL time.Duration

	TopAssetsCSV   string
	OtherAssetsCSV string

	TopRefreshInterval   time.Duration
	OtherRefreshInterval time.Duration

	BinanceBaseURL   string
	CoinGeckoBaseURL string
	CoinGeckoAPIKey  string
	CoinGeckoAssetMapJSON string

	CoinMarketCapBaseURL string
	CoinMarketCapAPIKey  string
	HistoricalTTL         time.Duration

	EnableBinanceWS bool
	BinanceWSURL    string

	GlitchMaxPct float64
	GlitchWindow time.Duration

	PublicRPS   float64
	PublicBurst int
}

func LoadConfig() (Config, error) {
	v := viper.New()

	v.SetDefault("HTTP_PORT", "8089")

	v.SetDefault("REDIS_HOST", "localhost")
	v.SetDefault("REDIS_PORT", "6379")
	v.SetDefault("REDIS_DB", 0)

	v.SetDefault("REDPANDA_BROKERS", "")
	v.SetDefault("PRICE_UPDATED_TOPIC", "price.updated.v1")
	v.SetDefault("ENABLE_PRICE_UPDATED_EVENTS", false)

	v.SetDefault("PRICE_TTL", "10s")

	v.SetDefault("TOP_ASSETS", "BTC,ETH,SOL,BNB,XRP")
	v.SetDefault("OTHER_ASSETS", "")

	v.SetDefault("TOP_REFRESH_INTERVAL", "5s")
	v.SetDefault("OTHER_REFRESH_INTERVAL", "30s")

	v.SetDefault("BINANCE_BASE_URL", "https://api.binance.com")
	v.SetDefault("COINGECKO_BASE_URL", "https://api.coingecko.com/api/v3")
	v.SetDefault("COINGECKO_ASSET_MAP_JSON", "")

	v.SetDefault("COINMARKETCAP_BASE_URL", "https://pro-api.coinmarketcap.com")
	v.SetDefault("COINMARKETCAP_API_KEY", "")
	v.SetDefault("HISTORICAL_TTL", "1h")

	v.SetDefault("ENABLE_BINANCE_WS", false)
	v.SetDefault("BINANCE_WS_URL", "")

	v.SetDefault("GLITCH_MAX_PCT", 0.20)
	v.SetDefault("GLITCH_WINDOW", "1s")

	v.SetDefault("PUBLIC_RPS", 50.0)
	v.SetDefault("PUBLIC_BURST", 100)

	v.AutomaticEnv()

	priceTTL, err := time.ParseDuration(v.GetString("PRICE_TTL"))
	if err != nil {
		return Config{}, fmt.Errorf("parse PRICE_TTL: %w", err)
	}

	historicalTTL, err := time.ParseDuration(v.GetString("HISTORICAL_TTL"))
	if err != nil {
		return Config{}, fmt.Errorf("parse HISTORICAL_TTL: %w", err)
	}

	topEvery, err := time.ParseDuration(v.GetString("TOP_REFRESH_INTERVAL"))
	if err != nil {
		return Config{}, fmt.Errorf("parse TOP_REFRESH_INTERVAL: %w", err)
	}

	otherEvery, err := time.ParseDuration(v.GetString("OTHER_REFRESH_INTERVAL"))
	if err != nil {
		return Config{}, fmt.Errorf("parse OTHER_REFRESH_INTERVAL: %w", err)
	}

	glitchWindow, err := time.ParseDuration(v.GetString("GLITCH_WINDOW"))
	if err != nil {
		return Config{}, fmt.Errorf("parse GLITCH_WINDOW: %w", err)
	}

	cfg := Config{
		HTTPPort: v.GetString("HTTP_PORT"),

		RedisHost:     v.GetString("REDIS_HOST"),
		RedisPort:     v.GetString("REDIS_PORT"),
		RedisAddr:     v.GetString("REDIS_ADDR"),
		RedisPassword: v.GetString("REDIS_PASSWORD"),
		RedisDB:       v.GetInt("REDIS_DB"),

		RedpandaBrokers: v.GetString("REDPANDA_BROKERS"),
		PriceUpdatedTopic: v.GetString("PRICE_UPDATED_TOPIC"),
		EnablePriceUpdatedEvents: v.GetBool("ENABLE_PRICE_UPDATED_EVENTS"),

		PriceTTL: priceTTL,

		TopAssetsCSV:   v.GetString("TOP_ASSETS"),
		OtherAssetsCSV: v.GetString("OTHER_ASSETS"),

		TopRefreshInterval:   topEvery,
		OtherRefreshInterval: otherEvery,

		BinanceBaseURL:   v.GetString("BINANCE_BASE_URL"),
		CoinGeckoBaseURL: v.GetString("COINGECKO_BASE_URL"),
		CoinGeckoAPIKey:  v.GetString("COINGECKO_API_KEY"),
		CoinGeckoAssetMapJSON: v.GetString("COINGECKO_ASSET_MAP_JSON"),

		CoinMarketCapBaseURL: v.GetString("COINMARKETCAP_BASE_URL"),
		CoinMarketCapAPIKey:  v.GetString("COINMARKETCAP_API_KEY"),
		HistoricalTTL:         historicalTTL,

		EnableBinanceWS: v.GetBool("ENABLE_BINANCE_WS"),
		BinanceWSURL:    v.GetString("BINANCE_WS_URL"),

		GlitchMaxPct: v.GetFloat64("GLITCH_MAX_PCT"),
		GlitchWindow: glitchWindow,

		PublicRPS:   v.GetFloat64("PUBLIC_RPS"),
		PublicBurst: v.GetInt("PUBLIC_BURST"),
	}

	if cfg.RedisAddr == "" && cfg.RedisHost != "" {
		cfg.RedisAddr = fmt.Sprintf("%s:%s", cfg.RedisHost, cfg.RedisPort)
	}

	return cfg, nil
}

