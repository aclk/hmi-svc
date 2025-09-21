package service

import (
	"context"
	"fmt"
	"time"

	taskentity "go-backend/internal/domain/task/entity"
	workflowentity "go-backend/internal/domain/workflow/entity"
)

// 请求类型定义

// CreatePickWorkflowRequest 创建拣货工作流请求
type CreatePickWorkflowRequest struct {
	OrderID             string                              `json:"order_id" binding:"required"`
	WaveID              *string                             `json:"wave_id,omitempty"`
	Priority            workflowentity.WorkflowPriority     `json:"priority" binding:"required"`
	WorkStation         string                              `json:"work_station" binding:"required"`
	PickItems           []PickItemRequest                   `json:"pick_items" binding:"required,min=1"`
	EstimatedDuration   int                                 `json:"estimated_duration"`
	RequireVerification bool                                `json:"require_verification"`
	QualityCheckPoints  []workflowentity.QualityCheckPoint  `json:"quality_check_points,omitempty"`
	CreatedBy           string                              `json:"created_by" binding:"required"`
	Metadata            map[string]interface{}              `json:"metadata,omitempty"`
}

// PickItemRequest 拣货物料请求
type PickItemRequest struct {
	ItemCode         string                             `json:"item_code" binding:"required"`
	ItemName         string                             `json:"item_name" binding:"required"`
	ItemBarcode      string                             `json:"item_barcode"`
	RequestedQty     int                                `json:"requested_qty" binding:"required,min=1"`
	UnitOfMeasure    string                             `json:"unit_of_measure" binding:"required"`
	SourceLocation   taskentity.TaskLocation            `json:"source_location" binding:"required"`
	TargetContainer  workflowentity.TargetContainer     `json:"target_container" binding:"required"`
	Instructions     string                             `json:"instructions"`
	EstimatedTime    int                                `json:"estimated_time"`
	Verification     workflowentity.PickVerification    `json:"verification"`
	LEDGuidance      taskentity.LEDGuidance             `json:"led_guidance"`
}

// CreatePutWorkflowRequest 创建上架工作流请求
type CreatePutWorkflowRequest struct {
	ReceiptID           string                              `json:"receipt_id" binding:"required"`
	WaveID              *string                             `json:"wave_id,omitempty"`
	Priority            workflowentity.WorkflowPriority     `json:"priority" binding:"required"`
	WorkStation         string                              `json:"work_station" binding:"required"`
	PutItems            []PutItemRequest                    `json:"put_items" binding:"required,min=1"`
	EstimatedDuration   int                                 `json:"estimated_duration"`
	RequireVerification bool                                `json:"require_verification"`
	QualityCheckPoints  []workflowentity.QualityCheckPoint  `json:"quality_check_points,omitempty"`
	CreatedBy           string                              `json:"created_by" binding:"required"`
	Metadata            map[string]interface{}              `json:"metadata,omitempty"`
}

// PutItemRequest 上架物料请求
type PutItemRequest struct {
	ItemCode         string                             `json:"item_code" binding:"required"`
	ItemName         string                             `json:"item_name" binding:"required"`
	ItemBarcode      string                             `json:"item_barcode"`
	RequestedQty     int                                `json:"requested_qty" binding:"required,min=1"`
	UnitOfMeasure    string                             `json:"unit_of_measure" binding:"required"`
	SourceContainer  workflowentity.SourceContainer     `json:"source_container" binding:"required"`
	TargetLocation   taskentity.TaskLocation            `json:"target_location" binding:"required"`
	StorageStrategy  workflowentity.StorageStrategy     `json:"storage_strategy"`
	PlacementRules   []workflowentity.PlacementRule     `json:"placement_rules,omitempty"`
	Instructions     string                             `json:"instructions"`
	EstimatedTime    int                                `json:"estimated_time"`
	Verification     workflowentity.PutVerification     `json:"verification"`
	LEDGuidance      taskentity.LEDGuidance             `json:"led_guidance"`
}

