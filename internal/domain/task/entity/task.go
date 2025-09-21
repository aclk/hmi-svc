package entity

import (
	"fmt"
	"time"
)

// Task 任务聚合根 - VLM操作任务的核心实体
type Task struct {
	ID              string           `json:"id" gorm:"primaryKey"`
	TaskNumber      string           `json:"task_number" gorm:"uniqueIndex"`
	TaskType        TaskType         `json:"task_type"`
	Priority        TaskPriority     `json:"priority"`
	Status          TaskStatus       `json:"status"`

	// 关联信息
	OrderID         *string          `json:"order_id,omitempty"`
	OrderLineID     *string          `json:"order_line_id,omitempty"`
	WaveID          *string          `json:"wave_id,omitempty"`

	// 物料信息
	ItemCode        string           `json:"item_code"`
	ItemName        string           `json:"item_name"`
	ItemBarcode     string           `json:"item_barcode"`
	RequestedQty    int              `json:"requested_qty"`
	ProcessedQty    int              `json:"processed_qty"`
	UnitOfMeasure   string           `json:"unit_of_measure"`

	// 位置信息
	SourceLocation  TaskLocation     `json:"source_location"`
	TargetLocation  *TaskLocation    `json:"target_location,omitempty"`

	// 操作员信息
	AssignedTo      *string          `json:"assigned_to,omitempty"`
	OperatorID      *string          `json:"operator_id,omitempty"`
	WorkStation     string           `json:"work_station"`

	// 时间信息
	CreatedAt       time.Time        `json:"created_at"`
	ScheduledAt     *time.Time       `json:"scheduled_at,omitempty"`
	StartedAt       *time.Time       `json:"started_at,omitempty"`
	CompletedAt     *time.Time       `json:"completed_at,omitempty"`
	DueDate         *time.Time       `json:"due_date,omitempty"`

	// 执行详情
	Instructions    string           `json:"instructions"`
	Notes           string           `json:"notes"`
	Verification    TaskVerification `json:"verification"`
	LEDGuidance     LEDGuidance      `json:"led_guidance"`

	// 性能指标
	EstimatedTime   int              `json:"estimated_time"`    // 预计时间(秒)
	ActualTime      *int             `json:"actual_time,omitempty"` // 实际时间(秒)
	ErrorCount      int              `json:"error_count"`
	RetryCount      int              `json:"retry_count"`

	// 元数据
	CreatedBy       string           `json:"created_by"`
	UpdatedAt       time.Time        `json:"updated_at"`
	Version         int              `json:"version"`
	Metadata        map[string]interface{} `json:"metadata,omitempty" gorm:"serializer:json"`
}

// TaskType 任务类型
type TaskType string

const (
	TaskTypePick        TaskType = "pick"        // 拣货
	TaskTypePut         TaskType = "put"         // 上架
	TaskTypeMove        TaskType = "move"        // 移库
	TaskTypeCount       TaskType = "count"       // 盘点
	TaskTypeReplenish   TaskType = "replenish"   // 补货
	TaskTypeAssemble    TaskType = "assemble"    // 组装
	TaskTypeDisassemble TaskType = "disassemble" // 拆装
	TaskTypeInspect     TaskType = "inspect"     // 检查
	TaskTypeMaintenance TaskType = "maintenance" // 维护
)

// TaskPriority 任务优先级
type TaskPriority int

const (
	PriorityLow      TaskPriority = 1 // 低优先级
	PriorityNormal   TaskPriority = 3 // 普通优先级
	PriorityHigh     TaskPriority = 5 // 高优先级
	PriorityUrgent   TaskPriority = 7 // 紧急
	PriorityCritical TaskPriority = 9 // 临界
)

// TaskStatus 任务状态
type TaskStatus string

