package entity

import (
	"fmt"
	"time"
)

// TagType PLC点位类型
type TagType string

const (
	TagTypeDigital TagType = "digital"
	TagTypeAnalog  TagType = "analog"
	TagTypeString  TagType = "string"
	TagTypeAlarm   TagType = "alarm"
)

// Protocol PLC通讯协议
type Protocol string

const (
	ProtocolModbusTCP Protocol = "modbus-tcp"
	ProtocolOPCUA     Protocol = "opcua"
	ProtocolS7        Protocol = "s7"
)

// DataQuality 数据质量
type DataQuality string

const (
	DataQualityGood      DataQuality = "good"
	DataQualityBad       DataQuality = "bad"
	DataQualityUncertain DataQuality = "uncertain"
)

// PLCTag PLC点位实体
type PLCTag struct {
	ID          uint     `gorm:"primaryKey;autoIncrement" json:"id"`
	TagName     string   `gorm:"uniqueIndex;size:50;not null" json:"tag_name"`
	TagCode     string   `gorm:"uniqueIndex;size:50" json:"tag_code"`
	Description string   `gorm:"size:255" json:"description"`
	TagType     TagType  `gorm:"size:50;index" json:"tag_type"`
	TagGroup    string   `gorm:"size:50;index" json:"tag_group"`

	// PLC连接信息
	PLCName  string   `gorm:"size:50" json:"plc_name"`
	PLCIP    string   `gorm:"size:50;index" json:"plc_ip"`
	PLCPort  int      `gorm:"default:502" json:"plc_port"`
	Protocol Protocol `gorm:"size:50;default:modbus-tcp" json:"protocol"`

	// 地址信息
	DataArea   string `gorm:"size:20" json:"data_area"`   // M, D, I, Q等
	DataType   string `gorm:"size:20" json:"data_type"`   // BOOL, INT, REAL, STRING等
	Address    string `gorm:"size:50" json:"address"`     // 实际地址
	TagAddress string `gorm:"size:50" json:"tag_address"` // 标签地址（别名）
	BitOffset  int    `gorm:"default:0" json:"bit_offset"`
	ByteLength int    `gorm:"default:0" json:"byte_length"`

	// 数值范围
	MinValue    *float64 `json:"min_value,omitempty"`
	MaxValue    *float64 `json:"max_value,omitempty"`
	Unit        string   `gorm:"size:20" json:"unit"`
	ScaleFactor float64  `gorm:"default:1.0" json:"scale_factor"`

	// 分类和状态
	Category string `gorm:"size:50;index" json:"category"`
	IsActive bool   `gorm:"default:true;index" json:"is_active"`
	Quality  string `gorm:"size:32;default:UNKNOWN" json:"quality"`

	// 当前值（缓存最新值）
	CurrentValue string `gorm:"type:text" json:"current_value"`

	// HMI显示
	DisplayPage  string `gorm:"size:50" json:"display_page"`
	DisplayArea  string `gorm:"size:50" json:"display_area"`
	DisplayOrder int    `gorm:"default:0" json:"display_order"`

	// 采集控制
	ScanRateMs int  `gorm:"default:1000" json:"scan_rate_ms"` // 扫描频率(毫秒)
	IsEnabled  bool `gorm:"default:true;index" json:"is_enabled"`
	IsWritable bool `gorm:"default:false" json:"is_writable"`

	// 报警配置
	AlarmEnabled bool     `gorm:"default:false" json:"alarm_enabled"`
	AlarmHigh    *float64 `json:"alarm_high,omitempty"`
	AlarmLow     *float64 `json:"alarm_low,omitempty"`

	// 审计字段
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
	CreatedBy string    `gorm:"size:64" json:"created_by"`
	UpdatedBy string    `gorm:"size:64" json:"updated_by"`
}

// TableName 指定表名
func (PLCTag) TableName() string {
	return "plc_tags"
}

// IsDigital 判断是否是数字量
func (t *PLCTag) IsDigital() bool {
	return t.TagType == TagTypeDigital
}

// IsAnalog 判断是否是模拟量
func (t *PLCTag) IsAnalog() bool {
	return t.TagType == TagTypeAnalog
}

// ShouldAlarm 判断是否应该报警
func (t *PLCTag) ShouldAlarm(value float64) bool {
	if !t.AlarmEnabled {
		return false
	}

	if t.AlarmHigh != nil && value > *t.AlarmHigh {
		return true
	}

	if t.AlarmLow != nil && value < *t.AlarmLow {
		return true
	}

	return false
}

// ScaleValue 缩放值
func (t *PLCTag) ScaleValue(rawValue float64) float64 {
	return rawValue * t.ScaleFactor
}

// UpdateValue 更新当前值
func (t *PLCTag) UpdateValue(value interface{}) {
	switch v := value.(type) {
	case string:
		t.CurrentValue = v
	case int, int32, int64, float32, float64:
		t.CurrentValue = fmt.Sprint(v)
	case bool:
		if v {
			t.CurrentValue = "1"
		} else {
			t.CurrentValue = "0"
		}
	default:
		t.CurrentValue = fmt.Sprint(v)
	}
}

// PLCTagValue PLC点位实时值
type PLCTagValue struct {
	ID        uint        `gorm:"primaryKey;autoIncrement" json:"id"`
	TagID     uint        `gorm:"not null;index:idx_tag_time,priority:1" json:"tag_id"`
	TagName   string      `gorm:"size:50;not null;index:idx_name_time,priority:1" json:"tag_name"`
	Value     string      `gorm:"type:text" json:"value"`
	Quality   DataQuality `gorm:"size:32;default:good" json:"quality"`
	Timestamp time.Time   `gorm:"autoCreateTime;index:idx_tag_time,priority:2;index:idx_name_time,priority:2" json:"timestamp"`

	// 关联
	Tag *PLCTag `gorm:"foreignKey:TagID" json:"tag,omitempty"`
}

// TableName 指定表名
func (PLCTagValue) TableName() string {
	return "plc_tag_values"
}

// IsGoodQuality 判断数据质量是否良好
func (v *PLCTagValue) IsGoodQuality() bool {
	return v.Quality == DataQualityGood
}
