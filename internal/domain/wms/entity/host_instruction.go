package entity

import (
	"time"
)

// InstructionType 指令类型
type InstructionType string

const (
	InstructionTypeInbound   InstructionType = "inbound"
	InstructionTypeOutbound  InstructionType = "outbound"
	InstructionTypeMove      InstructionType = "move"
	InstructionTypeInventory InstructionType = "inventory"
)

// InstructionStatus 指令状态
type InstructionStatus string

const (
	InstructionStatusPending   InstructionStatus = "pending"
	InstructionStatusQueued    InstructionStatus = "queued"
	InstructionStatusExecuting InstructionStatus = "executing"
	InstructionStatusCompleted InstructionStatus = "completed"
	InstructionStatusFailed    InstructionStatus = "failed"
	InstructionStatusCancelled InstructionStatus = "cancelled"
)

// HostInstruction 主机队列指令实体
type HostInstruction struct {
	ID uint `gorm:"primaryKey;autoIncrement" json:"id"`

	// 指令基本信息
	InstructionID   string            `gorm:"size:100;uniqueIndex" json:"instruction_id"`
	InstructionType InstructionType   `gorm:"size:50;not null;index" json:"instruction_type"`
	InstructionName string            `gorm:"size:100" json:"instruction_name"`
	Priority        int               `gorm:"default:0;index" json:"priority"`
	SequenceNo      string            `gorm:"size:50" json:"sequence_no"`

	// 库位/托盘信息
	ShelfCode string `gorm:"size:50" json:"shelf_code"`
	TrayCode  string `gorm:"size:50;index" json:"tray_code"`
	GridID    int    `gorm:"index" json:"grid_id"`

	// 物料信息
	ItemCode          string  `gorm:"size:100;index" json:"item_code"`
	ItemName          string  `gorm:"size:200" json:"item_name"`
	SkuCode           string  `gorm:"size:100" json:"sku_code"`
	RequestedQuantity float64 `json:"requested_quantity"`
	ActualQuantity    float64 `json:"actual_quantity"`

	// 出口信息
	ExportID       int    `gorm:"index" json:"export_id"`
	ExportCode     string `gorm:"size:50" json:"export_code"`
	ExportPriority int    `gorm:"default:0" json:"export_priority"`

	// 设备信息
	EquipmentCode  string `gorm:"size:50" json:"equipment_code"`
	SourceLocation string `gorm:"size:100" json:"source_location"`
	TargetLocation string `gorm:"size:100" json:"target_location"`

	// 执行状态
	Status          InstructionStatus `gorm:"size:32;default:pending;index" json:"status"`
	ExecuteProgress int               `gorm:"default:0" json:"execute_progress"` // 0-100

	// 操作员信息
	AssignedOperator string `gorm:"size:64" json:"assigned_operator"`
	ExecutedOperator string `gorm:"size:64" json:"executed_operator"`

	// 标记字段
	IsSimulation bool `gorm:"default:false" json:"is_simulation"`
	IsPaused     bool `gorm:"default:false" json:"is_paused"`
	IsUrgent     bool `gorm:"default:false" json:"is_urgent"`

	// PLC集成
	PLCTaskID   string `gorm:"size:100" json:"plc_task_id"`
	PLCSent     bool   `gorm:"default:false" json:"plc_sent"`
	LaserSent   bool   `gorm:"default:false" json:"laser_sent"`
	DisplaySent bool   `gorm:"default:false" json:"display_sent"`

	// 错误处理
	ErrorCode    string `gorm:"size:50" json:"error_code"`
	ErrorMessage string `gorm:"type:text" json:"error_message"`
	RetryCount   int    `gorm:"default:0" json:"retry_count"`
	MaxRetries   int    `gorm:"default:3" json:"max_retries"`

	// 时间记录
	CreatedAt   time.Time  `gorm:"autoCreateTime;index" json:"created_at"`
	UpdatedAt   time.Time  `gorm:"autoUpdateTime" json:"updated_at"`
	QueuedAt    *time.Time `json:"queued_at,omitempty"`
	StartedAt   *time.Time `json:"started_at,omitempty"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`

	// 审计字段
	CreatedBy string `gorm:"size:64" json:"created_by"`
	UpdatedBy string `gorm:"size:64" json:"updated_by"`
	Notes     string `gorm:"type:text" json:"notes"`
	Source    string `gorm:"size:32;default:wms" json:"source"`
}

