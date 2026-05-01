package app

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/notification-service/internal/abtest"
	"github.com/ashutoshkumar/crypto-app/services/notification-service/internal/config"
	"github.com/ashutoshkumar/crypto-app/services/notification-service/internal/consumer"
	"github.com/ashutoshkumar/crypto-app/services/notification-service/internal/engine"
	"github.com/ashutoshkumar/crypto-app/services/notification-service/internal/events"
	"github.com/ashutoshkumar/crypto-app/services/notification-service/internal/handler"
	"github.com/ashutoshkumar/crypto-app/services/notification-service/internal/middleware"
	"github.com/ashutoshkumar/crypto-app/services/notification-service/internal/observability"
	"github.com/ashutoshkumar/crypto-app/services/notification-service/internal/provider"
	"github.com/ashutoshkumar/crypto-app/services/notification-service/internal/repository"
	"github.com/ashutoshkumar/crypto-app/services/notification-service/internal/scheduler"
	"github.com/ashutoshkumar/crypto-app/services/notification-service/internal/service"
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
	observability.StartMetricsServer(context.Background(), ":"+cfg.MetricsPort, log)

	repo := repository.NewPostgresRepository(dbPool)
	eng := engine.NewDecisionEngine(repo)
	at := abtest.NewABTestEngine(repo)
	prov := provider.NewMockProvider(log)
	pub := events.NewKafkaPublisher(cfg.KafkaBrokers)
	defer func() { _ = pub.Close() }()
	go events.RunOutboxPublisher(context.Background(), repo, pub, log)
	go scheduler.New(repo, prov, log).Run(context.Background())

	svc := service.NewService(repo, eng, at, prov, pub, log)

	h := handler.New(svc)

	jwtManager := utils.NewJWTManager(cfg.JWTSecret, cfg.JWTIssuer, 24*time.Hour, cfg.JWTAudience)
	app.UseMiddleware(
		gofrhttp.Middleware(middleware.RequestID()),
		gofrhttp.Middleware(middleware.JWTHTTPMiddleware(jwtManager)),
	)

	app.GET("/health", func(c *gofr.Context) (any, error) {
		return map[string]string{"status": "ok"}, nil
	})

	app.GET("/api/v1/notifications", h.ListNotifications)
	app.POST("/api/v1/notifications/{id}/open", h.TrackOpen)
	app.POST("/api/v1/notifications/{id}/click", h.TrackClick)
	if len(cfg.KafkaBrokers) > 0 {
		c := consumer.NewInsightConsumer(consumer.ConsumerConfig{
			Brokers: cfg.KafkaBrokers,
			GroupID: cfg.ConsumerGroup,
		}, repo, svc, log)
		defer func() { _ = c.Close() }()
		go c.Run(context.Background())
	}

	app.Run()
	return nil
}
