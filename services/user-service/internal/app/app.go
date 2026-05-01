package app

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/ashutoshkumar/crypto-app/services/user-service/internal/config"
	"github.com/ashutoshkumar/crypto-app/services/user-service/internal/events"
	"github.com/ashutoshkumar/crypto-app/services/user-service/internal/handler"
	"github.com/ashutoshkumar/crypto-app/services/user-service/internal/middleware"
	"github.com/ashutoshkumar/crypto-app/services/user-service/internal/repository"
	"github.com/ashutoshkumar/crypto-app/services/user-service/internal/service"
	"github.com/ashutoshkumar/crypto-app/shared/db"
	"github.com/ashutoshkumar/crypto-app/shared/utils"
	"github.com/go-kit/log"
	"gofr.dev/pkg/gofr"
	gofrhttp "gofr.dev/pkg/gofr/http"
)

func Run() error {
	cfg, err := config.LoadConfig()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	gofrApp := gofr.New()

	dbPool, err := db.NewPostgresPool(context.Background(), cfg.DBURL)
	if err != nil {
		return fmt.Errorf("connect to db: %w", err)
	}
	defer dbPool.Close()

	jwtManager := utils.NewJWTManager(cfg.JWTSecret, cfg.JWTIssuer, cfg.JWTExpiration, cfg.JWTAudience)
	userRepo := repository.NewPostgresUserRepository(dbPool)

	slogJSON := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	var notifier events.UserEventNotifier = events.NoopUserEvents{}
	kafkaPub := events.NewKafkaWriterPublisher(events.ParseBrokers(cfg.RedpandaBrokers))
	if kafkaPub != nil {
		defer func() { _ = kafkaPub.Close() }()
		eventPub := events.NewProtoEventPublisher(kafkaPub)
		notifier = events.NewProtoNotifier(eventPub, slogJSON)
	}

	logger := log.NewLogfmtLogger(os.Stdout)
	baseSvc := service.NewUserService(userRepo, jwtManager, notifier)
	userService := middleware.LoggingMiddleware(logger)(baseSvc)

	authHandler := handler.NewAuthHandler(userService)
	adminHandler := handler.NewAdminHandler(userService)

	gofrApp.UseMiddleware(
		gofrhttp.Middleware(middleware.RequestID()),
		gofrhttp.Middleware(middleware.AuthRateLimit(cfg.AuthRatePerSec, cfg.AuthRateBurst)),
		gofrhttp.Middleware(middleware.JWTHTTPMiddleware(jwtManager)),
	)

	gofrApp.POST("/api/v1/auth/register", authHandler.Register)
	gofrApp.POST("/api/v1/auth/login", authHandler.Login)
	gofrApp.POST("/api/v1/auth/accept-invite", authHandler.AcceptInvite)
	gofrApp.POST("/api/v1/auth/reset-password", authHandler.ResetPassword)
	gofrApp.PATCH("/api/v1/user/profile", authHandler.UpdateProfile)

	gofrApp.GET("/api/v1/admin/users", adminHandler.ListUsers)
	gofrApp.GET("/api/v1/admin/users/by-email", adminHandler.GetUserByEmail)
	gofrApp.GET("/api/v1/admin/users/{id}", adminHandler.GetUser)
	gofrApp.PATCH("/api/v1/admin/users/{id}/suspension", adminHandler.SetSuspended)
	gofrApp.POST("/api/v1/admin/users/{id}/invite", adminHandler.CreateInvite)
	gofrApp.POST("/api/v1/admin/users/{id}/password-reset", adminHandler.CreatePasswordReset)
	gofrApp.PATCH("/api/v1/admin/users/{id}/password", adminHandler.SetPassword)

	gofrApp.Run()

	return nil
}
