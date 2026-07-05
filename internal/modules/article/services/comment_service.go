package services

import (
	"blog/internal/modules/article/models"
	"blog/internal/modules/article/repositories"
	"errors"
	"fmt"
)

type CommentService struct {
	commentRepository *repositories.CommentRepository
}

func NewCommentService() *CommentService {
	return &CommentService{
		commentRepository: repositories.NewCommentRepository(),
	}
}

func (s *CommentService) Create(content string, articleID, userID uint) (models.Comment, error) {
	fmt.Printf("Creating comment: content=%s, articleID=%d, userID=%d\n", content, articleID, userID)

	comment := models.Comment{
		Content:   content,
		ArticleID: articleID,
		UserID:    userID,
	}

	result, err := s.commentRepository.Create(comment)
	if err != nil {
		fmt.Printf("Error creating comment: %v\n", err)
		return result, err
	}

	fmt.Printf("Comment created successfully: ID=%d\n", result.ID)
	return result, nil
}

// Delete 删除评论
func (s *CommentService) Delete(commentID uint, userID uint) error {
	// 获取评论
	comment, err := s.commentRepository.Find(commentID)
	if err != nil {
		return err
	}

	// 检查评论是否存在
	if comment.ID == 0 {
		return errors.New("评论不存在")
	}

	// 检查是否是评论作者
	if comment.UserID != userID {
		return errors.New("没有权限删除此评论")
	}

	// 删除评论
	return s.commentRepository.Delete(comment)
}
