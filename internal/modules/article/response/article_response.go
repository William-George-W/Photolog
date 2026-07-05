package response

import (
	ArticleModel "blog/internal/modules/article/models"
	UserResponse "blog/internal/modules/user/responses"
	"fmt"
)

type Comment struct {
	ID        uint
	Content   string
	CreatedAt string
	UserID    uint
	User      UserResponse.User
}

type Article struct {
	ID        uint
	Image     string
	Document  string
	Title     string
	Content   string
	CreatedAt string
	User      UserResponse.User
	Comments  []Comment
}

type Articles struct {
	Data []Article
}

func ToComment(comment ArticleModel.Comment) Comment {
	return Comment{
		ID:        comment.ID,
		Content:   comment.Content,
		CreatedAt: fmt.Sprintf("%d/%02d/%02d", comment.CreatedAt.Year(), comment.CreatedAt.Month(), comment.CreatedAt.Day()),
		UserID:    comment.UserID,
		User:      UserResponse.ToUser(comment.User),
	}
}

func ToComments(comments []ArticleModel.Comment) []Comment {
	var response []Comment
	for _, comment := range comments {
		response = append(response, ToComment(comment))
	}
	return response
}

func ToArticle(article ArticleModel.Article) Article {
	return Article{
		ID:        article.ID,
		Title:     article.Title,
		Content:   article.Content,
		Image:     article.Image,
		Document:  article.Document,
		CreatedAt: fmt.Sprintf("%d/%02d/%02d", article.CreatedAt.Year(), article.CreatedAt.Month(), article.CreatedAt.Day()),
		User:      UserResponse.ToUser(article.User),
		Comments:  ToComments(article.Comments),
	}
}

func ToArticles(articles []ArticleModel.Article) Articles {
	var response Articles

	for _, article := range articles {
		response.Data = append(response.Data, ToArticle(article))
	}

	return response
}
