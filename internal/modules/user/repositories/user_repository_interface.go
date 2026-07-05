package repositories

import (
	userModel "blog/internal/modules/user/models"
)

type UserRepositoryInterface interface {
	Create(User userModel.User) userModel.User
	FindEmail(email string) userModel.User
	FindByID(id int) userModel.User
	Update(user userModel.User) userModel.User
}
