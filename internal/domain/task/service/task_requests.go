package service

import (
	"fmt"
	"time"

	"go-backend/internal/domain/task/entity"
)

// CreateTaskRequest 创建任务请求
type CreateTaskRequest struct {
	// 任务基本信息
	TaskType        entity.TaskType     `json:"task_type" binding:"required"`
	Priority        entity.TaskPriority `json:"priority" binding:"required"`

	// 关联信息
	OrderID         *string `json:"order_id,omitempty"`
	OrderLineID     *string `json:"order_line_id,omitempty"`
	WaveID          *string `json:"wave_id,omitempty"`

	// 物料信息
	ItemCode        string `json:"item_code" binding:"required"`
	ItemName        string `json:"item_name" binding:"required"`
	ItemBarcode     string `json:"item_barcode"`
	RequestedQty    int    `json:"requested_qty" binding:"required,min=1"`
	UnitOfMeasure   string `json:"unit_of_measure" binding:"required"`

	// 位置信息
	SourceLocation  entity.TaskLocation  `json:"source_location" binding:"required"`
	TargetLocation  *entity.TaskLocation `json:"target_location,omitempty"`

	// 工作站信息
	WorkStation     string `json:"work_station" binding:"required"`

	// 执行信息
	Instructions    string                   `json:"instructions"`
	EstimatedTime   int                      `json:"estimated_time"`
	DueDate         *time.Time               `json:"due_date,omitempty"`
	Verification    entity.TaskVerification  `json:"verification"`
	LEDGuidance     entity.LEDGuidance       `json:"led_guidance"`

	// 创建者信息
	CreatedBy       string                     `json:"created_by" binding:"required"`

	// 元数据
	Metadata        map[string]interface{}     `json:"metadata,omitempty"`
}

// Validate 验证创建任务请求
func (r *CreateTaskRequest) Validate() error {
	if r.TaskType == "" {
		return fmt.Errorf("task type is required")
	}
	if r.ItemCode == "" {
		return fmt.Errorf("item code is required")
	}
	if r.RequestedQty <= 0 {
		return fmt.Errorf("requested quantity must be greater than 0")
	}
	if r.SourceLocation.TrayID == "" {
		return fmt.Errorf("source tray ID is required")
	}
	if r.WorkStation == "" {
		return fmt.Errorf("work station is required")
	}
	if r.CreatedBy == "" {
		return fmt.Errorf("created by is required")
	}
	return nil
}

// UpdateTaskRequest 更新任务请求
type UpdateTaskRequest struct {
	Priority        *entity.TaskPriority       `json:"priority,omitempty"`
	Instructions    *string                    `json:"instructions,omitempty"`
	EstimatedTime   *int                       `json:"estimated_time,omitempty"`
	DueDate         *time.Time                 `json:"due_date,omitempty"`
	Metadata        map[string]interface{}     `json:"metadata,omitempty"`
}

// CompleteTaskRequest 完成任务请求
type CompleteTaskRequest struct {
	ActualQty        int                        `json:"actual_qty" binding:"required,min=0"`
	Notes            string                     `json:"notes"`
	OperatorID       string                     `json:"operator_id" binding:"required"`
	VerificationData map[string]interface{}     `json:"verification_data,omitempty"`
}

// CreateQueueRequest 创建队列请求
type CreateQueueRequest struct {
	Name           string             `json:"name" binding:"required"`
	QueueType      entity.QueueType   `json:"queue_type" binding:"required"`
	Priority       int                `json:"priority" binding:"required,min=1"`
	MaxConcurrency int                `json:"max_concurrency" binding:"required,min=1"`
	WorkStation    string             `json:"work_station" binding:"required"`
}

// UpdateQueueRequest 更新队列请求
type UpdateQueueRequest struct {
	Name           *string                 `json:"name,omitempty"`
	Priority       *int                    `json:"priority,omitempty"`
	MaxConcurrency *int                    `json:"max_concurrency,omitempty"`
	Status         *entity.QueueStatus     `json:"status,omitempty"`
}

// StartExecutionRequest 开始执行请求
type StartExecutionRequest struct {
	ExecutionStep int                        `json:"execution_step" binding:"required,min=1"`
	StepName      string                     `json:"step_name" binding:"required"`
	StepType      entity.ExecutionStepType   `json:"step_type" binding:"required"`
	OperatorID    string                     `json:"operator_id" binding:"required"`
}

// UpdateExecutionRequest 更新执行请求
type UpdateExecutionRequest struct {
	Status        *entity.ExecutionStatus    `json:"status,omitempty"`
	ErrorMessage  *string                    `json:"error_message,omitempty"`
	Metadata      map[string]interface{}     `json:"metadata,omitempty"`
}

// AssignTasksRequest 批量分配任务请求
type AssignTasksRequest struct {
	OperatorID    string   `json:"operator_id" binding:"required"`
	TaskIDs       []string `json:"task_ids,omitempty"`
	MaxTasks      int      `json:"max_tasks" binding:"min=1"`
	WorkStation   string   `json:"work_station,omitempty"`
}

