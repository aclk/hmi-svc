package entity

import (
	"fmt"
	"time"

	"go-backend/internal/domain/task/entity"
)

// PickWorkflow 拣货工作流程
type PickWorkflow struct {
	ID                  string                  `json:"id" gorm:"primaryKey"`
	WorkflowNumber      string                  `json:"workflow_number" gorm:"uniqueIndex"`
	OrderID             string                  `json:"order_id" gorm:"index"`
	WaveID              *string                 `json:"wave_id,omitempty" gorm:"index"`
	Priority            WorkflowPriority        `json:"priority"`
	Status              WorkflowStatus          `json:"status"`

	// 操作员信息
	OperatorID          *string                 `json:"operator_id,omitempty"`
	WorkStation         string                  `json:"work_station"`

	// 拣货步骤
	PickSteps           []PickStep              `json:"pick_steps" gorm:"serializer:json"`
	CurrentStepIndex    int                     `json:"current_step_index"`
	TotalSteps          int                     `json:"total_steps"`

	// 进度统计
	CompletedItems      int                     `json:"completed_items"`
	TotalItems          int                     `json:"total_items"`
	CompletedQty        int                     `json:"completed_qty"`
	TotalQty            int                     `json:"total_qty"`

	// 时间信息
	CreatedAt           time.Time               `json:"created_at"`
	StartedAt           *time.Time              `json:"started_at,omitempty"`
	CompletedAt         *time.Time              `json:"completed_at,omitempty"`
	EstimatedDuration   int                     `json:"estimated_duration"` // 预计用时(秒)
	ActualDuration      *int                    `json:"actual_duration,omitempty"` // 实际用时(秒)

	// 验证和质量控制
	RequireVerification bool                    `json:"require_verification"`
	VerificationData    map[string]interface{}  `json:"verification_data,omitempty" gorm:"serializer:json"`
	QualityCheckPoints  []QualityCheckPoint     `json:"quality_check_points" gorm:"serializer:json"`

	// 异常处理
	Exceptions          []WorkflowException     `json:"exceptions" gorm:"serializer:json"`
	RetryCount          int                     `json:"retry_count"`

	// 元数据
	CreatedBy           string                  `json:"created_by"`
	UpdatedAt           time.Time               `json:"updated_at"`
	Version             int                     `json:"version"`
	Metadata            map[string]interface{}  `json:"metadata,omitempty" gorm:"serializer:json"`
}

// PickStep 拣货步骤
type PickStep struct {
	StepID              string                  `json:"step_id"`
	TaskID              string                  `json:"task_id"` // 关联的任务ID
	Sequence            int                     `json:"sequence"`
	Status              StepStatus              `json:"status"`

	// 物料信息
	ItemCode            string                  `json:"item_code"`
	ItemName            string                  `json:"item_name"`
	ItemBarcode         string                  `json:"item_barcode"`
	RequestedQty        int                     `json:"requested_qty"`
	PickedQty           int                     `json:"picked_qty"`
	UnitOfMeasure       string                  `json:"unit_of_measure"`

	// 位置信息
	SourceLocation      entity.TaskLocation     `json:"source_location"`
	TargetContainer     TargetContainer         `json:"target_container"`

	// LED指引
	LEDGuidance         entity.LEDGuidance      `json:"led_guidance"`

	// 验证要求
	Verification        PickVerification        `json:"verification"`

	// 时间信息
	StartedAt           *time.Time              `json:"started_at,omitempty"`
	CompletedAt         *time.Time              `json:"completed_at,omitempty"`
	Duration            *int                    `json:"duration,omitempty"` // 毫秒

	// 操作结果
	ActualBarcode       string                  `json:"actual_barcode,omitempty"`
	Photos              []string                `json:"photos,omitempty"`
	Notes               string                  `json:"notes,omitempty"`
	ErrorMessage        string                  `json:"error_message,omitempty"`
}

// TargetContainer 目标容器
type TargetContainer struct {
	ContainerID         string                  `json:"container_id"`
	ContainerType       ContainerType           `json:"container_type"`
	ContainerBarcode    string                  `json:"container_barcode"`
	Position            string                  `json:"position"`
	Capacity            int                     `json:"capacity"`
	CurrentLoad         int                     `json:"current_load"`
	Coordinates         entity.Coordinates      `json:"coordinates"`
}

