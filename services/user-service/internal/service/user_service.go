package service

import (
	"context"
	"errors"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/user-service/api/dto"
	"github.com/ashutoshkumar/crypto-app/services/user-service/internal/events"
	"github.com/ashutoshkumar/crypto-app/services/user-service/internal/model"
	"github.com/ashutoshkumar/crypto-app/services/user-service/internal/repository"
	"github.com/ashutoshkumar/crypto-app/shared/utils"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrEmailAlreadyExists = errors.New("email already exists")
	ErrInvalidCredentials = errors.New("invalid credentials")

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
	email := emailString(req)
	existingUser, err := s.userRepo.GetByEmail(ctx, email)
	if err == nil && existingUser != nil {
		return ErrEmailAlreadyExists
	}
	if err != nil && !errors.Is(err, repository.ErrUserNotFound) {
		return err
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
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
