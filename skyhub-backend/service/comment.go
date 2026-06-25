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
	var comments []model.Comment
	var total int64

	// 获取一级评论总数
	query := utils.DB.Model(&model.Comment{}).Where("post_id = ? AND parent_id = 0 AND status = 1", postID)
	query.Count(&total)

	// 获取一级评论
	err := query.Preload("User").
		Order("created_at ASC").
		Offset(utils.GetOffset(page, pageSize)).Limit(pageSize).
		Find(&comments).Error
	if err != nil {
		return nil, 0, err
	}

	// 构建响应
	var responses []model.CommentResponse
	for _, c := range comments {
		resp := model.CommentResponse{
			ID:        c.ID,
			Content:   c.Content,
			PostID:    c.PostID,
			UserID:    c.UserID,
			ParentID:  c.ParentID,
			ReplyID:   c.ReplyID,
			LikeCount: c.LikeCount,
			CreatedAt: c.CreatedAt,
			User: model.UserBrief{
				ID:       c.User.ID,
				Username: c.User.Username,
				Nickname: c.User.Nickname,
				Avatar:   c.User.Avatar,
			},
		}

		// 获取回复的用户信息
		if c.ReplyID > 0 {
			var replyUser model.User
			if err := utils.DB.First(&replyUser, c.ReplyID).Error; err == nil {
				resp.ReplyUser = &model.UserBrief{
					ID:       replyUser.ID,
					Username: replyUser.Username,
					Nickname: replyUser.Nickname,
					Avatar:   replyUser.Avatar,
				}
			}
		}

		// 获取子评论（楼中楼）
		var children []model.Comment
		utils.DB.Where("parent_id = ? AND status = 1", c.ID).Preload("User").Order("created_at ASC").Limit(3).Find(&children)
		for _, child := range children {
			childResp := model.CommentResponse{
				ID:        child.ID,
				Content:   child.Content,
				PostID:    child.PostID,
				UserID:    child.UserID,
				ParentID:  child.ParentID,
				ReplyID:   child.ReplyID,
				LikeCount: child.LikeCount,
				CreatedAt: child.CreatedAt,
				User: model.UserBrief{
					ID:       child.User.ID,
					Username: child.User.Username,
					Nickname: child.User.Nickname,
					Avatar:   child.User.Avatar,
				},
			}
			if child.ReplyID > 0 {
				var replyUser model.User
				if err := utils.DB.First(&replyUser, child.ReplyID).Error; err == nil {
					childResp.ReplyUser = &model.UserBrief{
						ID:       replyUser.ID,
						Username: replyUser.Username,
						Nickname: replyUser.Nickname,
						Avatar:   replyUser.Avatar,
					}
				}
			}
			resp.Children = append(resp.Children, childResp)
		}

		responses = append(responses, resp)
	}

	return responses, total, nil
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
