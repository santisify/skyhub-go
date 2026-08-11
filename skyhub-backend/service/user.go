package service

import (
	"drone-forum/model"
	"drone-forum/utils"
	"errors"

	"gorm.io/gorm"
)

// UserService 用户服务
type UserService struct{}

// NewUserService 创建用户服务实例
func NewUserService() *UserService {
	return &UserService{}
}

// GetProfile 获取用户资料
func (s *UserService) GetProfile(userID uint) (*model.User, error) {
	var user model.User
	if err := utils.DB.First(&user, userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("用户不存在")
		}
		return nil, err
	}
	return &user, nil
}

// UpdateProfile 更新用户资料
func (s *UserService) UpdateProfile(userID uint, req *model.UpdateProfileRequest) (*model.User, error) {
	var user model.User
	if err := utils.DB.First(&user, userID).Error; err != nil {
		return nil, errors.New("用户不存在")
	}

	// 更新字段
	updates := map[string]interface{}{}
	if req.Nickname != "" {
		updates["nickname"] = req.Nickname
	}
	if req.Bio != "" {
		updates["bio"] = req.Bio
	}
	if req.DroneModel != "" {
		updates["drone_model"] = req.DroneModel
	}
	if req.FlightHours > 0 {
		updates["flight_hours"] = req.FlightHours
	}
	if req.FlightArea != "" {
		updates["flight_area"] = req.FlightArea
	}

	if len(updates) == 0 {
		return &user, nil
	}

	if err := utils.DB.Model(&user).Updates(updates).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

// UpdateAvatar 更新头像
func (s *UserService) UpdateAvatar(userID uint, avatarURL string) error {
	return utils.DB.Model(&model.User{}).Where("id = ?", userID).Update("avatar", avatarURL).Error
}

// ChangePassword 修改密码
func (s *UserService) ChangePassword(userID uint, req *model.ChangePasswordRequest) error {
	var user model.User
	if err := utils.DB.First(&user, userID).Error; err != nil {
		return errors.New("用户不存在")
	}

	// 验证旧密码
	if !utils.CheckPassword(req.OldPassword, user.Password) {
		return errors.New("旧密码错误")
	}

	// 加密新密码
	hashedPassword, err := utils.HashPassword(req.NewPassword)
	if err != nil {
		return err
	}

	return utils.DB.Model(&user).Update("password", hashedPassword).Error
}

// GetUserPosts 获取用户发帖列表
func (s *UserService) GetUserPosts(userID uint, page, pageSize int) ([]model.Post, int64, error) {
	var posts []model.Post
	var total int64

	query := utils.DB.Model(&model.Post{}).Where("user_id = ? AND status = 1", userID)
	query.Count(&total)

	err := query.Preload("Category").Preload("Media").
		Order("created_at DESC").
		Offset(utils.GetOffset(page, pageSize)).Limit(pageSize).
		Find(&posts).Error

	return posts, total, err
}

// GetUserFavorites 获取用户收藏列表
func (s *UserService) GetUserFavorites(userID uint, page, pageSize int) ([]model.Post, int64, error) {
	var posts []model.Post
	var total int64

	// 收藏通过likes表中type=2表示
	query := utils.DB.Model(&model.Post{}).
		Joins("JOIN likes ON likes.post_id = posts.id AND likes.user_id = ? AND likes.type = 2", userID).
		Where("posts.status = 1")
	query.Count(&total)

	err := query.Preload("Category").Preload("User").Preload("Media").
		Order("likes.created_at DESC").
		Offset(utils.GetOffset(page, pageSize)).Limit(pageSize).
		Find(&posts).Error

	return posts, total, err
}

// GetUserLikes 获取用户点赞列表
func (s *UserService) GetUserLikes(userID uint, page, pageSize int) ([]model.Post, int64, error) {
	var posts []model.Post
	var total int64

	query := utils.DB.Model(&model.Post{}).
		Joins("JOIN likes ON likes.post_id = posts.id AND likes.user_id = ? AND likes.comment_id = 0", userID).
		Where("posts.status = 1")
	query.Count(&total)

	err := query.Preload("Category").Preload("User").Preload("Media").
		Order("likes.created_at DESC").
		Offset(utils.GetOffset(page, pageSize)).Limit(pageSize).
		Find(&posts).Error

	return posts, total, err
}

// GetUserActivity 获取用户最近活动（最近发帖 + 最近评论）
func (s *UserService) GetUserActivity(userID uint, limit int) ([]map[string]interface{}, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}

	var posts []model.Post
	utils.DB.Where("user_id = ? AND status = 1", userID).
		Order("created_at DESC").
		Limit(limit).
		Preload("Category").
		Find(&posts)

	var activities []map[string]interface{}
	for _, p := range posts {
		activities = append(activities, map[string]interface{}{
			"type":      "post",
			"id":        p.ID,
			"title":     p.Title,
			"category":  p.Category.Name,
			"created_at": p.CreatedAt,
		})
	}

	var comments []model.Comment
	utils.DB.Where("user_id = ? AND status = 1", userID).
		Order("created_at DESC").
		Limit(limit).
		Find(&comments)

	for _, c := range comments {
		activities = append(activities, map[string]interface{}{
			"type":       "comment",
			"id":         c.ID,
			"content":    c.Content,
			"post_id":    c.PostID,
			"created_at": c.CreatedAt,
		})
	}

	// 按时间排序
	for i := 0; i < len(activities)-1; i++ {
		for j := i + 1; j < len(activities); j++ {
			t1 := activities[i]["created_at"].(interface{ String() string })
			t2 := activities[j]["created_at"].(interface{ String() string })
			if t1.String() < t2.String() {
				activities[i], activities[j] = activities[j], activities[i]
			}
		}
	}

	// 限制数量
	if len(activities) > limit {
		activities = activities[:limit]
	}

	return activities, nil
}
