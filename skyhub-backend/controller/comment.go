package controller

import (
	"drone-forum/middleware"
	"drone-forum/model"
	"drone-forum/service"
	"drone-forum/utils"
	"strconv"

	"github.com/gin-gonic/gin"
)

// CommentController 评论控制器
type CommentController struct {
	commentService *service.CommentService
}

// NewCommentController 创建评论控制器实例
func NewCommentController() *CommentController {
	return &CommentController{
		commentService: service.NewCommentService(),
	}
}

// CreateComment 创建评论
// @Summary 创建评论
// @Tags 评论
// @Security BearerAuth
// @Param id path int true "帖子ID"
// @Param data body model.CreateCommentRequest true "评论内容"
// @Success 200 {object} utils.Response
// @Router /api/v1/posts/{id}/comments [post]
func (ctrl *CommentController) CreateComment(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)
	postIDStr := c.Param("id")
	postID, err := strconv.ParseUint(postIDStr, 10, 32)
	if err != nil {
		utils.ErrorBadRequest(c, "无效的帖子ID")
		return
	}

	var req model.CreateCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorBadRequest(c, "参数错误: "+err.Error())
		return
	}

	comment, err := ctrl.commentService.CreateComment(userID, uint(postID), &req)
	if err != nil {
		utils.Error(c, 400, err.Error())
		return
	}

	utils.Success(c, comment)
}

// GetPostComments 获取帖子评论
// @Summary 获取帖子评论
// @Tags 评论
// @Param id path int true "帖子ID"
// @Param page query int false "页码"
// @Param page_size query int false "每页数量"
// @Success 200 {object} utils.Response
// @Router /api/v1/posts/{id}/comments [get]
func (ctrl *CommentController) GetPostComments(c *gin.Context) {
	postIDStr := c.Param("id")
	postID, err := strconv.ParseUint(postIDStr, 10, 32)
	if err != nil {
		utils.ErrorBadRequest(c, "无效的帖子ID")
		return
	}

	page, pageSize := utils.GetPageParams(c)

	comments, total, err := ctrl.commentService.GetPostComments(uint(postID), page, pageSize)
	if err != nil {
		utils.Error(c, 500, err.Error())
		return
	}

	utils.SuccessPage(c, comments, total, page, pageSize)
}

// DeleteComment 删除评论
// @Summary 删除评论
// @Tags 评论
// @Security BearerAuth
// @Param id path int true "评论ID"
// @Success 200 {object} utils.Response
// @Router /api/v1/comments/{id} [delete]
func (ctrl *CommentController) DeleteComment(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)
	role := middleware.GetCurrentRole(c)
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.ErrorBadRequest(c, "无效的评论ID")
		return
	}

	if err := ctrl.commentService.DeleteComment(userID, uint(id), role); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "删除成功", nil)
}

// ModDeleteComment 版主删除评论
// @Summary 版主删除评论
// @Tags 版主
// @Security BearerAuth
// @Param id path int true "评论ID"
// @Success 200 {object} utils.Response
// @Router /api/v1/mod/comments/{id} [delete]
func (ctrl *CommentController) ModDeleteComment(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)
	role := middleware.GetCurrentRole(c)
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.ErrorBadRequest(c, "无效的评论ID")
		return
	}

	if err := ctrl.commentService.DeleteComment(userID, uint(id), role); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "删除成功", nil)
}

// LikeComment 点赞评论
// @Summary 点赞评论
// @Tags 评论
// @Security BearerAuth
// @Param id path int true "评论ID"
// @Success 200 {object} utils.Response
// @Router /api/v1/comments/{id}/like [post]
func (ctrl *CommentController) LikeComment(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.ErrorBadRequest(c, "无效的评论ID")
		return
	}

	if err := ctrl.commentService.LikeComment(userID, uint(id)); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "点赞成功", nil)
}

// UnlikeComment 取消点赞评论
// @Summary 取消点赞评论
// @Tags 评论
// @Security BearerAuth
// @Param id path int true "评论ID"
// @Success 200 {object} utils.Response
// @Router /api/v1/comments/{id}/like [delete]
func (ctrl *CommentController) UnlikeComment(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.ErrorBadRequest(c, "无效的评论ID")
		return
	}

	if err := ctrl.commentService.UnlikeComment(userID, uint(id)); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "取消点赞成功", nil)
}
