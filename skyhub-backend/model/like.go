package model

import (
	"time"

	"gorm.io/gorm"
)

// Like 点赞模型
type Like struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	UserID    uint           `gorm:"not null;index" json:"user_id"`
	PostID    uint           `gorm:"default:0;index" json:"post_id"`   // 帖子点赞
	CommentID uint           `gorm:"default:0;index" json:"comment_id"` // 评论点赞
	Type      int            `gorm:"default:1;not null" json:"type"`   // 1:点赞 2:收藏
	CreatedAt time.Time      `json:"created_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// TableName 指定表名
func (Like) TableName() string {
	return "likes"
}
