package service

import (
	"drone-forum/model"
	"drone-forum/utils"
	"errors"

	"gorm.io/gorm"
)

// CommentService 评论服务
type CommentService struct{}

// NewCommentService 创建评论服务实例
func NewCommentService() *CommentService {
	return &CommentService{}
}

// CreateComment 创建评论
func (s *CommentService) CreateComment(userID, postID uint, req *model.CreateCommentRequest) (*model.Comment, error) {
	// 检查帖子是否存在
	var post model.Post
	if err := utils.DB.First(&post, postID).Error; err != nil {
		return nil, errors.New("帖子不存在")
	}

	// 敏感词过滤
	content := utils.GlobalSensitiveFilter.Filter(req.Content)

	comment := &model.Comment{
		Content:  content,
		PostID:   postID,
		UserID:   userID,
		ParentID: req.ParentID,
		ReplyID:  req.ReplyID,
		Status:   1,
	}

	if err := utils.DB.Create(comment).Error; err != nil {
		return nil, err
	}

	// 更新帖子评论数
	utils.DB.Model(&post).UpdateColumn("comment_count", gorm.Expr("comment_count + 1"))
	// 更新用户评论数
	utils.DB.Model(&model.User{}).Where("id = ?", userID).UpdateColumn("comment_count", gorm.Expr("comment_count + 1"))

	// 如果是回复评论，发送通知
	if req.ParentID > 0 {
		var parentComment model.Comment
		if err := utils.DB.First(&parentComment, req.ParentID).Error; err == nil {
			// 不通知自己
			if parentComment.UserID != userID {
				utils.DB.Create(&model.Message{
					Type:       2, // 帖子回复
					SenderID:   userID,
					ReceiverID: parentComment.UserID,
					Title:      "评论回复提醒",
					Content:    content,
					PostID:     postID,
				})
			}
		}
	}

	return comment, nil
}

// GetPostComments 获取帖子评论列表（楼中楼结构）
func (s *CommentService) GetPostComments(postID uint, page, pageSize int) ([]model.CommentResponse, int64, error) {
	// 获取所有状态为1的评论（不分页，前端自行处理）
	var allComments []model.Comment
	err := utils.DB.Where("post_id = ? AND status = 1", postID).
		Preload("User").
		Order("created_at ASC").
		Find(&allComments).Error
	if err != nil {
		return nil, 0, err
	}

	// 统计一级评论总数
	var total int64
	utils.DB.Model(&model.Comment{}).Where("post_id = ? AND parent_id = 0 AND status = 1", postID).Count(&total)

	// 构建评论映射，方便查找子评论
	commentsMap := make(map[uint]*model.Comment, len(allComments))
	childrenMap := make(map[uint][]uint) // parentID -> child IDs

	for i := range allComments {
		c := &allComments[i]
		commentsMap[c.ID] = c
		if c.ParentID > 0 {
			childrenMap[c.ParentID] = append(childrenMap[c.ParentID], c.ID)
		}
	}

	// 收集所有需要预加载的用户ID
	userIDs := make(map[uint]bool)
	for _, c := range allComments {
		userIDs[c.UserID] = true
		if c.ReplyID > 0 {
			userIDs[c.ReplyID] = true
		}
	}

	// 批量加载用户信息
	var users []model.User
	if len(userIDs) > 0 {
		ids := make([]uint, 0, len(userIDs))
		for id := range userIDs {
			ids = append(ids, id)
		}
		utils.DB.Find(&users, ids)
	}
	userMap := make(map[uint]model.User, len(users))
	for _, u := range users {
		userMap[u.ID] = u
	}

	// 构建响应（只返回一级评论，分页在返回前处理）
	var allResponses []model.CommentResponse
	for _, c := range allComments {
		if c.ParentID != 0 {
			continue
		}
		resp := buildCommentResponse(c, commentsMap, childrenMap, userMap)
		allResponses = append(allResponses, resp)
	}

	// 分页
	offset := utils.GetOffset(page, pageSize)
	if offset >= len(allResponses) {
		return []model.CommentResponse{}, total, nil
	}
	end := offset + pageSize
	if end > len(allResponses) {
		end = len(allResponses)
	}
	return allResponses[offset:end], total, nil
}

