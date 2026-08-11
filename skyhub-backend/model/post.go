package model

import (
	"time"

	"gorm.io/gorm"
)

// Post 帖子模型
type Post struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	Title        string         `gorm:"size:200;not null" json:"title" binding:"required,min=1,max=200"`
	Content      string         `gorm:"type:text;not null" json:"content" binding:"required"`
	UserID       uint           `gorm:"not null;index" json:"user_id"`
	CategoryID   uint           `gorm:"not null;index" json:"category_id" binding:"required"`
	CoverImage   string         `gorm:"size:255" json:"cover_image"`
	DroneModel   string         `gorm:"size:100" json:"drone_model"`   // 机型标签
	Tags         string         `gorm:"size:500" json:"tags"`           // 标签，逗号分隔
	ViewCount    int            `gorm:"default:0" json:"view_count"`
	LikeCount    int            `gorm:"default:0" json:"like_count"`
	CommentCount int            `gorm:"default:0" json:"comment_count"`
	IsTop        bool           `gorm:"default:false" json:"is_top"`     // 是否置顶
	IsEssence    bool           `gorm:"default:false" json:"is_essence"` // 是否精华
	Status       int            `gorm:"default:1;not null" json:"status"` // 1:正常 0:隐藏 -1:删除
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`

	// 关联
	User     User     `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Category Category `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
	Media    []PostMedia `gorm:"foreignKey:PostID" json:"media,omitempty"`
}

// TableName 指定表名
func (Post) TableName() string {
	return "posts"
}

// CreatePostRequest 创建帖子请求结构体
type CreatePostRequest struct {
	Title      string `json:"title" binding:"required,min=1,max=200"`
	Content    string `json:"content" binding:"required"`
	CategoryID uint   `json:"category_id" binding:"required"`
	DroneModel string `json:"drone_model" binding:"omitempty,max=100"`
	Tags       string `json:"tags" binding:"omitempty,max=500"`
	CoverImage string `json:"cover_image"`
}

// UpdatePostRequest 更新帖子请求结构体
type UpdatePostRequest struct {
	Title      string `json:"title" binding:"omitempty,min=1,max=200"`
	Content    string `json:"content"`
	CategoryID uint   `json:"category_id"`
	DroneModel string `json:"drone_model" binding:"omitempty,max=100"`
	Tags       string `json:"tags" binding:"omitempty,max=500"`
	CoverImage string `json:"cover_image"`
}

// TrendingTag 热门标签结构体
type TrendingTag struct {
	Tag     string `json:"tag"`
	Count   int64  `json:"count"`
}
