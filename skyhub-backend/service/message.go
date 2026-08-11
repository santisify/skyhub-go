package service

import (
	"drone-forum/model"
	"drone-forum/utils"
	"errors"
)

// MessageService 消息服务
type MessageService struct{}

// NewMessageService 创建消息服务实例
func NewMessageService() *MessageService {
	return &MessageService{}
}

// SendMessage 发送私信
func (s *MessageService) SendMessage(senderID uint, req *model.SendMessageRequest) error {
	// 检查接收者是否存在
	var receiver model.User
	if err := utils.DB.First(&receiver, req.ReceiverID).Error; err != nil {
		return errors.New("接收者不存在")
	}

	// 不能给自己发私信
	if senderID == req.ReceiverID {
		return errors.New("不能给自己发私信")
	}

	// 敏感词过滤
	content := utils.GlobalSensitiveFilter.Filter(req.Content)
	title := utils.GlobalSensitiveFilter.Filter(req.Title)

	message := &model.Message{
		Type:       4, // 私信
		SenderID:   senderID,
		ReceiverID: req.ReceiverID,
		Title:      title,
		Content:    content,
	}

	return utils.DB.Create(message).Error
}

// GetMessages 获取消息列表
func (s *MessageService) GetMessages(userID uint, msgType int, page, pageSize int) ([]model.Message, int64, error) {
	var messages []model.Message
	var total int64

	query := utils.DB.Model(&model.Message{}).Where("receiver_id = ?", userID)
	if msgType > 0 {
		query = query.Where("type = ?", msgType)
	}

	query.Count(&total)

	err := query.Preload("Sender").Preload("Receiver").
		Order("created_at DESC").
		Offset(utils.GetOffset(page, pageSize)).Limit(pageSize).
		Find(&messages).Error

	return messages, total, err
}

// GetConversation 获取与某用户的私信对话
func (s *MessageService) GetConversation(userID, otherUserID uint, page, pageSize int) ([]model.Message, int64, error) {
	var messages []model.Message
	var total int64

	query := utils.DB.Model(&model.Message{}).
		Where("type = 4 AND ((sender_id = ? AND receiver_id = ?) OR (sender_id = ? AND receiver_id = ?))",
			userID, otherUserID, otherUserID, userID)

	query.Count(&total)

	err := query.Order("created_at ASC").
		Preload("Sender").Preload("Receiver").
		Offset(utils.GetOffset(page, pageSize)).Limit(pageSize).
		Find(&messages).Error

	return messages, total, err
}

// ReadMessage 标记消息已读
func (s *MessageService) ReadMessage(userID, messageID uint) error {
	return utils.DB.Model(&model.Message{}).
		Where("id = ? AND receiver_id = ?", messageID, userID).
		Update("is_read", true).Error
}

// ReadAllMessages 标记所有消息已读
func (s *MessageService) ReadAllMessages(userID uint, msgType int) error {
	query := utils.DB.Model(&model.Message{}).Where("receiver_id = ? AND is_read = false", userID)
	if msgType > 0 {
		query = query.Where("type = ?", msgType)
	}
	return query.Update("is_read", true).Error
}

// GetUnreadCount 获取未读消息数
func (s *MessageService) GetUnreadCount(userID uint) (int64, error) {
	var count int64
	err := utils.DB.Model(&model.Message{}).Where("receiver_id = ? AND is_read = false", userID).Count(&count).Error
	return count, err
}