const (
	TaskStatusCreated    TaskStatus = "created"     // 已创建
	TaskStatusQueued     TaskStatus = "queued"      // 排队中
	TaskStatusAssigned   TaskStatus = "assigned"    // 已分配
	TaskStatusInProgress TaskStatus = "in_progress" // 进行中
	TaskStatusPaused     TaskStatus = "paused"      // 暂停
	TaskStatusCompleted  TaskStatus = "completed"   // 已完成
	TaskStatusFailed     TaskStatus = "failed"      // 失败
	TaskStatusCancelled  TaskStatus = "cancelled"   // 已取消
	TaskStatusOnHold     TaskStatus = "on_hold"     // 暂停
)

// TaskLocation 任务位置
type TaskLocation struct {
	TrayID      string  `json:"tray_id"`
	UnitID      string  `json:"unit_id"`
	Position    string  `json:"position"`    // 位置描述
	Level       int     `json:"level"`       // 层级
	Zone        string  `json:"zone"`        // 区域
	Coordinates Coordinates `json:"coordinates"`
}

// Coordinates 坐标
type Coordinates struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	Z float64 `json:"z"`
}

// TaskVerification 任务验证
type TaskVerification struct {
	Required        bool     `json:"required"`         // 是否需要验证
	BarcodeRequired bool     `json:"barcode_required"` // 是否需要扫码验证
	PhotoRequired   bool     `json:"photo_required"`   // 是否需要拍照验证
	SignatureReq    bool     `json:"signature_required"` // 是否需要签名
	CheckPoints     []string `json:"check_points"`     // 检查点
	VerifiedBy      *string  `json:"verified_by,omitempty"`
	VerifiedAt      *time.Time `json:"verified_at,omitempty"`
	VerificationData map[string]interface{} `json:"verification_data,omitempty"`
}

// LEDGuidance LED指引
type LEDGuidance struct {
	Enabled         bool     `json:"enabled"`
	TrayID          string   `json:"tray_id"`
	UnitID          string   `json:"unit_id"`
	LEDColor        string   `json:"led_color"`        // 红、绿、蓝、黄
	BlinkPattern    string   `json:"blink_pattern"`    // 常亮、慢闪、快闪
	DisplayText     string   `json:"display_text"`     // 显示文本
	AudioSignal     bool     `json:"audio_signal"`     // 声音信号
	Duration        int      `json:"duration"`         // 持续时间(秒)
	StartedAt       *time.Time `json:"started_at,omitempty"`
	CompletedAt     *time.Time `json:"completed_at,omitempty"`
}

// TaskQueue 任务队列
type TaskQueue struct {
	ID              string           `json:"id" gorm:"primaryKey"`
	Name            string           `json:"name"`
	QueueType       QueueType        `json:"queue_type"`
	Priority        int              `json:"priority"`
	MaxConcurrency  int              `json:"max_concurrency"`
	WorkStation     string           `json:"work_station"`
	AssignedTasks   []string         `json:"assigned_tasks" gorm:"serializer:json"`
	ActiveTasks     []string         `json:"active_tasks" gorm:"serializer:json"`
	Status          QueueStatus      `json:"status"`
	CreatedAt       time.Time        `json:"created_at"`
	UpdatedAt       time.Time        `json:"updated_at"`
	Metadata        map[string]interface{} `json:"metadata,omitempty" gorm:"serializer:json"`
}

// QueueType 队列类型
type QueueType string

const (
	QueueTypePicking    QueueType = "picking"    // 拣货队列
	QueueTypePutaway    QueueType = "putaway"    // 上架队列
	QueueTypeMovement   QueueType = "movement"   // 移库队列
	QueueTypeCounting   QueueType = "counting"   // 盘点队列
	QueueTypeMaintenance QueueType = "maintenance" // 维护队列
)

// QueueStatus 队列状态
type QueueStatus string

const (
	QueueStatusActive   QueueStatus = "active"   // 活跃
	QueueStatusPaused   QueueStatus = "paused"   // 暂停
	QueueStatusStopped  QueueStatus = "stopped"  // 停止
)

