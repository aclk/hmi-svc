package entity

import (
	"time"
)

// PLCTaskType PLC任务类型
type PLCTaskType string

const (
	PLCTaskTypeMoveTray   PLCTaskType = "move_tray"    // 移动托盘
	PLCTaskTypeInbound    PLCTaskType = "inbound"      // 入库
	PLCTaskTypeOutbound   PLCTaskType = "outbound"     // 出库
	PLCTaskTypePickup     PLCTaskType = "pickup"       // 取货
	PLCTaskTypePutdown    PLCTaskType = "putdown"      // 放货
	PLCTaskTypeEmergency  PLCTaskType = "emergency"    // 紧急停止
	PLCTaskTypeMaintenance PLCTaskType = "maintenance" // 维护模式
)

// PLCTaskStatus PLC任务状态
type PLCTaskStatus string

const (
	PLCTaskStatusPending    PLCTaskStatus = "pending"    // 待执行
	PLCTaskStatusQueued     PLCTaskStatus = "queued"     // 已入队
	PLCTaskStatusExecuting  PLCTaskStatus = "executing"  // 执行中
	PLCTaskStatusCompleted  PLCTaskStatus = "completed"  // 已完成
	PLCTaskStatusFailed     PLCTaskStatus = "failed"     // 失败
	PLCTaskStatusCancelled  PLCTaskStatus = "cancelled"  // 已取消
	PLCTaskStatusTimeout    PLCTaskStatus = "timeout"    // 超时
)

// PLCTask PLC任务实体
type PLCTask struct {
	ID              uint          `gorm:"primaryKey;autoIncrement" json:"id"`
	TaskID          string        `gorm:"uniqueIndex;size:100;not null" json:"task_id"`
	TaskType        PLCTaskType   `gorm:"size:50;not null;index" json:"task_type"`
	Status          PLCTaskStatus `gorm:"size:20;default:pending;index" json:"status"`
	Priority        int           `gorm:"default:0;index" json:"priority"`          // 优先级 (数字越大优先级越高)
	TrayCode        string        `gorm:"size:50;index" json:"tray_code"`
	SourceLocation  string        `gorm:"size:100" json:"source_location"`           // 起始位置
	TargetLocation  string        `gorm:"size:100" json:"target_location"`           // 目标位置
	GridCode        string        `gorm:"size:50;index" json:"grid_code"`
	ItemCode        string        `gorm:"size:100" json:"item_code"`
	Quantity        int           `gorm:"default:0" json:"quantity"`
	ExportID        int64         `json:"export_id"`                                 // 出口ID
	UserID          string        `gorm:"size:50" json:"user_id"`
	Simulation      bool          `gorm:"default:false" json:"simulation"`           // 是否模拟模式
	EstimatedTime   int           `gorm:"default:0" json:"estimated_time"`           // 预计耗时(秒)
	ActualTime      int           `gorm:"default:0" json:"actual_time"`              // 实际耗时(秒)
	Progress        int           `gorm:"default:0" json:"progress"`                 // 进度 (0-100)
	ErrorCode       string        `gorm:"size:50" json:"error_code,omitempty"`
	ErrorMessage    string        `gorm:"size:500" json:"error_message,omitempty"`
	RetryCount      int           `gorm:"default:0" json:"retry_count"`              // 重试次数
	MaxRetries      int           `gorm:"default:3" json:"max_retries"`              // 最大重试次数
	PLCResponse     string        `gorm:"type:text" json:"plc_response,omitempty"`   // PLC响应数据
	Metadata        string        `gorm:"type:text" json:"metadata,omitempty"`       // JSON格式的额外数据
	QueuedAt        *time.Time    `json:"queued_at,omitempty"`
	StartedAt       *time.Time    `json:"started_at,omitempty"`
	CompletedAt     *time.Time    `json:"completed_at,omitempty"`
	CreatedAt       time.Time     `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt       time.Time     `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt       *time.Time    `gorm:"index" json:"deleted_at,omitempty"`
}

// TableName 指定表名
func (PLCTask) TableName() string {
	return "plc_tasks"
}

// IsPending 判断任务是否待执行
func (t *PLCTask) IsPending() bool {
	return t.Status == PLCTaskStatusPending || t.Status == PLCTaskStatusQueued
}

// IsExecuting 判断任务是否执行中
func (t *PLCTask) IsExecuting() bool {
	return t.Status == PLCTaskStatusExecuting
}

// IsCompleted 判断任务是否已完成
func (t *PLCTask) IsCompleted() bool {
	return t.Status == PLCTaskStatusCompleted
}

// IsFailed 判断任务是否失败
func (t *PLCTask) IsFailed() bool {
	return t.Status == PLCTaskStatusFailed || t.Status == PLCTaskStatusTimeout
}

// CanRetry 判断任务是否可以重试
func (t *PLCTask) CanRetry() bool {
	return t.IsFailed() && t.RetryCount < t.MaxRetries
}

// MarkAsQueued 标记为已入队
func (t *PLCTask) MarkAsQueued() {
	t.Status = PLCTaskStatusQueued
	now := time.Now()
	t.QueuedAt = &now
}

// MarkAsExecuting 标记为执行中
func (t *PLCTask) MarkAsExecuting() {
	t.Status = PLCTaskStatusExecuting
	now := time.Now()
	t.StartedAt = &now
	t.Progress = 0
}

// MarkAsCompleted 标记为已完成
func (t *PLCTask) MarkAsCompleted() {
	t.Status = PLCTaskStatusCompleted
	now := time.Now()
	t.CompletedAt = &now
	t.Progress = 100

	// 计算实际耗时
	if t.StartedAt != nil {
		t.ActualTime = int(now.Sub(*t.StartedAt).Seconds())
	}
}

// MarkAsFailed 标记为失败
func (t *PLCTask) MarkAsFailed(errorCode, errorMessage string) {
	t.Status = PLCTaskStatusFailed
	t.ErrorCode = errorCode
	t.ErrorMessage = errorMessage
	now := time.Now()
	t.CompletedAt = &now
}

// IncrementRetry 增加重试次数
func (t *PLCTask) IncrementRetry() {
	t.RetryCount++
	t.Status = PLCTaskStatusPending
}

// UpdateProgress 更新进度
func (t *PLCTask) UpdateProgress(progress int) {
	if progress < 0 {
		progress = 0
	}
	if progress > 100 {
		progress = 100
	}
	t.Progress = progress
}

// Duration 计算任务持续时间
func (t *PLCTask) Duration() time.Duration {
	if t.StartedAt == nil {
		return 0
	}

	endTime := time.Now()
	if t.CompletedAt != nil {
		endTime = *t.CompletedAt
	}

	return endTime.Sub(*t.StartedAt)
}
