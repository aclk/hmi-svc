package entity

import (
	"time"
)

// MachinePoint PLC点位配置实体
type MachinePoint struct {
	ID               uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	TagName          string    `gorm:"size:50" json:"tag_name"`
	Description      string    `gorm:"size:255" json:"description"`
	TagType          string    `gorm:"size:50" json:"tag_type"`
	PageNumber       *int      `json:"page_number"`
	Protocol         string    `gorm:"size:50" json:"protocol"`
	PlcIP            string    `gorm:"size:20" json:"plc_ip"`
	Port             int       `gorm:"default:0" json:"port"`
	PlcDataArea      string    `gorm:"size:20" json:"plc_data_area"`
	PlcDataType      string    `gorm:"size:20" json:"plc_data_type"`
	PlcAddress       string    `gorm:"size:50" json:"plc_address"`
	AddrOffset       int       `gorm:"default:0" json:"addr_offset"`
	Loop             int       `gorm:"default:0" json:"loop"`
	MaxValue         *float64  `gorm:"type:decimal(15,2)" json:"max_value"`
	MinValue         *float64  `gorm:"type:decimal(15,2)" json:"min_value"`
	State            string    `gorm:"size:10" json:"state"`
	PlcAddrType      string    `json:"plc_addr_type"`
	Unit             string    `json:"unit"`
	DisableFlag      int       `gorm:"default:0" json:"disable_flag"`
	Length           int       `gorm:"default:0" json:"length"`
	Page             string    `gorm:"size:20" json:"page"`
	PageArea         string    `gorm:"size:20" json:"page_area"`
	OperateScreenIP  string    `gorm:"size:20" json:"operate_screen_ip"`
	CreatedTime      *time.Time `json:"created_time"`
	UpdatedTime      *time.Time `json:"updated_time"`
	CreatedBy        string    `gorm:"size:255" json:"created_by"`
	UpdatedBy        string    `gorm:"size:255" json:"updated_by"`
}

// TableName 指定表名
func (MachinePoint) TableName() string {
	return "machine_point"
}

// IsEnabled 检查点位是否启用
func (mp *MachinePoint) IsEnabled() bool {
	return mp.DisableFlag == 0
}

// GetFullAddress 获取完整的PLC地址
func (mp *MachinePoint) GetFullAddress() string {
	if mp.PlcDataArea != "" && mp.PlcAddress != "" {
		return mp.PlcDataArea + mp.PlcAddress
	}
	return mp.PlcAddress
}

// IsValidRange 检查值是否在有效范围内
func (mp *MachinePoint) IsValidRange(value float64) bool {
	if mp.MinValue != nil && value < *mp.MinValue {
		return false
	}
	if mp.MaxValue != nil && value > *mp.MaxValue {
		return false
	}
	return true
}