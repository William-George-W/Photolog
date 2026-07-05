package models

import (
	"blog/internal/modules/user/models"

	"gorm.io/gorm"
)

type Comment struct {
	gorm.Model
	Content   string `gorm:"type:text"`
	ArticleID uint
	Article   Article
	UserID    uint
	User      models.User
}
