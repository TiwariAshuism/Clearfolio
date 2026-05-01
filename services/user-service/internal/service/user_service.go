package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/user-service/api/dto"
	"github.com/ashutoshkumar/crypto-app/services/user-service/internal/events"
	"github.com/ashutoshkumar/crypto-app/services/user-service/internal/model"
	"github.com/ashutoshkumar/crypto-app/services/user-service/internal/repository"
	"github.com/ashutoshkumar/crypto-app/shared/utils"
	"golang.org/x/crypto/bcrypt"
)

// MinPasswordLen is the shortest password the API accepts (after trim).
const MinPasswordLen = 4

var (
	ErrEmailAlreadyExists = errors.New("email already exists")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrWeakPassword       = errors.New("password must be at least 4 characters")

	// dummyPasswordHash is used when the user is missing so bcrypt work still runs (timing resistance).
	dummyPasswordHash []byte
)

func init() {
	h, err := bcrypt.GenerateFromPassword([]byte("timing-mitigation-dummy"), bcrypt.DefaultCost)
	if err != nil {
		panic("user-service: bcrypt init: " + err.Error())
	}
	dummyPasswordHash = h
}

type UserService interface {
	Register(ctx context.Context, req dto.RegisterRequest) error
	Login(ctx context.Context, req dto.LoginRequest) (*dto.AuthResponse, error)
	UpdateProfile(ctx context.Context, userID uint64, req dto.UpdateProfileRequest) error
	AdminListUsers(ctx context.Context, limit, offset int32) ([]model.UserSummary, int64, error)
	AdminGetUser(ctx context.Context, id uint64) (*model.UserSummary, error)
	// AdminGetUserByEmail resolves a user id for admin tools (e.g. X-Act-As-User).
	AdminGetUserByEmail(ctx context.Context, email string) (*model.UserSummary, error)
	AdminSetSuspended(ctx context.Context, id uint64, suspended bool, reason string) error
	AdminCreateInvite(ctx context.Context, id uint64) (*dto.AdminInviteResponse, error)
	AdminCreatePasswordReset(ctx context.Context, id uint64) (*dto.AdminPasswordResetResponse, error)
	AdminSetPassword(ctx context.Context, id uint64, password string) error
	AcceptInvite(ctx context.Context, req dto.AcceptInviteRequest) (*dto.AuthResponse, error)
	ResetPassword(ctx context.Context, req dto.ResetPasswordRequest) (*dto.AuthResponse, error)
}

type userService struct {
	userRepo repository.UserRepository
	jwt      *utils.JWTManager
	events   events.UserEventNotifier
}

func NewUserService(userRepo repository.UserRepository, jwtManager *utils.JWTManager, notifier events.UserEventNotifier) UserService {
	if notifier == nil {
		notifier = events.NoopUserEvents{}
	}
	return &userService{
		userRepo: userRepo,
		jwt:      jwtManager,
		events:   notifier,
	}
}

func emailString(e dto.RegisterRequest) string {
	return string(e.Email)
}

func loginEmailString(e dto.LoginRequest) string {
	return string(e.Email)
}

func (s *userService) UpdateProfile(ctx context.Context, userID uint64, req dto.UpdateProfileRequest) error {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return err
	}

	user.DisplayName = req.DisplayName
	user.UpdatedAt = time.Now()

	if err := s.userRepo.Update(ctx, user); err != nil {
		return err
	}

	s.events.PublishProfileUpdated(ctx, user)
	return nil
}

