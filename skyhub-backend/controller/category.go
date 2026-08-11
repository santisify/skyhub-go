package controller

import (
	"drone-forum/model"
	"drone-forum/service"
	"drone-forum/utils"
	"strconv"

	"github.com/gin-gonic/gin"
)

// CategoryController 板块控制器
type CategoryController struct {
	categoryService *service.CategoryService
}

// NewCategoryController 创建板块控制器实例
func NewCategoryController() *CategoryController {
	return &CategoryController{
		categoryService: service.NewCategoryService(),
	}
}

// GetCategories 获取板块列表
// @Summary 获取板块列表
// @Tags 板块
// @Success 200 {object} utils.Response
// @Router /api/v1/categories [get]
func (ctrl *CategoryController) GetCategories(c *gin.Context) {
	categories, err := ctrl.categoryService.GetCategories()
	if err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	utils.Success(c, categories)
}

// GetCategory 获取板块详情
// @Summary 获取板块详情
// @Tags 板块
// @Param id path int true "板块ID"
// @Success 200 {object} utils.Response
// @Router /api/v1/categories/{id} [get]
func (ctrl *CategoryController) GetCategory(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.ErrorBadRequest(c, "无效的板块ID")
		return
	}

	category, err := ctrl.categoryService.GetCategory(uint(id))
	if err != nil {
		utils.Error(c, 400, err.Error())
		return
	}

	utils.Success(c, category)
}

// CreateCategory 创建板块（管理员）
// @Summary 创建板块
// @Tags 管理员
// @Security BearerAuth
// @Param data body model.CreateCategoryRequest true "板块信息"
// @Success 200 {object} utils.Response
// @Router /api/v1/admin/categories [post]
func (ctrl *CategoryController) CreateCategory(c *gin.Context) {
	var req model.CreateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorBadRequest(c, "参数错误: "+err.Error())
		return
	}

	category, err := ctrl.categoryService.CreateCategory(&req)
	if err != nil {
		utils.Error(c, 400, err.Error())
		return
	}

	utils.Success(c, category)
}

// UpdateCategory 更新板块（管理员）
// @Summary 更新板块
// @Tags 管理员
// @Security BearerAuth
// @Param id path int true "板块ID"
// @Param data body model.UpdateCategoryRequest true "板块信息"
// @Success 200 {object} utils.Response
// @Router /api/v1/admin/categories/{id} [put]
func (ctrl *CategoryController) UpdateCategory(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.ErrorBadRequest(c, "无效的板块ID")
		return
	}

	var req model.UpdateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorBadRequest(c, "参数错误: "+err.Error())
		return
	}

	if err := ctrl.categoryService.UpdateCategory(uint(id), &req); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "更新成功", nil)
}

// DeleteCategory 删除板块（管理员）
// @Summary 删除板块
// @Tags 管理员
// @Security BearerAuth
// @Param id path int true "板块ID"
// @Success 200 {object} utils.Response
// @Router /api/v1/admin/categories/{id} [delete]
func (ctrl *CategoryController) DeleteCategory(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.ErrorBadRequest(c, "无效的板块ID")
		return
	}

	if err := ctrl.categoryService.DeleteCategory(uint(id)); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "删除成功", nil)
}
