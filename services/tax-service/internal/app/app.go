package app

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/tax-service/internal/cache"
	"github.com/ashutoshkumar/crypto-app/services/tax-service/internal/config"
	"github.com/ashutoshkumar/crypto-app/services/tax-service/internal/consumer"
	"github.com/ashutoshkumar/crypto-app/services/tax-service/internal/handler"
	"github.com/ashutoshkumar/crypto-app/services/tax-service/internal/insights"
	"github.com/ashutoshkumar/crypto-app/services/tax-service/internal/middleware"
	"github.com/ashutoshkumar/crypto-app/services/tax-service/internal/repository"
	"github.com/ashutoshkumar/crypto-app/services/tax-service/internal/rules"
	sharedcache "github.com/ashutoshkumar/crypto-app/shared/cache"
	"github.com/ashutoshkumar/crypto-app/shared/db"
	"github.com/ashutoshkumar/crypto-app/shared/utils"
	"gofr.dev/pkg/gofr"
	gofrhttp "gofr.dev/pkg/gofr/http"
)

// Run starts the tax service.
func Run() error {
	cfg, err := config.LoadConfig()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	_ = cfg.HTTPPort

	app := gofr.New()

	dbPool, err := db.NewPostgresPool(context.Background(), cfg.DBURL)
	if err != nil {
		return fmt.Errorf("connect to db: %w", err)
	}
	defer dbPool.Close()

	jwtManager := utils.NewJWTManager(
		cfg.JWTSecret,
		cfg.JWTIssuer,
		cfg.JWTExpiration,
		cfg.JWTAudience,
	)

	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	repo := repository.NewPostgresTaxRepository(dbPool)
	var summaryCache *cache.SummaryCache
	redisAddr := cfg.RedisAddr
	if redisAddr == "" && cfg.RedisHost != "" {
		redisAddr = cfg.RedisHost + ":" + cfg.RedisPort
	}
	if redisAddr != "" {
		rdb, err := sharedcache.NewRedisClient(context.Background(), sharedcache.RedisOptions{
			Addr:     redisAddr,
			Password: cfg.RedisPassword,
			DB:       cfg.RedisDB,
		})
		if err == nil {
			defer func() { _ = rdb.Close() }()
			summaryCache = cache.NewSummaryCache(rdb, 30*time.Second)
		} else {
			log.Warn("redis disabled", "err", err)
		}
	}
	tdsPolicy := rules.DefaultTDSPolicy()
	tdsPolicy.Mode = rules.TDSPolicyMode(cfg.TDSMode)
	tdsPolicy.BuyerCategory = rules.BuyerCategory(cfg.TDSBuyerCategory)
	tdsPolicy.ThresholdSpecifiedPaise = cfg.TDSThresholdSpecifiedPaise
	tdsPolicy.ThresholdOtherPaise = cfg.TDSThresholdOtherPaise
	ruleEngine := rules.NewIndiaVDARules(tdsPolicy)
	insightEngine := insights.NewEngine(repo, insights.EngineConfig{
		MinInterval: 5 * time.Minute,
		MaxPerDay:   10,
	})

	h := handler.NewTaxHandler(repo, ruleEngine, summaryCache)
	h.ScheduleVDAIncludeLossRows = cfg.ScheduleVDAIncludeLossRows
	h.DeductSellFee = cfg.DeductSellFee

	// Kafka consumer (optional).
	brokers := consumer.ParseBrokers(cfg.RedpandaBrokers)
	if len(brokers) > 0 {
		pub := consumer.NewKafkaPublisher(brokers)
		defer func() { _ = pub.Close() }()

		// Outbox publisher loop (durable publishing).
		go consumer.RunOutboxPublisher(context.Background(), repo, pub, log)

		c := consumer.NewLedgerUpdatedConsumer(consumer.LedgerUpdatedConsumerConfig{
			Brokers: brokers,
			GroupID: cfg.ConsumerGroup,
			DeductSellFee: cfg.DeductSellFee,
		}, repo, ruleEngine, insightEngine, pub, log)
		go c.Run(context.Background())
	}

	// Auth + request-id middleware matches other services.
	app.UseMiddleware(
		gofrhttp.Middleware(middleware.RequestID()),
		gofrhttp.Middleware(middleware.JWTHTTPMiddleware(jwtManager)),
	)

	// Internal admin endpoints.
	app.POST("/internal/tax/recompute", h.RecomputeUser)
	app.POST("/internal/tax/tds/import", h.ImportTDS)

	// Public API endpoints.
	app.GET("/api/v1/tax/summary/yearly", h.YearlySummary)
	app.GET("/api/v1/tax/summary/monthly", h.MonthlySummary)
	app.GET("/api/v1/tax/what-if", h.WhatIf)
	app.GET("/api/v1/tax/realized", h.ListRealized)
	app.GET("/api/v1/tax/unmatched", h.ListUnmatched)
	app.GET("/api/v1/tax/reports/schedule-vda", h.ScheduleVDA)
	app.GET("/api/v1/tax/income-events", h.IncomeEvents)
	app.GET("/api/v1/tax/raw-records", h.RawRecords)

	// Healthcheck endpoint.
	app.GET("/api/v1/tax/health", func(c *gofr.Context) (interface{}, error) {
		_ = json.NewEncoder(os.Stdout) // keep imports stable in gofr.
		return map[string]string{"status": "ok"}, nil
	})

	app.Run()
	return nil
}

