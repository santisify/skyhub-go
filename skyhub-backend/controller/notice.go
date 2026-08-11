package controller

import (
	"drone-forum/middleware"
	"drone-forum/model"
	"drone-forum/service"
	"drone-forum/utils"
	"strconv"

	"github.com/gin-gonic/gin"
)

// NoticeController 公告控制器
type NoticeController struct {
	noticeService *service.NoticeService
}

// NewNoticeController 创建公告控制器实例
func NewNoticeController() *NoticeController {
	return &NoticeController{
		noticeService: service.NewNoticeService(),
	}
}

// GetNotices 获取公告列表
// @Summary 获取公告列表
// @Tags 公告
// @Param page query int false "页码"
// @Param page_size query int false "每页数量"
// @Success 200 {object} utils.Response
// @Router /api/v1/notices [get]
func (ctrl *NoticeController) GetNotices(c *gin.Context) {
	page, pageSize := utils.GetPageParams(c)

	notices, total, err := ctrl.noticeService.GetNotices(page, pageSize)
	if err != nil {
		utils.Error(c, 500, err.Error())
		return
	}

	utils.SuccessPage(c, notices, total, page, pageSize)
}

// GetNotice 获取公告详情
// @Summary 获取公告详情
// @Tags 公告
// @Param id path int true "公告ID"
// @Success 200 {object} utils.Response
// @Router /api/v1/notices/{id} [get]
func (ctrl *NoticeController) GetNotice(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.ErrorBadRequest(c, "无效的公告ID")
		return
	}

	notice, err := ctrl.noticeService.GetNotice(uint(id))
	if err != nil {
		utils.Error(c, 400, err.Error())
		return
	}

	utils.Success(c, notice)
}

// CreateNotice 创建公告（管理员）
// @Summary 创建公告
// @Tags 管理员
// @Security BearerAuth
// @Param data body model.CreateNoticeRequest true "公告内容"
// @Success 200 {object} utils.Response
// @Router /api/v1/admin/notices [post]
func (ctrl *NoticeController) CreateNotice(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)
	var req model.CreateNoticeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorBadRequest(c, "参数错误: "+err.Error())
		return
	}

	notice, err := ctrl.noticeService.CreateNotice(userID, &req)
	if err != nil {
		utils.Error(c, 400, err.Error())
		return
	}

	utils.Success(c, notice)
}

// UpdateNotice 更新公告（管理员）
// @Summary 更新公告
// @Tags 管理员
// @Security BearerAuth
// @Param id path int true "公告ID"
// @Param data body model.UpdateNoticeRequest true "公告信息"
// @Success 200 {object} utils.Response
// @Router /api/v1/admin/notices/{id} [put]
func (ctrl *NoticeController) UpdateNotice(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.ErrorBadRequest(c, "无效的公告ID")
		return
	}

	var req model.UpdateNoticeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorBadRequest(c, "参数错误: "+err.Error())
		return
	}

	if err := ctrl.noticeService.UpdateNotice(uint(id), &req); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "更新成功", nil)
}

// DeleteNotice 删除公告（管理员）
// @Summary 删除公告
// @Tags 管理员
// @Security BearerAuth
// @Param id path int true "公告ID"
// @Success 200 {object} utils.Response
// @Router /api/v1/admin/notices/{id} [delete]
func (ctrl *NoticeController) DeleteNotice(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.ErrorBadRequest(c, "无效的公告ID")
		return
	}

	if err := ctrl.noticeService.DeleteNotice(uint(id)); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "删除成功", nil)
}
