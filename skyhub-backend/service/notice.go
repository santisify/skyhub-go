package service

import (
	"drone-forum/model"
	"drone-forum/utils"
	"errors"

	"gorm.io/gorm"
)

// NoticeService 公告服务
type NoticeService struct{}

// NewNoticeService 创建公告服务实例
func NewNoticeService() *NoticeService {
	return &NoticeService{}
}

// GetNotices 获取公告列表
func (s *NoticeService) GetNotices(page, pageSize int) ([]model.Notice, int64, error) {
	var notices []model.Notice
	var total int64

	query := utils.DB.Model(&model.Notice{}).Where("status = 1")
	query.Count(&total)

	err := query.Preload("User").
		Order("created_at DESC").
		Offset(utils.GetOffset(page, pageSize)).Limit(pageSize).
		Find(&notices).Error

	return notices, total, err
}

// GetNotice 获取公告详情
func (s *NoticeService) GetNotice(id uint) (*model.Notice, error) {
	var notice model.Notice
	if err := utils.DB.Preload("User").First(&notice, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("公告不存在")
		}
		return nil, err
	}
	return &notice, nil
}

// CreateNotice 创建公告（管理员）
func (s *NoticeService) CreateNotice(userID uint, req *model.CreateNoticeRequest) (*model.Notice, error) {
	notice := &model.Notice{
		Title:    req.Title,
		Content:  req.Content,
		Type:     req.Type,
		UserID:   userID,
		Status:   1,
	}

	if err := utils.DB.Create(notice).Error; err != nil {
		return nil, err
	}
	return notice, nil
}

// UpdateNotice 更新公告（管理员）
func (s *NoticeService) UpdateNotice(id uint, req *model.UpdateNoticeRequest) error {
	updates := map[string]interface{}{}
	if req.Title != "" {
		updates["title"] = req.Title
	}
	if req.Content != "" {
		updates["content"] = req.Content
	}
	if req.Type > 0 {
		updates["type"] = req.Type
	}

	if len(updates) == 0 {
		return errors.New("没有需要更新的字段")
	}

	return utils.DB.Model(&model.Notice{}).Where("id = ?", id).Updates(updates).Error
}

// DeleteNotice 删除公告（管理员）
func (s *NoticeService) DeleteNotice(id uint) error {
	return utils.DB.Delete(&model.Notice{}, id).Error
}
