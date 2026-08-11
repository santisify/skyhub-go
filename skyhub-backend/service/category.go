package service

import (
	"drone-forum/model"
	"drone-forum/utils"
	"errors"

	"gorm.io/gorm"
)

// CategoryService 板块服务
type CategoryService struct{}

// NewCategoryService 创建板块服务实例
func NewCategoryService() *CategoryService {
	return &CategoryService{}
}

// GetCategories 获取所有板块
func (s *CategoryService) GetCategories() ([]model.Category, error) {
	var categories []model.Category
	err := utils.DB.Where("status = 1").Order("sort ASC").Find(&categories).Error
	return categories, err
}

// GetCategory 获取板块详情
func (s *CategoryService) GetCategory(id uint) (*model.Category, error) {
	var category model.Category
	if err := utils.DB.First(&category, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("板块不存在")
		}
		return nil, err
	}
	return &category, nil
}

// CreateCategory 创建板块（管理员）
func (s *CategoryService) CreateCategory(req *model.CreateCategoryRequest) (*model.Category, error) {
	// 检查名称是否重复
	var count int64
	utils.DB.Model(&model.Category{}).Where("name = ?", req.Name).Count(&count)
	if count > 0 {
		return nil, errors.New("板块名称已存在")
	}

	category := &model.Category{
		Name:        req.Name,
		Description: req.Description,
		Icon:        req.Icon,
		Status:      1,
	}

	if err := utils.DB.Create(category).Error; err != nil {
		return nil, err
	}
	return category, nil
}

// UpdateCategory 更新板块（管理员）
func (s *CategoryService) UpdateCategory(id uint, req *model.UpdateCategoryRequest) error {
	updates := map[string]interface{}{}
	if req.Name != "" {
		updates["name"] = req.Name
	}
	if req.Description != "" {
		updates["description"] = req.Description
	}
	if req.Icon != "" {
		updates["icon"] = req.Icon
	}

	if len(updates) == 0 {
		return errors.New("没有需要更新的字段")
	}

	return utils.DB.Model(&model.Category{}).Where("id = ?", id).Updates(updates).Error
}

// DeleteCategory 删除板块（管理员）
func (s *CategoryService) DeleteCategory(id uint) error {
	// 检查板块下是否有帖子
	var count int64
	utils.DB.Model(&model.Post{}).Where("category_id = ? AND status = 1", id).Count(&count)
	if count > 0 {
		return errors.New("板块下还有帖子，无法删除")
	}

	return utils.DB.Delete(&model.Category{}, id).Error
}
