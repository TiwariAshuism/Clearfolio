package app

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/ledger-service/internal/cache"
	"github.com/ashutoshkumar/crypto-app/services/ledger-service/internal/config"
	"github.com/ashutoshkumar/crypto-app/services/ledger-service/internal/consumer"
	"github.com/ashutoshkumar/crypto-app/services/ledger-service/internal/events"
	"github.com/ashutoshkumar/crypto-app/services/ledger-service/internal/handler"
	"github.com/ashutoshkumar/crypto-app/services/ledger-service/internal/middleware"
	"github.com/ashutoshkumar/crypto-app/services/ledger-service/internal/repository"
	sharedcache "github.com/ashutoshkumar/crypto-app/shared/cache"
	"github.com/ashutoshkumar/crypto-app/shared/db"
	"github.com/ashutoshkumar/crypto-app/shared/utils"
	"gofr.dev/pkg/gofr"
	gofrhttp "gofr.dev/pkg/gofr/http"
)

// Run starts the ledger service.
func Run() error {
	cfg, err := config.LoadConfig()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	_ = cfg.HTTPPort // gofr reads HTTP_PORT from env; loaded for validation/defaults

	gofrApp := gofr.New()

	dbPool, err := db.NewPostgresPool(context.Background(), cfg.DBURL)
	if err != nil {
		return fmt.Errorf("connect to db: %w", err)
	}
	defer dbPool.Close()

	jwtManager := utils.NewJWTManager(cfg.JWTSecret, cfg.JWTIssuer, cfg.JWTExpiration, cfg.JWTAudience)

	ledgerRepo := repository.NewPostgresLedgerRepository(dbPool)
	var booksCache *cache.BooksCache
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
			booksCache = cache.NewBooksCache(rdb, 15*time.Second)
		} else {
			slog.Default().Warn("redis disabled", "err", err)
		}
	}
	ledgerHandler := handler.NewLedgerHandler(ledgerRepo, booksCache)

	// Kafka consumer for pipeline -> ledger ingestion.
	slogJSON := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	brokers := consumer.ParseBrokers(cfg.RedpandaBrokers)
	if len(brokers) > 0 {
		pub := events.NewKafkaWriterPublisher(brokers)
		defer func() { _ = pub.Close() }()
		pc := consumer.NewPipelineConsumer(brokers, cfg.ConsumerGroup, ledgerRepo, pub, slogJSON)
		go pc.Run(context.Background())
	}

	gofrApp.UseMiddleware(
		gofrhttp.Middleware(middleware.RequestID()),
		gofrhttp.Middleware(middleware.JWTHTTPMiddleware(jwtManager)),
	)

	// Truth-ledger endpoints.
	gofrApp.POST("/internal/ledger/ingest", ledgerHandler.IngestTransaction)
	gofrApp.GET("/api/v1/ledger/timeline", ledgerHandler.Timeline)
	gofrApp.GET("/api/v1/ledger/cashflow", ledgerHandler.Cashflow)
	gofrApp.GET("/api/v1/ledger/daily", ledgerHandler.DailySummary)
	gofrApp.GET("/api/v1/books/summary", ledgerHandler.BooksSummary)
	gofrApp.GET("/api/v1/books/entries", ledgerHandler.BooksEntries)
	gofrApp.GET("/api/v1/ledger/health", func(c *gofr.Context) (interface{}, error) {
		_ = json.NewEncoder(os.Stdout)
		return map[string]string{"status": "ok"}, nil
	})

	gofrApp.Run()

	return nil
}

