package repositories

import (
	ArticleModel "blog/internal/modules/article/models"
)

type ArticleRepositoryInterface interface {
	List(limit int) []ArticleModel.Article
	Find(id int) ArticleModel.Article
	Create(article ArticleModel.Article) ArticleModel.Article
	GetUserArticles(userID uint) []ArticleModel.Article
	Update(article ArticleModel.Article) ArticleModel.Article
	Delete(article ArticleModel.Article) bool
	Search(query string) []ArticleModel.Article
}