// TaskExecution 任务执行记录
type TaskExecution struct {
	ID              string           `json:"id" gorm:"primaryKey"`
	TaskID          string           `json:"task_id" gorm:"index"`
	ExecutionStep   int              `json:"execution_step"`
	StepName        string           `json:"step_name"`
	StepType        ExecutionStepType `json:"step_type"`
	Status          ExecutionStatus  `json:"status"`
	StartedAt       time.Time        `json:"started_at"`
	CompletedAt     *time.Time       `json:"completed_at,omitempty"`
	Duration        *int             `json:"duration,omitempty"` // 毫秒
	Result          ExecutionResult  `json:"result"`
	ErrorMessage    string           `json:"error_message"`
	OperatorID      string           `json:"operator_id"`
	UpdatedAt       time.Time        `json:"updated_at"`
	Metadata        map[string]interface{} `json:"metadata,omitempty" gorm:"serializer:json"`
}

// ExecutionStepType 执行步骤类型
type ExecutionStepType string

const (
	StepTypeNavigation   ExecutionStepType = "navigation"   // 导航
	StepTypeIdentify     ExecutionStepType = "identify"     // 识别
	StepTypePick         ExecutionStepType = "pick"         // 拣取
	StepTypeVerify       ExecutionStepType = "verify"       // 验证
	StepTypePlace        ExecutionStepType = "place"        // 放置
	StepTypeConfirm      ExecutionStepType = "confirm"      // 确认
)

// ExecutionStatus 执行状态
type ExecutionStatus string

const (
	ExecStatusPending    ExecutionStatus = "pending"     // 等待
	ExecStatusExecuting  ExecutionStatus = "executing"   // 执行中
	ExecStatusCompleted  ExecutionStatus = "completed"   // 完成
	ExecStatusFailed     ExecutionStatus = "failed"      // 失败
	ExecStatusSkipped    ExecutionStatus = "skipped"     // 跳过
)

// ExecutionResult 执行结果
type ExecutionResult struct {
	Success         bool                   `json:"success"`
	ActualQty       int                    `json:"actual_qty"`
	VerificationData map[string]interface{} `json:"verification_data"`
	Photos          []string               `json:"photos"`
	Signature       string                 `json:"signature"`
	Notes           string                 `json:"notes"`
	Timestamp       time.Time              `json:"timestamp"`
}

// 业务方法

// CanStart 检查任务是否可以开始
func (t *Task) CanStart() bool {
	return t.Status == TaskStatusQueued || t.Status == TaskStatusAssigned
}

// CanPause 检查任务是否可以暂停
func (t *Task) CanPause() bool {
	return t.Status == TaskStatusInProgress
}

// CanResume 检查任务是否可以恢复
func (t *Task) CanResume() bool {
	return t.Status == TaskStatusPaused
}

// CanComplete 检查任务是否可以完成
func (t *Task) CanComplete() bool {
	return t.Status == TaskStatusInProgress
}

// Start 开始任务
func (t *Task) Start(operatorID string) error {
	if !t.CanStart() {
		return fmt.Errorf("task %s cannot be started, current status: %s", t.ID, t.Status)
	}

	t.Status = TaskStatusInProgress
	t.OperatorID = &operatorID
	now := time.Now()
	t.StartedAt = &now
	t.UpdatedAt = now
	t.Version++

	return nil
}

// Pause 暂停任务
func (t *Task) Pause(reason string) error {
	if !t.CanPause() {
		return fmt.Errorf("task %s cannot be paused, current status: %s", t.ID, t.Status)
	}

	t.Status = TaskStatusPaused
	t.Notes = reason
	t.UpdatedAt = time.Now()
	t.Version++

	return nil
}

// Resume 恢复任务
func (t *Task) Resume(operatorID string) error {
	if !t.CanResume() {
		return fmt.Errorf("task %s cannot be resumed, current status: %s", t.ID, t.Status)
	}

	t.Status = TaskStatusInProgress
	t.OperatorID = &operatorID
	t.UpdatedAt = time.Now()
	t.Version++

	return nil
}

