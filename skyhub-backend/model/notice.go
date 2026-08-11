package model

import (
	"time"

	"gorm.io/gorm"
)

// Notice 公告模型
type Notice struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Title     string         `gorm:"size:200;not null" json:"title" binding:"required"`
	Content   string         `gorm:"type:text;not null" json:"content" binding:"required"`
	Type      int            `gorm:"default:1;not null" json:"type"` // 1:官方公告 2:新规通知 3:安全提醒
	UserID    uint           `gorm:"not null" json:"user_id"`       // 发布者ID
	Status    int            `gorm:"default:1;not null" json:"status"` // 1:正常 0:隐藏
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// 关联
	User User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

// UpdateNoticeRequest 更新公告请求
type UpdateNoticeRequest struct {
	Title   string `json:"title" binding:"omitempty,min=1,max=200"`
	Content string `json:"content" binding:"omitempty,min=1"`
	Type    int    `json:"type" binding:"omitempty,oneof=1 2 3"`
}

// CreateNoticeRequest 创建公告请求结构体
type CreateNoticeRequest struct {
	Title   string `json:"title" binding:"required"`
	Content string `json:"content" binding:"required"`
	Type    int    `json:"type" binding:"required,oneof=1 2 3"`
}
