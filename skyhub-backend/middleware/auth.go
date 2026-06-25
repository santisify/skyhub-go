package middleware

import (
	"context"
	"drone-forum/config"
	"drone-forum/utils"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// JWTAuth JWT鉴权中间件
func JWTAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 获取Authorization头
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, utils.Response{
				Code: 401,
				Msg:  "请先登录",
			})
			c.Abort()
			return
		}

		// 解析Bearer token
		parts := strings.SplitN(authHeader, " ", 2)
		if !(len(parts) == 2 && parts[0] == "Bearer") {
			c.JSON(http.StatusUnauthorized, utils.Response{
				Code: 401,
				Msg:  "Token格式错误",
			})
			c.Abort()
			return
		}

		// 解析Token
		claims, err := utils.ParseToken(parts[1], config.GlobalConfig.JWT.Secret)
		if err != nil {
			c.JSON(http.StatusUnauthorized, utils.Response{
				Code: 401,
				Msg:  "Token无效或已过期",
			})
			c.Abort()
			return
		}

		// 检查Redis中Token是否在黑名单
		exists, _ := utils.RDB.Exists(context.Background(), "token:blacklist:"+parts[1]).Result()
		if exists > 0 {
			c.JSON(http.StatusUnauthorized, utils.Response{
				Code: 401,
				Msg:  "Token已失效，请重新登录",
			})
			c.Abort()
			return
		}

		// 将用户信息存入上下文
		c.Set("user_id", claims.UserID)
		c.Set("role", claims.Role)
		c.Set("token", parts[1])
		c.Next()
	}
}

// GetCurrentUserID 获取当前登录用户ID
func GetCurrentUserID(c *gin.Context) uint {
	userID, exists := c.Get("user_id")
	if !exists {
		return 0
	}
	return userID.(uint)
}

// GetCurrentRole 获取当前用户角色
func GetCurrentRole(c *gin.Context) int {
	role, exists := c.Get("role")
	if !exists {
		return 0
	}
	return role.(int)
}
