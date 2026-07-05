package repositories

import (
	ArticleModel "blog/internal/modules/article/models"
	"blog/pkg/database"
	"fmt"

	"gorm.io/gorm"
)

type ArticleRepository struct {
}

func New() *ArticleRepository {
	return &ArticleRepository{}
}

func (repository *ArticleRepository) List(limit int) []ArticleModel.Article {
	var articles []ArticleModel.Article
	database.DB.Preload("User").Order("id DESC").Limit(limit).Find(&articles)
	return articles
}

func (repository *ArticleRepository) Find(id int) ArticleModel.Article {
	var article ArticleModel.Article
	database.DB.Preload("User").
		Preload("Comments", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at DESC")
		}).
		Preload("Comments.User").
		First(&article, id)
	return article
}

func (repository *ArticleRepository) Create(article ArticleModel.Article) ArticleModel.Article {
	database.DB.Create(&article)
	return article
}

func (repository *ArticleRepository) GetUserArticles(userID uint) []ArticleModel.Article {
	var articles []ArticleModel.Article
	database.DB.Preload("User").Where("user_id = ?", userID).Find(&articles)
	return articles
}

func (repository *ArticleRepository) Update(article ArticleModel.Article) ArticleModel.Article {
	database.DB.Save(&article)
	return article
}

func (repository *ArticleRepository) Delete(article ArticleModel.Article) bool {
	result := database.DB.Delete(&article)
	return result.RowsAffected > 0
}

func (repository *ArticleRepository) Search(query string) []ArticleModel.Article {
	var articles []ArticleModel.Article
	fmt.Printf("Executing search query: title/content LIKE '%%%s%%'\n", query)

	result := database.DB.Preload("User").
		Where("title LIKE ?", "%"+query+"%").
		Or("content LIKE ?", "%"+query+"%").
		Order("created_at DESC").
		Find(&articles)

	if result.Error != nil {
		fmt.Printf("Search error: %v\n", result.Error)
		return []ArticleModel.Article{}
	}

	fmt.Printf("Search completed, found %d articles\n", len(articles))
	return articles
}
