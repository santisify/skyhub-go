package controller

import (
	"drone-forum/middleware"
	"drone-forum/model"
	"drone-forum/service"
	"drone-forum/utils"
	"strconv"

	"github.com/gin-gonic/gin"
)

// UserController 用户控制器
type UserController struct {
	userService *service.UserService
}

// NewUserController 创建用户控制器实例
func NewUserController() *UserController {
	return &UserController{
		userService: service.NewUserService(),
	}
}

// GetProfile 获取个人资料
// @Summary 获取个人资料
// @Tags 用户
// @Security BearerAuth
// @Success 200 {object} utils.Response
// @Router /api/v1/user/profile [get]
func (ctrl *UserController) GetProfile(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)
	user, err := ctrl.userService.GetProfile(userID)
	if err != nil {
		utils.Error(c, 400, err.Error())
		return
	}
	utils.Success(c, user)
}

// UpdateProfile 修改个人资料
// @Summary 修改个人资料
// @Tags 用户
// @Security BearerAuth
// @Param data body model.UpdateProfileRequest true "资料信息"
// @Success 200 {object} utils.Response
// @Router /api/v1/user/profile [put]
func (ctrl *UserController) UpdateProfile(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)
	var req model.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorBadRequest(c, "参数错误: "+err.Error())
		return
	}

	user, err := ctrl.userService.UpdateProfile(userID, &req)
	if err != nil {
		utils.Error(c, 400, err.Error())
		return
	}
	utils.Success(c, user)
}

// UploadAvatar 上传头像
// @Summary 上传头像
// @Tags 用户
// @Security BearerAuth
// @Accept multipart/form-data
// @Produce json
// @Param file formData file true "头像文件"
// @Success 200 {object} utils.Response
// @Router /api/v1/user/avatar [post]
func (ctrl *UserController) UploadAvatar(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)

	file, err := c.FormFile("file")
	if err != nil {
		utils.ErrorBadRequest(c, "请选择文件")
		return
	}

	// 验证文件格式
	if !utils.IsImageFile(file.Filename) {
		utils.ErrorBadRequest(c, "仅支持图片格式(jpg/png/gif)")
		return
	}

	// 上传文件
	url, err := utils.UploadFile(file, "images", utils.GetImageAllowExts())
	if err != nil {
		utils.Error(c, 500, err.Error())
		return
	}

	// 更新头像
	if err := ctrl.userService.UpdateAvatar(userID, url); err != nil {
		utils.Error(c, 500, err.Error())
		return
	}

	utils.Success(c, gin.H{"avatar": url})
}

// ChangePassword 修改密码
// @Summary 修改密码
// @Tags 用户
// @Security BearerAuth
// @Param data body model.ChangePasswordRequest true "密码信息"
// @Success 200 {object} utils.Response
// @Router /api/v1/user/password [put]
func (ctrl *UserController) ChangePassword(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)
	var req model.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorBadRequest(c, "参数错误: "+err.Error())
		return
	}

	if err := ctrl.userService.ChangePassword(userID, &req); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}
	utils.SuccessWithMessage(c, "密码修改成功", nil)
}

// GetUserPosts 获取我的发帖
// @Summary 获取我的发帖
// @Tags 用户
// @Security BearerAuth
// @Param page query int false "页码"
// @Param page_size query int false "每页数量"
// @Success 200 {object} utils.Response
// @Router /api/v1/user/posts [get]
func (ctrl *UserController) GetUserPosts(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)
	page, pageSize := utils.GetPageParams(c)

	posts, total, err := ctrl.userService.GetUserPosts(userID, page, pageSize)
	if err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	utils.SuccessPage(c, posts, total, page, pageSize)
}

// GetUserFavorites 获取我的收藏
// @Summary 获取我的收藏
// @Tags 用户
// @Security BearerAuth
// @Param page query int false "页码"
// @Param page_size query int false "每页数量"
// @Success 200 {object} utils.Response
// @Router /api/v1/user/favorites [get]
func (ctrl *UserController) GetUserFavorites(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)
	page, pageSize := utils.GetPageParams(c)

	posts, total, err := ctrl.userService.GetUserFavorites(userID, page, pageSize)
	if err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	utils.SuccessPage(c, posts, total, page, pageSize)
}

// GetUserLikes 获取我的点赞
// @Summary 获取我的点赞
// @Tags 用户
// @Security BearerAuth
// @Param page query int false "页码"
// @Param page_size query int false "每页数量"
// @Success 200 {object} utils.Response
// @Router /api/v1/user/likes [get]
func (ctrl *UserController) GetUserLikes(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)
	page, pageSize := utils.GetPageParams(c)

	posts, total, err := ctrl.userService.GetUserLikes(userID, page, pageSize)
	if err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	utils.SuccessPage(c, posts, total, page, pageSize)
}

// GetPublicProfile 获取用户公开资料（无需登录）
// @Summary 获取用户公开资料
// @Tags 用户
// @Param id query int true "用户ID"
// @Success 200 {object} utils.Response
// @Router /api/v1/user/public [get]
func (ctrl *UserController) GetPublicProfile(c *gin.Context) {
	idStr := c.Query("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.ErrorBadRequest(c, "无效的用户ID")
		return
	}

	user, err := ctrl.userService.GetProfile(uint(id))
	if err != nil {
		utils.Error(c, 400, err.Error())
		return
	}

	utils.Success(c, gin.H{
		"id":            user.ID,
		"nickname":      user.Nickname,
		"avatar":        user.Avatar,
		"bio":           user.Bio,
		"drone_model":   user.DroneModel,
		"flight_hours":  user.FlightHours,
		"flight_area":   user.FlightArea,
		"post_count":    user.PostCount,
		"comment_count": user.CommentCount,
		"created_at":    user.CreatedAt,
	})
}

// GetUserActivity 获取用户最近活动
// @Summary 获取用户最近活动
// @Tags 用户
// @Security BearerAuth
// @Param limit query int false "数量"
// @Success 200 {object} utils.Response
// @Router /api/v1/user/activity [get]
func (ctrl *UserController) GetUserActivity(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)
	limitStr := c.DefaultQuery("limit", "20")
	limit, _ := strconv.Atoi(limitStr)
	if limit <= 0 || limit > 50 {
		limit = 20
	}

	activities, err := ctrl.userService.GetUserActivity(userID, limit)
	if err != nil {
		utils.Error(c, 500, err.Error())
		return
	}

	utils.Success(c, activities)
}
