package app

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"

	"github.com/ashutoshkumar/crypto-app/services/portfolio-service/internal/cache"
	"github.com/ashutoshkumar/crypto-app/services/portfolio-service/internal/config"
	"github.com/ashutoshkumar/crypto-app/services/portfolio-service/internal/consumer"
	"github.com/ashutoshkumar/crypto-app/services/portfolio-service/internal/handler"
	"github.com/ashutoshkumar/crypto-app/services/portfolio-service/internal/middleware"
	"github.com/ashutoshkumar/crypto-app/services/portfolio-service/internal/repository"
	"github.com/ashutoshkumar/crypto-app/services/portfolio-service/internal/service"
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

	var pcache *cache.PortfolioCache
	if cfg.RedisAddr != "" {
		rdb, err := sharedcache.NewRedisClient(context.Background(), sharedcache.RedisOptions{
			Addr:     cfg.RedisAddr,
			Password: cfg.RedisPassword,
			DB:       cfg.RedisDB,
		})
		if err == nil {
			defer func() { _ = rdb.Close() }()
			pcache = cache.NewPortfolioCache(rdb)
		} else {
			log.Warn("redis disabled", "err", err)
		}
	}

	repo := repository.NewPostgresRepository(dbPool)

	priceProvider, err := service.NewStaticPriceProvider(cfg.AssetINRRateJSON)
	if err != nil {
		return fmt.Errorf("parse ASSET_INR_RATES_JSON: %w", err)
	}

	svc := service.New(repo, pcache, priceProvider, cfg.SnapshotInterval, log)
	h := handler.New(repo, svc)

	jwtManager := utils.NewJWTManager(cfg.JWTSecret, cfg.JWTIssuer, cfg.JWTExpiration, cfg.JWTAudience)
	app.UseMiddleware(
		gofrhttp.Middleware(middleware.RequestID()),
		gofrhttp.Middleware(middleware.JWTHTTPMiddleware(jwtManager)),
	)

	app.GET("/api/v1/portfolio", h.GetPortfolio)
	// Static paths must register before /{asset}, otherwise "history" / "health"
	// are treated as asset symbols (GetAsset → entity not found).
	app.GET("/api/v1/portfolio/history", h.GetHistory)
	app.GET("/api/v1/portfolio/health", func(c *gofr.Context) (any, error) {
		_ = json.NewEncoder(os.Stdout)
		return map[string]string{"status": "ok"}, nil
	})
	app.GET("/api/v1/portfolio/{asset}", h.GetAsset)

	brokers := consumer.ParseBrokers(cfg.RedpandaBrokers)
	if len(brokers) > 0 {
		c := consumer.NewLedgerConsumer(consumer.ConsumerConfig{
			Brokers: brokers,
			GroupID: cfg.ConsumerGroup,
		}, repo, svc, log)
		defer func() { _ = c.Close() }()
		go c.Run(context.Background())
	}

	app.Run()
	return nil
}
