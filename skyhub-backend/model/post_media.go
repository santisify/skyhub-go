package model

import (
	"time"

	"gorm.io/gorm"
)

// PostMedia 帖子媒体文件关联表
type PostMedia struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	PostID    uint           `gorm:"not null;index" json:"post_id"`
	Type      string         `gorm:"size:20;not null" json:"type"` // image/video
	URL       string         `gorm:"size:255;not null" json:"url"`
	Sort      int            `gorm:"default:0" json:"sort"`
	CreatedAt time.Time      `json:"created_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// TableName 指定表名
func (PostMedia) TableName() string {
	return "post_media"
}
