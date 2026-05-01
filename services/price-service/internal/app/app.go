package app

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/price-service/internal/cache"
	"github.com/ashutoshkumar/crypto-app/services/price-service/internal/config"
	"github.com/ashutoshkumar/crypto-app/services/price-service/internal/events"
	"github.com/ashutoshkumar/crypto-app/services/price-service/internal/handler"
	"github.com/ashutoshkumar/crypto-app/services/price-service/internal/middleware"
	"github.com/ashutoshkumar/crypto-app/services/price-service/internal/observability"
	"github.com/ashutoshkumar/crypto-app/services/price-service/internal/provider"
	"github.com/ashutoshkumar/crypto-app/services/price-service/internal/provider/binance"
	"github.com/ashutoshkumar/crypto-app/services/price-service/internal/provider/coinmarketcap"
	"github.com/ashutoshkumar/crypto-app/services/price-service/internal/provider/coingecko"
	"github.com/ashutoshkumar/crypto-app/services/price-service/internal/scheduler"
	"github.com/ashutoshkumar/crypto-app/services/price-service/internal/service"
	"github.com/ashutoshkumar/crypto-app/services/price-service/internal/stream"
	sharedcache "github.com/ashutoshkumar/crypto-app/shared/cache"
	"github.com/ashutoshkumar/crypto-app/shared/utils"
	"github.com/prometheus/client_golang/prometheus"
	"gofr.dev/pkg/gofr"
	gofrhttp "gofr.dev/pkg/gofr/http"
)

func Run() error {
	cfg, err := config.LoadConfig()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	app := gofr.New()

	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	reg := prometheus.NewRegistry()
	metrics := observability.NewMetrics(reg)

	var priceCache *cache.PriceCache
	if cfg.RedisAddr != "" {
		rdb, err := sharedcache.NewRedisClient(context.Background(), sharedcache.RedisOptions{
			Addr:     cfg.RedisAddr,
			Password: cfg.RedisPassword,
			DB:       cfg.RedisDB,
		})
		if err == nil {
			defer func() { _ = rdb.Close() }()
			priceCache = cache.NewPriceCache(rdb)
		} else {
			log.Warn("redis disabled", "err", err)
		}
	}

	bin := binance.New(cfg.BinanceBaseURL)
	assetMapOverride, err := coingecko.ParseAssetMapJSON(cfg.CoinGeckoAssetMapJSON)
	if err != nil {
		return err
	}
	cg := coingecko.New(coingecko.Options{
		BaseURL:          cfg.CoinGeckoBaseURL,
		APIKey:           cfg.CoinGeckoAPIKey,
		AssetToIDOverride: assetMapOverride,
	})
	providers := []provider.Provider{bin, cg}

	var publisher events.Publisher
	if cfg.EnablePriceUpdatedEvents {
		publisher = events.NewKafkaWriterPublisher(events.ParseBrokers(cfg.RedpandaBrokers))
		if publisher != nil {
			defer func() { _ = publisher.Close() }()
		} else {
			log.Warn("price.updated publisher disabled (no brokers configured)")
		}
	}

	svc := service.New(
		priceCache,
		providers,
		cg,
		service.Config{
			PriceTTL:     cfg.PriceTTL,
			GlitchMaxPct: cfg.GlitchMaxPct,
			GlitchWindow: cfg.GlitchWindow,
			FXCacheTTL:   30 * time.Second,
			EnablePriceUpdatedEvents: cfg.EnablePriceUpdatedEvents,
			PriceUpdatedTopic: cfg.PriceUpdatedTopic,
		},
		log,
		metrics,
		publisher,
	)

	if cfg.CoinMarketCapAPIKey != "" {
		cmc := coinmarketcap.New(coinmarketcap.Options{
			BaseURL: cfg.CoinMarketCapBaseURL,
			APIKey:  cfg.CoinMarketCapAPIKey,
		})
		svc.SetCoinMarketCapClient(cmc, cfg.HistoricalTTL)
	} else {
		log.Warn("coinmarketcap disabled (missing COINMARKETCAP_API_KEY)")
	}

	s := scheduler.New(svc, log)
	h := handler.New(svc, s)

	jwtSecret := strings.TrimSpace(os.Getenv("JWT_SECRET"))
	if jwtSecret == "" {
		jwtSecret = "supersecret"
	}
	jwtIssuer := strings.TrimSpace(os.Getenv("JWT_ISSUER"))
	if jwtIssuer == "" {
		jwtIssuer = "crypto-app"
	}
	jwtAudience := strings.TrimSpace(os.Getenv("JWT_AUDIENCE"))
	expStr := strings.TrimSpace(os.Getenv("JWT_EXPIRATION"))
	if expStr == "" {
		expStr = "168h"
	}
	jwtDur, derr := time.ParseDuration(expStr)
	if derr != nil {
		return fmt.Errorf("parse JWT_EXPIRATION: %w", derr)
	}
	jwtManager := utils.NewJWTManager(jwtSecret, jwtIssuer, jwtDur, jwtAudience)

	app.UseMiddleware(gofrhttp.Middleware(middleware.RequestID()))
	app.UseMiddleware(gofrhttp.Middleware(middleware.RequireAdminInternalJWT(jwtManager)))
	app.UseMiddleware(gofrhttp.Middleware(middleware.PublicRateLimit(cfg.PublicRPS, cfg.PublicBurst)))

	app.GET("/health", h.Health)
	app.GET("/metrics", handler.Metrics(reg))

	app.GET("/price/{asset}", h.GetPrice)
	app.GET("/prices", h.GetPrices)
	app.GET("/price/historical/{asset}", h.Historical)

	app.GET("/api/v1/price/{asset}", h.GetPrice)
	app.GET("/api/v1/prices", h.GetPrices)
	app.GET("/api/v1/price/historical/{asset}", h.Historical)
	app.GET("/api/v1/price/health", func(c *gofr.Context) (any, error) {
		_ = json.NewEncoder(os.Stdout)
		return map[string]string{"status": "ok"}, nil
	})

	bg, cancel := context.WithCancel(context.Background())
	defer cancel()
	s.Run(bg, cfg.TopAssetsCSV, cfg.TopRefreshInterval, cfg.OtherAssetsCSV, cfg.OtherRefreshInterval)

	if cfg.EnableBinanceWS && cfg.BinanceWSURL != "" {
		ws := stream.NewBinanceTradeStream(cfg.BinanceWSURL, log, svc)
		go func() {
			if err := ws.Run(bg); err != nil {
				log.Warn("binance websocket streamer stopped", "err", err)
			}
		}()
	}

	// Admin endpoint to re-read env config and update scheduler sets/intervals without redeploying.
	app.POST("/internal/price/reload-scheduler", h.ReloadScheduler)

	app.Run()
	return nil
}

