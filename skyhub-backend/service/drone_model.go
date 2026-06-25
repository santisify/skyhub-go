package service

import (
	"context"
	"drone-forum/model"
	"drone-forum/utils"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

const (
	droneModelCacheKey    = "drone:model:%d"
	droneModelListCache   = "drone:models:list:%s"
	droneModelHotCache    = "drone:models:hot"
	droneModelCacheExpire = 30 * time.Minute
	droneModelListExpire = 10 * time.Minute
)

type DroneModelService struct{}

func NewDroneModelService() *DroneModelService {
	return &DroneModelService{}
}

// ========== 机型资料库 CRUD ==========

// GetDroneModel 获取单个机型（优先Redis）
func (s *DroneModelService) GetDroneModel(id uint) (*model.DroneModel, error) {
	ctx := context.Background()
	cacheKey := fmt.Sprintf(droneModelCacheKey, id)

	// 尝试从Redis读取
	if utils.RDB != nil {
		data, err := utils.RDB.Get(ctx, cacheKey).Result()
		if err == nil {
			var dm model.DroneModel
			if json.Unmarshal([]byte(data), &dm) == nil {
				return &dm, nil
			}
		}
	}

	var dm model.DroneModel
	if err := utils.DB.First(&dm, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("机型不存在")
		}
		return nil, err
	}

	// 写入Redis缓存
	if utils.RDB != nil {
		if data, err := json.Marshal(dm); err == nil {
			utils.RDB.Set(ctx, cacheKey, data, droneModelCacheExpire)
		}
	}

	return &dm, nil
}

// GetDroneModels 获取机型列表（分页+筛选）
func (s *DroneModelService) GetDroneModels(query *model.DroneModelQuery, page, pageSize int) ([]model.DroneModel, int64, error) {
	ctx := context.Background()

	// 构建缓存key
	cacheKey := fmt.Sprintf(droneModelListCache, fmt.Sprintf("%s:%s:%s:%s:%d:%d", query.Brand, query.Category, query.Grade, query.Keyword, page, pageSize))

	// 尝试从Redis读取列表缓存
	if utils.RDB != nil {
		data, err := utils.RDB.Get(ctx, cacheKey).Result()
		if err == nil {
			var cached struct {
				List  []model.DroneModel `json:"list"`
				Total int64              `json:"total"`
			}
			if json.Unmarshal([]byte(data), &cached) == nil {
				return cached.List, cached.Total, nil
			}
		}
	}

	var models []model.DroneModel
	var total int64

	queryBuilder := utils.DB.Model(&model.DroneModel{}).Where("status = 1")

	// 筛选条件
	if query.Brand != "" {
		queryBuilder = queryBuilder.Where("brand = ?", query.Brand)
	}
	if query.Category != "" {
		queryBuilder = queryBuilder.Where("category = ?", query.Category)
	}
	if query.Grade != "" {
		queryBuilder = queryBuilder.Where("grade = ?", query.Grade)
	}
	if query.Keyword != "" {
		keyword := "%" + query.Keyword + "%"
		queryBuilder = queryBuilder.Where("(name LIKE ? OR brand LIKE ? OR tags LIKE ? OR description LIKE ?)", keyword, keyword, keyword, keyword)
	}

	queryBuilder.Count(&total)

	// 排序
	switch query.OrderBy {
	case "price_asc":
		queryBuilder = queryBuilder.Order("price ASC")
	case "price_desc":
		queryBuilder = queryBuilder.Order("price DESC")
	case "popular":
		queryBuilder = queryBuilder.Order("post_count DESC, user_count DESC")
	case "new":
		queryBuilder = queryBuilder.Order("created_at DESC")
	default:
		queryBuilder = queryBuilder.Order("sort DESC, id DESC")
	}

	err := queryBuilder.Offset(utils.GetOffset(page, pageSize)).Limit(pageSize).Find(&models).Error

	// 写入Redis缓存
	if err == nil && utils.RDB != nil {
		cached := struct {
			List  []model.DroneModel `json:"list"`
			Total int64              `json:"total"`
		}{List: models, Total: total}
		if data, marshalErr := json.Marshal(cached); marshalErr == nil {
			utils.RDB.Set(ctx, cacheKey, data, droneModelListExpire)
		}
	}

	return models, total, err
}