// TableName 指定表名
func (HostInstruction) TableName() string {
	return "host_instructions"
}

// IsPending 判断是否待执行
func (h *HostInstruction) IsPending() bool {
	return h.Status == InstructionStatusPending || h.Status == InstructionStatusQueued
}

// IsExecuting 判断是否执行中
func (h *HostInstruction) IsExecuting() bool {
	return h.Status == InstructionStatusExecuting
}

// IsCompleted 判断是否已完成
func (h *HostInstruction) IsCompleted() bool {
	return h.Status == InstructionStatusCompleted
}

// IsFailed 判断是否失败
func (h *HostInstruction) IsFailed() bool {
	return h.Status == InstructionStatusFailed
}

// CanRetry 判断是否可以重试
func (h *HostInstruction) CanRetry() bool {
	return h.IsFailed() && h.RetryCount < h.MaxRetries
}

// MarkAsQueued 标记为已入队
func (h *HostInstruction) MarkAsQueued() {
	h.Status = InstructionStatusQueued
	h.ExecuteProgress = 0
	h.ErrorCode = ""
	h.ErrorMessage = ""
	now := time.Now()
	h.QueuedAt = &now
	h.StartedAt = nil
	h.CompletedAt = nil
}

// MarkAsExecuting 标记为执行中
func (h *HostInstruction) MarkAsExecuting() {
	h.Status = InstructionStatusExecuting
	now := time.Now()
	h.StartedAt = &now
	h.ExecuteProgress = 0
}

// MarkAsCompleted 标记为已完成
func (h *HostInstruction) MarkAsCompleted() {
	h.Status = InstructionStatusCompleted
	now := time.Now()
	h.CompletedAt = &now
	h.ExecuteProgress = 100
}

// MarkAsFailed 标记为失败
func (h *HostInstruction) MarkAsFailed(errorCode, errorMessage string) {
	h.Status = InstructionStatusFailed
	h.ErrorCode = errorCode
	h.ErrorMessage = errorMessage
	now := time.Now()
	h.CompletedAt = &now
}

// MarkAsCancelled 标记为已取消
func (h *HostInstruction) MarkAsCancelled() {
	h.Status = InstructionStatusCancelled
	h.ErrorCode = ""
	h.ErrorMessage = ""
	now := time.Now()
	h.CompletedAt = &now
}

// IncrementRetry 增加重试次数
func (h *HostInstruction) IncrementRetry() {
	h.RetryCount++
	h.ResetToPending()
}

// ResetToPending 重置为待执行状态
func (h *HostInstruction) ResetToPending() {
	h.Status = InstructionStatusPending
	h.ExecuteProgress = 0
	h.ErrorCode = ""
	h.ErrorMessage = ""
	h.StartedAt = nil
	h.CompletedAt = nil
	h.QueuedAt = nil
}

// UpdateProgress 更新进度
func (h *HostInstruction) UpdateProgress(progress int) {
	if progress < 0 {
		progress = 0
	}
	if progress > 100 {
		progress = 100
	}
	h.ExecuteProgress = progress
}

// Duration 计算执行时长
func (h *HostInstruction) Duration() time.Duration {
	if h.StartedAt == nil {
		return 0
	}

	endTime := time.Now()
	if h.CompletedAt != nil {
		endTime = *h.CompletedAt
	}

	return endTime.Sub(*h.StartedAt)
}