func (s *userService) Register(ctx context.Context, req dto.RegisterRequest) error {
	pw := strings.TrimSpace(req.Password)
	if len(pw) < MinPasswordLen {
		return ErrWeakPassword
	}
	email := emailString(req)
	existingUser, err := s.userRepo.GetByEmail(ctx, email)
	if err == nil && existingUser != nil {
		return ErrEmailAlreadyExists
	}
	if err != nil && !errors.Is(err, repository.ErrUserNotFound) {
		return err
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user := &model.User{
		Email:        email,
		PasswordHash: string(hashedPassword),
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return err
	}

	s.events.PublishUserRegistered(ctx, user)
	return nil
}

func (s *userService) Login(ctx context.Context, req dto.LoginRequest) (*dto.AuthResponse, error) {
	email := loginEmailString(req)
	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			_ = bcrypt.CompareHashAndPassword(dummyPasswordHash, []byte(req.Password))
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	if user.IsSuspended {
		return nil, ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	role := user.Role
	if role == "" {
		role = utils.RoleUser
	}

	token, expiresIn, err := s.jwt.Generate(user.ID, role)
	if err != nil {
		return nil, err
	}

	at := time.Now().Unix()
	s.events.PublishUserLoggedIn(ctx, user.ID, at)

	r := role
	return &dto.AuthResponse{
		AccessToken: token,
		TokenType:   "Bearer",
		ExpiresIn:   expiresIn,
		Role:        &r,
	}, nil
}

func (s *userService) AdminListUsers(ctx context.Context, limit, offset int32) ([]model.UserSummary, int64, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	total, err := s.userRepo.CountUsers(ctx)
	if err != nil {
		return nil, 0, err
	}
	items, err := s.userRepo.ListSummaries(ctx, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (s *userService) AdminGetUser(ctx context.Context, id uint64) (*model.UserSummary, error) {
	return s.userRepo.GetSummaryByID(ctx, id)
}

func (s *userService) AdminGetUserByEmail(ctx context.Context, email string) (*model.UserSummary, error) {
	user, err := s.userRepo.GetByEmail(ctx, strings.TrimSpace(email))
	if err != nil {
		return nil, err
	}
	return &model.UserSummary{
		ID:          user.ID,
		Email:       user.Email,
		DisplayName: user.DisplayName,
		Role:        user.Role,
		IsSuspended: user.IsSuspended,
		CreatedAt:   user.CreatedAt,
		UpdatedAt:   user.UpdatedAt,
	}, nil
}

func (s *userService) AdminSetSuspended(ctx context.Context, id uint64, suspended bool, reason string) error {
	return s.userRepo.SetSuspension(ctx, id, suspended, reason)
}

func (s *userService) AdminCreateInvite(ctx context.Context, id uint64) (*dto.AdminInviteResponse, error) {
	token, tokenHash, err := newOpaqueToken()
	if err != nil {
		return nil, err
	}
	expiresAt := time.Now().Add(24 * time.Hour)
	if err := s.userRepo.SetInviteToken(ctx, id, tokenHash, expiresAt); err != nil {
		return nil, err
	}
	return &dto.AdminInviteResponse{InviteToken: token, ExpiresAt: expiresAt}, nil
}

func (s *userService) AdminCreatePasswordReset(ctx context.Context, id uint64) (*dto.AdminPasswordResetResponse, error) {
	token, tokenHash, err := newOpaqueToken()
	if err != nil {
		return nil, err
	}
	expiresAt := time.Now().Add(30 * time.Minute)
	if err := s.userRepo.SetPasswordResetToken(ctx, id, tokenHash, expiresAt); err != nil {
		return nil, err
	}
	return &dto.AdminPasswordResetResponse{ResetToken: token, ExpiresAt: expiresAt}, nil
}

func (s *userService) AdminSetPassword(ctx context.Context, id uint64, password string) error {
	p := strings.TrimSpace(password)
	if len(p) < MinPasswordLen {
		return ErrWeakPassword
	}
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(p), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return s.userRepo.AdminUpdatePasswordHash(ctx, id, string(hashedPassword))
}

func (s *userService) AcceptInvite(ctx context.Context, req dto.AcceptInviteRequest) (*dto.AuthResponse, error) {
	pw := strings.TrimSpace(req.Password)
	if req.InviteToken == "" || pw == "" {
		return nil, ErrInvalidCredentials
	}
	if len(pw) < MinPasswordLen {
		return nil, ErrWeakPassword
	}
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	user, err := s.userRepo.ConsumeInviteToken(ctx, hashOpaqueToken(req.InviteToken), string(hashedPassword), req.DisplayName)
	if err != nil {
		return nil, err
	}
	token, expiresIn, err := s.jwt.Generate(user.ID, user.Role)
	if err != nil {
		return nil, err
	}
	r := user.Role
	return &dto.AuthResponse{AccessToken: token, TokenType: "Bearer", ExpiresIn: expiresIn, Role: &r}, nil
}

func (s *userService) ResetPassword(ctx context.Context, req dto.ResetPasswordRequest) (*dto.AuthResponse, error) {
	pw := strings.TrimSpace(req.Password)
	if req.ResetToken == "" || pw == "" {
		return nil, ErrInvalidCredentials
	}
	if len(pw) < MinPasswordLen {
		return nil, ErrWeakPassword
	}
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	user, err := s.userRepo.ConsumePasswordResetToken(ctx, hashOpaqueToken(req.ResetToken), string(hashedPassword))
	if err != nil {
		return nil, err
	}
	token, expiresIn, err := s.jwt.Generate(user.ID, user.Role)
	if err != nil {
		return nil, err
	}
	r := user.Role
	return &dto.AuthResponse{AccessToken: token, TokenType: "Bearer", ExpiresIn: expiresIn, Role: &r}, nil
}

func newOpaqueToken() (string, string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", "", err
	}
	token := base64.RawURLEncoding.EncodeToString(b)
	return token, hashOpaqueToken(token), nil
}

func hashOpaqueToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
