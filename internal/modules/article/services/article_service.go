package services

import (
	ArticleModel "blog/internal/modules/article/models"
	ArticleRepository "blog/internal/modules/article/repositories"
	"blog/internal/modules/article/requests/articles"
	ArticleResponse "blog/internal/modules/article/response"
	UserResponse "blog/internal/modules/user/responses"
	"blog/pkg/upload"
	"errors"
)

type ArticleService struct {
	articleRepository ArticleRepository.ArticleRepositoryInterface
}

func New() *ArticleService {
	return &ArticleService{
		articleRepository: ArticleRepository.New(),
	}
}

func (articleService *ArticleService) GetFeaturedArticles() ArticleResponse.Articles {
	articles := articleService.articleRepository.List(6)

	return ArticleResponse.ToArticles(articles)
}

func (articleService *ArticleService) GetStoriesArticles() ArticleResponse.Articles {
	articles := articleService.articleRepository.List(9)

	return ArticleResponse.ToArticles(articles)
}

func (articleService *ArticleService) Find(id int) (ArticleResponse.Article, error) {
	var response ArticleResponse.Article

	article := articleService.articleRepository.Find(id)

	if article.ID == 0 {
		return response, errors.New("article not found")
	}
	return ArticleResponse.ToArticle(article), nil
}

func (articleService *ArticleService) StoreAsUser(request articles.StoreRequest, user UserResponse.User) (ArticleResponse.Article, error) {
	var article ArticleModel.Article
	var response ArticleResponse.Article

	article.Title = request.Title
	article.Content = request.Content
	article.UserID = user.ID

	// 处理图片上传
	if request.Image != nil {
		imagePath, err := upload.SaveImage(request.Image, "assets/uploads")
		if err != nil {
			return response, err
		}
		article.Image = imagePath
	}

	// 处理文档上传
	if request.Document != nil {
		documentPath, err := upload.SaveDocument(request.Document, "assets/uploads/documents")
		if err != nil {
			return response, err
		}
		article.Document = documentPath
	}

	newArticle := articleService.articleRepository.Create(article)

	if newArticle.ID == 0 {
		return response, errors.New("error in creating the article")
	}
	return ArticleResponse.ToArticle(newArticle), nil
}

func (articleService *ArticleService) GetUserArticles(userID uint) ArticleResponse.Articles {
	articles := articleService.articleRepository.GetUserArticles(userID)
	return ArticleResponse.ToArticles(articles)
}

func (service *ArticleService) Delete(id int) error {
	article := service.articleRepository.Find(id)
	if article.ID == 0 {
		return errors.New("文章不存在")
	}

	if !service.articleRepository.Delete(article) {
		return errors.New("删除文章失败")
	}
	return nil
}

func (service *ArticleService) Update(id int, request articles.UpdateRequest, user UserResponse.User) (ArticleResponse.Article, error) {
	article := service.articleRepository.Find(id)
	if article.ID == 0 {
		return ArticleResponse.Article{}, errors.New("文章不存在")
	}

	if article.UserID != user.ID {
		return ArticleResponse.Article{}, errors.New("您没有权限编辑此文章")
	}

	article.Title = request.Title
	article.Content = request.Content

	// 处理图片上传
	if request.Image != nil {
		imagePath, err := upload.SaveImage(request.Image, "assets/uploads")
		if err != nil {
			return ArticleResponse.Article{}, err
		}
		article.Image = imagePath
	}

	// 处理文档上传
	if request.Document != nil {
		documentPath, err := upload.SaveDocument(request.Document, "assets/uploads/documents")
		if err != nil {
			return ArticleResponse.Article{}, err
		}
		article.Document = documentPath
	}

	updatedArticle := service.articleRepository.Update(article)
	if updatedArticle.ID == 0 {
		return ArticleResponse.Article{}, errors.New("更新文章失败")
	}

	return ArticleResponse.ToArticle(updatedArticle), nil
}

func (service *ArticleService) Search(query string) ArticleResponse.Articles {
	articles := service.articleRepository.Search(query)
	return ArticleResponse.ToArticles(articles)
}
