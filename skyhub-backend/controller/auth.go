package controller

import (
	"drone-forum/middleware"
	"drone-forum/model"
	"drone-forum/service"
	"drone-forum/utils"

	"github.com/gin-gonic/gin"
)

// AuthController 认证控制器
type AuthController struct {
	authService *service.AuthService
}

// NewAuthController 创建认证控制器实例
func NewAuthController() *AuthController {
	return &AuthController{
		authService: service.NewAuthService(),
	}
}

// Register 用户注册
// @Summary 用户注册
// @Tags 认证
// @Accept json
// @Produce json
// @Param data body model.RegisterRequest true "注册信息"
// @Success 200 {object} utils.Response
// @Router /api/v1/register [post]
func (ctrl *AuthController) Register(c *gin.Context) {
	var req model.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorBadRequest(c, "参数错误: "+err.Error())
		return
	}

	user, err := ctrl.authService.Register(&req)
	if err != nil {
		utils.Error(c, 400, err.Error())
		return
	}

	utils.Success(c, gin.H{
		"id":       user.ID,
		"username": user.Username,
		"nickname": user.Nickname,
	})
}

// Login 用户登录
// @Summary 用户登录
// @Tags 认证
// @Accept json
// @Produce json
// @Param data body model.LoginRequest true "登录信息"
// @Success 200 {object} utils.Response
// @Router /api/v1/login [post]
func (ctrl *AuthController) Login(c *gin.Context) {
	var req model.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorBadRequest(c, "参数错误: "+err.Error())
		return
	}

	user, token, err := ctrl.authService.Login(&req)
	if err != nil {
		utils.Error(c, 400, err.Error())
		return
	}

	utils.Success(c, gin.H{
		"token": token,
		"user": gin.H{
			"id":       user.ID,
			"username": user.Username,
			"nickname": user.Nickname,
			"avatar":   user.Avatar,
			"role":     user.Role,
		},
	})
}

// Logout 退出登录
// @Summary 退出登录
// @Tags 认证
// @Security BearerAuth
// @Success 200 {object} utils.Response
// @Router /api/v1/logout [post]
func (ctrl *AuthController) Logout(c *gin.Context) {
	token := middleware.GetCurrentRole(c)
	_ = token

	tokenStr, exists := c.Get("token")
	if exists {
		ctrl.authService.Logout(tokenStr.(string))
	}

	utils.SuccessWithMessage(c, "退出成功", nil)
}
