package model

import (
	"time"

	"gorm.io/gorm"
)

// Comment 评论模型
type Comment struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Content   string         `gorm:"type:text;not null" json:"content" binding:"required,min=1,max=1000"`
	PostID    uint           `gorm:"not null;index" json:"post_id"`
	UserID    uint           `gorm:"not null;index" json:"user_id"`
	ParentID  uint           `gorm:"default:0;index" json:"parent_id"`  // 上级评论ID，0为一级评论
	ReplyID   uint           `gorm:"default:0" json:"reply_id"`         // 回复的用户ID
	LikeCount int            `gorm:"default:0" json:"like_count"`
	Status    int            `gorm:"default:1;not null" json:"status"` // 1:正常 0:删除
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// 关联
	User User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

// TableName 指定表名
func (Comment) TableName() string {
	return "comments"
}

// CreateCommentRequest 创建评论请求结构体
type CreateCommentRequest struct {
	Content  string `json:"content" binding:"required,min=1,max=1000"`
	ParentID uint   `json:"parent_id"`
	ReplyID  uint   `json:"reply_id"`
}

// CommentResponse 评论响应结构体
type CommentResponse struct {
	ID        uint              `json:"id"`
	Content   string            `json:"content"`
	PostID    uint              `json:"post_id"`
	UserID    uint              `json:"user_id"`
	ParentID  uint              `json:"parent_id"`
	ReplyID   uint              `json:"reply_id"`
	LikeCount int               `json:"like_count"`
	CreatedAt time.Time         `json:"created_at"`
	User      UserBrief         `json:"user"`
	ReplyUser *UserBrief        `json:"reply_user,omitempty"`
	Children  []CommentResponse `json:"children,omitempty"`
}

// UserBrief 用户简要信息
type UserBrief struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
}

// CommentLike 评论点赞记录
type CommentLike struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null;index" json:"user_id"`
	CommentID uint      `gorm:"not null;index" json:"comment_id"`
	CreatedAt time.Time `json:"created_at"`
}

// TableName 指定表名
func (CommentLike) TableName() string {
	return "comment_likes"
}
