package controller

import (
	"drone-forum/middleware"
	"drone-forum/model"
	"drone-forum/service"
	"drone-forum/utils"
	"strconv"

	"github.com/gin-gonic/gin"
)

// MessageController 消息控制器
type MessageController struct {
	messageService *service.MessageService
}

// NewMessageController 创建消息控制器实例
func NewMessageController() *MessageController {
	return &MessageController{
		messageService: service.NewMessageService(),
	}
}

// SendMessage 发送私信
// @Summary 发送私信
// @Tags 消息
// @Security BearerAuth
// @Param data body model.SendMessageRequest true "私信内容"
// @Success 200 {object} utils.Response
// @Router /api/v1/messages [post]
func (ctrl *MessageController) SendMessage(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)
	var req model.SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorBadRequest(c, "参数错误: "+err.Error())
		return
	}

	if err := ctrl.messageService.SendMessage(userID, &req); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "发送成功", nil)
}

// GetMessages 获取消息列表
// @Summary 获取消息列表
// @Tags 消息
// @Security BearerAuth
// @Param type query int false "消息类型(1:系统通知 2:帖子回复 3:点赞提醒 4:私信)"
// @Param page query int false "页码"
// @Param page_size query int false "每页数量"
// @Success 200 {object} utils.Response
// @Router /api/v1/messages [get]
func (ctrl *MessageController) GetMessages(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)
	page, pageSize := utils.GetPageParams(c)

	var msgType int
	if typeStr := c.Query("type"); typeStr != "" {
		msgType, _ = strconv.Atoi(typeStr)
	}

	messages, total, err := ctrl.messageService.GetMessages(userID, msgType, page, pageSize)
	if err != nil {
		utils.Error(c, 500, err.Error())
		return
	}

	utils.SuccessPage(c, messages, total, page, pageSize)
}

// GetConversation 获取与某用户的私信对话
// @Summary 获取私信对话
// @Tags 消息
// @Security BearerAuth
// @Param user_id query int true "对方用户ID"
// @Param page query int false "页码"
// @Param page_size query int false "每页数量"
// @Success 200 {object} utils.Response
// @Router /api/v1/messages/conversation [get]
func (ctrl *MessageController) GetConversation(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)
	otherUserIDStr := c.Query("user_id")
	otherUserID, err := strconv.ParseUint(otherUserIDStr, 10, 32)
	if err != nil {
		utils.ErrorBadRequest(c, "无效的用户ID")
		return
	}

	page, pageSize := utils.GetPageParams(c)

	messages, total, err := ctrl.messageService.GetConversation(userID, uint(otherUserID), page, pageSize)
	if err != nil {
		utils.Error(c, 500, err.Error())
		return
	}

	utils.SuccessPage(c, messages, total, page, pageSize)
}

// ReadMessage 标记消息已读
// @Summary 标记消息已读
// @Tags 消息
// @Security BearerAuth
// @Param id path int true "消息ID"
// @Success 200 {object} utils.Response
// @Router /api/v1/messages/{id}/read [put]
func (ctrl *MessageController) ReadMessage(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.ErrorBadRequest(c, "无效的消息ID")
		return
	}

	if err := ctrl.messageService.ReadMessage(userID, uint(id)); err != nil {
		utils.Error(c, 500, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "标记已读", nil)
}

// ReadAllMessages 标记所有消息已读
// @Summary 标记所有消息已读
// @Tags 消息
// @Security BearerAuth
// @Param type query int false "消息类型"
// @Success 200 {object} utils.Response
// @Router /api/v1/messages/read-all [put]
func (ctrl *MessageController) ReadAllMessages(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)
	var msgType int
	if typeStr := c.Query("type"); typeStr != "" {
		msgType, _ = strconv.Atoi(typeStr)
	}

	if err := ctrl.messageService.ReadAllMessages(userID, msgType); err != nil {
		utils.Error(c, 500, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "全部已读", nil)
}

// GetUnreadCount 获取未读消息数
// @Summary 获取未读消息数
// @Tags 消息
// @Security BearerAuth
// @Success 200 {object} utils.Response
// @Router /api/v1/messages/unread [get]
func (ctrl *MessageController) GetUnreadCount(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)

	count, err := ctrl.messageService.GetUnreadCount(userID)
	if err != nil {
		utils.Error(c, 500, err.Error())
		return
	}

	utils.Success(c, gin.H{"unread_count": count})
}
