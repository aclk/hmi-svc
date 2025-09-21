package repository

import (
	"context"
	"time"

	"go-backend/internal/domain/task/entity"
)

// TaskRepository 任务仓储接口
type TaskRepository interface {
	// 基础 CRUD 操作
	Create(ctx context.Context, task *entity.Task) error
	GetByID(ctx context.Context, id string) (*entity.Task, error)
	GetByTaskNumber(ctx context.Context, taskNumber string) (*entity.Task, error)
	Update(ctx context.Context, task *entity.Task) error
	Delete(ctx context.Context, id string) error

	// 批量操作
	CreateBatch(ctx context.Context, tasks []*entity.Task) error
	GetByIDs(ctx context.Context, ids []string) ([]*entity.Task, error)
	UpdateBatch(ctx context.Context, tasks []*entity.Task) error

	// 查询操作
	List(ctx context.Context, filter TaskFilter) ([]*entity.Task, error)
	Count(ctx context.Context, filter TaskFilter) (int64, error)
	ListWithPagination(ctx context.Context, filter TaskFilter, offset, limit int) ([]*entity.Task, int64, error)

	// 状态查询
	GetByStatus(ctx context.Context, status entity.TaskStatus) ([]*entity.Task, error)
	GetByStatusAndWorkStation(ctx context.Context, status entity.TaskStatus, workStation string) ([]*entity.Task, error)
	GetByOperator(ctx context.Context, operatorID string) ([]*entity.Task, error)
	GetAssignedTasks(ctx context.Context, operatorID string) ([]*entity.Task, error)

	// 优先级和调度查询
	GetByPriority(ctx context.Context, priority entity.TaskPriority) ([]*entity.Task, error)
	GetPendingTasksByPriority(ctx context.Context, workStation string) ([]*entity.Task, error)
	GetOverdueTasks(ctx context.Context) ([]*entity.Task, error)
	GetTasksInTimeRange(ctx context.Context, start, end time.Time) ([]*entity.Task, error)

	// 工作站查询
	GetByWorkStation(ctx context.Context, workStation string) ([]*entity.Task, error)
	GetActiveTasksByWorkStation(ctx context.Context, workStation string) ([]*entity.Task, error)

	// 位置查询
	GetBySourceLocation(ctx context.Context, trayID, unitID string) ([]*entity.Task, error)
	GetByTargetLocation(ctx context.Context, trayID, unitID string) ([]*entity.Task, error)
	GetTasksByLocation(ctx context.Context, trayID string) ([]*entity.Task, error)

	// 订单和批次查询
	GetByOrderID(ctx context.Context, orderID string) ([]*entity.Task, error)
	GetByWaveID(ctx context.Context, waveID string) ([]*entity.Task, error)
	GetByOrderLineID(ctx context.Context, orderLineID string) ([]*entity.Task, error)

	// 统计和分析
	GetTaskStatistics(ctx context.Context, filter TaskFilter) (*TaskStatistics, error)
	GetPerformanceMetrics(ctx context.Context, startTime, endTime time.Time) (*PerformanceMetrics, error)
	GetOperatorPerformance(ctx context.Context, operatorID string, startTime, endTime time.Time) (*OperatorPerformance, error)

	// 队列操作
	GetQueueByID(ctx context.Context, queueID string) (*entity.TaskQueue, error)
	GetQueuesByWorkStation(ctx context.Context, workStation string) ([]*entity.TaskQueue, error)
	GetActiveQueues(ctx context.Context) ([]*entity.TaskQueue, error)
	CreateQueue(ctx context.Context, queue *entity.TaskQueue) error
	UpdateQueue(ctx context.Context, queue *entity.TaskQueue) error
	DeleteQueue(ctx context.Context, queueID string) error

	// 执行记录操作
	CreateExecution(ctx context.Context, execution *entity.TaskExecution) error
	GetExecutionsByTaskID(ctx context.Context, taskID string) ([]*entity.TaskExecution, error)
	GetExecutionsByOperator(ctx context.Context, operatorID string, limit int) ([]*entity.TaskExecution, error)
	UpdateExecution(ctx context.Context, execution *entity.TaskExecution) error
}