// PickVerification 拣货验证
type PickVerification struct {
	BarcodeRequired     bool                    `json:"barcode_required"`
	PhotoRequired       bool                    `json:"photo_required"`
	WeightCheck         bool                    `json:"weight_check"`
	DimensionCheck      bool                    `json:"dimension_check"`
	ExpiryDateCheck     bool                    `json:"expiry_date_check"`
	SerialNumberCheck   bool                    `json:"serial_number_check"`

	// 验证结果
	VerifiedAt          *time.Time              `json:"verified_at,omitempty"`
	VerifiedBy          *string                 `json:"verified_by,omitempty"`
	VerificationResult  map[string]interface{}  `json:"verification_result,omitempty"`
}

// QualityCheckPoint 质量检查点
type QualityCheckPoint struct {
	CheckID             string                  `json:"check_id"`
	CheckType           QualityCheckType        `json:"check_type"`
	Description         string                  `json:"description"`
	Required            bool                    `json:"required"`
	Status              CheckStatus             `json:"status"`

	// 检查标准
	Standards           map[string]interface{}  `json:"standards,omitempty"`
	ToleranceRange      map[string]float64      `json:"tolerance_range,omitempty"`

	// 检查结果
	CheckedAt           *time.Time              `json:"checked_at,omitempty"`
	CheckedBy           *string                 `json:"checked_by,omitempty"`
	Result              CheckResult             `json:"result"`
	Measurements        map[string]float64      `json:"measurements,omitempty"`
	Photos              []string                `json:"photos,omitempty"`
	Notes               string                  `json:"notes,omitempty"`
}

// WorkflowException 工作流异常
type WorkflowException struct {
	ExceptionID         string                  `json:"exception_id"`
	Type                ExceptionType           `json:"type"`
	Severity            ExceptionSeverity       `json:"severity"`
	Message             string                  `json:"message"`

	// 异常上下文
	StepID              *string                 `json:"step_id,omitempty"`
	ItemCode            *string                 `json:"item_code,omitempty"`
	Location            *entity.TaskLocation    `json:"location,omitempty"`

	// 处理信息
	Status              ExceptionStatus         `json:"status"`
	Resolution          string                  `json:"resolution,omitempty"`
	ResolvedBy          *string                 `json:"resolved_by,omitempty"`
	ResolvedAt          *time.Time              `json:"resolved_at,omitempty"`

	// 时间信息
	OccurredAt          time.Time               `json:"occurred_at"`
	ReportedBy          string                  `json:"reported_by"`

	// 附加信息
	Metadata            map[string]interface{}  `json:"metadata,omitempty"`
}

// 枚举类型定义

// WorkflowPriority 工作流优先级
type WorkflowPriority int

const (
	WorkflowPriorityLow      WorkflowPriority = 1 // 低优先级
	WorkflowPriorityNormal   WorkflowPriority = 3 // 普通优先级
	WorkflowPriorityHigh     WorkflowPriority = 5 // 高优先级
	WorkflowPriorityUrgent   WorkflowPriority = 7 // 紧急
	WorkflowPriorityCritical WorkflowPriority = 9 // 临界
)

// WorkflowStatus 工作流状态
type WorkflowStatus string

const (
	WorkflowStatusCreated    WorkflowStatus = "created"     // 已创建
	WorkflowStatusAssigned   WorkflowStatus = "assigned"    // 已分配
	WorkflowStatusInProgress WorkflowStatus = "in_progress" // 进行中
	WorkflowStatusPaused     WorkflowStatus = "paused"      // 暂停
	WorkflowStatusCompleted  WorkflowStatus = "completed"   // 已完成
	WorkflowStatusFailed     WorkflowStatus = "failed"      // 失败
	WorkflowStatusCancelled  WorkflowStatus = "cancelled"   // 已取消
)

// StepStatus 步骤状态
type StepStatus string

