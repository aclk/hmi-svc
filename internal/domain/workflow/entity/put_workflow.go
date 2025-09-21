package entity

import (
	"fmt"
	"time"

	"go-backend/internal/domain/task/entity"
)

// PutWorkflow 上架工作流程
type PutWorkflow struct {
	ID                  string                  `json:"id" gorm:"primaryKey"`
	WorkflowNumber      string                  `json:"workflow_number" gorm:"uniqueIndex"`
	ReceiptID           string                  `json:"receipt_id" gorm:"index"`
	WaveID              *string                 `json:"wave_id,omitempty" gorm:"index"`
	Priority            WorkflowPriority        `json:"priority"`
	Status              WorkflowStatus          `json:"status"`

	// 操作员信息
	OperatorID          *string                 `json:"operator_id,omitempty"`
	WorkStation         string                  `json:"work_station"`

	// 上架步骤
	PutSteps            []PutStep               `json:"put_steps" gorm:"serializer:json"`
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

// PutStep 上架步骤
type PutStep struct {
	StepID              string                  `json:"step_id"`
	TaskID              string                  `json:"task_id"` // 关联的任务ID
	Sequence            int                     `json:"sequence"`
	Status              StepStatus              `json:"status"`

	// 物料信息
	ItemCode            string                  `json:"item_code"`
	ItemName            string                  `json:"item_name"`
	ItemBarcode         string                  `json:"item_barcode"`
	RequestedQty        int                     `json:"requested_qty"`
	PutQty              int                     `json:"put_qty"`
	UnitOfMeasure       string                  `json:"unit_of_measure"`

	// 位置信息
	SourceContainer     SourceContainer         `json:"source_container"`
	TargetLocation      entity.TaskLocation     `json:"target_location"`

	// 存储策略
	StorageStrategy     StorageStrategy         `json:"storage_strategy"`
	PlacementRules      []PlacementRule         `json:"placement_rules"`

	// LED指引
	LEDGuidance         entity.LEDGuidance      `json:"led_guidance"`

	// 验证要求
	Verification        PutVerification         `json:"verification"`

	// 时间信息
	StartedAt           *time.Time              `json:"started_at,omitempty"`
	CompletedAt         *time.Time              `json:"completed_at,omitempty"`
	Duration            *int                    `json:"duration,omitempty"` // 毫秒

	// 操作结果
	ActualLocation      *entity.TaskLocation    `json:"actual_location,omitempty"`
	ActualBarcode       string                  `json:"actual_barcode,omitempty"`
	Photos              []string                `json:"photos,omitempty"`
	Notes               string                  `json:"notes,omitempty"`
	ErrorMessage        string                  `json:"error_message,omitempty"`
}

// SourceContainer 源容器
type SourceContainer struct {
	ContainerID         string                  `json:"container_id"`
	ContainerType       ContainerType           `json:"container_type"`
	ContainerBarcode    string                  `json:"container_barcode"`
	Position            string                  `json:"position"`
	CurrentLoad         int                     `json:"current_load"`
	Coordinates         entity.Coordinates      `json:"coordinates"`

	// 容器状态
	Status              ContainerStatus         `json:"status"`
	LastUpdated         time.Time               `json:"last_updated"`
}

// StorageStrategy 存储策略
type StorageStrategy struct {
	StrategyType        StorageStrategyType     `json:"strategy_type"`
	Parameters          map[string]interface{}  `json:"parameters,omitempty"`

	// ABC分类
	ABCCategory         ABCCategory             `json:"abc_category,omitempty"`

	// 先进先出
	FIFORequired        bool                    `json:"fifo_required"`
	ExpiryDate          *time.Time              `json:"expiry_date,omitempty"`

	// 快速通道
	FastMoving          bool                    `json:"fast_moving"`
	AccessFrequency     AccessFrequency         `json:"access_frequency"`

	// 存储限制
	MaxStackHeight      *int                    `json:"max_stack_height,omitempty"`
	WeightLimit         *float64                `json:"weight_limit,omitempty"`
	TemperatureRange    *TemperatureRange       `json:"temperature_range,omitempty"`
	HumidityRange       *HumidityRange          `json:"humidity_range,omitempty"`
}

// PlacementRule 放置规则
type PlacementRule struct {
	RuleID              string                  `json:"rule_id"`
	RuleType            PlacementRuleType       `json:"rule_type"`
	Description         string                  `json:"description"`
	Priority            int                     `json:"priority"`
	Conditions          map[string]interface{}  `json:"conditions,omitempty"`
	Actions             map[string]interface{}  `json:"actions,omitempty"`
	Enabled             bool                    `json:"enabled"`
}

// PutVerification 上架验证
type PutVerification struct {
	LocationRequired    bool                    `json:"location_required"`
	BarcodeRequired     bool                    `json:"barcode_required"`
	PhotoRequired       bool                    `json:"photo_required"`
	WeightCheck         bool                    `json:"weight_check"`
	DimensionCheck      bool                    `json:"dimension_check"`
	StackHeightCheck    bool                    `json:"stack_height_check"`

	// 存储环境检查
	TemperatureCheck    bool                    `json:"temperature_check"`
	HumidityCheck       bool                    `json:"humidity_check"`

	// 兼容性检查
	ItemCompatibility   bool                    `json:"item_compatibility"`
	HazmatCheck         bool                    `json:"hazmat_check"`

	// 验证结果
	VerifiedAt          *time.Time              `json:"verified_at,omitempty"`
	VerifiedBy          *string                 `json:"verified_by,omitempty"`
	VerificationResult  map[string]interface{}  `json:"verification_result,omitempty"`
}

// TemperatureRange 温度范围
type TemperatureRange struct {
	MinTemperature      float64                 `json:"min_temperature"`
	MaxTemperature      float64                 `json:"max_temperature"`
	Unit                string                  `json:"unit"` // Celsius, Fahrenheit
}

// HumidityRange 湿度范围
type HumidityRange struct {
	MinHumidity         float64                 `json:"min_humidity"`
	MaxHumidity         float64                 `json:"max_humidity"`
}

// 新增枚举类型

// ContainerStatus 容器状态
type ContainerStatus string

const (
	ContainerStatusEmpty     ContainerStatus = "empty"     // 空
	ContainerStatusPartial   ContainerStatus = "partial"   // 部分装载
	ContainerStatusFull      ContainerStatus = "full"      // 满载
	ContainerStatusSealed    ContainerStatus = "sealed"    // 已封装
	ContainerStatusDamaged   ContainerStatus = "damaged"   // 损坏
)

// StorageStrategyType 存储策略类型
type StorageStrategyType string

const (
	StorageStrategyRandom    StorageStrategyType = "random"    // 随机存储
	StorageStrategyABC       StorageStrategyType = "abc"       // ABC分类存储
	StorageStrategyFIFO      StorageStrategyType = "fifo"      // 先进先出
	StorageStrategyLIFO      StorageStrategyType = "lifo"      // 后进先出
	StorageStrategyFastZone  StorageStrategyType = "fast_zone" // 快速通道
	StorageStrategyDedicated StorageStrategyType = "dedicated" // 专用存储
)

// ABCCategory ABC分类
type ABCCategory string

const (
	ABCCategoryA    ABCCategory = "A"    // A类物料
	ABCCategoryB    ABCCategory = "B"    // B类物料
	ABCCategoryC    ABCCategory = "C"    // C类物料
)

// AccessFrequency 访问频率
type AccessFrequency string

const (
	AccessFrequencyHigh    AccessFrequency = "high"    // 高频
	AccessFrequencyMedium  AccessFrequency = "medium"  // 中频
	AccessFrequencyLow     AccessFrequency = "low"     // 低频
)

// PlacementRuleType 放置规则类型
type PlacementRuleType string

const (
	PlacementRuleTypeLocation     PlacementRuleType = "location"     // 位置规则
	PlacementRuleTypeCompatibility PlacementRuleType = "compatibility" // 兼容性规则
	PlacementRuleTypeCapacity     PlacementRuleType = "capacity"     // 容量规则
	PlacementRuleTypeEnvironment  PlacementRuleType = "environment"  // 环境规则
	PlacementRuleTypeSafety       PlacementRuleType = "safety"       // 安全规则
)

// 业务方法

// Start 开始上架工作流
func (w *PutWorkflow) Start(operatorID string) error {
	if w.Status != WorkflowStatusAssigned {
		return fmt.Errorf("put workflow %s cannot be started, current status: %s", w.ID, w.Status)
	}

	w.Status = WorkflowStatusInProgress
	w.OperatorID = &operatorID
	now := time.Now()
	w.StartedAt = &now
	w.UpdatedAt = now
	w.Version++

	// 激活第一个步骤
	if len(w.PutSteps) > 0 {
		w.PutSteps[0].Status = StepStatusActive
		w.CurrentStepIndex = 0
		w.PutSteps[0].StartedAt = &now
	}

	return nil
}

// CompleteStep 完成当前上架步骤
func (w *PutWorkflow) CompleteStep(stepID string, putQty int, actualLocation *entity.TaskLocation, verification *PutVerification) error {
	if w.Status != WorkflowStatusInProgress {
		return fmt.Errorf("put workflow %s is not in progress", w.ID)
	}

	// 查找步骤
	stepIndex := -1
	for i, step := range w.PutSteps {
		if step.StepID == stepID {
			stepIndex = i
			break
		}
	}

	if stepIndex == -1 {
		return fmt.Errorf("step %s not found in put workflow %s", stepID, w.ID)
	}

	if stepIndex != w.CurrentStepIndex {
		return fmt.Errorf("step %s is not the current active step", stepID)
	}

	// 完成当前步骤
	step := &w.PutSteps[stepIndex]
	step.Status = StepStatusCompleted
	step.PutQty = putQty
	step.ActualLocation = actualLocation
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
	w.CompletedQty += putQty

	// 移动到下一步骤
	if stepIndex < len(w.PutSteps)-1 {
		w.CurrentStepIndex++
		w.PutSteps[w.CurrentStepIndex].Status = StepStatusActive
		stepStartTime := time.Now()
		w.PutSteps[w.CurrentStepIndex].StartedAt = &stepStartTime
	} else {
		// 所有步骤完成，完成工作流
		return w.Complete()
	}

	w.UpdatedAt = now
	w.Version++
	return nil
}

// ValidateStorageLocation 验证存储位置
func (w *PutWorkflow) ValidateStorageLocation(stepID string, targetLocation *entity.TaskLocation) error {
	step := w.getCurrentStepByID(stepID)
	if step == nil {
		return fmt.Errorf("step %s not found", stepID)
	}

	// 检查存储策略
	strategy := step.StorageStrategy

	// 检查ABC分类限制
	if strategy.ABCCategory != "" {
		// 这里应该根据位置检查ABC分类规则
		// 实际实现需要集成仓储管理系统
	}

	// 检查放置规则
	for _, rule := range step.PlacementRules {
		if !rule.Enabled {
			continue
		}

		switch rule.RuleType {
		case PlacementRuleTypeLocation:
			if err := w.validateLocationRule(rule, targetLocation); err != nil {
				return err
			}
		case PlacementRuleTypeCapacity:
			if err := w.validateCapacityRule(rule, targetLocation, step.RequestedQty); err != nil {
				return err
			}
		case PlacementRuleTypeEnvironment:
			if err := w.validateEnvironmentRule(rule, targetLocation); err != nil {
				return err
			}
		}
	}

	return nil
}

func (w *PutWorkflow) validateLocationRule(rule PlacementRule, location *entity.TaskLocation) error {
	// 实现位置规则验证逻辑
	return nil
}

func (w *PutWorkflow) validateCapacityRule(rule PlacementRule, location *entity.TaskLocation, qty int) error {
	// 实现容量规则验证逻辑
	return nil
}

func (w *PutWorkflow) validateEnvironmentRule(rule PlacementRule, location *entity.TaskLocation) error {
	// 实现环境规则验证逻辑
	return nil
}

// OptimizeStorageLocation 优化存储位置
func (w *PutWorkflow) OptimizeStorageLocation(stepID string) (*entity.TaskLocation, error) {
	step := w.getCurrentStepByID(stepID)
	if step == nil {
		return nil, fmt.Errorf("step %s not found", stepID)
	}

	strategy := step.StorageStrategy

	switch strategy.StrategyType {
	case StorageStrategyABC:
		return w.findABCOptimalLocation(step)
	case StorageStrategyFIFO:
		return w.findFIFOOptimalLocation(step)
	case StorageStrategyFastZone:
		return w.findFastZoneLocation(step)
	case StorageStrategyRandom:
		return w.findRandomLocation(step)
	default:
		return &step.TargetLocation, nil
	}
}

func (w *PutWorkflow) findABCOptimalLocation(step *PutStep) (*entity.TaskLocation, error) {
	// 实现ABC分类最优位置查找逻辑
	return &step.TargetLocation, nil
}

func (w *PutWorkflow) findFIFOOptimalLocation(step *PutStep) (*entity.TaskLocation, error) {
	// 实现FIFO最优位置查找逻辑
	return &step.TargetLocation, nil
}

func (w *PutWorkflow) findFastZoneLocation(step *PutStep) (*entity.TaskLocation, error) {
	// 实现快速通道位置查找逻辑
	return &step.TargetLocation, nil
}

func (w *PutWorkflow) findRandomLocation(step *PutStep) (*entity.TaskLocation, error) {
	// 实现随机位置查找逻辑
	return &step.TargetLocation, nil
}

func (w *PutWorkflow) getCurrentStepByID(stepID string) *PutStep {
	for i := range w.PutSteps {
		if w.PutSteps[i].StepID == stepID {
			return &w.PutSteps[i]
		}
	}
	return nil
}

// Pause 暂停上架工作流
func (w *PutWorkflow) Pause(reason string) error {
	if w.Status != WorkflowStatusInProgress {
		return fmt.Errorf("put workflow %s cannot be paused, current status: %s", w.ID, w.Status)
	}

	w.Status = WorkflowStatusPaused
	w.UpdatedAt = time.Now()
	w.Version++

	// 记录暂停原因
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

// Resume 恢复上架工作流
func (w *PutWorkflow) Resume(operatorID string) error {
	if w.Status != WorkflowStatusPaused {
		return fmt.Errorf("put workflow %s cannot be resumed, current status: %s", w.ID, w.Status)
	}

	w.Status = WorkflowStatusInProgress
	w.OperatorID = &operatorID
	w.UpdatedAt = time.Now()
	w.Version++

	return nil
}

// Complete 完成上架工作流
func (w *PutWorkflow) Complete() error {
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

// GetProgress 获取进度百分比
func (w *PutWorkflow) GetProgress() float64 {
	if w.TotalItems == 0 {
		return 0
	}
	return float64(w.CompletedItems) / float64(w.TotalItems) * 100
}

// GetCurrentStep 获取当前步骤
func (w *PutWorkflow) GetCurrentStep() *PutStep {
	if w.CurrentStepIndex >= 0 && w.CurrentStepIndex < len(w.PutSteps) {
		return &w.PutSteps[w.CurrentStepIndex]
	}
	return nil
}

// ActivateLEDGuidance 激活当前步骤的LED指引
func (w *PutWorkflow) ActivateLEDGuidance() error {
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

// Validate 验证上架工作流数据
func (w *PutWorkflow) Validate() error {
	if w.ReceiptID == "" {
		return fmt.Errorf("receipt ID is required")
	}
	if w.WorkStation == "" {
		return fmt.Errorf("work station is required")
	}
	if len(w.PutSteps) == 0 {
		return fmt.Errorf("put steps are required")
	}
	if w.TotalSteps != len(w.PutSteps) {
		return fmt.Errorf("total steps mismatch")
	}
	return nil
}