// CompletePickStepRequest 完成拣货步骤请求
type CompletePickStepRequest struct {
	PickedQty        int                                `json:"picked_qty" binding:"required,min=0"`
	Verification     *workflowentity.PickVerification   `json:"verification,omitempty"`
	Notes            string                             `json:"notes,omitempty"`
	VerificationData map[string]interface{}             `json:"verification_data,omitempty"`
}

// CompletePutStepRequest 完成上架步骤请求
type CompletePutStepRequest struct {
	PutQty           int                                `json:"put_qty" binding:"required,min=0"`
	ActualLocation   *taskentity.TaskLocation               `json:"actual_location,omitempty"`
	Verification     *workflowentity.PutVerification    `json:"verification,omitempty"`
	Notes            string                             `json:"notes,omitempty"`
	VerificationData map[string]interface{}             `json:"verification_data,omitempty"`
}

// ReportExceptionRequest 报告异常请求
type ReportExceptionRequest struct {
	Type        workflowentity.ExceptionType      `json:"type" binding:"required"`
	Severity    workflowentity.ExceptionSeverity  `json:"severity" binding:"required"`
	Message     string                            `json:"message" binding:"required"`
	StepID      *string                           `json:"step_id,omitempty"`
	ItemCode    *string                           `json:"item_code,omitempty"`
	Location    *taskentity.TaskLocation              `json:"location,omitempty"`
	ReportedBy  string                            `json:"reported_by" binding:"required"`
	Metadata    map[string]interface{}            `json:"metadata,omitempty"`
}

// 响应类型定义

// WorkflowInfo 工作流信息
type WorkflowInfo struct {
	ID                string     `json:"id"`
	WorkflowNumber    string     `json:"workflow_number"`
	Type              string     `json:"type"` // pick, put
	Status            string     `json:"status"`
	Priority          int        `json:"priority"`
	OperatorID        *string    `json:"operator_id,omitempty"`
	Progress          float64    `json:"progress"`
	EstimatedDuration int        `json:"estimated_duration"`
	CreatedAt         time.Time  `json:"created_at"`
}

// WorkflowStatistics 工作流统计
type WorkflowStatistics struct {
	TotalWorkflows        int64     `json:"total_workflows"`
	CompletedWorkflows    int64     `json:"completed_workflows"`
	InProgressWorkflows   int64     `json:"in_progress_workflows"`
	PausedWorkflows       int64     `json:"paused_workflows"`
	FailedWorkflows       int64     `json:"failed_workflows"`
	CancelledWorkflows    int64     `json:"cancelled_workflows"`

	AverageCompletionTime float64   `json:"average_completion_time"` // 秒
	CompletionRate        float64   `json:"completion_rate"`         // 百分比
	FailureRate           float64   `json:"failure_rate"`            // 百分比

	PickWorkflows         int64     `json:"pick_workflows"`
	PutWorkflows          int64     `json:"put_workflows"`

	CreatedAt             time.Time `json:"created_at"`
}

// OperatorWorkflowPerformance 操作员工作流绩效
type OperatorWorkflowPerformance struct {
	OperatorID         string    `json:"operator_id"`
	OperatorName       string    `json:"operator_name"`
	TimePeriod         string    `json:"time_period"`

	TotalWorkflows     int64     `json:"total_workflows"`
	CompletedWorkflows int64     `json:"completed_workflows"`
	FailedWorkflows    int64     `json:"failed_workflows"`

	CompletionRate     float64   `json:"completion_rate"`     // 百分比
	AverageTime        float64   `json:"average_time"`        // 秒
	WorkflowsPerHour   float64   `json:"workflows_per_hour"`

	TotalSteps         int64     `json:"total_steps"`
	CompletedSteps     int64     `json:"completed_steps"`
	SkippedSteps       int64     `json:"skipped_steps"`
	FailedSteps        int64     `json:"failed_steps"`

	AverageStepTime    float64   `json:"average_step_time"`   // 秒
	StepsPerHour       float64   `json:"steps_per_hour"`

	ErrorCount         int64     `json:"error_count"`
	RetryCount         int64     `json:"retry_count"`
	ErrorRate          float64   `json:"error_rate"`          // 百分比

	WorkingHours       float64   `json:"working_hours"`       // 小时
	EfficiencyScore    float64   `json:"efficiency_score"`    // 综合效率分数

	PickWorkflows      int64     `json:"pick_workflows"`
	PutWorkflows       int64     `json:"put_workflows"`

	CreatedAt          time.Time `json:"created_at"`
}