const (
	StepStatusPending    StepStatus = "pending"    // 等待中
	StepStatusActive     StepStatus = "active"     // 活跃中
	StepStatusCompleted  StepStatus = "completed"  // 已完成
	StepStatusSkipped    StepStatus = "skipped"    // 已跳过
	StepStatusFailed     StepStatus = "failed"     // 失败
)

// ContainerType 容器类型
type ContainerType string

const (
	ContainerTypeTote    ContainerType = "tote"    // 周转箱
	ContainerTypeCarton  ContainerType = "carton"  // 纸箱
	ContainerTypePallet  ContainerType = "pallet"  // 托盘
	ContainerTypeBag     ContainerType = "bag"     // 袋装
	ContainerTypeCustom  ContainerType = "custom"  // 自定义
)

// QualityCheckType 质量检查类型
type QualityCheckType string

const (
	QualityCheckTypeVisual      QualityCheckType = "visual"      // 目视检查
	QualityCheckTypeWeight      QualityCheckType = "weight"      // 重量检查
	QualityCheckTypeDimension   QualityCheckType = "dimension"   // 尺寸检查
	QualityCheckTypeBarcode     QualityCheckType = "barcode"     // 条码检查
	QualityCheckTypeExpiry      QualityCheckType = "expiry"      // 有效期检查
	QualityCheckTypeSerial      QualityCheckType = "serial"      // 序列号检查
	QualityCheckTypeCustom      QualityCheckType = "custom"      // 自定义检查
)

// CheckStatus 检查状态
type CheckStatus string

const (
	CheckStatusPending   CheckStatus = "pending"   // 待检查
	CheckStatusPassed    CheckStatus = "passed"    // 通过
	CheckStatusFailed    CheckStatus = "failed"    // 失败
	CheckStatusSkipped   CheckStatus = "skipped"   // 跳过
)

// CheckResult 检查结果
type CheckResult string

const (
	CheckResultPass     CheckResult = "pass"     // 通过
	CheckResultFail     CheckResult = "fail"     // 失败
	CheckResultWarning  CheckResult = "warning"  // 警告
	CheckResultNA       CheckResult = "na"       // 不适用
)

// ExceptionType 异常类型
type ExceptionType string

const (
	ExceptionTypeItemMissing     ExceptionType = "item_missing"     // 物料缺失
	ExceptionTypeItemDamaged     ExceptionType = "item_damaged"     // 物料损坏
	ExceptionTypeQtyMismatch     ExceptionType = "qty_mismatch"     // 数量不符
	ExceptionTypeBarcodeError    ExceptionType = "barcode_error"    // 条码错误
	ExceptionTypeLocationError   ExceptionType = "location_error"   // 位置错误
	ExceptionTypeSystemError     ExceptionType = "system_error"     // 系统错误
	ExceptionTypeOperatorError   ExceptionType = "operator_error"   // 操作员错误
	ExceptionTypeEquipmentError  ExceptionType = "equipment_error"  // 设备错误
)

// ExceptionSeverity 异常严重程度
type ExceptionSeverity string

const (
	ExceptionSeverityLow      ExceptionSeverity = "low"      // 低
	ExceptionSeverityMedium   ExceptionSeverity = "medium"   // 中
	ExceptionSeverityHigh     ExceptionSeverity = "high"     // 高
	ExceptionSeverityCritical ExceptionSeverity = "critical" // 临界
)

// ExceptionStatus 异常状态
type ExceptionStatus string

const (
	ExceptionStatusOpen      ExceptionStatus = "open"      // 开放
	ExceptionStatusInProgress ExceptionStatus = "in_progress" // 处理中
	ExceptionStatusResolved  ExceptionStatus = "resolved"  // 已解决
	ExceptionStatusClosed    ExceptionStatus = "closed"    // 已关闭
)

// 业务方法

// Start 开始工作流
func (w *PickWorkflow) Start(operatorID string) error {
	if w.Status != WorkflowStatusAssigned {
		return fmt.Errorf("workflow %s cannot be started, current status: %s", w.ID, w.Status)
	}

	w.Status = WorkflowStatusInProgress
	w.OperatorID = &operatorID
	now := time.Now()
	w.StartedAt = &now
	w.UpdatedAt = now
	w.Version++

	// 激活第一个步骤
	if len(w.PickSteps) > 0 {
		w.PickSteps[0].Status = StepStatusActive
		w.CurrentStepIndex = 0
	}

	return nil
}

