package model

import (
	"time"

	"gorm.io/gorm"
)

// SensitiveWord 敏感词模型
type SensitiveWord struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Word      string         `gorm:"uniqueIndex;size:100;not null" json:"word" binding:"required"`
	Type      int            `gorm:"default:1;not null" json:"type"` // 1:违禁词 2:广告词 3:其他
	Status    int            `gorm:"default:1;not null" json:"status"` // 1:启用 0:禁用
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// TableName 指定表名
func (SensitiveWord) TableName() string {
	return "sensitive_words"
}

// CreateSensitiveWordRequest 添加敏感词请求结构体
type CreateSensitiveWordRequest struct {
	Word string `json:"word" binding:"required"`
	Type int    `json:"type" binding:"required,oneof=1 2 3"`
}