// WorkflowStatisticsFilter 工作流统计过滤器
type WorkflowStatisticsFilter struct {
	WorkflowType  *string    `json:"workflow_type,omitempty"`  // pick, put
	WorkStation   *string    `json:"work_station,omitempty"`
	OperatorID    *string    `json:"operator_id,omitempty"`
	StartTime     *time.Time `json:"start_time,omitempty"`
	EndTime       *time.Time `json:"end_time,omitempty"`
	Status        *string    `json:"status,omitempty"`
	Priority      *int       `json:"priority,omitempty"`
}

// 仓储接口定义

// PickWorkflowRepository 拣货工作流仓储接口
type PickWorkflowRepository interface {
	// 基础操作
	Create(ctx context.Context, workflow *workflowentity.PickWorkflow) error
	GetByID(ctx context.Context, id string) (*workflowentity.PickWorkflow, error)
	GetByNumber(ctx context.Context, workflowNumber string) (*workflowentity.PickWorkflow, error)
	Update(ctx context.Context, workflow *workflowentity.PickWorkflow) error
	Delete(ctx context.Context, id string) error

	// 查询操作
	GetByOrderID(ctx context.Context, orderID string) ([]*workflowentity.PickWorkflow, error)
	GetByWaveID(ctx context.Context, waveID string) ([]*workflowentity.PickWorkflow, error)
	GetByOperator(ctx context.Context, operatorID string) ([]*workflowentity.PickWorkflow, error)
	GetActiveByWorkStation(ctx context.Context, workStation string) ([]*workflowentity.PickWorkflow, error)
	GetByStatus(ctx context.Context, status workflowentity.WorkflowStatus) ([]*workflowentity.PickWorkflow, error)

	// 分页查询
	ListWithPagination(ctx context.Context, filter PickWorkflowFilter, offset, limit int) ([]*workflowentity.PickWorkflow, int64, error)

	// 统计操作
	GetStatistics(ctx context.Context, filter PickWorkflowFilter) (*WorkflowStatistics, error)
}

// PutWorkflowRepository 上架工作流仓储接口
type PutWorkflowRepository interface {
	// 基础操作
	Create(ctx context.Context, workflow *workflowentity.PutWorkflow) error
	GetByID(ctx context.Context, id string) (*workflowentity.PutWorkflow, error)
	GetByNumber(ctx context.Context, workflowNumber string) (*workflowentity.PutWorkflow, error)
	Update(ctx context.Context, workflow *workflowentity.PutWorkflow) error
	Delete(ctx context.Context, id string) error

	// 查询操作
	GetByReceiptID(ctx context.Context, receiptID string) ([]*workflowentity.PutWorkflow, error)
	GetByWaveID(ctx context.Context, waveID string) ([]*workflowentity.PutWorkflow, error)
	GetByOperator(ctx context.Context, operatorID string) ([]*workflowentity.PutWorkflow, error)
	GetActiveByWorkStation(ctx context.Context, workStation string) ([]*workflowentity.PutWorkflow, error)
	GetByStatus(ctx context.Context, status workflowentity.WorkflowStatus) ([]*workflowentity.PutWorkflow, error)

	// 分页查询
	ListWithPagination(ctx context.Context, filter PutWorkflowFilter, offset, limit int) ([]*workflowentity.PutWorkflow, int64, error)

	// 统计操作
	GetStatistics(ctx context.Context, filter PutWorkflowFilter) (*WorkflowStatistics, error)
}

