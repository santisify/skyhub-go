package controller

import (
	"drone-forum/service"
	"drone-forum/utils"
	"strconv"

	"github.com/gin-gonic/gin"
)

// AdminController 管理后台控制器
type AdminController struct {
	adminService *service.AdminService
}

// NewAdminController 创建管理后台控制器实例
func NewAdminController() *AdminController {
	return &AdminController{
		adminService: service.NewAdminService(),
	}
}

// GetUsers 获取用户列表
// @Summary 获取用户列表
// @Tags 管理员
// @Security BearerAuth
// @Param page query int false "页码"
// @Param page_size query int false "每页数量"
// @Success 200 {object} utils.Response
// @Router /api/v1/admin/users [get]
func (ctrl *AdminController) GetUsers(c *gin.Context) {
	page, pageSize := utils.GetPageParams(c)

	users, total, err := ctrl.adminService.GetUsers(page, pageSize)
	if err != nil {
		utils.Error(c, 500, err.Error())
		return
	}

	utils.SuccessPage(c, users, total, page, pageSize)
}

// UpdateUserRole 修改用户角色
// @Summary 修改用户角色
// @Tags 管理员
// @Security BearerAuth
// @Param id path int true "用户ID"
// @Param role query int true "角色(1:普通用户 2:版主 3:管理员)"
// @Success 200 {object} utils.Response
// @Router /api/v1/admin/users/{id}/role [put]
func (ctrl *AdminController) UpdateUserRole(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.ErrorBadRequest(c, "无效的用户ID")
		return
	}

	roleStr := c.Query("role")
	role, err := strconv.Atoi(roleStr)
	if err != nil {
		utils.ErrorBadRequest(c, "无效的角色")
		return
	}

	if err := ctrl.adminService.UpdateUserRole(uint(id), role); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "修改成功", nil)
}

// BanUser 封禁/解封用户
// @Summary 封禁/解封用户
// @Tags 管理员
// @Security BearerAuth
// @Param id path int true "用户ID"
// @Param ban query bool true "是否封禁"
// @Success 200 {object} utils.Response
// @Router /api/v1/admin/users/{id}/ban [put]
func (ctrl *AdminController) BanUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.ErrorBadRequest(c, "无效的用户ID")
		return
	}

	ban := c.Query("ban") == "true"
	if err := ctrl.adminService.BanUser(uint(id), ban); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}

	msg := "封禁成功"
	if !ban {
		msg = "解封成功"
	}
	utils.SuccessWithMessage(c, msg, nil)
}

// GetSensitiveWords 获取敏感词列表
// @Summary 获取敏感词列表
// @Tags 管理员
// @Security BearerAuth
// @Param page query int false "页码"
// @Param page_size query int false "每页数量"
// @Success 200 {object} utils.Response
// @Router /api/v1/admin/sensitive-words [get]
func (ctrl *AdminController) GetSensitiveWords(c *gin.Context) {
	page, pageSize := utils.GetPageParams(c)

	words, total, err := ctrl.adminService.GetSensitiveWords(page, pageSize)
	if err != nil {
		utils.Error(c, 500, err.Error())
		return
	}

	utils.SuccessPage(c, words, total, page, pageSize)
}

// CreateSensitiveWord 添加敏感词
// @Summary 添加敏感词
// @Tags 管理员
// @Security BearerAuth
// @Param word query string true "敏感词"
// @Param type query int true "类型(1:违禁词 2:广告词 3:其他)"
// @Success 200 {object} utils.Response
// @Router /api/v1/admin/sensitive-words [post]
func (ctrl *AdminController) CreateSensitiveWord(c *gin.Context) {
	word := c.Query("word")
	if word == "" {
		utils.ErrorBadRequest(c, "敏感词不能为空")
		return
	}

	wordTypeStr := c.DefaultQuery("type", "1")
	wordType, _ := strconv.Atoi(wordTypeStr)

	sensitiveWord, err := ctrl.adminService.CreateSensitiveWord(word, wordType)
	if err != nil {
		utils.Error(c, 400, err.Error())
		return
	}

	utils.Success(c, sensitiveWord)
}

// DeleteSensitiveWord 删除敏感词
// @Summary 删除敏感词
// @Tags 管理员
// @Security BearerAuth
// @Param id path int true "敏感词ID"
// @Success 200 {object} utils.Response
// @Router /api/v1/admin/sensitive-words/{id} [delete]
func (ctrl *AdminController) DeleteSensitiveWord(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.ErrorBadRequest(c, "无效的ID")
		return
	}

	if err := ctrl.adminService.DeleteSensitiveWord(uint(id)); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "删除成功", nil)
}

// GetStats 全站统计数据
// @Summary 全站统计数据
// @Tags 管理员
// @Security BearerAuth
// @Success 200 {object} utils.Response
// @Router /api/v1/admin/stats [get]
func (ctrl *AdminController) GetStats(c *gin.Context) {
	stats, err := ctrl.adminService.GetStats()
	if err != nil {
		utils.Error(c, 500, err.Error())
		return
	}

	utils.Success(c, stats)
}

// ModBanUser 版主封禁用户
// @Summary 版主封禁用户
// @Tags 版主
// @Security BearerAuth
// @Param id path int true "用户ID"
// @Param ban query bool true "是否封禁"
// @Success 200 {object} utils.Response
// @Router /api/v1/mod/users/{id}/ban [put]
func (ctrl *AdminController) ModBanUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.ErrorBadRequest(c, "无效的用户ID")
		return
	}

	ban := c.Query("ban") == "true"
	if err := ctrl.adminService.BanUser(uint(id), ban); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}

	msg := "封禁成功"
	if !ban {
		msg = "解封成功"
	}
	utils.SuccessWithMessage(c, msg, nil)
}
