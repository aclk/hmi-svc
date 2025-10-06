package entity

import (
	"time"
)

// Grid 库位实体
type Grid struct {
	ID              uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	GridCode        string    `gorm:"uniqueIndex;size:50;not null" json:"grid_code"`
	GridName        string    `gorm:"size:100" json:"grid_name"`
	TrayCode        string    `gorm:"size:50;index" json:"tray_code"`
	Status          string    `gorm:"size:20;default:empty;index" json:"status"` // empty, occupied, reserved, locked
	ItemCode        string    `gorm:"size:100;index" json:"item_code"`
	ItemName        string    `gorm:"size:200" json:"item_name"`
	CurrentQuantity int       `gorm:"default:0" json:"current_quantity"`
	Capacity        int       `gorm:"default:100" json:"capacity"`
	Unit            string    `gorm:"size:20" json:"unit"`
	BatchNumber     string    `gorm:"size:50" json:"batch_number"`
	ExpiryDate      *string   `gorm:"size:50" json:"expiry_date"`
	ProductionDate  *string   `gorm:"size:50" json:"production_date"`
	Location        string    `gorm:"size:100" json:"location"`        // 物理位置
	Zone            string    `gorm:"size:50;index" json:"zone"`       // 区域
	Level           int       `gorm:"default:1" json:"level"`          // 层级
	Position        int       `gorm:"default:1" json:"position"`       // 位置序号
	Temperature     *float64  `json:"temperature"`                     // 温度
	Humidity        *float64  `json:"humidity"`                        // 湿度
	LastInboundAt   *time.Time `json:"last_inbound_at"`                // 最后入库时间
	LastOutboundAt  *time.Time `json:"last_outbound_at"`               // 最后出库时间
	Metadata        string    `gorm:"type:text" json:"metadata"`       // JSON 格式的额外元数据
	CreatedAt       time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt       time.Time `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt       *time.Time `gorm:"index" json:"deleted_at,omitempty"`
}

// TableName 指定表名
func (Grid) TableName() string {
	return "warehouse_grids"
}

// IsEmpty 判断库位是否为空
func (g *Grid) IsEmpty() bool {
	return g.Status == "empty" || g.CurrentQuantity == 0
}

// IsOccupied 判断库位是否已占用
func (g *Grid) IsOccupied() bool {
	return g.Status == "occupied" && g.CurrentQuantity > 0
}

// CanInbound 判断是否可以入库
func (g *Grid) CanInbound(quantity int) bool {
	return g.Status != "locked" && (g.CurrentQuantity+quantity) <= g.Capacity
}

// CanOutbound 判断是否可以出库
func (g *Grid) CanOutbound(quantity int) bool {
	return g.Status == "occupied" && g.CurrentQuantity >= quantity
}

// Utilization 计算利用率
func (g *Grid) Utilization() float64 {
	if g.Capacity == 0 {
		return 0
	}
	return float64(g.CurrentQuantity) / float64(g.Capacity) * 100
}
