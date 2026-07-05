package routes

import (
	"blog/internal/middlewares"
	articleCtrl "blog/internal/modules/article/controllers"

	"github.com/gin-gonic/gin"
)

func Routes(router *gin.Engine) {
	articlesController := articleCtrl.New()
	commentsController := articleCtrl.NewCommentController()

	// 文章路由组
	articles := router.Group("/articles")
	{
		// 公开路由 - 无需认证
		articles.GET("/search", articlesController.Search) // 搜索路由放在最前面
		articles.GET("/:id", articlesController.Show)      // 文章详情

		// 需要认证的路由
		auth := articles.Group("")
		auth.Use(middlewares.IsAuth())
		{
			auth.GET("/create", articlesController.Create)
			auth.POST("/store", articlesController.Store)
			auth.GET("/:id/edit", articlesController.Edit)
			auth.POST("/:id/update", articlesController.Update)
			auth.POST("/:id/delete", articlesController.Delete)

			// 评论路由
			comments := auth.Group("/:id/comments")
			{
				comments.POST("", commentsController.Store)
				comments.POST("/:comment_id/delete", commentsController.Delete)
			}
		}
	}
}
