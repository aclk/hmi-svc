package entity

import (
	"time"
)

// Inventory 库存实体
type Inventory struct {
	ID              uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	ItemCode        string    `gorm:"index;size:100;not null" json:"item_code"`
	ItemName        string    `gorm:"size:200" json:"item_name"`
	ItemType        string    `gorm:"size:50;index" json:"item_type"`
	Category        string    `gorm:"size:50;index" json:"category"`
	GridCode        string    `gorm:"index;size:50" json:"grid_code"`
	TrayCode        string    `gorm:"index;size:50" json:"tray_code"`
	Quantity        int       `gorm:"default:0;not null" json:"quantity"`
	AvailableQty    int       `gorm:"default:0" json:"available_quantity"`  // 可用数量
	ReservedQty     int       `gorm:"default:0" json:"reserved_quantity"`   // 预留数量
	Unit            string    `gorm:"size:20" json:"unit"`
	BatchNumber     string    `gorm:"size:50;index" json:"batch_number"`
	ExpiryDate      *string   `gorm:"size:50" json:"expiry_date"`
	ProductionDate  *string   `gorm:"size:50" json:"production_date"`
	Supplier        string    `gorm:"size:200" json:"supplier"`
	Cost            float64   `gorm:"default:0" json:"cost"`
	Price           float64   `gorm:"default:0" json:"price"`
	Status          string    `gorm:"size:20;default:normal;index" json:"status"` // normal, expired, damaged, reserved
	Zone            string    `gorm:"size:50;index" json:"zone"`
	Location        string    `gorm:"size:100" json:"location"`
	MinStockLevel   int       `gorm:"default:0" json:"min_stock_level"`     // 最小库存
	MaxStockLevel   int       `gorm:"default:0" json:"max_stock_level"`     // 最大库存
	ReorderPoint    int       `gorm:"default:0" json:"reorder_point"`       // 补货点
	LastInboundAt   *time.Time `json:"last_inbound_at"`
	LastOutboundAt  *time.Time `json:"last_outbound_at"`
	LastCountAt     *time.Time `json:"last_count_at"`                       // 最后盘点时间
	Metadata        string    `gorm:"type:text" json:"metadata"`
	CreatedAt       time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt       time.Time `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt       *time.Time `gorm:"index" json:"deleted_at,omitempty"`
}

// TableName 指定表名
func (Inventory) TableName() string {
	return "warehouse_inventory"
}

// IsAvailable 判断库存是否可用
func (i *Inventory) IsAvailable() bool {
	return i.Status == "normal" && i.AvailableQty > 0
}

// CanReserve 判断是否可以预留
func (i *Inventory) CanReserve(quantity int) bool {
	return i.Status == "normal" && i.AvailableQty >= quantity
}

// Reserve 预留库存
func (i *Inventory) Reserve(quantity int) bool {
	if !i.CanReserve(quantity) {
		return false
	}
	i.AvailableQty -= quantity
	i.ReservedQty += quantity
	return true
}

// Release 释放预留
func (i *Inventory) Release(quantity int) bool {
	if i.ReservedQty < quantity {
		return false
	}
	i.ReservedQty -= quantity
	i.AvailableQty += quantity
	return true
}

// NeedReorder 判断是否需要补货
func (i *Inventory) NeedReorder() bool {
	return i.ReorderPoint > 0 && i.Quantity <= i.ReorderPoint
}

// IsLowStock 判断是否低库存
func (i *Inventory) IsLowStock() bool {
	return i.MinStockLevel > 0 && i.Quantity <= i.MinStockLevel
}

// IsOverStock 判断是否超库存
func (i *Inventory) IsOverStock() bool {
	return i.MaxStockLevel > 0 && i.Quantity >= i.MaxStockLevel
}
