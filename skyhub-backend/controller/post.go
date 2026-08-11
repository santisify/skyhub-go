package controller

import (
	"drone-forum/middleware"
	"drone-forum/model"
	"drone-forum/service"
	"drone-forum/utils"
	"strconv"

	"github.com/gin-gonic/gin"
)

// PostController 帖子控制器
type PostController struct {
	postService *service.PostService
}

// NewPostController 创建帖子控制器实例
func NewPostController() *PostController {
	return &PostController{
		postService: service.NewPostService(),
	}
}

// CreatePost 创建帖子
// @Summary 创建帖子
// @Tags 帖子
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param data body model.CreatePostRequest true "帖子信息"
// @Success 200 {object} utils.Response
// @Router /api/v1/posts [post]
func (ctrl *PostController) CreatePost(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)
	var req model.CreatePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorBadRequest(c, "参数错误: "+err.Error())
		return
	}

	post, err := ctrl.postService.CreatePost(userID, &req)
	if err != nil {
		utils.Error(c, 400, err.Error())
		return
	}

	utils.Success(c, post)
}

// GetPost 获取帖子详情
// @Summary 获取帖子详情
// @Tags 帖子
// @Param id path int true "帖子ID"
// @Success 200 {object} utils.Response
// @Router /api/v1/posts/{id} [get]
func (ctrl *PostController) GetPost(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.ErrorBadRequest(c, "无效的帖子ID")
		return
	}

	post, err := ctrl.postService.GetPost(uint(id))
	if err != nil {
		utils.Error(c, 400, err.Error())
		return
	}

	utils.Success(c, post)
}

// UpdatePost 更新帖子
// @Summary 更新帖子
// @Tags 帖子
// @Security BearerAuth
// @Param id path int true "帖子ID"
// @Param data body model.UpdatePostRequest true "帖子信息"
// @Success 200 {object} utils.Response
// @Router /api/v1/posts/{id} [put]
func (ctrl *PostController) UpdatePost(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.ErrorBadRequest(c, "无效的帖子ID")
		return
	}

	var req model.UpdatePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorBadRequest(c, "参数错误: "+err.Error())
		return
	}

	post, err := ctrl.postService.UpdatePost(userID, uint(id), &req)
	if err != nil {
		utils.Error(c, 400, err.Error())
		return
	}

	utils.Success(c, post)
}

// DeletePost 删除帖子
// @Summary 删除帖子
// @Tags 帖子
// @Security BearerAuth
// @Param id path int true "帖子ID"
// @Success 200 {object} utils.Response
// @Router /api/v1/posts/{id} [delete]
func (ctrl *PostController) DeletePost(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)
	role := middleware.GetCurrentRole(c)
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.ErrorBadRequest(c, "无效的帖子ID")
		return
	}

	if err := ctrl.postService.DeletePost(userID, uint(id), role); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "删除成功", nil)
}

// GetPosts 获取帖子列表
// @Summary 获取帖子列表
// @Tags 帖子
// @Param category_id query int false "板块ID"
// @Param order_by query string false "排序方式(hot/essence/top)"
// @Param drone_model query string false "机型筛选"
// @Param page query int false "页码"
// @Param page_size query int false "每页数量"
// @Success 200 {object} utils.Response
// @Router /api/v1/posts [get]
func (ctrl *PostController) GetPosts(c *gin.Context) {
	page, pageSize := utils.GetPageParams(c)

	var categoryID uint
	if idStr := c.Query("category_id"); idStr != "" {
		id, _ := strconv.ParseUint(idStr, 10, 32)
		categoryID = uint(id)
	}

	orderBy := c.DefaultQuery("order_by", "new")
	droneModel := c.Query("drone_model")

	posts, total, err := ctrl.postService.GetPosts(categoryID, orderBy, droneModel, page, pageSize)
	if err != nil {
		utils.Error(c, 500, err.Error())
		return
	}

	utils.SuccessPage(c, posts, total, page, pageSize)
}

// SearchPosts 搜索帖子
// @Summary 搜索帖子
// @Tags 帖子
// @Param keyword query string true "搜索关键词"
// @Param page query int false "页码"
// @Param page_size query int false "每页数量"
// @Success 200 {object} utils.Response
// @Router /api/v1/search [get]
func (ctrl *PostController) SearchPosts(c *gin.Context) {
	keyword := c.Query("keyword")
	if keyword == "" {
		utils.ErrorBadRequest(c, "请输入搜索关键词")
		return
	}

	page, pageSize := utils.GetPageParams(c)

	posts, total, err := ctrl.postService.SearchPosts(keyword, page, pageSize)
	if err != nil {
		utils.Error(c, 500, err.Error())
		return
	}

	utils.SuccessPage(c, posts, total, page, pageSize)
}

// LikePost 点赞帖子
// @Summary 点赞帖子
// @Tags 帖子
// @Security BearerAuth
// @Param id path int true "帖子ID"
// @Success 200 {object} utils.Response
// @Router /api/v1/posts/{id}/like [post]
func (ctrl *PostController) LikePost(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.ErrorBadRequest(c, "无效的帖子ID")
		return
	}

	if err := ctrl.postService.LikePost(userID, uint(id)); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "点赞成功", nil)
}

