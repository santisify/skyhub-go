package router

import (
	"drone-forum/controller"
	"drone-forum/middleware"
	"drone-forum/service"
	"drone-forum/utils"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// SetupRouter 初始化路由
func SetupRouter(mode string) *gin.Engine {
	// 设置运行模式
	if mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}

	r := gin.New()

	// 全局中间件
	r.Use(middleware.Recovery())
	r.Use(middleware.CORS())
	r.Use(middleware.RequestLogger())
	r.Use(middleware.SensitiveFilter())

	// 静态文件
	r.Static("/static", "./static")

	// Swagger文档
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// 初始化控制器
	authCtrl := controller.NewAuthController()
	userCtrl := controller.NewUserController()
	postCtrl := controller.NewPostController()
	commentCtrl := controller.NewCommentController()
	categoryCtrl := controller.NewCategoryController()
	messageCtrl := controller.NewMessageController()
	noticeCtrl := controller.NewNoticeController()
	adminCtrl := controller.NewAdminController()
	droneModelCtrl := controller.NewDroneModelController()

	// 初始化服务
	adminService := service.NewAdminService()
	// 启动时加载敏感词
	adminService.LoadSensitiveWords()

	// API v1 路由组
	v1 := r.Group("/api/v1")
	{
		// ===== 公开路由（无需登录）=====
		v1.POST("/register", authCtrl.Register)
		v1.POST("/login", authCtrl.Login)

		// 帖子列表（公开）
		v1.GET("/posts", postCtrl.GetPosts)
		v1.GET("/posts/hot", postCtrl.GetHotPosts)
		v1.GET("/posts/essence", postCtrl.GetEssencePosts)
		v1.GET("/posts/:id", postCtrl.GetPost)
		v1.GET("/posts/:id/comments", commentCtrl.GetPostComments)

		// 板块（公开）
		v1.GET("/categories", categoryCtrl.GetCategories)
		v1.GET("/categories/:id", categoryCtrl.GetCategory)

		// 公告（公开）
		v1.GET("/notices", noticeCtrl.GetNotices)
		v1.GET("/notices/:id", noticeCtrl.GetNotice)

		// 搜索（公开）
		v1.GET("/search", postCtrl.SearchPosts)
		v1.GET("/tags/trending", postCtrl.GetTrendingTags)

		// 用户公开资料（公开）
		v1.GET("/user/public", userCtrl.GetPublicProfile)
		v1.GET("/user/activity", middleware.JWTAuth(), userCtrl.GetUserActivity)

		// 机型资料库（公开）
		v1.GET("/drone-models", droneModelCtrl.GetDroneModels)
		v1.GET("/drone-models/hot", droneModelCtrl.GetHotModels)
		v1.GET("/drone-models/search", droneModelCtrl.SearchModels)
		v1.GET("/drone-models/brands", droneModelCtrl.GetBrands)
		v1.GET("/drone-models/:id", droneModelCtrl.GetDroneModel)
		v1.GET("/drone-models/:id/users", droneModelCtrl.GetModelUsers)

		// ===== 需要登录的路由 =====
		auth := v1.Group("")
		auth.Use(middleware.JWTAuth())
		{
			// 退出登录
			auth.POST("/logout", authCtrl.Logout)

			// 用户资料
			auth.GET("/user/profile", userCtrl.GetProfile)
			auth.PUT("/user/profile", userCtrl.UpdateProfile)
			auth.POST("/user/avatar", userCtrl.UploadAvatar)
			auth.PUT("/user/password", userCtrl.ChangePassword)

			// 个人中心
			auth.GET("/user/posts", userCtrl.GetUserPosts)
			auth.GET("/user/favorites", userCtrl.GetUserFavorites)
			auth.GET("/user/likes", userCtrl.GetUserLikes)

		// 帖子操作
		auth.POST("/posts", middleware.PostLimiter(), postCtrl.CreatePost)
		auth.PUT("/posts/:id", postCtrl.UpdatePost)
		auth.DELETE("/posts/:id", postCtrl.DeletePost)
		auth.POST("/posts/:id/like", postCtrl.LikePost)
		auth.DELETE("/posts/:id/like", postCtrl.UnlikePost)
		auth.POST("/posts/:id/favorite", postCtrl.FavoritePost)
		auth.DELETE("/posts/:id/favorite", postCtrl.UnfavoritePost)

		// 评论操作
		auth.POST("/posts/:id/comments", middleware.CommentLimiter(), commentCtrl.CreateComment)
		auth.DELETE("/comments/:id", commentCtrl.DeleteComment)
		auth.POST("/comments/:id/like", commentCtrl.LikeComment)
		auth.DELETE("/comments/:id/like", commentCtrl.UnlikeComment)

			// 消息私信
			auth.GET("/messages", messageCtrl.GetMessages)
			auth.POST("/messages", middleware.MessageLimiter(), messageCtrl.SendMessage)
			auth.GET("/messages/conversation", messageCtrl.GetConversation)
			auth.PUT("/messages/:id/read", messageCtrl.ReadMessage)
			auth.PUT("/messages/read-all", messageCtrl.ReadAllMessages)
			auth.GET("/messages/unread", messageCtrl.GetUnreadCount)

			// 我的机型
			auth.GET("/user/drones", droneModelCtrl.GetUserDrones)
			auth.POST("/user/drones", droneModelCtrl.AddUserDrone)
			auth.PUT("/user/drones/:user_drone_id", droneModelCtrl.UpdateUserDrone)
			auth.DELETE("/user/drones/:user_drone_id", droneModelCtrl.RemoveUserDrone)
		}

		// ===== 版主路由 =====
		mod := v1.Group("/mod")
		mod.Use(middleware.JWTAuth(), middleware.RequireModOrAdmin())
		{
			// 版主管理帖子
			mod.PUT("/posts/:id/top", postCtrl.TopPost)
			mod.PUT("/posts/:id/essence", postCtrl.EssencePost)
			mod.DELETE("/posts/:id", postCtrl.ModDeletePost)
			mod.DELETE("/comments/:id", commentCtrl.ModDeleteComment)
			mod.PUT("/users/:id/ban", adminCtrl.ModBanUser)
		}

		// ===== 管理员路由 =====
		admin := v1.Group("/admin")
		admin.Use(middleware.JWTAuth(), middleware.RequireAdmin())
		{
			// 用户管理
			admin.GET("/users", adminCtrl.GetUsers)
			admin.PUT("/users/:id/role", adminCtrl.UpdateUserRole)
			admin.PUT("/users/:id/ban", adminCtrl.BanUser)

			// 板块管理
			admin.POST("/categories", categoryCtrl.CreateCategory)
			admin.PUT("/categories/:id", categoryCtrl.UpdateCategory)
			admin.DELETE("/categories/:id", categoryCtrl.DeleteCategory)

			// 公告管理
			admin.POST("/notices", noticeCtrl.CreateNotice)
			admin.PUT("/notices/:id", noticeCtrl.UpdateNotice)
			admin.DELETE("/notices/:id", noticeCtrl.DeleteNotice)

			// 敏感词管理
			admin.GET("/sensitive-words", adminCtrl.GetSensitiveWords)
			admin.POST("/sensitive-words", adminCtrl.CreateSensitiveWord)
			admin.DELETE("/sensitive-words/:id", adminCtrl.DeleteSensitiveWord)

			// 全站统计
			admin.GET("/stats", adminCtrl.GetStats)

			// 机型管理（管理员）
			admin.POST("/drone-models", droneModelCtrl.CreateDroneModel)
			admin.PUT("/drone-models/:id", droneModelCtrl.UpdateDroneModel)
			admin.DELETE("/drone-models/:id", droneModelCtrl.DeleteDroneModel)
		}
	}

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		utils.Success(c, gin.H{"status": "ok"})
	})

	return r
}
