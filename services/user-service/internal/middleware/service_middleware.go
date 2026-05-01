package middleware

import (
	"context"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/user-service/api/dto"
	"github.com/ashutoshkumar/crypto-app/services/user-service/internal/model"
	"github.com/ashutoshkumar/crypto-app/services/user-service/internal/service"
	"github.com/go-kit/log"
)

type loggingMiddleware struct {
	logger log.Logger
	next   service.UserService
}

func LoggingMiddleware(logger log.Logger) func(service.UserService) service.UserService {
	return func(next service.UserService) service.UserService {
		return &loggingMiddleware{logger, next}
	}
}

func (mw loggingMiddleware) Register(ctx context.Context, req dto.RegisterRequest) (err error) {
	defer func(begin time.Time) {
		_ = mw.logger.Log(
			"method", "Register",
			"email", string(req.Email),
			"err", err,
			"took", time.Since(begin),
		)
	}(time.Now())
	return mw.next.Register(ctx, req)
}

func (mw loggingMiddleware) Login(ctx context.Context, req dto.LoginRequest) (resp *dto.AuthResponse, err error) {
	defer func(begin time.Time) {
		_ = mw.logger.Log(
			"method", "Login",
			"email", string(req.Email),
			"err", err,
			"took", time.Since(begin),
		)
	}(time.Now())
	return mw.next.Login(ctx, req)
}

func (mw loggingMiddleware) UpdateProfile(ctx context.Context, userID uint64, req dto.UpdateProfileRequest) (err error) {
	defer func(begin time.Time) {
		_ = mw.logger.Log(
			"method", "UpdateProfile",
			"user_id", userID,
			"err", err,
			"took", time.Since(begin),
		)
	}(time.Now())

	return mw.next.UpdateProfile(ctx, userID, req)
}

func (mw loggingMiddleware) AdminListUsers(ctx context.Context, limit, offset int32) (items []model.UserSummary, total int64, err error) {
	defer func(begin time.Time) {
		_ = mw.logger.Log(
			"method", "AdminListUsers",
			"limit", limit,
			"offset", offset,
			"err", err,
			"took", time.Since(begin),
		)
	}(time.Now())
	return mw.next.AdminListUsers(ctx, limit, offset)
}

func (mw loggingMiddleware) AdminGetUser(ctx context.Context, id uint64) (u *model.UserSummary, err error) {
	defer func(begin time.Time) {
		_ = mw.logger.Log(
			"method", "AdminGetUser",
			"user_id", id,
			"err", err,
			"took", time.Since(begin),
		)
	}(time.Now())
	return mw.next.AdminGetUser(ctx, id)
}

func (mw loggingMiddleware) AdminGetUserByEmail(ctx context.Context, email string) (u *model.UserSummary, err error) {
	defer func(begin time.Time) {
		_ = mw.logger.Log(
			"method", "AdminGetUserByEmail",
			"err", err,
			"took", time.Since(begin),
		)
	}(time.Now())
	return mw.next.AdminGetUserByEmail(ctx, email)
}

func (mw loggingMiddleware) AdminSetSuspended(ctx context.Context, id uint64, suspended bool, reason string) (err error) {
	defer func(begin time.Time) {
		_ = mw.logger.Log(
			"method", "AdminSetSuspended",
			"user_id", id,
			"suspended", suspended,
			"err", err,
			"took", time.Since(begin),
		)
	}(time.Now())
	return mw.next.AdminSetSuspended(ctx, id, suspended, reason)
}

func (mw loggingMiddleware) AdminCreateInvite(ctx context.Context, id uint64) (resp *dto.AdminInviteResponse, err error) {
	defer func(begin time.Time) {
		_ = mw.logger.Log(
			"method", "AdminCreateInvite",
			"user_id", id,
			"err", err,
			"took", time.Since(begin),
		)
	}(time.Now())
	return mw.next.AdminCreateInvite(ctx, id)
}

func (mw loggingMiddleware) AdminCreatePasswordReset(ctx context.Context, id uint64) (resp *dto.AdminPasswordResetResponse, err error) {
	defer func(begin time.Time) {
		_ = mw.logger.Log(
			"method", "AdminCreatePasswordReset",
			"user_id", id,
			"err", err,
			"took", time.Since(begin),
		)
	}(time.Now())
	return mw.next.AdminCreatePasswordReset(ctx, id)
}

func (mw loggingMiddleware) AdminSetPassword(ctx context.Context, id uint64, password string) (err error) {
	defer func(begin time.Time) {
		_ = mw.logger.Log(
			"method", "AdminSetPassword",
			"user_id", id,
			"err", err,
			"took", time.Since(begin),
		)
	}(time.Now())
	return mw.next.AdminSetPassword(ctx, id, password)
}

func (mw loggingMiddleware) AcceptInvite(ctx context.Context, req dto.AcceptInviteRequest) (resp *dto.AuthResponse, err error) {
	defer func(begin time.Time) {
		_ = mw.logger.Log(
			"method", "AcceptInvite",
			"err", err,
			"took", time.Since(begin),
		)
	}(time.Now())
	return mw.next.AcceptInvite(ctx, req)
}

func (mw loggingMiddleware) ResetPassword(ctx context.Context, req dto.ResetPasswordRequest) (resp *dto.AuthResponse, err error) {
	defer func(begin time.Time) {
		_ = mw.logger.Log(
			"method", "ResetPassword",
			"err", err,
			"took", time.Since(begin),
		)
	}(time.Now())
	return mw.next.ResetPassword(ctx, req)
}
