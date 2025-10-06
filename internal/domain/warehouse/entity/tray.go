package entity

import (
	"time"
)

// Tray 托盘实体
type Tray struct {
	ID              uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	TrayCode        string    `gorm:"uniqueIndex;size:50;not null" json:"tray_code"`
	TrayName        string    `gorm:"size:100" json:"tray_name"`
	TrayType        string    `gorm:"size:50;index" json:"tray_type"`       // 托盘类型
	Status          string    `gorm:"size:20;default:idle;index" json:"status"` // idle, moving, working, maintenance
	CurrentGridCode string    `gorm:"size:50;index" json:"current_grid_code"` // 当前所在库位
	TargetLocation  string    `gorm:"size:100" json:"target_location"`      // 目标位置
	Zone            string    `gorm:"size:50;index" json:"zone"`            // 所属区域
	Capacity        int       `gorm:"default:100" json:"capacity"`          // 容量
	CurrentLoad     int       `gorm:"default:0" json:"current_load"`        // 当前负载
	MaxWeight       int       `gorm:"default:500" json:"max_weight"`        // 最大重量(kg)
	CurrentWeight   int       `gorm:"default:0" json:"current_weight"`      // 当前重量(kg)
	Width           int       `gorm:"default:0" json:"width"`               // 宽度(mm)
	Height          int       `gorm:"default:0" json:"height"`              // 高度(mm)
	Depth           int       `gorm:"default:0" json:"depth"`               // 深度(mm)
	Priority        int       `gorm:"default:0;index" json:"priority"`      // 优先级
	LastMoveAt      *time.Time `json:"last_move_at"`                        // 最后移动时间
	Metadata        string    `gorm:"type:text" json:"metadata"`            // JSON 格式的额外元数据
	CreatedAt       time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt       time.Time `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt       *time.Time `gorm:"index" json:"deleted_at,omitempty"`
}

// TableName 指定表名
func (Tray) TableName() string {
	return "warehouse_trays"
}

// IsIdle 判断托盘是否空闲
func (t *Tray) IsIdle() bool {
	return t.Status == "idle"
}

// IsMoving 判断托盘是否正在移动
func (t *Tray) IsMoving() bool {
	return t.Status == "moving"
}

// CanMove 判断托盘是否可以移动
func (t *Tray) CanMove() bool {
	return t.Status == "idle" || t.Status == "working"
}

// LoadUtilization 计算负载利用率
func (t *Tray) LoadUtilization() float64 {
	if t.Capacity == 0 {
		return 0
	}
	return float64(t.CurrentLoad) / float64(t.Capacity) * 100
}

// WeightUtilization 计算重量利用率
func (t *Tray) WeightUtilization() float64 {
	if t.MaxWeight == 0 {
		return 0
	}
	return float64(t.CurrentWeight) / float64(t.MaxWeight) * 100
}
