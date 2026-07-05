package controllers

import (
	"blog/internal/modules/article/services"
	"blog/pkg/html"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type CommentController struct {
	commentService *services.CommentService
}

func NewCommentController() *CommentController {
	return &CommentController{
		commentService: services.NewCommentService(),
	}
}

// Store 创建新评论
func (c *CommentController) Store(ctx *gin.Context) {
	articleID := ctx.Param("id")
	content := ctx.PostForm("content")
	userID := ctx.GetUint("user_id")

	fmt.Printf("Controller: Received comment request - articleID=%s, content=%s, userID=%d\n", articleID, content, userID)

	if content == "" {
		html.Render(ctx, http.StatusBadRequest, "templates/errors/html/400", gin.H{
			"title":   "错误请求",
			"message": "评论内容不能为空",
		})
		return
	}

	articleIDUint, err := strconv.ParseUint(articleID, 10, 32)
	if err != nil {
		fmt.Printf("Controller: Error parsing articleID: %v\n", err)
		html.Render(ctx, http.StatusBadRequest, "templates/errors/html/400", gin.H{
			"title":   "错误请求",
			"message": fmt.Sprintf("无效的文章ID: %v", err),
		})
		return
	}

	comment, err := c.commentService.Create(content, uint(articleIDUint), userID)
	if err != nil {
		fmt.Printf("Controller: Error creating comment: %v\n", err)
		html.Render(ctx, http.StatusInternalServerError, "templates/errors/html/500", gin.H{
			"title":   "服务器错误",
			"message": fmt.Sprintf("创建评论失败: %v", err),
		})
		return
	}

	fmt.Printf("Controller: Comment created successfully with ID: %d\n", comment.ID)
	ctx.Redirect(http.StatusFound, "/articles/"+articleID)
}

// Delete 删除评论
func (c *CommentController) Delete(ctx *gin.Context) {
	articleID := ctx.Param("id")
	commentID := ctx.Param("comment_id")
	userID := ctx.GetUint("user_id")

	fmt.Printf("Controller: Received delete comment request - articleID=%s, commentID=%s, userID=%d\n", articleID, commentID, userID)

	commentIDUint, err := strconv.ParseUint(commentID, 10, 32)
	if err != nil {
		fmt.Printf("Controller: Error parsing commentID: %v\n", err)
		html.Render(ctx, http.StatusBadRequest, "templates/errors/html/400", gin.H{
			"title":   "错误请求",
			"message": fmt.Sprintf("无效的评论ID: %v", err),
		})
		return
	}

	err = c.commentService.Delete(uint(commentIDUint), userID)
	if err != nil {
		fmt.Printf("Controller: Error deleting comment: %v\n", err)
		html.Render(ctx, http.StatusInternalServerError, "templates/errors/html/500", gin.H{
			"title":   "服务器错误",
			"message": fmt.Sprintf("删除评论失败: %v", err),
		})
		return
	}

	fmt.Printf("Controller: Comment deleted successfully\n")
	ctx.Redirect(http.StatusFound, "/articles/"+articleID)
}
