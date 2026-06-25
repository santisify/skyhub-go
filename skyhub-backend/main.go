package main

import (
	"drone-forum/config"
	_ "drone-forum/docs"
	"drone-forum/model"
	"drone-forum/router"
	"drone-forum/utils"
	"fmt"
	"log"

	"go.uber.org/zap"
)

// @title 无人机爱好者交流论坛 API
// @version 1.0
// @description 无人机爱好者交流论坛后端API文档
// @termsOfService http://swagger.io/terms/

// @contact.name 论坛管理员
// @contact.url http://www.drone-forum.com
// @contact.email admin@drone-forum.com

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8080
// @BasePath /
// @schemes http

func main() {
	// 1. 初始化配置
	if err := config.Init("config.yaml"); err != nil {
		log.Fatalf("初始化配置失败: %v", err)
	}

	// 2. 初始化日志
	utils.InitLogger(&config.GlobalConfig.Log)

	// 3. 初始化数据库
	utils.InitMySQL(&config.GlobalConfig.MySQL)

	// 4. 初始化Redis
	utils.InitRedis(&config.GlobalConfig.Redis)

	// 5. 自动迁移数据库表
	utils.Log.Info("开始自动迁移数据库表...")
	err := utils.DB.AutoMigrate(
		&model.User{},
		&model.Category{},
		&model.Post{},
		&model.PostMedia{},
		&model.Comment{},
		&model.Like{},
		&model.Message{},
		&model.Notice{},
		&model.SensitiveWord{},
		&model.DroneModel{},
		&model.UserDrone{},
	)
	if err != nil {
		utils.Log.Fatal("数据库迁移失败: " + err.Error())
	}
	utils.Log.Info("数据库迁移完成")

	// 6. 初始化路由
	r := router.SetupRouter(config.GlobalConfig.Server.Mode)

	// 7. 启动服务器
	addr := fmt.Sprintf(":%d", config.GlobalConfig.Server.Port)
	utils.Log.Info("服务器启动", zap.String("addr", addr))

	if err := r.Run(addr); err != nil {
		utils.Log.Fatal("服务器启动失败: " + err.Error())
	}
}
