package controllers

import (
	"blog/internal/modules/article/requests/articles"
	ArticleService "blog/internal/modules/article/services"
	"blog/internal/modules/user/helpers"
	"blog/pkg/html"
	"fmt"
	"mime/multipart"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Controller struct {
	articleService ArticleService.ArticleServiceInterface
}

func New() *Controller {
	return &Controller{
		articleService: ArticleService.New(),
	}
}

func (controller *Controller) Show(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		html.Render(c, http.StatusInternalServerError, "templates/errors/html/500", gin.H{"title": "服务器错误", "message": "ID转换错误"})
		return
	}

	article, err := controller.articleService.Find(id)
	if err != nil {
		html.Render(c, http.StatusNotFound, "templates/errors/html/404", gin.H{"title": "页面未找到", "message": err.Error()})
		return
	}

	html.Render(c, http.StatusOK, "modules/article/html/show", gin.H{
		"title":   article.Title,
		"article": article,
	})
}

func (controller *Controller) Create(c *gin.Context) {
	html.Render(c, http.StatusOK, "modules/article/html/create", gin.H{
		"title": "发表文章",
	})
}

func (controller *Controller) Store(c *gin.Context) {
	var image, document *multipart.FileHeader
	if file, err := c.FormFile("image"); err == nil {
		image = file
	}
	if file, err := c.FormFile("document"); err == nil {
		document = file
	}

	request := articles.StoreRequest{
		Title:    c.PostForm("title"),
		Content:  c.PostForm("content"),
		Image:    image,
		Document: document,
	}

	user := helpers.Auth(c)
	article, err := controller.articleService.StoreAsUser(request, user)
	if err != nil {
		html.Render(c, http.StatusOK, "modules/article/html/create", gin.H{
			"title":  "发表文章",
			"ERRORS": map[string]string{"title": err.Error()},
			"OLD":    map[string][]string{"title": {request.Title}, "content": {request.Content}},
		})
		return
	}

	c.Redirect(http.StatusFound, "/articles/"+strconv.Itoa(int(article.ID)))
}

func (controller *Controller) Edit(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		html.Render(c, http.StatusInternalServerError, "templates/errors/html/500", gin.H{"title": "服务器错误", "message": "ID转换错误"})
		return
	}

	article, err := controller.articleService.Find(id)
	if err != nil {
		html.Render(c, http.StatusNotFound, "templates/errors/html/404", gin.H{"title": "页面未找到", "message": err.Error()})
		return
	}

	// 检查文章是否属于当前用户
	currentUser := helpers.Auth(c)
	if article.User.ID != currentUser.ID {
		html.Render(c, http.StatusForbidden, "templates/errors/html/403", gin.H{"title": "禁止访问", "message": "您没有权限编辑此文章"})
		return
	}

	html.Render(c, http.StatusOK, "modules/article/html/edit", gin.H{
		"title":   "编辑文章",
		"article": article,
	})
}

func (controller *Controller) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		html.Render(c, http.StatusInternalServerError, "templates/errors/html/500", gin.H{"title": "服务器错误", "message": "ID转换错误"})
		return
	}

	var image, document *multipart.FileHeader
	if file, err := c.FormFile("image"); err == nil {
		image = file
	}
	if file, err := c.FormFile("document"); err == nil {
		document = file
	}

	request := articles.UpdateRequest{
		Title:    c.PostForm("title"),
		Content:  c.PostForm("content"),
		Image:    image,
		Document: document,
	}

	user := helpers.Auth(c)
	article, err := controller.articleService.Update(id, request, user)
	if err != nil {
		html.Render(c, http.StatusOK, "modules/article/html/edit", gin.H{
			"title":   "编辑文章",
			"article": article,
			"ERRORS": map[string]string{
				"title": err.Error(),
			},
		})
		return
	}

	c.Redirect(http.StatusFound, "/articles/"+strconv.Itoa(int(article.ID)))
}

func (controller *Controller) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		html.Render(c, http.StatusInternalServerError, "templates/errors/html/500", gin.H{"title": "服务器错误", "message": "ID转换错误"})
		return
	}

	err = controller.articleService.Delete(id)
	if err != nil {
		html.Render(c, http.StatusInternalServerError, "templates/errors/html/500", gin.H{"title": "服务器错误", "message": err.Error()})
		return
	}

	c.Redirect(http.StatusFound, "/")
}

func (controller *Controller) Search(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		c.Redirect(http.StatusFound, "/")
		return
	}

	fmt.Printf("Searching for query: %s\n", query)
	articles := controller.articleService.Search(query)
	fmt.Printf("Search completed\n")

	c.HTML(http.StatusOK, "search", gin.H{
		"title":    "搜索结果",
		"query":    query,
		"articles": articles,
	})
}
