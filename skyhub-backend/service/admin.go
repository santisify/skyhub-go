package service

import (
	"drone-forum/model"
	"drone-forum/utils"
	"errors"

	"go.uber.org/zap"
)

// AdminService 管理后台服务
type AdminService struct{}

// NewAdminService 创建管理后台服务实例
func NewAdminService() *AdminService {
	return &AdminService{}
}

// GetUsers 获取用户列表
func (s *AdminService) GetUsers(page, pageSize int) ([]model.User, int64, error) {
	var users []model.User
	var total int64

	utils.DB.Model(&model.User{}).Count(&total)

	err := utils.DB.Order("created_at DESC").
		Offset(utils.GetOffset(page, pageSize)).Limit(pageSize).
		Find(&users).Error

	return users, total, err
}

// UpdateUserRole 修改用户角色
func (s *AdminService) UpdateUserRole(userID uint, role int) error {
	if role < 1 || role > 3 {
		return errors.New("无效的角色")
	}
	return utils.DB.Model(&model.User{}).Where("id = ?", userID).Update("role", role).Error
}

// BanUser 封禁/解封用户
func (s *AdminService) BanUser(userID uint, ban bool) error {
	status := 1
	if ban {
		status = 0
	}
	return utils.DB.Model(&model.User{}).Where("id = ?", userID).Update("status", status).Error
}

// GetSensitiveWords 获取敏感词列表
func (s *AdminService) GetSensitiveWords(page, pageSize int) ([]model.SensitiveWord, int64, error) {
	var words []model.SensitiveWord
	var total int64

	utils.DB.Model(&model.SensitiveWord{}).Count(&total)

	err := utils.DB.Order("created_at DESC").
		Offset(utils.GetOffset(page, pageSize)).Limit(pageSize).
		Find(&words).Error

	return words, total, err
}

// CreateSensitiveWord 添加敏感词
func (s *AdminService) CreateSensitiveWord(word string, wordType int) (*model.SensitiveWord, error) {
	// 检查是否已存在
	var count int64
	utils.DB.Model(&model.SensitiveWord{}).Where("word = ?", word).Count(&count)
	if count > 0 {
		return nil, errors.New("敏感词已存在")
	}

	sensitiveWord := &model.SensitiveWord{
		Word:   word,
		Type:   wordType,
		Status: 1,
	}

	if err := utils.DB.Create(sensitiveWord).Error; err != nil {
		return nil, err
	}

	// 添加到内存过滤器
	utils.GlobalSensitiveFilter.AddWord(word)

	return sensitiveWord, nil
}

// DeleteSensitiveWord 删除敏感词
func (s *AdminService) DeleteSensitiveWord(id uint) error {
	var word model.SensitiveWord
	if err := utils.DB.First(&word, id).Error; err != nil {
		return errors.New("敏感词不存在")
	}

	// 从内存过滤器移除
	utils.GlobalSensitiveFilter.RemoveWord(word.Word)

	return utils.DB.Delete(&word).Error
}

// GetStats 全站统计数据
func (s *AdminService) GetStats() (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// 用户总数
	var userCount int64
	utils.DB.Model(&model.User{}).Count(&userCount)
	stats["user_count"] = userCount

	// 帖子总数
	var postCount int64
	utils.DB.Model(&model.Post{}).Where("status = 1").Count(&postCount)
	stats["post_count"] = postCount

	// 评论总数
	var commentCount int64
	utils.DB.Model(&model.Comment{}).Where("status = 1").Count(&commentCount)
	stats["comment_count"] = commentCount

	// 今日新增用户
	var todayUsers int64
	utils.DB.Model(&model.User{}).Where("DATE(created_at) = CURDATE()").Count(&todayUsers)
	stats["today_users"] = todayUsers

	// 今日新增帖子
	var todayPosts int64
	utils.DB.Model(&model.Post{}).Where("DATE(created_at) = CURDATE() AND status = 1").Count(&todayPosts)
	stats["today_posts"] = todayPosts

	// 板块统计
	var categories []model.Category
	utils.DB.Where("status = 1").Find(&categories)
	stats["categories"] = categories

	// 近7天发帖趋势
	var trend []map[string]interface{}
	utils.DB.Model(&model.Post{}).
		Select("DATE(created_at) as date, COUNT(*) as count").
		Where("created_at >= DATE_SUB(CURDATE(), INTERVAL 7 DAY) AND status = 1").
		Group("DATE(created_at)").
		Order("date ASC").
		Scan(&trend)
	stats["post_trend"] = trend

	return stats, nil
}

// LoadSensitiveWords 启动时加载所有敏感词到内存
func (s *AdminService) LoadSensitiveWords() {
	var words []model.SensitiveWord
	utils.DB.Where("status = 1").Find(&words)
	for _, w := range words {
		utils.GlobalSensitiveFilter.AddWord(w.Word)
	}
	utils.Log.Info("敏感词加载完成", zap.Int("count", len(words)))
}
