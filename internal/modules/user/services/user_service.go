package services

import (
	userModel "blog/internal/modules/user/models"
	UserRepository "blog/internal/modules/user/repositories"
	"blog/internal/modules/user/requests/auth"
	"blog/internal/modules/user/requests/profile"
	UserResponse "blog/internal/modules/user/responses"
	"blog/pkg/upload"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	userRepository UserRepository.UserRepositoryInterface
}

func New() *UserService {
	return &UserService{
		userRepository: UserRepository.New(),
	}
}

func (userService *UserService) Create(request auth.RegisterRequest) (UserResponse.User, error) {
	var response UserResponse.User
	var user userModel.User

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(request.Password), 12)
	if err != nil {
		return response, errors.New("hashed password password")
	}

	user.Name = request.Name
	user.Email = request.Email
	user.Password = string(hashedPassword)

	newUser := userService.userRepository.Create(user)

	if newUser.ID == 0 {
		return response, errors.New("error on creating the user")
	}
	return UserResponse.ToUser(newUser), nil
}

func (userService *UserService) CheckUserExists(email string) bool {
	user := userService.userRepository.FindEmail(email)

	if user.ID != 0 {
		return true
	}
	return false
}

func (userService *UserService) HandUserLogin(request auth.LoginRequest) (UserResponse.User, error) {
	var response UserResponse.User
	existsUser := userService.userRepository.FindEmail(request.Email)

	if existsUser.ID == 0 {
		return response, errors.New("invalid credentials")
	}

	err := bcrypt.CompareHashAndPassword([]byte(existsUser.Password), []byte(request.Password))

	if err != nil {
		return response, errors.New("invalid credentials")
	}

	return UserResponse.ToUser(existsUser), nil

}

func (userService *UserService) Update(currentUser UserResponse.User, request profile.UpdateRequest) (UserResponse.User, error) {
	var response UserResponse.User
	user := userService.userRepository.FindByID(int(currentUser.ID))

	if user.ID == 0 {
		return response, errors.New("user not found")
	}

	// 检查邮箱是否被其他用户使用
	if user.Email != request.Email {
		existingUser := userService.userRepository.FindEmail(request.Email)
		if existingUser.ID != 0 && existingUser.ID != user.ID {
			return response, errors.New("email already taken")
		}
	}

	// 处理头像上传
	if request.Avatar != nil {
		avatarPath, err := upload.SaveImage(request.Avatar, filepath.Join("assets", "uploads", "avatars"))
		if err != nil {
			return response, err
		}
		user.Avatar = avatarPath
	}

	// 分开处理密码修改
	if request.Password != "" || request.OldPassword != "" {
		// 如果提供了新密码或旧密码，则进行密码修改流程
		if request.Password == "" {
			return response, errors.New("new password is required when old password is provided")
		}
		if request.OldPassword == "" {
			return response, errors.New("old password is required when changing password")
		}

		// 验证旧密码
		err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(request.OldPassword))
		if err != nil {
			return response, errors.New("incorrect old password")
		}

		// 验证密码确认
		if request.Password != request.PasswordConfirmation {
			return response, errors.New("password confirmation does not match")
		}

		// 验证新密码长度
		if len(request.Password) < 8 {
			return response, errors.New("new password must be at least 8 characters")
		}

		// 更新密码
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(request.Password), 12)
		if err != nil {
			return response, errors.New("error hashing password")
		}
		user.Password = string(hashedPassword)
	}

	// 更新基本信息
	user.Name = request.Name
	user.Email = request.Email
	user.Introduction = request.Introduction

	updatedUser := userService.userRepository.Update(user)
	return UserResponse.ToUser(updatedUser), nil
}