// TaskFilter 任务过滤条件
type TaskFilter struct {
	// 基础字段过滤
	TaskType     *entity.TaskType     `json:"task_type,omitempty"`
	Status       *entity.TaskStatus   `json:"status,omitempty"`
	Priority     *entity.TaskPriority `json:"priority,omitempty"`
	WorkStation  *string              `json:"work_station,omitempty"`
	OperatorID   *string              `json:"operator_id,omitempty"`
	AssignedTo   *string              `json:"assigned_to,omitempty"`

	// 关联信息过滤
	OrderID      *string `json:"order_id,omitempty"`
	OrderLineID  *string `json:"order_line_id,omitempty"`
	WaveID       *string `json:"wave_id,omitempty"`

	// 物料信息过滤
	ItemCode     *string `json:"item_code,omitempty"`
	ItemBarcode  *string `json:"item_barcode,omitempty"`

	// 位置信息过滤
	SourceTrayID *string `json:"source_tray_id,omitempty"`
	TargetTrayID *string `json:"target_tray_id,omitempty"`
	Zone         *string `json:"zone,omitempty"`

	// 时间范围过滤
	CreatedAfter    *time.Time `json:"created_after,omitempty"`
	CreatedBefore   *time.Time `json:"created_before,omitempty"`
	ScheduledAfter  *time.Time `json:"scheduled_after,omitempty"`
	ScheduledBefore *time.Time `json:"scheduled_before,omitempty"`
	DueBefore       *time.Time `json:"due_before,omitempty"`

	// 特殊条件
	IsOverdue        *bool `json:"is_overdue,omitempty"`
	IsAssigned       *bool `json:"is_assigned,omitempty"`
	HasVerification  *bool `json:"has_verification,omitempty"`
	HasLEDGuidance   *bool `json:"has_led_guidance,omitempty"`

	// 排序选项
	SortBy    string `json:"sort_by,omitempty"`    // priority, created_at, due_date, etc.
	SortOrder string `json:"sort_order,omitempty"` // asc, desc
}

// TaskStatistics 任务统计信息
type TaskStatistics struct {
	TotalTasks       int64                       `json:"total_tasks"`
	TasksByStatus    map[entity.TaskStatus]int64 `json:"tasks_by_status"`
	TasksByType      map[entity.TaskType]int64   `json:"tasks_by_type"`
	TasksByPriority  map[entity.TaskPriority]int64 `json:"tasks_by_priority"`
	TasksByWorkStation map[string]int64          `json:"tasks_by_work_station"`

	OverdueTasks     int64                       `json:"overdue_tasks"`
	CompletedToday   int64                       `json:"completed_today"`
	AverageTime      float64                     `json:"average_completion_time"` // 秒
	ErrorRate        float64                     `json:"error_rate"`              // 百分比

	CreatedAt        time.Time                   `json:"created_at"`
}

// PerformanceMetrics 性能指标
type PerformanceMetrics struct {
	TimePeriod       string                      `json:"time_period"`
	TotalTasks       int64                       `json:"total_tasks"`
	CompletedTasks   int64                       `json:"completed_tasks"`
	FailedTasks      int64                       `json:"failed_tasks"`
	CancelledTasks   int64                       `json:"cancelled_tasks"`

	CompletionRate   float64                     `json:"completion_rate"`   // 百分比
	FailureRate      float64                     `json:"failure_rate"`      // 百分比
	AverageTime      float64                     `json:"average_time"`      // 秒
	TotalTime        float64                     `json:"total_time"`        // 秒

	TasksPerHour     float64                     `json:"tasks_per_hour"`
	ErrorCount       int64                       `json:"error_count"`
	RetryCount       int64                       `json:"retry_count"`

	OperatorCount    int64                       `json:"operator_count"`
	WorkStationCount int64                       `json:"work_station_count"`

	CreatedAt        time.Time                   `json:"created_at"`
}

// OperatorPerformance 操作员性能指标
type OperatorPerformance struct {
	OperatorID       string                      `json:"operator_id"`
	OperatorName     string                      `json:"operator_name"`
	TimePeriod       string                      `json:"time_period"`

	TotalTasks       int64                       `json:"total_tasks"`
	CompletedTasks   int64                       `json:"completed_tasks"`
	FailedTasks      int64                       `json:"failed_tasks"`

	CompletionRate   float64                     `json:"completion_rate"`   // 百分比
	AverageTime      float64                     `json:"average_time"`      // 秒
	TasksPerHour     float64                     `json:"tasks_per_hour"`

	ErrorCount       int64                       `json:"error_count"`
	RetryCount       int64                       `json:"retry_count"`
	ErrorRate        float64                     `json:"error_rate"`        // 百分比

	WorkingHours     float64                     `json:"working_hours"`     // 小时
	EfficiencyScore  float64                     `json:"efficiency_score"`  // 综合效率分数

	TasksByType      map[entity.TaskType]int64   `json:"tasks_by_type"`

	CreatedAt        time.Time                   `json:"created_at"`
}