// UnlikePost 取消点赞
// @Summary 取消点赞
// @Tags 帖子
// @Security BearerAuth
// @Param id path int true "帖子ID"
// @Success 200 {object} utils.Response
// @Router /api/v1/posts/{id}/like [delete]
func (ctrl *PostController) UnlikePost(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.ErrorBadRequest(c, "无效的帖子ID")
		return
	}

	if err := ctrl.postService.UnlikePost(userID, uint(id)); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "取消点赞成功", nil)
}

// FavoritePost 收藏帖子
// @Summary 收藏帖子
// @Tags 帖子
// @Security BearerAuth
// @Param id path int true "帖子ID"
// @Success 200 {object} utils.Response
// @Router /api/v1/posts/{id}/favorite [post]
func (ctrl *PostController) FavoritePost(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.ErrorBadRequest(c, "无效的帖子ID")
		return
	}

	if err := ctrl.postService.FavoritePost(userID, uint(id)); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "收藏成功", nil)
}

// UnfavoritePost 取消收藏
// @Summary 取消收藏
// @Tags 帖子
// @Security BearerAuth
// @Param id path int true "帖子ID"
// @Success 200 {object} utils.Response
// @Router /api/v1/posts/{id}/favorite [delete]
func (ctrl *PostController) UnfavoritePost(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.ErrorBadRequest(c, "无效的帖子ID")
		return
	}

	if err := ctrl.postService.UnfavoritePost(userID, uint(id)); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "取消收藏成功", nil)
}

// TopPost 置顶帖子
// @Summary 置顶帖子
// @Tags 版主
// @Security BearerAuth
// @Param id path int true "帖子ID"
// @Param data body object true "置顶信息"
// @Success 200 {object} utils.Response
// @Router /api/v1/mod/posts/{id}/top [put]
func (ctrl *PostController) TopPost(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.ErrorBadRequest(c, "无效的帖子ID")
		return
	}

	var req struct {
		IsTop bool `json:"is_top" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorBadRequest(c, "参数错误")
		return
	}

	if err := ctrl.postService.TopPost(uint(id), req.IsTop); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "操作成功", nil)
}

// EssencePost 加精帖子
// @Summary 加精帖子
// @Tags 版主
// @Security BearerAuth
// @Param id path int true "帖子ID"
// @Param data body object true "加精信息"
// @Success 200 {object} utils.Response
// @Router /api/v1/mod/posts/{id}/essence [put]
func (ctrl *PostController) EssencePost(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.ErrorBadRequest(c, "无效的帖子ID")
		return
	}

	var req struct {
		IsEssence bool `json:"is_essence" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorBadRequest(c, "参数错误")
		return
	}

	if err := ctrl.postService.EssencePost(uint(id), req.IsEssence); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "操作成功", nil)
}

// GetHotPosts 获取热门帖子
// @Summary 获取热门帖子
// @Tags 帖子
// @Param limit query int false "数量"
// @Success 200 {object} utils.Response
// @Router /api/v1/posts/hot [get]
func (ctrl *PostController) GetHotPosts(c *gin.Context) {
	limitStr := c.DefaultQuery("limit", "20")
	limit, _ := strconv.Atoi(limitStr)
	if limit <= 0 || limit > 50 {
		limit = 20
	}

	posts, err := ctrl.postService.GetHotPosts(limit)
	if err != nil {
		utils.Error(c, 500, err.Error())
		return
	}

	utils.Success(c, posts)
}

// GetEssencePosts 获取精华帖子
// @Summary 获取精华帖子
// @Tags 帖子
// @Param page query int false "页码"
// @Param page_size query int false "每页数量"
// @Success 200 {object} utils.Response
// @Router /api/v1/posts/essence [get]
func (ctrl *PostController) GetEssencePosts(c *gin.Context) {
	page, pageSize := utils.GetPageParams(c)

	posts, total, err := ctrl.postService.GetEssencePosts(page, pageSize)
	if err != nil {
		utils.Error(c, 500, err.Error())
		return
	}

	utils.SuccessPage(c, posts, total, page, pageSize)
}

// ModDeletePost 版主删除帖子
// @Summary 版主删除帖子
// @Tags 版主
// @Security BearerAuth
// @Param id path int true "帖子ID"
// @Success 200 {object} utils.Response
// @Router /api/v1/mod/posts/{id} [delete]
func (ctrl *PostController) ModDeletePost(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)
	role := middleware.GetCurrentRole(c)
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.ErrorBadRequest(c, "无效的帖子ID")
		return
	}

	if err := ctrl.postService.DeletePost(userID, uint(id), role); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "删除成功", nil)
}

// GetTrendingTags 获取热门标签
// @Summary 获取热门标签
// @Tags 帖子
// @Param limit query int false "数量"
// @Success 200 {object} utils.Response
// @Router /api/v1/tags/trending [get]
func (ctrl *PostController) GetTrendingTags(c *gin.Context) {
	limitStr := c.DefaultQuery("limit", "20")
	limit, _ := strconv.Atoi(limitStr)
	if limit <= 0 || limit > 50 {
		limit = 20
	}

	tags, err := ctrl.postService.GetTrendingTags(limit)
	if err != nil {
		utils.Error(c, 500, err.Error())
		return
	}

	utils.Success(c, tags)
}