func buildCommentResponse(c model.Comment, commentsMap map[uint]*model.Comment, childrenMap map[uint][]uint, userMap map[uint]model.User) model.CommentResponse {
	resp := model.CommentResponse{
		ID:        c.ID,
		Content:   c.Content,
		PostID:    c.PostID,
		UserID:    c.UserID,
		ParentID:  c.ParentID,
		ReplyID:   c.ReplyID,
		LikeCount: c.LikeCount,
		CreatedAt: c.CreatedAt,
	}
	if u, ok := userMap[c.UserID]; ok {
		resp.User = model.UserBrief{ID: u.ID, Username: u.Username, Nickname: u.Nickname, Avatar: u.Avatar}
	}
	if c.ReplyID > 0 {
		if u, ok := userMap[c.ReplyID]; ok {
			brief := model.UserBrief{ID: u.ID, Username: u.Username, Nickname: u.Nickname, Avatar: u.Avatar}
			resp.ReplyUser = &brief
		}
	}
	for _, childID := range childrenMap[c.ID] {
		if child, ok := commentsMap[childID]; ok {
			resp.Children = append(resp.Children, buildCommentResponse(*child, commentsMap, childrenMap, userMap))
		}
	}
	return resp
}

// DeleteComment 删除评论
func (s *CommentService) DeleteComment(userID, commentID uint, role int) error {
	var comment model.Comment
	if err := utils.DB.First(&comment, commentID).Error; err != nil {
		return errors.New("评论不存在")
	}

	// 检查权限
	if comment.UserID != userID && role < 2 {
		return errors.New("无权删除此评论")
	}

	// 软删除
	if err := utils.DB.Model(&comment).Update("status", 0).Error; err != nil {
		return err
	}

	// 更新计数
	utils.DB.Model(&model.Post{}).Where("id = ?", comment.PostID).UpdateColumn("comment_count", gorm.Expr("comment_count - 1"))
	utils.DB.Model(&model.User{}).Where("id = ?", comment.UserID).UpdateColumn("comment_count", gorm.Expr("comment_count - 1"))

	return nil
}

// LikeComment 点赞评论
func (s *CommentService) LikeComment(userID, commentID uint) error {
	// 检查评论是否存在
	var comment model.Comment
	if err := utils.DB.First(&comment, commentID).Error; err != nil {
		return errors.New("评论不存在")
	}

	// 检查是否已点赞
	var count int64
	utils.DB.Model(&model.CommentLike{}).Where("user_id = ? AND comment_id = ?", userID, commentID).Count(&count)
	if count > 0 {
		return errors.New("已点赞")
	}

	// 创建点赞记录
	like := &model.CommentLike{
		UserID:    userID,
		CommentID: commentID,
	}
	if err := utils.DB.Create(like).Error; err != nil {
		return err
	}

	// 更新评论点赞数
	utils.DB.Model(&comment).UpdateColumn("like_count", gorm.Expr("like_count + 1"))
	return nil
}

// UnlikeComment 取消点赞评论
func (s *CommentService) UnlikeComment(userID, commentID uint) error {
	result := utils.DB.Where("user_id = ? AND comment_id = ?", userID, commentID).Delete(&model.CommentLike{})
	if result.RowsAffected == 0 {
		return errors.New("未点赞")
	}

	utils.DB.Model(&model.Comment{}).Where("id = ?", commentID).UpdateColumn("like_count", gorm.Expr("like_count - 1"))
	return nil
}

// IsCommentLiked 检查用户是否已点赞该评论
func (s *CommentService) IsCommentLiked(userID, commentID uint) bool {
	var count int64
	utils.DB.Model(&model.CommentLike{}).Where("user_id = ? AND comment_id = ?", userID, commentID).Count(&count)
	return count > 0
}
