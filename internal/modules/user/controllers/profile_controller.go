package controllers

import (
	ArticleService "blog/internal/modules/article/services"
	"blog/internal/modules/user/helpers"
	"blog/internal/modules/user/requests/profile"
	UserService "blog/internal/modules/user/services"
	"blog/pkg/converters"
	"blog/pkg/errors"
	"blog/pkg/html"
	"blog/pkg/old"
	"blog/pkg/sessions"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ProfileController struct {
	userService    UserService.UserServiceInterface
	articleService ArticleService.ArticleServiceInterface
}

func NewProfileController() *ProfileController {
	return &ProfileController{
		userService:    UserService.New(),
		articleService: ArticleService.New(),
	}
}

func (controller *ProfileController) Show(c *gin.Context) {
	currentUser := helpers.Auth(c)
	articles := controller.articleService.GetUserArticles(currentUser.ID)

	html.Render(c, http.StatusOK, "templates/layouts/html/profile", gin.H{
		"title":    "个人信息",
		"AUTH":     currentUser,
		"Articles": articles.Data,
	})
}

func (controller *ProfileController) Update(c *gin.Context) {
	var request profile.UpdateRequest
	if err := c.ShouldBind(&request); err != nil {
		errors.Init()
		errors.SetFromErrors(err)
		sessions.Set(c, "errors", converters.MapToString(errors.Get()))

		old.Init()
		old.Set(c)
		sessions.Set(c, "old", converters.UrlValuesToString(old.Get()))

		c.Redirect(http.StatusFound, "/profile")
		return
	}

	currentUser := helpers.Auth(c)
	_, err := controller.userService.Update(currentUser, request)

	if err != nil {
		errors.Init()
		errors.Add("error", err.Error())
		sessions.Set(c, "errors", converters.MapToString(errors.Get()))

		old.Init()
		old.Set(c)
		sessions.Set(c, "old", converters.UrlValuesToString(old.Get()))

		c.Redirect(http.StatusFound, "/profile")
		return
	}

	sessions.Set(c, "success", "个人信息更新成功")
	c.Redirect(http.StatusFound, "/profile")
}

// UpdateName 更新用户名
func (controller *ProfileController) UpdateName(c *gin.Context) {
	name := c.PostForm("name")
	if name == "" {
		errors.Init()
		errors.Add("name", "用户名不能为空")
		sessions.Set(c, "errors", converters.MapToString(errors.Get()))
		c.Redirect(http.StatusFound, "/profile")
		return
	}

	currentUser := helpers.Auth(c)
	_, err := controller.userService.UpdateName(currentUser, name)
	if err != nil {
		errors.Init()
		errors.Add("name", err.Error())
		sessions.Set(c, "errors", converters.MapToString(errors.Get()))
		c.Redirect(http.StatusFound, "/profile")
		return
	}

	sessions.Set(c, "success", "用户名更新成功")
	c.Redirect(http.StatusFound, "/profile")
}

// UpdateEmail 更新邮箱
func (controller *ProfileController) UpdateEmail(c *gin.Context) {
	email := c.PostForm("email")
	if email == "" {
		errors.Init()
		errors.Add("email", "邮箱不能为空")
		sessions.Set(c, "errors", converters.MapToString(errors.Get()))
		c.Redirect(http.StatusFound, "/profile")
		return
	}

	currentUser := helpers.Auth(c)
	_, err := controller.userService.UpdateEmail(currentUser, email)
	if err != nil {
		errors.Init()
		errors.Add("email", err.Error())
		sessions.Set(c, "errors", converters.MapToString(errors.Get()))
		c.Redirect(http.StatusFound, "/profile")
		return
	}

	sessions.Set(c, "success", "邮箱更新成功")
	c.Redirect(http.StatusFound, "/profile")
}

// UpdateAvatar 更新头像
func (controller *ProfileController) UpdateAvatar(c *gin.Context) {
	var request profile.UpdateRequest
	if err := c.ShouldBind(&request); err != nil {
		errors.Init()
		errors.Add("avatar", "头像上传失败")
		sessions.Set(c, "errors", converters.MapToString(errors.Get()))
		c.Redirect(http.StatusFound, "/profile")
		return
	}

	if request.Avatar == nil {
		errors.Init()
		errors.Add("avatar", "请选择要上传的头像")
		sessions.Set(c, "errors", converters.MapToString(errors.Get()))
		c.Redirect(http.StatusFound, "/profile")
		return
	}

	currentUser := helpers.Auth(c)
	_, err := controller.userService.UpdateAvatar(currentUser, &request)
	if err != nil {
		errors.Init()
		errors.Add("avatar", err.Error())
		sessions.Set(c, "errors", converters.MapToString(errors.Get()))
		c.Redirect(http.StatusFound, "/profile")
		return
	}

	sessions.Set(c, "success", "头像更新成功")
	c.Redirect(http.StatusFound, "/profile")
}

// UpdatePassword 更新密码
func (controller *ProfileController) UpdatePassword(c *gin.Context) {
	oldPassword := c.PostForm("old_password")
	newPassword := c.PostForm("password")
	passwordConfirmation := c.PostForm("password_confirmation")

	if oldPassword == "" || newPassword == "" || passwordConfirmation == "" {
		errors.Init()
		errors.Add("password", "所有密码字段都必须填写")
		sessions.Set(c, "errors", converters.MapToString(errors.Get()))
		c.Redirect(http.StatusFound, "/profile")
		return
	}

	currentUser := helpers.Auth(c)
	_, err := controller.userService.UpdatePassword(currentUser, oldPassword, newPassword, passwordConfirmation)
	if err != nil {
		errors.Init()
		errors.Add("password", err.Error())
		sessions.Set(c, "errors", converters.MapToString(errors.Get()))
		c.Redirect(http.StatusFound, "/profile")
		return
	}

	sessions.Set(c, "success", "密码更新成功")
	c.Redirect(http.StatusFound, "/profile")
}

// UpdateIntroduction 更新个人简介
func (controller *ProfileController) UpdateIntroduction(c *gin.Context) {
	introduction := c.PostForm("introduction")

	currentUser := helpers.Auth(c)
	_, err := controller.userService.UpdateIntroduction(currentUser, introduction)
	if err != nil {
		errors.Init()
		errors.Add("introduction", err.Error())
		sessions.Set(c, "errors", converters.MapToString(errors.Get()))
		c.Redirect(http.StatusFound, "/profile")
		return
	}

	sessions.Set(c, "success", "个人简介更新成功")
	c.Redirect(http.StatusFound, "/profile")
}
