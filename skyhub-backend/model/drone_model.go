package model

import (
	"time"

	"gorm.io/gorm"
)

// DroneModel 机型资料库
type DroneModel struct {
	ID            uint           `gorm:"primaryKey" json:"id"`
	Name          string         `gorm:"size:100;not null;index" json:"name" binding:"required,min=1,max=100"`
	Brand         string         `gorm:"size:50;not null;index" json:"brand" binding:"required,min=1,max=50"`
	Category      string         `gorm:"size:50;not null;index" json:"category" binding:"required"` // 航拍机/穿越机/行业机/玩具机
	Grade         string         `gorm:"size:20;not null" json:"grade" binding:"required"`         // 入门/中端/专业/旗舰
	Price         float64        `gorm:"default:0" json:"price"`                                   // 官方参考价(元)
	Weight        float64        `gorm:"default:0" json:"weight"`                                  // 起飞重量(g)
	MaxSpeed      float64        `gorm:"default:0" json:"max_speed"`                               // 最大飞行速度(km/h)
	MaxFlightTime int            `gorm:"default:0" json:"max_flight_time"`                        // 最大续航(分钟)
	MaxRange      float64        `gorm:"default:0" json:"max_range"`                               // 最大遥控距离(km)
	MaxHeight     float64        `gorm:"default:0" json:"max_height"`                              // 最大飞行高度(m)
	Camera        string         `gorm:"size:200" json:"camera"`                                   // 相机参数
	Sensor        string         `gorm:"size:200" json:"sensor"`                                   // 传感器
	GPS           bool           `gorm:"default:false" json:"gps"`
	ObstacleAvoid bool           `gorm:"default:false" json:"obstacle_avoid"`                      // 避障
	Foldable      bool           `gorm:"default:false" json:"foldable"`                            // 可折叠
	Waterproof    bool           `gorm:"default:false" json:"waterproof"`                          // 防水
	Image         string         `gorm:"size:255" json:"image"`                                    // 产品图
	Description   string         `gorm:"type:text" json:"description"`                             // 详细描述
	Tags          string         `gorm:"size:500" json:"tags"`                                     // 标签，逗号分隔
	PostCount     int            `gorm:"default:0" json:"post_count"`                              // 关联帖子数
	UserCount     int            `gorm:"default:0" json:"user_count"`                              // 持有用户数
	Sort          int            `gorm:"default:0" json:"sort"`
	Status        int            `gorm:"default:1;not null" json:"status"`                         // 1:正常 0:下架
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`
}

func (DroneModel) TableName() string { return "drone_models" }

// UserDrone 用户持有机型关联
type UserDrone struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	UserID       uint           `gorm:"not null;index" json:"user_id"`
	DroneModelID uint           `gorm:"not null;index" json:"drone_model_id"`
	IsPrimary    bool           `gorm:"default:false" json:"is_primary"` // 是否主力机型
	BuyDate      *time.Time     `json:"buy_date"`                       // 购入日期
	FlightHours  float64        `gorm:"default:0" json:"flight_hours"`  // 该机型飞行时长
	Notes        string         `gorm:"size:500" json:"notes"`          // 备注
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`

	User       User       `gorm:"foreignKey:UserID" json:"user,omitempty"`
	DroneModel DroneModel `gorm:"foreignKey:DroneModelID" json:"drone_model,omitempty"`
}

func (UserDrone) TableName() string { return "user_drones" }

// CreateDroneModelRequest 创建机型请求
type CreateDroneModelRequest struct {
	Name          string  `json:"name" binding:"required,min=1,max=100"`
	Brand         string  `json:"brand" binding:"required,min=1,max=50"`
	Category      string  `json:"category" binding:"required"`
	Grade         string  `json:"grade" binding:"required"`
	Price         float64 `json:"price"`
	Weight        float64 `json:"weight"`
	MaxSpeed      float64 `json:"max_speed"`
	MaxFlightTime int     `json:"max_flight_time"`
	MaxRange      float64 `json:"max_range"`
	MaxHeight     float64 `json:"max_height"`
	Camera        string  `json:"camera"`
	Sensor        string  `json:"sensor"`
	GPS           bool    `json:"gps"`
	ObstacleAvoid bool    `json:"obstacle_avoid"`
	Foldable      bool    `json:"foldable"`
	Waterproof    bool    `json:"waterproof"`
	Image         string  `json:"image"`
	Description   string  `json:"description"`
	Tags          string  `json:"tags"`
}

// UpdateDroneModelRequest 更新机型请求
type UpdateDroneModelRequest struct {
	Name          string  `json:"name" binding:"omitempty,max=100"`
	Brand         string  `json:"brand" binding:"omitempty,max=50"`
	Category      string  `json:"category"`
	Grade         string  `json:"grade"`
	Price         float64 `json:"price"`
	Weight        float64 `json:"weight"`
	MaxSpeed      float64 `json:"max_speed"`
	MaxFlightTime int     `json:"max_flight_time"`
	MaxRange      float64 `json:"max_range"`
	MaxHeight     float64 `json:"max_height"`
	Camera        string  `json:"camera"`
	Sensor        string  `json:"sensor"`
	GPS           *bool   `json:"gps"`
	ObstacleAvoid *bool   `json:"obstacle_avoid"`
	Foldable      *bool   `json:"foldable"`
	Waterproof    *bool   `json:"waterproof"`
	Image         string  `json:"image"`
	Description   string  `json:"description"`
	Tags          string  `json:"tags"`
	Status        *int    `json:"status"`
}

// AddUserDroneRequest 添加持有机型
type AddUserDroneRequest struct {
	DroneModelID uint   `json:"drone_model_id" binding:"required"`
	IsPrimary    bool   `json:"is_primary"`
	BuyDate      string `json:"buy_date"`
	FlightHours  float64 `json:"flight_hours"`
	Notes        string `json:"notes" binding:"omitempty,max=500"`
}

// UpdateUserDroneRequest 更新持有机型
type UpdateUserDroneRequest struct {
	IsPrimary   *bool   `json:"is_primary"`
	BuyDate     string  `json:"buy_date"`
	FlightHours float64 `json:"flight_hours"`
	Notes       string  `json:"notes" binding:"omitempty,max=500"`
}

// DroneModelQuery 机型查询参数
type DroneModelQuery struct {
	Brand    string `form:"brand"`
	Category string `form:"category"`
	Grade    string `form:"grade"`
	Keyword  string `form:"keyword"`
	OrderBy  string `form:"order_by"` // price_asc/price_desc/new/popular
}
