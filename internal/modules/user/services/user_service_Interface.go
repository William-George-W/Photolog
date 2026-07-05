package services

import (
	"blog/internal/modules/user/requests/auth"
	"blog/internal/modules/user/requests/profile"
	UserResponse "blog/internal/modules/user/responses"
)

type UserServiceInterface interface {
	Create(request auth.RegisterRequest) (UserResponse.User, error)
	CheckUserExists(email string) bool
	HandUserLogin(request auth.LoginRequest) (UserResponse.User, error)
	Update(user UserResponse.User, request profile.UpdateRequest) (UserResponse.User, error)
	UpdateName(currentUser UserResponse.User, name string) (UserResponse.User, error)
	UpdateEmail(currentUser UserResponse.User, email string) (UserResponse.User, error)
	UpdateAvatar(currentUser UserResponse.User, avatar *profile.UpdateRequest) (UserResponse.User, error)
	UpdatePassword(currentUser UserResponse.User, oldPassword, newPassword, passwordConfirmation string) (UserResponse.User, error)
	UpdateIntroduction(currentUser UserResponse.User, introduction string) (UserResponse.User, error)
}
