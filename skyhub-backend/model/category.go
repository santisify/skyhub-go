package model

import (
	"time"

	"gorm.io/gorm"
)

// Category 帖子分类模型
type Category struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	Name        string         `gorm:"uniqueIndex;size:50;not null" json:"name"`
	Description string         `gorm:"size:200" json:"description"`
	Icon        string         `gorm:"size:100" json:"icon"`
	Sort        int            `gorm:"default:0" json:"sort"`
	PostCount   int            `gorm:"default:0" json:"post_count"`
	Status      int            `gorm:"default:1;not null" json:"status"` // 1:正常 0:禁用
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

// CreateCategoryRequest 创建板块请求
type CreateCategoryRequest struct {
	Name        string `json:"name" binding:"required,min=1,max=50"`
	Description string `json:"description" binding:"omitempty,max=200"`
	Icon        string `json:"icon" binding:"omitempty,max=100"`
}

// UpdateCategoryRequest 更新板块请求
type UpdateCategoryRequest struct {
	Name        string `json:"name" binding:"omitempty,min=1,max=50"`
	Description string `json:"description" binding:"omitempty,max=200"`
	Icon        string `json:"icon" binding:"omitempty,max=100"`
}