// BatchCreateTasksRequest 批量创建任务请求
type BatchCreateTasksRequest struct {
	Tasks []CreateTaskRequest `json:"tasks" binding:"required,min=1"`
}

// TaskQueryRequest 任务查询请求
type TaskQueryRequest struct {
	// 基础过滤
	TaskType     *entity.TaskType     `json:"task_type,omitempty"`
	Status       *entity.TaskStatus   `json:"status,omitempty"`
	Priority     *entity.TaskPriority `json:"priority,omitempty"`
	WorkStation  *string              `json:"work_station,omitempty"`
	OperatorID   *string              `json:"operator_id,omitempty"`

	// 关联信息过滤
	OrderID      *string `json:"order_id,omitempty"`
	WaveID       *string `json:"wave_id,omitempty"`

	// 物料信息过滤
	ItemCode     *string `json:"item_code,omitempty"`

	// 时间范围过滤
	CreatedAfter    *time.Time `json:"created_after,omitempty"`
	CreatedBefore   *time.Time `json:"created_before,omitempty"`
	DueBefore       *time.Time `json:"due_before,omitempty"`

	// 特殊条件
	IsOverdue       *bool `json:"is_overdue,omitempty"`
	IsAssigned      *bool `json:"is_assigned,omitempty"`

	// 分页
	Page         int    `json:"page" binding:"min=1"`
	Size         int    `json:"size" binding:"min=1,max=100"`

	// 排序
	SortBy       string `json:"sort_by,omitempty"`
	SortOrder    string `json:"sort_order,omitempty"` // asc, desc
}

// SetDefaults 设置默认值
func (r *TaskQueryRequest) SetDefaults() {
	if r.Page == 0 {
		r.Page = 1
	}
	if r.Size == 0 {
		r.Size = 20
	}
	if r.SortBy == "" {
		r.SortBy = "priority"
	}
	if r.SortOrder == "" {
		r.SortOrder = "desc"
	}
}

// StatisticsRequest 统计请求
type StatisticsRequest struct {
	StartTime   *time.Time `json:"start_time,omitempty"`
	EndTime     *time.Time `json:"end_time,omitempty"`
	WorkStation *string    `json:"work_station,omitempty"`
	OperatorID  *string    `json:"operator_id,omitempty"`
}

// PerformanceQueryRequest 性能查询请求
type PerformanceQueryRequest struct {
	StartTime   time.Time `json:"start_time" binding:"required"`
	EndTime     time.Time `json:"end_time" binding:"required"`
	WorkStation *string   `json:"work_station,omitempty"`
	OperatorID  *string   `json:"operator_id,omitempty"`
	Granularity string    `json:"granularity,omitempty"` // hour, day, week, month
}

// SetDefaults 设置默认值
func (r *PerformanceQueryRequest) SetDefaults() {
	if r.Granularity == "" {
		r.Granularity = "day"
	}
}

// TaskActionRequest 任务操作请求
type TaskActionRequest struct {
	Action     string `json:"action" binding:"required"`      // start, pause, resume, complete, fail, cancel
	OperatorID string `json:"operator_id" binding:"required"`
	Reason     string `json:"reason,omitempty"`
	Notes      string `json:"notes,omitempty"`
	ActualQty  *int   `json:"actual_qty,omitempty"`
}

// BulkTaskActionRequest 批量任务操作请求
type BulkTaskActionRequest struct {
	TaskIDs    []string `json:"task_ids" binding:"required,min=1"`
	Action     string   `json:"action" binding:"required"`
	OperatorID string   `json:"operator_id" binding:"required"`
	Reason     string   `json:"reason,omitempty"`
}

// LEDGuidanceRequest LED指引请求
type LEDGuidanceRequest struct {
	Enabled      bool   `json:"enabled"`
	LEDColor     string `json:"led_color"`     // 红、绿、蓝、黄
	BlinkPattern string `json:"blink_pattern"` // 常亮、慢闪、快闪
	DisplayText  string `json:"display_text"`
	AudioSignal  bool   `json:"audio_signal"`
	Duration     int    `json:"duration"`      // 持续时间(秒)
}

// TaskScheduleRequest 任务调度请求
type TaskScheduleRequest struct {
	TaskIDs      []string   `json:"task_ids" binding:"required,min=1"`
	ScheduledAt  time.Time  `json:"scheduled_at" binding:"required"`
	Priority     *entity.TaskPriority `json:"priority,omitempty"`
	WorkStation  *string    `json:"work_station,omitempty"`
}

// TaskReportRequest 任务报告请求
type TaskReportRequest struct {
	StartTime    time.Time `json:"start_time" binding:"required"`
	EndTime      time.Time `json:"end_time" binding:"required"`
	ReportType   string    `json:"report_type" binding:"required"` // summary, detailed, performance
	WorkStation  *string   `json:"work_station,omitempty"`
	OperatorID   *string   `json:"operator_id,omitempty"`
	Format       string    `json:"format,omitempty"`               // json, csv, excel
}

// SetDefaults 设置默认值
func (r *TaskReportRequest) SetDefaults() {
	if r.Format == "" {
		r.Format = "json"
	}
}