package app

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/ashutoshkumar/crypto-app/services/pipeline-service/internal/config"
	"github.com/ashutoshkumar/crypto-app/services/pipeline-service/internal/events"
	"github.com/ashutoshkumar/crypto-app/services/pipeline-service/internal/handler"
	"github.com/ashutoshkumar/crypto-app/services/pipeline-service/internal/middleware"
	"github.com/ashutoshkumar/crypto-app/services/pipeline-service/internal/metrics"
	"github.com/ashutoshkumar/crypto-app/services/pipeline-service/internal/normalizer"
	"github.com/ashutoshkumar/crypto-app/services/pipeline-service/internal/repository"
	"github.com/ashutoshkumar/crypto-app/services/pipeline-service/internal/service"
	"github.com/ashutoshkumar/crypto-app/services/pipeline-service/internal/upload"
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

	_ = cfg.HTTPPort

	app := gofr.New()

	dbPool, err := db.NewPostgresPool(context.Background(), cfg.DBURL)
	if err != nil {
		return fmt.Errorf("connect to db: %w", err)
	}
	defer dbPool.Close()

	repo := repository.New(dbPool)

	slogJSON := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	kafkaPub := events.NewKafkaWriterPublisher(events.ParseBrokers(cfg.RedpandaBrokers))
	if kafkaPub != nil {
		defer func() { _ = kafkaPub.Close() }()
	}
	jsonPub := events.NewJSONEventPublisher(kafkaPub)

	// Prometheus metrics.
	outboxMetrics := metrics.NewOutboxMetrics(nil)
	go func() {
		addr := ":" + cfg.MetricsPort
		slogJSON.Info("metrics server listening", "addr", addr)
		mux := http.NewServeMux()
		mux.Handle("/metrics", metrics.Handler())
		_ = http.ListenAndServe(addr, mux)
	}()

	// Outbox worker.
	outbox := service.NewOutboxPublisher(repo, kafkaPub, cfg.OutboxInterval, cfg.OutboxBatchSize, outboxMetrics)
	go outbox.Run(context.Background())

	assetRates := map[string]float64{}
	if cfg.AssetINRRateJSON != "" {
		_ = json.Unmarshal([]byte(cfg.AssetINRRateJSON), &assetRates)
	}

	jwtManager := utils.NewJWTManager(
		cfg.JWTSecret,
		cfg.JWTIssuer,
		cfg.JWTExpiration,
		cfg.JWTAudience,
	)

	// Streaming upload server (multipart CSV).
	up := &upload.Server{
		Repo:       repo,
		EventPub:   jsonPub,
		Conv:       normalizer.Converter{USDINRRate: cfg.USDINRRate, AssetINR: assetRates},
		JWTManager: jwtManager,
	}
	go func() {
		slogJSON.Info("upload server listening", "port", cfg.UploadPort)
		_ = http.ListenAndServe(":"+cfg.UploadPort, up.Handler())
	}()

	ingestHandler := handler.NewIngestHandler(repo, jsonPub, normalizer.Converter{USDINRRate: cfg.USDINRRate, AssetINR: assetRates})
	manualHandler := handler.NewManualHandler(ingestHandler)

	app.UseMiddleware(
		gofrhttp.Middleware(middleware.RequestID()),
		gofrhttp.Middleware(middleware.InternalRateLimit(10, 20)),
		gofrhttp.Middleware(middleware.BodyLimit(0)),
		gofrhttp.Middleware(middleware.JWTHTTPMiddleware(jwtManager)),
	)

	// Ingestion endpoints (internal).
	app.POST("/internal/pipeline/binance/trade", ingestHandler.IngestBinanceTrade)
	app.POST("/internal/pipeline/csv/trades", ingestHandler.IngestCSV)
	app.POST("/internal/pipeline/ingest", manualHandler.IngestNormalized)
	app.GET("/api/v1/pipeline/health", func(c *gofr.Context) (any, error) {
		_ = json.NewEncoder(os.Stdout)
		return map[string]string{"status": "ok"}, nil
	})

	slogJSON.Info("pipeline-service started", "http_port", cfg.HTTPPort)
	app.Run()
	return nil
}