// SearchDroneModels 搜索机型
func (s *DroneModelService) SearchDroneModels(keyword string, page, pageSize int) ([]model.DroneModel, int64, error) {
	var models []model.DroneModel
	var total int64

	k := "%" + keyword + "%"
	queryBuilder := utils.DB.Model(&model.DroneModel{}).
		Where("status = 1 AND (name LIKE ? OR brand LIKE ? OR tags LIKE ? OR description LIKE ? OR camera LIKE ?)", k, k, k, k, k)

	queryBuilder.Count(&total)

	err := queryBuilder.Order("post_count DESC, user_count DESC").
		Offset(utils.GetOffset(page, pageSize)).Limit(pageSize).
		Find(&models).Error

	return models, total, err
}

// GetHotDroneModels 获取热门机型（Redis缓存）
func (s *DroneModelService) GetHotDroneModels(limit int) ([]model.DroneModel, error) {
	ctx := context.Background()

	// 尝试从Redis读取
	if utils.RDB != nil {
		data, err := utils.RDB.Get(ctx, droneModelHotCache).Result()
		if err == nil {
			var models []model.DroneModel
			if json.Unmarshal([]byte(data), &models) == nil {
				if len(models) <= limit {
					return models, nil
				}
				return models[:limit], nil
			}
		}
	}

	var models []model.DroneModel
	err := utils.DB.Where("status = 1").
		Order("post_count DESC, user_count DESC").
		Limit(limit).
		Find(&models).Error

	// 写入Redis缓存
	if err == nil && utils.RDB != nil {
		if data, marshalErr := json.Marshal(models); marshalErr == nil {
			utils.RDB.Set(ctx, droneModelHotCache, data, droneModelCacheExpire)
		}
	}

	return models, err
}

// GetBrands 获取所有品牌
func (s *DroneModelService) GetBrands() ([]string, error) {
	var brands []string
	err := utils.DB.Model(&model.DroneModel{}).
		Where("status = 1").
		Distinct("brand").
		Pluck("brand", &brands).Error
	return brands, err
}

// CreateDroneModel 创建机型（管理员）
func (s *DroneModelService) CreateDroneModel(req *model.CreateDroneModelRequest) (*model.DroneModel, error) {
	dm := &model.DroneModel{
		Name:          req.Name,
		Brand:         req.Brand,
		Category:      req.Category,
		Grade:         req.Grade,
		Price:         req.Price,
		Weight:        req.Weight,
		MaxSpeed:      req.MaxSpeed,
		MaxFlightTime: req.MaxFlightTime,
		MaxRange:      req.MaxRange,
		MaxHeight:     req.MaxHeight,
		Camera:        req.Camera,
		Sensor:        req.Sensor,
		GPS:           req.GPS,
		ObstacleAvoid: req.ObstacleAvoid,
		Foldable:      req.Foldable,
		Waterproof:    req.Waterproof,
		Image:         req.Image,
		Description:   req.Description,
		Tags:          req.Tags,
		Status:        1,
	}

	if err := utils.DB.Create(dm).Error; err != nil {
		return nil, err
	}

	// 清除列表缓存
	s.clearListCache()

	utils.Log.Info("机型创建成功", zap.String("name", dm.Name), zap.String("brand", dm.Brand))
	return dm, nil
}

