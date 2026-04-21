package app

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/insights-service/internal/cache"
	"github.com/ashutoshkumar/crypto-app/services/insights-service/internal/config"
	"github.com/ashutoshkumar/crypto-app/services/insights-service/internal/consumer"
	"github.com/ashutoshkumar/crypto-app/services/insights-service/internal/engine"
	"github.com/ashutoshkumar/crypto-app/services/insights-service/internal/events"
	"github.com/ashutoshkumar/crypto-app/services/insights-service/internal/handler"
	"github.com/ashutoshkumar/crypto-app/services/insights-service/internal/middleware"
	"github.com/ashutoshkumar/crypto-app/services/insights-service/internal/repository"
	"github.com/ashutoshkumar/crypto-app/services/insights-service/internal/rules"
	"github.com/ashutoshkumar/crypto-app/services/insights-service/internal/service"
	sharedcache "github.com/ashutoshkumar/crypto-app/shared/cache"
	"github.com/ashutoshkumar/crypto-app/shared/db"
	"github.com/ashutoshkumar/crypto-app/shared/utils"
	"gofr.dev/pkg/gofr"
	gofrhttp "gofr.dev/pkg/gofr/http"
)

func Run() error {
	cfg, err := config.LoadConfig()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	app := gofr.New()

	dbPool, err := db.NewPostgresPool(context.Background(), cfg.DBURL)
	if err != nil {
		return fmt.Errorf("connect to db: %w", err)
	}
	defer dbPool.Close()

	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	var rdbCache *cache.InsightsCache
	if cfg.RedisAddr != "" {
		rdb, err := sharedcache.NewRedisClient(context.Background(), sharedcache.RedisOptions{
			Addr:     cfg.RedisAddr,
			Password: cfg.RedisPassword,
			DB:       cfg.RedisDB,
		})
		if err == nil {
			defer func() { _ = rdb.Close() }()
			rdbCache = cache.NewInsightsCache(rdb)
		} else {
			log.Warn("redis disabled", "err", err)
		}
	}

	repo := repository.NewPostgresRepository(dbPool)
	eng := engine.New(repo, rules.DefaultRules(), engine.Config{
		Cooldown:    cfg.InsightCooldown,
		MaxPerDay:   cfg.InsightMaxPerDay,
		RuleTimeout: 2 * time.Second,
	}, log)
	svc := service.New(repo, eng, rdbCache, log)

	h := handler.New(repo, rdbCache)

	jwtManager := utils.NewJWTManager(
		cfg.JWTSecret,
		cfg.JWTIssuer,
		cfg.JWTExpiration,
		cfg.JWTAudience,
	)

	app.UseMiddleware(
		gofrhttp.Middleware(middleware.RequestID()),
		gofrhttp.Middleware(middleware.JWTHTTPMiddleware(jwtManager)),
	)

	app.GET("/api/v1/insights", h.ListInsights)
	app.POST("/api/v1/insights/{id}/read", h.MarkRead)

	app.GET("/api/v1/insights/health", func(c *gofr.Context) (any, error) {
		_ = json.NewEncoder(os.Stdout)
		return map[string]string{"status": "ok"}, nil
	})

	brokers := consumer.ParseBrokers(cfg.RedpandaBrokers)
	if len(brokers) > 0 {
		pub := events.NewKafkaPublisher(brokers)
		if pub != nil {
			defer func() { _ = pub.Close() }()
		}

		c := consumer.NewUserEventConsumer(consumer.ConsumerConfig{
			Brokers: brokers,
			GroupID: cfg.ConsumerGroup,
		}, repo, svc, pub, log)
		defer func() { _ = c.Close() }()
		c.Run(context.Background())
	}

	app.Run()
	return nil
}
