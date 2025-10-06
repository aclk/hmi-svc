package entity

import (
	"time"
)

// OperationType 操作类型
type OperationType string

const (
	OperationTypeLogin     OperationType = "login"
	OperationTypeLogout    OperationType = "logout"
	OperationTypeInbound   OperationType = "inbound"
	OperationTypeOutbound  OperationType = "outbound"
	OperationTypeMove      OperationType = "move"
	OperationTypeConfig    OperationType = "config"
	OperationTypeUserAdmin OperationType = "user_admin"
	OperationTypePLCWrite  OperationType = "plc_write"
)

// OperationStatus 操作状态
type OperationStatus string

const (
	OperationStatusSuccess OperationStatus = "success"
	OperationStatusFailed  OperationStatus = "failed"
	OperationStatusError   OperationStatus = "error"
)

// OperationLog 操作日志实体
type OperationLog struct {
	ID uint `gorm:"primaryKey;autoIncrement" json:"id"`

	// 操作基本信息
	UserID        *uint          `gorm:"index" json:"user_id,omitempty"`
	Username      string         `gorm:"size:64;index" json:"username"`
	OperationType OperationType  `gorm:"size:50;index" json:"operation_type"`
	OperationName string         `gorm:"size:100" json:"operation_name"`
	APIEndpoint   string         `gorm:"size:255" json:"api_endpoint"`
	HTTPMethod    string         `gorm:"size:10" json:"http_method"`

	// 业务数据
	TrayCode      string `gorm:"size:50;index" json:"tray_code"`
	GridID        *int   `json:"grid_id,omitempty"`
	ItemCode      string `gorm:"size:100" json:"item_code"`
	InstructionID string `gorm:"size:100" json:"instruction_id"`

	// 请求响应
	RequestParams  string `gorm:"type:text" json:"request_params"`  // JSON格式
	ResponseData   string `gorm:"type:text" json:"response_data"`   // JSON格式
	ResponseTimeMs int    `json:"response_time_ms"`

	// 结果
	Status       OperationStatus `gorm:"size:32;index" json:"status"`
	ErrorCode    string          `gorm:"size:50" json:"error_code"`
	ErrorMessage string          `gorm:"type:text" json:"error_message"`

	// 客户端信息
	IPAddress string `gorm:"size:50" json:"ip_address"`
	UserAgent string `gorm:"type:text" json:"user_agent"`

	// 时间记录
	StartedAt   time.Time  `gorm:"autoCreateTime;index" json:"started_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

// TableName 指定表名
func (OperationLog) TableName() string {
	return "operation_logs"
}

// IsSuccess 判断操作是否成功
func (o *OperationLog) IsSuccess() bool {
	return o.Status == OperationStatusSuccess
}

// Complete 完成操作
func (o *OperationLog) Complete(success bool, errorCode, errorMessage string) {
	now := time.Now()
	o.CompletedAt = &now

	if success {
		o.Status = OperationStatusSuccess
	} else {
		o.Status = OperationStatusFailed
		o.ErrorCode = errorCode
		o.ErrorMessage = errorMessage
	}

	// 计算响应时间
	o.ResponseTimeMs = int(now.Sub(o.StartedAt).Milliseconds())
}

// Duration 计算操作时长
func (o *OperationLog) Duration() time.Duration {
	if o.CompletedAt == nil {
		return time.Since(o.StartedAt)
	}
	return o.CompletedAt.Sub(o.StartedAt)
}

// AlarmLevel 告警级别类型
type AlarmLevel int

// 告警级别常量
const (
	AlarmLevelInfo     AlarmLevel = 0 // 信息
	AlarmLevelWarning  AlarmLevel = 1 // 警告
	AlarmLevelError    AlarmLevel = 2 // 错误
	AlarmLevelCritical AlarmLevel = 3 // 严重
)

// AlarmStatus 告警状态类型
type AlarmStatus string

// 告警状态常量
const (
	AlarmStatusActive       AlarmStatus = "active"       // 活跃
	AlarmStatusAcknowledged AlarmStatus = "acknowledged" // 已确认
	AlarmStatusResolved     AlarmStatus = "resolved"     // 已解决
	AlarmStatusCleared      AlarmStatus = "cleared"      // 已清除
)

// SystemAlarm 系统告警实体
type SystemAlarm struct {
	ID           uint        `gorm:"primaryKey;autoIncrement" json:"id"`
	AlarmCode    string      `gorm:"size:50;index" json:"alarm_code"`
	AlarmType    string      `gorm:"size:50;index" json:"alarm_type"` // error, warning, info
	AlarmLevel   AlarmLevel  `gorm:"default:0;index" json:"alarm_level"` // 0=info, 1=warning, 2=error, 3=critical
	AlarmMessage string      `gorm:"type:text;not null" json:"alarm_message"`
	AlarmSource  string      `gorm:"size:100" json:"alarm_source"` // 告警来源

	// 业务关联
	InstructionID string `gorm:"size:100" json:"instruction_id"`
	TrayCode      string `gorm:"size:50" json:"tray_code"`
	GridID        *int   `json:"grid_id,omitempty"`
	PLCTagName    string `gorm:"size:50" json:"plc_tag_name"`
	TagName       string `gorm:"size:50" json:"tag_name"`  // 标签名称
	TagValue      string `gorm:"size:100" json:"tag_value"` // 标签值

	// 状态
	Status AlarmStatus `gorm:"size:32;default:active;index" json:"status"` // active, acknowledged, resolved, cleared

	// 处理信息
	AcknowledgedBy    string     `gorm:"size:64" json:"acknowledged_by"`
	AcknowledgedAt    *time.Time `json:"acknowledged_at,omitempty"`
	AcknowledgeNotes  string     `gorm:"type:text" json:"acknowledge_notes"`
	ResolvedBy        string     `gorm:"size:64" json:"resolved_by"`
	ResolvedAt        *time.Time `json:"resolved_at,omitempty"`
	ResolutionNotes   string     `gorm:"type:text" json:"resolution_notes"`
	ClearedBy         string     `gorm:"size:64" json:"cleared_by"`
	ClearedAt         *time.Time `json:"cleared_at,omitempty"`
	ClearNotes        string     `gorm:"type:text" json:"clear_notes"`
	CreatedBy         string     `gorm:"size:64" json:"created_by"` // 创建者

	// 时间记录
	OccurredAt time.Time `gorm:"index" json:"occurred_at"`
	CreatedAt  time.Time `gorm:"autoCreateTime" json:"created_at"`
}

// TableName 指定表名
func (SystemAlarm) TableName() string {
	return "system_alarms"
}

// IsActive 判断告警是否活跃
func (a *SystemAlarm) IsActive() bool {
	return a.Status == AlarmStatusActive
}

// Acknowledge 确认告警
func (a *SystemAlarm) Acknowledge(username string) {
	a.Status = AlarmStatusAcknowledged
	a.AcknowledgedBy = username
	now := time.Now()
	a.AcknowledgedAt = &now
}

// Resolve 解决告警
func (a *SystemAlarm) Resolve(username, notes string) {
	a.Status = AlarmStatusResolved
	a.ResolvedBy = username
	a.ResolutionNotes = notes
	now := time.Now()
	a.ResolvedAt = &now
}

// Clear 清除告警
func (a *SystemAlarm) Clear(username, notes string) {
	a.Status = AlarmStatusCleared
	a.ClearedBy = username
	a.ClearNotes = notes
	now := time.Now()
	a.ClearedAt = &now
}

// IsCritical 判断是否严重告警
func (a *SystemAlarm) IsCritical() bool {
	return a.AlarmLevel >= 3
}
