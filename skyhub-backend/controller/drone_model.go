package controller

import (
	"drone-forum/middleware"
	"drone-forum/model"
	"drone-forum/service"
	"drone-forum/utils"
	"strconv"

	"github.com/gin-gonic/gin"
)

type DroneModelController struct {
	droneModelService *service.DroneModelService
}

func NewDroneModelController() *DroneModelController {
	return &DroneModelController{droneModelService: service.NewDroneModelService()}
}

// ========== 游客可访问接口 ==========

// GetDroneModels 获取机型列表
func (ctrl *DroneModelController) GetDroneModels(c *gin.Context) {
	var query model.DroneModelQuery
	c.ShouldBindQuery(&query)
	page, pageSize := utils.GetPageParams(c)

	models, total, err := ctrl.droneModelService.GetDroneModels(&query, page, pageSize)
	if err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	utils.SuccessPage(c, models, total, page, pageSize)
}

// GetDroneModel 获取机型详情
func (ctrl *DroneModelController) GetDroneModel(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.ErrorBadRequest(c, "无效的机型ID")
		return
	}
	dm, err := ctrl.droneModelService.GetDroneModel(uint(id))
	if err != nil {
		utils.Error(c, 400, err.Error())
		return
	}
	utils.Success(c, dm)
}

// GetHotModels 获取热门机型
func (ctrl *DroneModelController) GetHotModels(c *gin.Context) {
	limitStr := c.DefaultQuery("limit", "10")
	limit, _ := strconv.Atoi(limitStr)
	if limit < 1 || limit > 50 {
		limit = 10
	}

	models, err := ctrl.droneModelService.GetHotDroneModels(limit)
	if err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	utils.Success(c, models)
}

// SearchModels 搜索机型
func (ctrl *DroneModelController) SearchModels(c *gin.Context) {
	keyword := c.Query("keyword")
	if keyword == "" {
		utils.ErrorBadRequest(c, "请输入搜索关键词")
		return
	}
	page, pageSize := utils.GetPageParams(c)

	models, total, err := ctrl.droneModelService.SearchDroneModels(keyword, page, pageSize)
	if err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	utils.SuccessPage(c, models, total, page, pageSize)
}

// GetBrands 获取品牌列表
func (ctrl *DroneModelController) GetBrands(c *gin.Context) {
	brands, err := ctrl.droneModelService.GetBrands()
	if err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	utils.Success(c, brands)
}

// GetModelUsers 获取机型持有用户
func (ctrl *DroneModelController) GetModelUsers(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.ErrorBadRequest(c, "无效的机型ID")
		return
	}
	page, pageSize := utils.GetPageParams(c)

	drones, total, err := ctrl.droneModelService.GetModelUsers(uint(id), page, pageSize)
	if err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	utils.SuccessPage(c, drones, total, page, pageSize)
}

// ========== 登录用户接口 ==========

// GetUserDrones 获取我的持有机型
func (ctrl *DroneModelController) GetUserDrones(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)
	drones, err := ctrl.droneModelService.GetUserDrones(userID)
	if err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	utils.Success(c, drones)
}

// AddUserDrone 添加持有机型
func (ctrl *DroneModelController) AddUserDrone(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)
	var req model.AddUserDroneRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorBadRequest(c, "参数错误: "+err.Error())
		return
	}

	ud, err := ctrl.droneModelService.AddUserDrone(userID, &req)
	if err != nil {
		utils.Error(c, 400, err.Error())
		return
	}
	utils.Success(c, ud)
}

// UpdateUserDrone 更新持有机型
func (ctrl *DroneModelController) UpdateUserDrone(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)
	userDroneID, err := strconv.ParseUint(c.Param("user_drone_id"), 10, 32)
	if err != nil {
		utils.ErrorBadRequest(c, "无效的记录ID")
		return
	}

	var req model.UpdateUserDroneRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorBadRequest(c, "参数错误: "+err.Error())
		return
	}

	ud, err := ctrl.droneModelService.UpdateUserDrone(userID, uint(userDroneID), &req)
	if err != nil {
		utils.Error(c, 400, err.Error())
		return
	}
	utils.Success(c, ud)
}

// RemoveUserDrone 移除持有机型
func (ctrl *DroneModelController) RemoveUserDrone(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)
	userDroneID, err := strconv.ParseUint(c.Param("user_drone_id"), 10, 32)
	if err != nil {
		utils.ErrorBadRequest(c, "无效的记录ID")
		return
	}

	if err := ctrl.droneModelService.RemoveUserDrone(userID, uint(userDroneID)); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}
	utils.SuccessWithMessage(c, "移除成功", nil)
}

// ========== 管理员接口 ==========

// CreateDroneModel 创建机型
func (ctrl *DroneModelController) CreateDroneModel(c *gin.Context) {
	var req model.CreateDroneModelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorBadRequest(c, "参数错误: "+err.Error())
		return
	}

	dm, err := ctrl.droneModelService.CreateDroneModel(&req)
	if err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	utils.Success(c, dm)
}

// UpdateDroneModel 更新机型
func (ctrl *DroneModelController) UpdateDroneModel(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.ErrorBadRequest(c, "无效的机型ID")
		return
	}

	var req model.UpdateDroneModelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorBadRequest(c, "参数错误: "+err.Error())
		return
	}

	dm, err := ctrl.droneModelService.UpdateDroneModel(uint(id), &req)
	if err != nil {
		utils.Error(c, 400, err.Error())
		return
	}
	utils.Success(c, dm)
}

// DeleteDroneModel 删除机型
func (ctrl *DroneModelController) DeleteDroneModel(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.ErrorBadRequest(c, "无效的机型ID")
		return
	}

	if err := ctrl.droneModelService.DeleteDroneModel(uint(id)); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}
	utils.SuccessWithMessage(c, "删除成功", nil)
}