// UpdateDroneModel 更新机型（管理员）
func (s *DroneModelService) UpdateDroneModel(id uint, req *model.UpdateDroneModelRequest) (*model.DroneModel, error) {
	var dm model.DroneModel
	if err := utils.DB.First(&dm, id).Error; err != nil {
		return nil, errors.New("机型不存在")
	}

	updates := map[string]interface{}{}
	if req.Name != "" {
		updates["name"] = req.Name
	}
	if req.Brand != "" {
		updates["brand"] = req.Brand
	}
	if req.Category != "" {
		updates["category"] = req.Category
	}
	if req.Grade != "" {
		updates["grade"] = req.Grade
	}
	if req.Price > 0 {
		updates["price"] = req.Price
	}
	if req.Weight > 0 {
		updates["weight"] = req.Weight
	}
	if req.MaxSpeed > 0 {
		updates["max_speed"] = req.MaxSpeed
	}
	if req.MaxFlightTime > 0 {
		updates["max_flight_time"] = req.MaxFlightTime
	}
	if req.MaxRange > 0 {
		updates["max_range"] = req.MaxRange
	}
	if req.MaxHeight > 0 {
		updates["max_height"] = req.MaxHeight
	}
	if req.Camera != "" {
		updates["camera"] = req.Camera
	}
	if req.Sensor != "" {
		updates["sensor"] = req.Sensor
	}
	if req.GPS != nil {
		updates["gps"] = *req.GPS
	}
	if req.ObstacleAvoid != nil {
		updates["obstacle_avoid"] = *req.ObstacleAvoid
	}
	if req.Foldable != nil {
		updates["foldable"] = *req.Foldable
	}
	if req.Waterproof != nil {
		updates["waterproof"] = *req.Waterproof
	}
	if req.Image != "" {
		updates["image"] = req.Image
	}
	if req.Description != "" {
		updates["description"] = req.Description
	}
	if req.Tags != "" {
		updates["tags"] = req.Tags
	}
	if req.Status != nil {
		updates["status"] = *req.Status
	}

	if err := utils.DB.Model(&dm).Updates(updates).Error; err != nil {
		return nil, err
	}

	// 清除缓存
	s.clearModelCache(id)
	s.clearListCache()

	return &dm, nil
}

// DeleteDroneModel 删除机型（管理员软删除）
func (s *DroneModelService) DeleteDroneModel(id uint) error {
	result := utils.DB.Delete(&model.DroneModel{}, id)
	if result.RowsAffected == 0 {
		return errors.New("机型不存在")
	}

	s.clearModelCache(id)
	s.clearListCache()
	return nil
}

// ========== 用户持有机型 ==========

// GetUserDrones 获取用户持有机型列表
func (s *DroneModelService) GetUserDrones(userID uint) ([]model.UserDrone, error) {
	var drones []model.UserDrone
	err := utils.DB.Preload("DroneModel").
		Where("user_id = ?", userID).
		Order("is_primary DESC, created_at DESC").
		Find(&drones).Error
	return drones, err
}

// AddUserDrone 添加持有机型
func (s *DroneModelService) AddUserDrone(userID uint, req *model.AddUserDroneRequest) (*model.UserDrone, error) {
	// 检查机型是否存在
	var dm model.DroneModel
	if err := utils.DB.First(&dm, req.DroneModelID).Error; err != nil {
		return nil, errors.New("机型不存在")
	}

	// 检查是否已持有该机型
	var count int64
	utils.DB.Model(&model.UserDrone{}).Where("user_id = ? AND drone_model_id = ?", userID, req.DroneModelID).Count(&count)
	if count > 0 {
		return nil, errors.New("已持有该机型")
	}

	// 如果设为主力机型，取消其他主力
	if req.IsPrimary {
		utils.DB.Model(&model.UserDrone{}).Where("user_id = ?", userID).Update("is_primary", false)
	}

	ud := &model.UserDrone{
		UserID:       userID,
		DroneModelID: req.DroneModelID,
		IsPrimary:    req.IsPrimary,
		FlightHours:  req.FlightHours,
		Notes:        req.Notes,
	}

	// 解析购入日期
	if req.BuyDate != "" {
		if t, err := time.Parse("2006-01-02", req.BuyDate); err == nil {
			ud.BuyDate = &t
		}
	}

	if err := utils.DB.Create(ud).Error; err != nil {
		return nil, err
	}

	// 更新机型持有用户数
	utils.DB.Model(&model.DroneModel{}).Where("id = ?", req.DroneModelID).UpdateColumn("user_count", gorm.Expr("user_count + 1"))

	// 重新加载关联
	utils.DB.Preload("DroneModel").First(ud, ud.ID)

	utils.Log.Info("用户添加持有机型", zap.Uint("user_id", userID), zap.Uint("model_id", req.DroneModelID))
	return ud, nil
}

