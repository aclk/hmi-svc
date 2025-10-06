package entity

import (
	"encoding/json"
	"strconv"
	"time"
)

// SettingType 配置类型
type SettingType string

const (
	SettingTypeString  SettingType = "string"
	SettingTypeInteger SettingType = "integer"
	SettingTypeBoolean SettingType = "boolean"
	SettingTypeJSON    SettingType = "json"
)

// SettingCategory 配置分类
type SettingCategory string

const (
	SettingCategorySystem    SettingCategory = "system"
	SettingCategoryPLC       SettingCategory = "plc"
	SettingCategoryWMS       SettingCategory = "wms"
	SettingCategoryWarehouse SettingCategory = "warehouse"
	SettingCategoryUI        SettingCategory = "ui"
)

// SystemSetting 系统参数实体
type SystemSetting struct {
	ID           uint            `gorm:"primaryKey;autoIncrement" json:"id"`
	SettingKey   string          `gorm:"uniqueIndex;size:128;not null" json:"setting_key"`
	DisplayName  string          `gorm:"size:128" json:"display_name"` // 显示名称（友好名称）
	SettingValue string          `gorm:"type:text" json:"setting_value"`
	DefaultValue string          `gorm:"type:text" json:"default_value"` // 默认值
	SettingType  SettingType     `gorm:"size:32;default:string" json:"setting_type"`
	Category     SettingCategory `gorm:"size:50;index" json:"category"`
	Description  string          `gorm:"type:text" json:"description"`
	IsEditable   bool            `gorm:"default:true" json:"is_editable"`
	DisplayOrder int             `gorm:"default:0" json:"display_order"`
	CreatedAt    time.Time       `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time       `gorm:"autoUpdateTime" json:"updated_at"`
	UpdatedBy    string          `gorm:"size:64" json:"updated_by,omitempty"`
}

// TableName 指定表名
func (SystemSetting) TableName() string {
	return "system_settings"
}

// GetString 获取字符串值
func (s *SystemSetting) GetString() string {
	return s.SettingValue
}

// GetInt 获取整数值
func (s *SystemSetting) GetInt() (int, error) {
	return strconv.Atoi(s.SettingValue)
}

// GetBool 获取布尔值
func (s *SystemSetting) GetBool() bool {
	return s.SettingValue == "true" || s.SettingValue == "1"
}

// GetJSON 获取JSON对象
func (s *SystemSetting) GetJSON(v interface{}) error {
	return json.Unmarshal([]byte(s.SettingValue), v)
}

// SetString 设置字符串值
func (s *SystemSetting) SetString(value string) {
	s.SettingValue = value
	s.SettingType = SettingTypeString
}

// SetInt 设置整数值
func (s *SystemSetting) SetInt(value int) {
	s.SettingValue = strconv.Itoa(value)
	s.SettingType = SettingTypeInteger
}

// SetBool 设置布尔值
func (s *SystemSetting) SetBool(value bool) {
	if value {
		s.SettingValue = "true"
	} else {
		s.SettingValue = "false"
	}
	s.SettingType = SettingTypeBoolean
}

// SetJSON 设置JSON对象
func (s *SystemSetting) SetJSON(v interface{}) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	s.SettingValue = string(data)
	s.SettingType = SettingTypeJSON
	return nil
}
