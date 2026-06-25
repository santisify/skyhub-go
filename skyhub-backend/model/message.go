package model

import (
	"time"

	"gorm.io/gorm"
)

// Message 消息通知模型
type Message struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Type      int            `gorm:"not null;index" json:"type"` // 1:系统通知 2:帖子回复 3:点赞提醒 4:私信
	SenderID  uint           `gorm:"default:0" json:"sender_id"` // 发送者ID，0为系统
	ReceiverID uint          `gorm:"not null;index" json:"receiver_id"` // 接收者ID
	Title     string         `gorm:"size:200" json:"title"`
	Content   string         `gorm:"type:text" json:"content"`
	PostID    uint           `gorm:"default:0" json:"post_id"` // 关联帖子
	IsRead    bool           `gorm:"default:false" json:"is_read"`
	CreatedAt time.Time      `json:"created_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// 关联
	Sender   User `gorm:"foreignKey:SenderID" json:"sender,omitempty"`
	Receiver User `gorm:"foreignKey:ReceiverID" json:"receiver,omitempty"`
}

// TableName 指定表名
func (Message) TableName() string {
	return "messages"
}

// SendMessageRequest 发送私信请求结构体
type SendMessageRequest struct {
	ReceiverID uint   `json:"receiver_id" binding:"required"`
	Title      string `json:"title" binding:"omitempty,max=200"`
	Content    string `json:"content" binding:"required,min=1,max=2000"`
}