// UpdateUserDrone 更新持有机型
func (s *DroneModelService) UpdateUserDrone(userID, userDroneID uint, req *model.UpdateUserDroneRequest) (*model.UserDrone, error) {
	var ud model.UserDrone
	if err := utils.DB.Where("id = ? AND user_id = ?", userDroneID, userID).First(&ud).Error; err != nil {
		return nil, errors.New("记录不存在")
	}

	updates := map[string]interface{}{}
	if req.IsPrimary != nil {
		if *req.IsPrimary {
			utils.DB.Model(&model.UserDrone{}).Where("user_id = ?", userID).Update("is_primary", false)
		}
		updates["is_primary"] = *req.IsPrimary
	}
	if req.BuyDate != "" {
		if t, err := time.Parse("2006-01-02", req.BuyDate); err == nil {
			updates["buy_date"] = t
		}
	}
	if req.FlightHours > 0 {
		updates["flight_hours"] = req.FlightHours
	}
	if req.Notes != "" {
		updates["notes"] = req.Notes
	}

	if err := utils.DB.Model(&ud).Updates(updates).Error; err != nil {
		return nil, err
	}

	utils.DB.Preload("DroneModel").First(&ud, ud.ID)
	return &ud, nil
}

// RemoveUserDrone 移除持有机型
func (s *DroneModelService) RemoveUserDrone(userID, userDroneID uint) error {
	var ud model.UserDrone
	if err := utils.DB.Where("id = ? AND user_id = ?", userDroneID, userID).First(&ud).Error; err != nil {
		return errors.New("记录不存在")
	}

	if err := utils.DB.Delete(&ud).Error; err != nil {
		return err
	}

	// 更新机型持有用户数
	utils.DB.Model(&model.DroneModel{}).Where("id = ?", ud.DroneModelID).UpdateColumn("user_count", gorm.Expr("user_count - 1"))

	return nil
}

// GetModelUsers 获取某机型的持有用户
func (s *DroneModelService) GetModelUsers(modelID uint, page, pageSize int) ([]model.UserDrone, int64, error) {
	var drones []model.UserDrone
	var total int64

	query := utils.DB.Model(&model.UserDrone{}).Where("drone_model_id = ?", modelID)
	query.Count(&total)

	err := query.Preload("User").
		Order("is_primary DESC, created_at DESC").
		Offset(utils.GetOffset(page, pageSize)).Limit(pageSize).
		Find(&drones).Error

	return drones, total, err
}

// ========== 缓存清理 ==========

func (s *DroneModelService) clearModelCache(id uint) {
	if utils.RDB == nil {
		return
	}
	ctx := context.Background()
	utils.RDB.Del(ctx, fmt.Sprintf(droneModelCacheKey, id))
	utils.RDB.Del(ctx, droneModelHotCache)
}

func (s *DroneModelService) clearListCache() {
	if utils.RDB == nil {
		return
	}
	ctx := context.Background()
	// 使用通配符删除列表缓存
	iter := utils.RDB.Scan(ctx, 0, "drone:models:list:*", 100).Iterator()
	for iter.Next(ctx) {
		utils.RDB.Del(ctx, iter.Val())
	}
	utils.RDB.Del(ctx, droneModelHotCache)
}
