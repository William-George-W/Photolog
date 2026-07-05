package repositories

import (
	"blog/internal/modules/article/models"
	"blog/pkg/database"
	"fmt"
)

type CommentRepository struct{}

func NewCommentRepository() *CommentRepository {
	return &CommentRepository{}
}

func (r *CommentRepository) Create(comment models.Comment) (models.Comment, error) {
	fmt.Printf("Repository: Creating comment in database: %+v\n", comment)

	err := database.DB.Create(&comment).Error
	if err != nil {
		fmt.Printf("Repository: Error creating comment: %v\n", err)
		return comment, err
	}

	fmt.Printf("Repository: Comment created successfully with ID: %d\n", comment.ID)
	return comment, nil
}

// Find 根据ID查找评论
func (r *CommentRepository) Find(id uint) (models.Comment, error) {
	var comment models.Comment
	err := database.DB.First(&comment, id).Error
	return comment, err
}

// Delete 删除评论
func (r *CommentRepository) Delete(comment models.Comment) error {
	return database.DB.Delete(&comment).Error
}
