package services

import (
	"blog/internal/modules/article/requests/articles"
	ArticleResponse "blog/internal/modules/article/response"
	UserResponse "blog/internal/modules/user/responses"
)

type ArticleServiceInterface interface {
	GetFeaturedArticles() ArticleResponse.Articles
	GetStoriesArticles() ArticleResponse.Articles
	Find(id int) (ArticleResponse.Article, error)
	StoreAsUser(request articles.StoreRequest, user UserResponse.User) (ArticleResponse.Article, error)
	GetUserArticles(userID uint) ArticleResponse.Articles
	Update(id int, request articles.UpdateRequest, user UserResponse.User) (ArticleResponse.Article, error)
	Delete(id int) error
	Search(query string) ArticleResponse.Articles
}
