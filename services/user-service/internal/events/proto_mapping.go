package events

import (
	userv1 "github.com/ashutoshkumar/crypto-app/services/user-service/internal/gen/proto/user/v1"
	"github.com/ashutoshkumar/crypto-app/services/user-service/internal/model"
)

func ProtoUserRegistered(u *model.User) *userv1.UserRegisteredEvent {
	return &userv1.UserRegisteredEvent{
		UserId:        u.ID,
		Email:         u.Email,
		CreatedAtUnix: u.CreatedAt.Unix(),
	}
}

func ProtoUserLoggedIn(userID uint64, atUnix int64) *userv1.UserLoggedInEvent {
	return &userv1.UserLoggedInEvent{
		UserId:         userID,
		LoggedInAtUnix: atUnix,
	}
}

func ProtoUserProfileUpdated(u *model.User) *userv1.UserProfileUpdatedEvent {
	return &userv1.UserProfileUpdatedEvent{
		UserId:        u.ID,
		DisplayName:   u.DisplayName,
		UpdatedAtUnix: u.UpdatedAt.Unix(),
	}
}
