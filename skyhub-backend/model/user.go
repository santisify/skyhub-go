package model

import (
	"time"

	"gorm.io/gorm"
)

// User 用户模型
type User struct {
	ID            uint           `gorm:"primaryKey" json:"id"`
	Username      string         `gorm:"uniqueIndex;size:50;not null" json:"username" binding:"required,min=3,max=20"`
	Password      string         `gorm:"size:255;not null" json:"-"`
	Nickname      string         `gorm:"size:50" json:"nickname"`
	Avatar        string         `gorm:"size:255" json:"avatar"`
	Bio           string         `gorm:"size:500" json:"bio"`
	DroneModel    string         `gorm:"size:100" json:"drone_model"`  // 擅长机型
	FlightHours   float64        `gorm:"default:0" json:"flight_hours"` // 飞行时长
	FlightArea    string         `gorm:"size:200" json:"flight_area"`   // 飞行地区
	Role          int            `gorm:"default:1;not null" json:"role"` // 1:普通用户 2:版主 3:管理员
	Status        int            `gorm:"default:1;not null" json:"status"` // 1:正常 0:封禁
	PostCount     int            `gorm:"default:0" json:"post_count"`
	CommentCount  int            `gorm:"default:0" json:"comment_count"`
	LikeCount     int            `gorm:"default:0" json:"like_count"`
	FavoriteCount int            `gorm:"default:0" json:"favorite_count"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`
}

// TableName 指定表名
func (User) TableName() string {
	return "users"
}

// LoginRequest 登录请求结构体
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// RegisterRequest 注册请求结构体
type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=3,max=20"`
	Password string `json:"password" binding:"required,min=6,max=20"`
	Nickname string `json:"nickname" binding:"required,min=1,max=20"`
}

// UpdateProfileRequest 更新资料请求结构体
type UpdateProfileRequest struct {
	Nickname    string  `json:"nickname" binding:"omitempty,max=20"`
	Bio         string  `json:"bio" binding:"omitempty,max=500"`
	DroneModel  string  `json:"drone_model" binding:"omitempty,max=100"`
	FlightHours float64 `json:"flight_hours" binding:"omitempty,min=0"`
	FlightArea  string  `json:"flight_area" binding:"omitempty,max=200"`
}

// ChangePasswordRequest 修改密码请求结构体
type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=6,max=20"`
}
