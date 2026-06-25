package service

import (
	"context"
	"drone-forum/config"
	"drone-forum/model"
	"drone-forum/utils"
	"errors"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

// AuthService 认证服务
type AuthService struct{}

// NewAuthService 创建认证服务实例
func NewAuthService() *AuthService {
	return &AuthService{}
}

// Register 用户注册
func (s *AuthService) Register(req *model.RegisterRequest) (*model.User, error) {
	// 检查用户名是否已存在
	var count int64
	utils.DB.Model(&model.User{}).Where("username = ?", req.Username).Count(&count)
	if count > 0 {
		return nil, errors.New("用户名已存在")
	}

	// 密码加密
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	// 创建用户
	user := &model.User{
		Username: req.Username,
		Password: hashedPassword,
		Nickname: req.Nickname,
		Role:     1, // 普通用户
		Status:   1, // 正常
	}

	if err := utils.DB.Create(user).Error; err != nil {
		return nil, err
	}

	utils.Log.Info("用户注册成功", zap.String("username", user.Username))
	return user, nil
}

// Login 用户登录
func (s *AuthService) Login(req *model.LoginRequest) (*model.User, string, error) {
	var user model.User
	if err := utils.DB.Where("username = ?", req.Username).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, "", errors.New("用户名或密码错误")
		}
		return nil, "", err
	}

	// 检查用户状态
	if user.Status == 0 {
		return nil, "", errors.New("账号已被封禁")
	}

	// 验证密码
	if !utils.CheckPassword(req.Password, user.Password) {
		return nil, "", errors.New("用户名或密码错误")
	}

	// 生成Token
	token, err := utils.GenerateToken(user.ID, user.Role, config.GlobalConfig.JWT.Secret, config.GlobalConfig.JWT.Expire)
	if err != nil {
		return nil, "", err
	}

	utils.Log.Info("用户登录成功", zap.String("username", user.Username))
	return &user, token, nil
}

// Logout 退出登录
func (s *AuthService) Logout(token string) error {
	// 将Token加入黑名单，过期时间与Token一致
	return utils.RDB.Set(context.Background(), "token:blacklist:"+token, "1", time.Duration(config.GlobalConfig.JWT.Expire)*time.Second).Err()
}
