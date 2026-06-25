package middleware

import (
	"drone-forum/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

// RequireLogin 要求登录中间件
func RequireLogin() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := GetCurrentUserID(c)
		if userID == 0 {
			c.JSON(http.StatusUnauthorized, utils.Response{
				Code: 401,
				Msg:  "请先登录",
			})
			c.Abort()
			return
		}
		c.Next()
	}
}

// RequireRole 要求角色中间件
func RequireRole(roles ...int) gin.HandlerFunc {
	return func(c *gin.Context) {
		role := GetCurrentRole(c)
		allowed := false
		for _, r := range roles {
			if role == r {
				allowed = true
				break
			}
		}
		if !allowed {
			c.JSON(http.StatusForbidden, utils.Response{
				Code: 403,
				Msg:  "权限不足",
			})
			c.Abort()
			return
		}
		c.Next()
	}
}

// RequireModOrAdmin 版主或管理员
func RequireModOrAdmin() gin.HandlerFunc {
	return RequireRole(2, 3)
}

// RequireAdmin 仅管理员
func RequireAdmin() gin.HandlerFunc {
	return RequireRole(3)
}
