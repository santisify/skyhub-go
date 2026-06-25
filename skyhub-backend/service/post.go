package service

import (
	"context"
	"drone-forum/model"
	"drone-forum/utils"
	"errors"
	"fmt"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

// PostService 帖子服务
type PostService struct{}

// NewPostService 创建帖子服务实例
func NewPostService() *PostService {
	return &PostService{}
}

// CreatePost 创建帖子
func (s *PostService) CreatePost(userID uint, req *model.CreatePostRequest) (*model.Post, error) {
	// 敏感词过滤
	title := utils.GlobalSensitiveFilter.Filter(req.Title)
	content := utils.GlobalSensitiveFilter.Filter(req.Content)

	post := &model.Post{
		Title:      title,
		Content:    content,
		UserID:     userID,
		CategoryID: req.CategoryID,
		DroneModel: req.DroneModel,
		Tags:       req.Tags,
		CoverImage: req.CoverImage,
		Status:     1,
	}

	if err := utils.DB.Create(post).Error; err != nil {
		return nil, err
	}

	// 更新用户发帖数
	utils.DB.Model(&model.User{}).Where("id = ?", userID).UpdateColumn("post_count", gorm.Expr("post_count + 1"))
	// 更新板块帖子数
	utils.DB.Model(&model.Category{}).Where("id = ?", req.CategoryID).UpdateColumn("post_count", gorm.Expr("post_count + 1"))

	utils.Log.Info("帖子创建成功", zap.Uint("post_id", post.ID), zap.Uint("user_id", userID))
	return post, nil
}

// GetPost 获取帖子详情
func (s *PostService) GetPost(postID uint) (*model.Post, error) {
	var post model.Post
	if err := utils.DB.Preload("User").Preload("Category").Preload("Media").
		First(&post, postID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("帖子不存在")
		}
		return nil, err
	}

	// 增加浏览量 - 先尝试Redis，失败则直接更新数据库
	ctx := context.Background()
	key := fmt.Sprintf("post:view:%d", postID)
	exists, _ := utils.RDB.Exists(ctx, key).Result()
	if exists == 0 {
		// 首次浏览，设置过期时间
		utils.RDB.Set(ctx, key, "1", 10*time.Minute)
		utils.DB.Model(&post).UpdateColumn("view_count", gorm.Expr("view_count + 1"))
	} else {
		// 浏览量在Redis中累加，定时同步到MySQL
		utils.RDB.Incr(ctx, key)
	}

	return &post, nil
}

// UpdatePost 更新帖子
func (s *PostService) UpdatePost(userID, postID uint, req *model.UpdatePostRequest) (*model.Post, error) {
	var post model.Post
	if err := utils.DB.First(&post, postID).Error; err != nil {
		return nil, errors.New("帖子不存在")
	}

	// 检查是否是自己的帖子
	if post.UserID != userID {
		return nil, errors.New("无权编辑此帖子")
	}

	updates := map[string]interface{}{}
	if req.Title != "" {
		updates["title"] = utils.GlobalSensitiveFilter.Filter(req.Title)
	}
	if req.Content != "" {
		updates["content"] = utils.GlobalSensitiveFilter.Filter(req.Content)
	}
	if req.CategoryID > 0 {
		updates["category_id"] = req.CategoryID
	}
	if req.DroneModel != "" {
		updates["drone_model"] = req.DroneModel
	}
	if req.Tags != "" {
		updates["tags"] = req.Tags
	}
	if req.CoverImage != "" {
		updates["cover_image"] = req.CoverImage
	}

	if err := utils.DB.Model(&post).Updates(updates).Error; err != nil {
		return nil, err
	}

	return &post, nil
}

// DeletePost 删除帖子
func (s *PostService) DeletePost(userID, postID uint, role int) error {
	var post model.Post
	if err := utils.DB.First(&post, postID).Error; err != nil {
		return errors.New("帖子不存在")
	}

	// 检查权限：只有作者、版主、管理员可以删除
	if post.UserID != userID && role < 2 {
		return errors.New("无权删除此帖子")
	}

	// 软删除
	if err := utils.DB.Model(&post).Update("status", -1).Error; err != nil {
		return err
	}

	// 更新计数
	utils.DB.Model(&model.User{}).Where("id = ?", post.UserID).UpdateColumn("post_count", gorm.Expr("post_count - 1"))
	utils.DB.Model(&model.Category{}).Where("id = ?", post.CategoryID).UpdateColumn("post_count", gorm.Expr("post_count - 1"))

	return nil
}

// GetPosts 获取帖子列表（分页、筛选）
func (s *PostService) GetPosts(categoryID uint, orderBy string, droneModel string, page, pageSize int) ([]model.Post, int64, error) {
	var posts []model.Post
	var total int64

	query := utils.DB.Model(&model.Post{}).Where("status = 1")

	if categoryID > 0 {
		query = query.Where("category_id = ?", categoryID)
	}
	if droneModel != "" {
		query = query.Where("drone_model = ?", droneModel)
	}

	query.Count(&total)

	// 排序方式
	switch orderBy {
	case "hot":
		query = query.Order("view_count DESC, like_count DESC")
	case "essence":
		query = query.Where("is_essence = ?", true).Order("created_at DESC")
	case "top":
		query = query.Order("is_top DESC, created_at DESC")
	default:
		query = query.Order("is_top DESC, created_at DESC")
	}

	err := query.Preload("User").Preload("Category").Preload("Media").
		Offset(utils.GetOffset(page, pageSize)).Limit(pageSize).
		Find(&posts).Error

	return posts, total, err
}

