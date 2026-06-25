package utils

import (
	"context"
	"drone-forum/config"
	"fmt"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var (
	DB  *gorm.DB    // 全局数据库实例
	RDB *redis.Client // 全局Redis实例
)

// InitMySQL 初始化MySQL数据库连接
func InitMySQL(cfg *config.MySQLConfig) {
	dsn := cfg.GetDSN()
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		panic("连接MySQL失败: " + err.Error())
	}

	sqlDB, err := db.DB()
	if err != nil {
		panic("获取数据库实例失败: " + err.Error())
	}

	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)

	DB = db
	Log.Info("MySQL连接成功", zap.String("database", cfg.Database))
}

// InitRedis 初始化Redis连接
func InitRedis(cfg *config.RedisConfig) {
	RDB = redis.NewClient(&redis.Options{
		Addr:     cfg.GetAddr(),
		Password: cfg.Password,
		DB:       cfg.DB,
		PoolSize: cfg.PoolSize,
	})

	ctx := context.Background()
	if RDB.Ping(ctx).Err() != nil {
		panic(fmt.Sprintf("连接Redis失败: %v", RDB.Ping(ctx).Err()))
	}

	Log.Info("Redis连接成功", zap.String("addr", cfg.GetAddr()))
}
