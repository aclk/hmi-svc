package entity

import (
	"time"
)

// SyncStatus 同步状态
type SyncStatus string

const (
	SyncStatusSynced  SyncStatus = "synced"
	SyncStatusPending SyncStatus = "pending"
	SyncStatusError   SyncStatus = "error"
)

// WMSItem WMS物料实体
type WMSItem struct {
	ID       uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	ItemCode string `gorm:"uniqueIndex;size:100;not null" json:"item_code"`
	ItemName string `gorm:"size:200;not null" json:"item_name"`
	Category string `gorm:"size:50;index" json:"category"`
	Brand    string `gorm:"size:100" json:"brand"`
	Unit     string `gorm:"size:20" json:"unit"`
	Barcode  string `gorm:"size:100;index" json:"barcode"`

	// 物理属性
	Length      float64 `json:"length"`
	Width       float64 `json:"width"`
	Height      float64 `json:"height"`
	GrossWeight float64 `json:"gross_weight"`
	NetWeight   float64 `json:"net_weight"`

	// 价格信息
	CostPrice    float64 `json:"cost_price"`
	SellingPrice float64 `json:"selling_price"`

	// 库存控制
	MinStock     int `gorm:"default:0" json:"min_stock"`
	MaxStock     int `gorm:"default:0" json:"max_stock"`
	ReorderPoint int `gorm:"default:0" json:"reorder_point"`

	// 同步信息
	SyncStatus SyncStatus `gorm:"size:32;default:synced;index" json:"sync_status"`
	Source     string     `gorm:"size:32;default:wms" json:"source"` // wms, manual, import

	// 审计字段
	Remark    string     `gorm:"type:text" json:"remark"`
	CreatedAt time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time  `gorm:"autoUpdateTime" json:"updated_at"`
	CreatedBy string     `gorm:"size:64" json:"created_by"`
	UpdatedBy string     `gorm:"size:64" json:"updated_by"`
	DeletedAt *time.Time `gorm:"index" json:"deleted_at,omitempty"`
}

// TableName 指定表名
func (WMSItem) TableName() string {
	return "wms_items"
}

// IsSynced 判断是否已同步
func (w *WMSItem) IsSynced() bool {
	return w.SyncStatus == SyncStatusSynced
}

// MarkAsSynced 标记为已同步
func (w *WMSItem) MarkAsSynced() {
	w.SyncStatus = SyncStatusSynced
}

// MarkAsPending 标记为待同步
func (w *WMSItem) MarkAsPending() {
	w.SyncStatus = SyncStatusPending
}

// MarkAsError 标记为同步错误
func (w *WMSItem) MarkAsError() {
	w.SyncStatus = SyncStatusError
}

// IsLowStock 判断是否低库存（需要配合inventory表使用）
func (w *WMSItem) IsLowStock(currentStock int) bool {
	return currentStock <= w.ReorderPoint
}

// Volume 计算体积
func (w *WMSItem) Volume() float64 {
	return w.Length * w.Width * w.Height
}