// 过滤器定义

// PickWorkflowFilter 拣货工作流过滤器
type PickWorkflowFilter struct {
	Status        *workflowentity.WorkflowStatus   `json:"status,omitempty"`
	Priority      *workflowentity.WorkflowPriority `json:"priority,omitempty"`
	WorkStation   *string                          `json:"work_station,omitempty"`
	OperatorID    *string                          `json:"operator_id,omitempty"`
	OrderID       *string                          `json:"order_id,omitempty"`
	WaveID        *string                          `json:"wave_id,omitempty"`
	CreatedAfter  *time.Time                       `json:"created_after,omitempty"`
	CreatedBefore *time.Time                       `json:"created_before,omitempty"`
	SortBy        string                           `json:"sort_by,omitempty"`
	SortOrder     string                           `json:"sort_order,omitempty"`
}

// PutWorkflowFilter 上架工作流过滤器
type PutWorkflowFilter struct {
	Status        *workflowentity.WorkflowStatus   `json:"status,omitempty"`
	Priority      *workflowentity.WorkflowPriority `json:"priority,omitempty"`
	WorkStation   *string                          `json:"work_station,omitempty"`
	OperatorID    *string                          `json:"operator_id,omitempty"`
	ReceiptID     *string                          `json:"receipt_id,omitempty"`
	WaveID        *string                          `json:"wave_id,omitempty"`
	CreatedAfter  *time.Time                       `json:"created_after,omitempty"`
	CreatedBefore *time.Time                       `json:"created_before,omitempty"`
	SortBy        string                           `json:"sort_by,omitempty"`
	SortOrder     string                           `json:"sort_order,omitempty"`
}

// 验证方法

// Validate 验证创建拣货工作流请求
func (r *CreatePickWorkflowRequest) Validate() error {
	if r.OrderID == "" {
		return fmt.Errorf("order ID is required")
	}
	if r.WorkStation == "" {
		return fmt.Errorf("work station is required")
	}
	if len(r.PickItems) == 0 {
		return fmt.Errorf("pick items are required")
	}
	if r.CreatedBy == "" {
		return fmt.Errorf("created by is required")
	}

	for i, item := range r.PickItems {
		if item.ItemCode == "" {
			return fmt.Errorf("item code is required for pick item %d", i+1)
		}
		if item.RequestedQty <= 0 {
			return fmt.Errorf("requested quantity must be greater than 0 for pick item %d", i+1)
		}
		if item.SourceLocation.TrayID == "" {
			return fmt.Errorf("source tray ID is required for pick item %d", i+1)
		}
		if item.TargetContainer.ContainerID == "" {
			return fmt.Errorf("target container ID is required for pick item %d", i+1)
		}
	}

	return nil
}

// Validate 验证创建上架工作流请求
func (r *CreatePutWorkflowRequest) Validate() error {
	if r.ReceiptID == "" {
		return fmt.Errorf("receipt ID is required")
	}
	if r.WorkStation == "" {
		return fmt.Errorf("work station is required")
	}
	if len(r.PutItems) == 0 {
		return fmt.Errorf("put items are required")
	}
	if r.CreatedBy == "" {
		return fmt.Errorf("created by is required")
	}

	for i, item := range r.PutItems {
		if item.ItemCode == "" {
			return fmt.Errorf("item code is required for put item %d", i+1)
		}
		if item.RequestedQty <= 0 {
			return fmt.Errorf("requested quantity must be greater than 0 for put item %d", i+1)
		}
		if item.SourceContainer.ContainerID == "" {
			return fmt.Errorf("source container ID is required for put item %d", i+1)
		}
		if item.TargetLocation.TrayID == "" {
			return fmt.Errorf("target tray ID is required for put item %d", i+1)
		}
	}

	return nil
}