package middleware

import (
	"drone-forum/utils"

	"github.com/gin-gonic/gin"
)

// SensitiveFilter 敏感词过滤中间件
func SensitiveFilter() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 此中间件仅标记，实际过滤在service层处理
		// 这里提供中间件级别的敏感词检测
		c.Set("sensitive_filter", utils.GlobalSensitiveFilter)
		c.Next()
	}
}

// CheckSensitiveContent 检查内容是否包含敏感词
func CheckSensitiveContent(content string) (bool, string) {
	if utils.GlobalSensitiveFilter.ContainsSensitiveWord(content) {
		filtered := utils.GlobalSensitiveFilter.Filter(content)
		return true, filtered
	}
	return false, ""
}
