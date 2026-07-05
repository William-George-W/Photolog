package responses

import (
	userModels "blog/internal/modules/user/models"
	"fmt"
)

type User struct {
	ID           uint
	Image        string
	Name         string
	Email        string
	Introduction string
}

type Users struct {
	Data []User
}

func ToUser(user userModels.User) User {
	// 如果用户有上传头像，使用上传的头像，否则使用默认头像
	var avatarURL string
	if user.Avatar != "" {
		avatarURL = user.Avatar
	} else {
		avatarURL = fmt.Sprintf("https://ui-avatars.com/api/?name=%s", user.Name)
	}

	return User{
		ID:           user.ID,
		Name:         user.Name,
		Email:        user.Email,
		Image:        avatarURL,
		Introduction: user.Introduction,
	}
}
