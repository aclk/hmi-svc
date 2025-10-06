package entity

import (
	"time"
)

// DictType 字典类型
type DictType string

const (
	DictTypeSystem   DictType = "system"
	DictTypeBusiness DictType = "business"
	DictTypeUI       DictType = "ui"
)

// Dictionary 数据字典实体
type Dictionary struct {
	ID          uint     `gorm:"primaryKey;autoIncrement" json:"id"`
	DictCode    string   `gorm:"uniqueIndex;size:50;not null" json:"dict_code"`
	DictName    string   `gorm:"size:100;not null" json:"dict_name"`
	DictType    DictType `gorm:"size:50" json:"dict_type"`
	Description string   `gorm:"type:text" json:"description"`
	IsEditable  bool     `gorm:"default:true" json:"is_editable"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime" json:"updated_at"`

	// 关联
	Items []DictionaryItem `gorm:"foreignKey:DictCode;references:DictCode" json:"items,omitempty"`
}

// TableName 指定表名
func (Dictionary) TableName() string {
	return "dictionaries"
}

// DictionaryItem 字典项实体
type DictionaryItem struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	DictCode  string    `gorm:"size:50;not null;index:idx_dict_key,priority:1" json:"dict_code"`
	ItemKey   string    `gorm:"size:50;not null;index:idx_dict_key,priority:2" json:"item_key"`
	ItemValue string    `gorm:"size:200;not null" json:"item_value"`
	ItemLabel string    `gorm:"size:200" json:"item_label"` // 显示标签
	ItemColor string    `gorm:"size:50" json:"item_color"`  // UI颜色
	ItemIcon  string    `gorm:"size:50" json:"item_icon"`   // UI图标
	SortOrder int       `gorm:"default:0" json:"sort_order"`
	IsActive  bool      `gorm:"default:true" json:"is_active"`
	Remark    string    `gorm:"type:text" json:"remark"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`

	// 关联
	Dictionary *Dictionary `gorm:"foreignKey:DictCode;references:DictCode" json:"dictionary,omitempty"`
}

// TableName 指定表名
func (DictionaryItem) TableName() string {
	return "dictionary_items"
}

// GetDisplayText 获取显示文本
func (d *DictionaryItem) GetDisplayText() string {
	if d.ItemLabel != "" {
		return d.ItemLabel
	}
	return d.ItemValue
}