// CompleteStep 完成当前步骤
func (w *PickWorkflow) CompleteStep(stepID string, pickedQty int, verification *PickVerification) error {
	if w.Status != WorkflowStatusInProgress {
		return fmt.Errorf("workflow %s is not in progress", w.ID)
	}

	// 查找步骤
	stepIndex := -1
	for i, step := range w.PickSteps {
		if step.StepID == stepID {
			stepIndex = i
			break
		}
	}

	if stepIndex == -1 {
		return fmt.Errorf("step %s not found in workflow %s", stepID, w.ID)
	}

	if stepIndex != w.CurrentStepIndex {
		return fmt.Errorf("step %s is not the current active step", stepID)
	}

	// 完成当前步骤
	step := &w.PickSteps[stepIndex]
	step.Status = StepStatusCompleted
	step.PickedQty = pickedQty
	now := time.Now()
	step.CompletedAt = &now

	if step.StartedAt != nil {
		duration := int(now.Sub(*step.StartedAt).Milliseconds())
		step.Duration = &duration
	}

	if verification != nil {
		step.Verification = *verification
	}

	// 更新进度
	w.CompletedItems++
	w.CompletedQty += pickedQty

	// 移动到下一步骤
	if stepIndex < len(w.PickSteps)-1 {
		w.CurrentStepIndex++
		w.PickSteps[w.CurrentStepIndex].Status = StepStatusActive
		stepStartTime := time.Now()
		w.PickSteps[w.CurrentStepIndex].StartedAt = &stepStartTime
	} else {
		// 所有步骤完成，完成工作流
		return w.Complete()
	}

	w.UpdatedAt = now
	w.Version++
	return nil
}

// SkipStep 跳过当前步骤
func (w *PickWorkflow) SkipStep(stepID, reason string) error {
	if w.Status != WorkflowStatusInProgress {
		return fmt.Errorf("workflow %s is not in progress", w.ID)
	}

	stepIndex := w.CurrentStepIndex
	if stepIndex >= len(w.PickSteps) || w.PickSteps[stepIndex].StepID != stepID {
		return fmt.Errorf("step %s is not the current active step", stepID)
	}

	// 跳过当前步骤
	step := &w.PickSteps[stepIndex]
	step.Status = StepStatusSkipped
	step.Notes = reason
	now := time.Now()
	step.CompletedAt = &now

	// 移动到下一步骤
	if stepIndex < len(w.PickSteps)-1 {
		w.CurrentStepIndex++
		w.PickSteps[w.CurrentStepIndex].Status = StepStatusActive
		stepStartTime := time.Now()
		w.PickSteps[w.CurrentStepIndex].StartedAt = &stepStartTime
	} else {
		// 所有步骤完成，完成工作流
		return w.Complete()
	}

	w.UpdatedAt = now
	w.Version++
	return nil
}

// Pause 暂停工作流
func (w *PickWorkflow) Pause(reason string) error {
	if w.Status != WorkflowStatusInProgress {
		return fmt.Errorf("workflow %s cannot be paused, current status: %s", w.ID, w.Status)
	}

	w.Status = WorkflowStatusPaused
	w.UpdatedAt = time.Now()
	w.Version++

	// 记录暂停原因为异常
	exception := WorkflowException{
		ExceptionID: fmt.Sprintf("pause-%d", time.Now().Unix()),
		Type:        ExceptionTypeOperatorError,
		Severity:    ExceptionSeverityLow,
		Message:     reason,
		Status:      ExceptionStatusOpen,
		OccurredAt:  time.Now(),
		ReportedBy:  *w.OperatorID,
	}
	w.Exceptions = append(w.Exceptions, exception)

	return nil
}

// Resume 恢复工作流
func (w *PickWorkflow) Resume(operatorID string) error {
	if w.Status != WorkflowStatusPaused {
		return fmt.Errorf("workflow %s cannot be resumed, current status: %s", w.ID, w.Status)
	}

	w.Status = WorkflowStatusInProgress
	w.OperatorID = &operatorID
	w.UpdatedAt = time.Now()
	w.Version++

	return nil
}