// SearchPosts 搜索帖子
func (s *PostService) SearchPosts(keyword string, page, pageSize int) ([]model.Post, int64, error) {
	var posts []model.Post
	var total int64

	query := utils.DB.Model(&model.Post{}).
		Where("status = 1 AND (title LIKE ? OR content LIKE ? OR drone_model LIKE ? OR tags LIKE ?)",
			"%"+keyword+"%", "%"+keyword+"%", "%"+keyword+"%", "%"+keyword+"%")

	query.Count(&total)

	err := query.Preload("User").Preload("Category").Preload("Media").
		Order("created_at DESC").
		Offset(utils.GetOffset(page, pageSize)).Limit(pageSize).
		Find(&posts).Error

	return posts, total, err
}

// LikePost 点赞帖子
func (s *PostService) LikePost(userID, postID uint) error {
	// 检查是否已点赞
	var count int64
	utils.DB.Model(&model.Like{}).Where("user_id = ? AND post_id = ? AND comment_id = 0", userID, postID).Count(&count)
	if count > 0 {
		return errors.New("已经点赞过了")
	}

	// 创建点赞记录
	like := &model.Like{
		UserID: userID,
		PostID: postID,
	}
	if err := utils.DB.Create(like).Error; err != nil {
		return err
	}

	// 更新帖子点赞数
	utils.DB.Model(&model.Post{}).Where("id = ?", postID).UpdateColumn("like_count", gorm.Expr("like_count + 1"))

	return nil
}

// UnlikePost 取消点赞
func (s *PostService) UnlikePost(userID, postID uint) error {
	result := utils.DB.Where("user_id = ? AND post_id = ? AND comment_id = 0", userID, postID).Delete(&model.Like{})
	if result.RowsAffected == 0 {
		return errors.New("未点赞")
	}

	utils.DB.Model(&model.Post{}).Where("id = ?", postID).UpdateColumn("like_count", gorm.Expr("like_count - 1"))
	return nil
}

// FavoritePost 收藏帖子
func (s *PostService) FavoritePost(userID, postID uint) error {
	var count int64
	utils.DB.Model(&model.Like{}).Where("user_id = ? AND post_id = ? AND type = 2", userID, postID).Count(&count)
	if count > 0 {
		return errors.New("已经收藏过了")
	}

	// 使用type字段表示收藏（2=收藏）
	if err := utils.DB.Table("likes").Create(map[string]interface{}{
		"user_id":  userID,
		"post_id":  postID,
		"type":     2,
	}).Error; err != nil {
		return err
	}

	utils.DB.Model(&model.User{}).Where("id = ?", userID).UpdateColumn("favorite_count", gorm.Expr("favorite_count + 1"))
	return nil
}

// UnfavoritePost 取消收藏
func (s *PostService) UnfavoritePost(userID, postID uint) error {
	result := utils.DB.Where("user_id = ? AND post_id = ? AND type = 2", userID, postID).Delete(&model.Like{})
	if result.RowsAffected == 0 {
		return errors.New("未收藏")
	}

	utils.DB.Model(&model.User{}).Where("id = ?", userID).UpdateColumn("favorite_count", gorm.Expr("favorite_count - 1"))
	return nil
}

// TopPost 置顶帖子（版主/管理员）
func (s *PostService) TopPost(postID uint, isTop bool) error {
	return utils.DB.Model(&model.Post{}).Where("id = ?", postID).Update("is_top", isTop).Error
}

// EssencePost 加精帖子（版主/管理员）
func (s *PostService) EssencePost(postID uint, isEssence bool) error {
	return utils.DB.Model(&model.Post{}).Where("id = ?", postID).Update("is_essence", isEssence).Error
}

// GetHotPosts 获取热门帖子
func (s *PostService) GetHotPosts(limit int) ([]model.Post, error) {
	var posts []model.Post
	err := utils.DB.Where("status = 1").
		Order("view_count DESC, like_count DESC").
		Preload("User").Preload("Category").
		Limit(limit).
		Find(&posts).Error
	return posts, err
}

// GetEssencePosts 获取精华帖子
func (s *PostService) GetEssencePosts(page, pageSize int) ([]model.Post, int64, error) {
	var posts []model.Post
	var total int64

	query := utils.DB.Model(&model.Post{}).Where("status = 1 AND is_essence = ?", true)
	query.Count(&total)

	err := query.Preload("User").Preload("Category").Preload("Media").
		Order("created_at DESC").
		Offset(utils.GetOffset(page, pageSize)).Limit(pageSize).
		Find(&posts).Error

	return posts, total, err
}