// Complete 完成任务
func (t *Task) Complete(actualQty int, notes string) error {
	if !t.CanComplete() {
		return fmt.Errorf("task %s cannot be completed, current status: %s", t.ID, t.Status)
	}

	t.Status = TaskStatusCompleted
	t.ProcessedQty = actualQty
	t.Notes = notes
	now := time.Now()
	t.CompletedAt = &now
	t.UpdatedAt = now

	// 计算实际用时
	if t.StartedAt != nil {
		duration := int(now.Sub(*t.StartedAt).Seconds())
		t.ActualTime = &duration
	}

	t.Version++
	return nil
}

// Fail 任务失败
func (t *Task) Fail(reason string) error {
	t.Status = TaskStatusFailed
	t.Notes = reason
	t.ErrorCount++
	t.UpdatedAt = time.Now()
	t.Version++

	return nil
}

// Cancel 取消任务
func (t *Task) Cancel(reason string) error {
	if t.Status == TaskStatusCompleted {
		return fmt.Errorf("cannot cancel completed task %s", t.ID)
	}

	t.Status = TaskStatusCancelled
	t.Notes = reason
	t.UpdatedAt = time.Now()
	t.Version++

	return nil
}

// ActivateLEDGuidance 激活LED指引
func (t *Task) ActivateLEDGuidance() error {
	t.LEDGuidance.Enabled = true
	now := time.Now()
	t.LEDGuidance.StartedAt = &now
	t.UpdatedAt = now

	return nil
}

// DeactivateLEDGuidance 关闭LED指引
func (t *Task) DeactivateLEDGuidance() error {
	t.LEDGuidance.Enabled = false
	now := time.Now()
	t.LEDGuidance.CompletedAt = &now
	t.UpdatedAt = now

	return nil
}

// GetProgress 获取任务进度
func (t *Task) GetProgress() float64 {
	if t.RequestedQty == 0 {
		return 0
	}
	return float64(t.ProcessedQty) / float64(t.RequestedQty) * 100
}

// GetEstimatedCompletion 获取预计完成时间
func (t *Task) GetEstimatedCompletion() *time.Time {
	if t.StartedAt == nil || t.EstimatedTime == 0 {
		return nil
	}

	estimated := t.StartedAt.Add(time.Duration(t.EstimatedTime) * time.Second)
	return &estimated
}

// IsOverdue 是否超期
func (t *Task) IsOverdue() bool {
	if t.DueDate == nil {
		return false
	}
	return time.Now().After(*t.DueDate) && t.Status != TaskStatusCompleted
}

// GetPriorityString 获取优先级字符串
func (t *Task) GetPriorityString() string {
	switch t.Priority {
	case PriorityLow:
		return "低"
	case PriorityNormal:
		return "普通"
	case PriorityHigh:
		return "高"
	case PriorityUrgent:
		return "紧急"
	case PriorityCritical:
		return "临界"
	default:
		return "未知"
	}
}

// GetTypeString 获取任务类型字符串
func (t *Task) GetTypeString() string {
	switch t.TaskType {
	case TaskTypePick:
		return "拣货"
	case TaskTypePut:
		return "上架"
	case TaskTypeMove:
		return "移库"
	case TaskTypeCount:
		return "盘点"
	case TaskTypeReplenish:
		return "补货"
	case TaskTypeAssemble:
		return "组装"
	case TaskTypeDisassemble:
		return "拆装"
	case TaskTypeInspect:
		return "检查"
	case TaskTypeMaintenance:
		return "维护"
	default:
		return "未知"
	}
}

// Validate 验证任务数据
func (t *Task) Validate() error {
	if t.ItemCode == "" {
		return fmt.Errorf("item code is required")
	}
	if t.RequestedQty <= 0 {
		return fmt.Errorf("requested quantity must be greater than 0")
	}
	if t.SourceLocation.TrayID == "" {
		return fmt.Errorf("source tray ID is required")
	}
	if t.WorkStation == "" {
		return fmt.Errorf("work station is required")
	}
	return nil
}