// Complete 完成工作流
func (w *PickWorkflow) Complete() error {
	w.Status = WorkflowStatusCompleted
	now := time.Now()
	w.CompletedAt = &now
	w.UpdatedAt = now

	// 计算实际用时
	if w.StartedAt != nil {
		duration := int(now.Sub(*w.StartedAt).Seconds())
		w.ActualDuration = &duration
	}

	w.Version++
	return nil
}

// AddException 添加异常
func (w *PickWorkflow) AddException(exceptionType ExceptionType, severity ExceptionSeverity, message string, stepID *string) error {
	exception := WorkflowException{
		ExceptionID: fmt.Sprintf("exc-%d", time.Now().UnixNano()),
		Type:        exceptionType,
		Severity:    severity,
		Message:     message,
		StepID:      stepID,
		Status:      ExceptionStatusOpen,
		OccurredAt:  time.Now(),
		ReportedBy:  *w.OperatorID,
	}

	w.Exceptions = append(w.Exceptions, exception)
	w.UpdatedAt = time.Now()
	w.Version++

	return nil
}

// ResolveException 解决异常
func (w *PickWorkflow) ResolveException(exceptionID, resolution, resolvedBy string) error {
	for i := range w.Exceptions {
		if w.Exceptions[i].ExceptionID == exceptionID {
			w.Exceptions[i].Status = ExceptionStatusResolved
			w.Exceptions[i].Resolution = resolution
			w.Exceptions[i].ResolvedBy = &resolvedBy
			now := time.Now()
			w.Exceptions[i].ResolvedAt = &now
			w.UpdatedAt = now
			w.Version++
			return nil
		}
	}

	return fmt.Errorf("exception %s not found", exceptionID)
}

// GetProgress 获取进度百分比
func (w *PickWorkflow) GetProgress() float64 {
	if w.TotalItems == 0 {
		return 0
	}
	return float64(w.CompletedItems) / float64(w.TotalItems) * 100
}

// GetCurrentStep 获取当前步骤
func (w *PickWorkflow) GetCurrentStep() *PickStep {
	if w.CurrentStepIndex >= 0 && w.CurrentStepIndex < len(w.PickSteps) {
		return &w.PickSteps[w.CurrentStepIndex]
	}
	return nil
}

// GetPendingExceptions 获取待处理异常
func (w *PickWorkflow) GetPendingExceptions() []WorkflowException {
	var pending []WorkflowException
	for _, exception := range w.Exceptions {
		if exception.Status == ExceptionStatusOpen || exception.Status == ExceptionStatusInProgress {
			pending = append(pending, exception)
		}
	}
	return pending
}

// HasCriticalExceptions 检查是否有严重异常
func (w *PickWorkflow) HasCriticalExceptions() bool {
	for _, exception := range w.Exceptions {
		if exception.Severity == ExceptionSeverityCritical &&
		   (exception.Status == ExceptionStatusOpen || exception.Status == ExceptionStatusInProgress) {
			return true
		}
	}
	return false
}

// ActivateLEDGuidance 激活当前步骤的LED指引
func (w *PickWorkflow) ActivateLEDGuidance() error {
	currentStep := w.GetCurrentStep()
	if currentStep == nil {
		return fmt.Errorf("no active step to activate LED guidance")
	}

	currentStep.LEDGuidance.Enabled = true
	now := time.Now()
	currentStep.LEDGuidance.StartedAt = &now
	w.UpdatedAt = now
	w.Version++

	return nil
}

// Validate 验证工作流数据
func (w *PickWorkflow) Validate() error {
	if w.OrderID == "" {
		return fmt.Errorf("order ID is required")
	}
	if w.WorkStation == "" {
		return fmt.Errorf("work station is required")
	}
	if len(w.PickSteps) == 0 {
		return fmt.Errorf("pick steps are required")
	}
	if w.TotalSteps != len(w.PickSteps) {
		return fmt.Errorf("total steps mismatch")
	}
	return nil
}