// UpdateName 单独更新用户名
func (userService *UserService) UpdateName(currentUser UserResponse.User, name string) (UserResponse.User, error) {
	var response UserResponse.User
	user := userService.userRepository.FindByID(int(currentUser.ID))

	if user.ID == 0 {
		return response, errors.New("user not found")
	}

	if len(name) < 3 || len(name) > 100 {
		return response, errors.New("name must be between 3 and 100 characters")
	}

	user.Name = name
	updatedUser := userService.userRepository.Update(user)
	return UserResponse.ToUser(updatedUser), nil
}

// UpdateEmail 单独更新邮箱
func (userService *UserService) UpdateEmail(currentUser UserResponse.User, email string) (UserResponse.User, error) {
	var response UserResponse.User
	user := userService.userRepository.FindByID(int(currentUser.ID))

	if user.ID == 0 {
		return response, errors.New("user not found")
	}

	// 检查邮箱是否被其他用户使用
	if user.Email != email {
		existingUser := userService.userRepository.FindEmail(email)
		if existingUser.ID != 0 && existingUser.ID != user.ID {
			return response, errors.New("email already taken")
		}
	}

	user.Email = email
	updatedUser := userService.userRepository.Update(user)
	return UserResponse.ToUser(updatedUser), nil
}

// UpdateAvatar 单独更新头像
func (userService *UserService) UpdateAvatar(currentUser UserResponse.User, avatar *profile.UpdateRequest) (UserResponse.User, error) {
	var response UserResponse.User
	user := userService.userRepository.FindByID(int(currentUser.ID))

	if user.ID == 0 {
		return response, errors.New("user not found")
	}

	if avatar == nil || avatar.Avatar == nil {
		return response, errors.New("请选择要上传的头像")
	}

	// 验证文件大小（2MB）
	if avatar.Avatar.Size > 2*1024*1024 {
		return response, errors.New("头像文件大小不能超过2MB")
	}

	// 验证文件类型
	contentType := avatar.Avatar.Header.Get("Content-Type")
	if !strings.HasPrefix(contentType, "image/") {
		return response, errors.New("只能上传图片文件")
	}

	// 创建上传目录
	uploadDir := "assets/uploads/avatars"
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		return response, errors.New("创建上传目录失败")
	}

	// 保存文件
	savedPath, err := upload.SaveImage(avatar.Avatar, uploadDir)
	if err != nil {
		return response, errors.New("保存头像失败: " + err.Error())
	}

	// 更新用户头像路径
	user.Avatar = savedPath
	updatedUser := userService.userRepository.Update(user)
	return UserResponse.ToUser(updatedUser), nil
}

// UpdatePassword 单独更新密码
func (userService *UserService) UpdatePassword(currentUser UserResponse.User, oldPassword, newPassword, passwordConfirmation string) (UserResponse.User, error) {
	var response UserResponse.User
	user := userService.userRepository.FindByID(int(currentUser.ID))

	if user.ID == 0 {
		return response, errors.New("user not found")
	}

	// 验证旧密码
	err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(oldPassword))
	if err != nil {
		return response, errors.New("incorrect old password")
	}

	// 验证密码确认
	if newPassword != passwordConfirmation {
		return response, errors.New("password confirmation does not match")
	}

	// 验证新密码长度
	if len(newPassword) < 8 {
		return response, errors.New("new password must be at least 8 characters")
	}

	// 更新密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), 12)
	if err != nil {
		return response, errors.New("error hashing password")
	}
	user.Password = string(hashedPassword)

	updatedUser := userService.userRepository.Update(user)
	return UserResponse.ToUser(updatedUser), nil
}

// UpdateIntroduction 单独更新个人简介
func (userService *UserService) UpdateIntroduction(currentUser UserResponse.User, introduction string) (UserResponse.User, error) {
	var response UserResponse.User
	user := userService.userRepository.FindByID(int(currentUser.ID))

	if user.ID == 0 {
		return response, errors.New("user not found")
	}

	if len(introduction) > 1000 {
		return response, errors.New("introduction must not exceed 1000 characters")
	}

	user.Introduction = introduction
	updatedUser := userService.userRepository.Update(user)
	return UserResponse.ToUser(updatedUser), nil
}
