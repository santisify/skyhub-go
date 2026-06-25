package utils

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

// GetPageParams 获取分页参数
func GetPageParams(c *gin.Context) (page, pageSize int) {
	page, _ = strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ = strconv.Atoi(c.DefaultQuery("page_size", "10"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}
	return
}

// GetOffset 计算SQL偏移量
func GetOffset(page, pageSize int) int {
	return (page - 1) * pageSize
}
