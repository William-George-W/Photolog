package routes

import (
	"blog/internal/middlewares"
	userCtrl "blog/internal/modules/user/controllers"

	"github.com/gin-gonic/gin"
)

func Routes(router *gin.Engine) {
	userController := userCtrl.New()
	profileController := userCtrl.NewProfileController()

	guestGroup := router.Group("/")
	guestGroup.Use(middlewares.IsGuest())
	{
		guestGroup.GET("/register", userController.Register)
		guestGroup.POST("/register", userController.HandleRegister)

		guestGroup.GET("/login", userController.Login)
		guestGroup.POST("/login", userController.HandleLogin)
	}

	authGroup := router.Group("/")
	authGroup.Use(middlewares.IsAuth())
	{
		authGroup.POST("/logout", userController.HandleLogout)

		// 个人信息相关路由
		authGroup.GET("/profile", profileController.Show)

		// 分开的个人信息更新路由
		authGroup.POST("/profile/name", profileController.UpdateName)
		authGroup.POST("/profile/email", profileController.UpdateEmail)
		authGroup.POST("/profile/avatar", profileController.UpdateAvatar)
		authGroup.POST("/profile/password", profileController.UpdatePassword)
		authGroup.POST("/profile/introduction", profileController.UpdateIntroduction)
	}
}
