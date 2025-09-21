package entity

import (
	"fmt"
	"time"
)

// MaterialBox 料盒实体
type MaterialBox struct {
	ID              string                    `json:"id" gorm:"primaryKey"`
	Code            string                    `json:"code"`             // 料盒编码
	Name            string                    `json:"name"`             // 料盒名称
	Type            MaterialBoxType           `json:"type"`             // 料盒类型
	Specifications  MaterialBoxSpec           `json:"specifications"`   // 规格
	Status          MaterialBoxStatus         `json:"status"`           // 状态
	Content         *MaterialContent          `json:"content,omitempty"` // 内容
	Position        *MaterialBoxPosition      `json:"position,omitempty"` // 当前位置
	Barcode         string                    `json:"barcode"`          // 条码
	RFID            string                    `json:"rfid"`             // RFID标签
	CreatedAt       time.Time                 `json:"created_at"`
	UpdatedAt       time.Time                 `json:"updated_at"`
	Metadata        map[string]interface{}    `json:"metadata,omitempty"`
}

// MaterialBoxType 料盒类型
type MaterialBoxType string

const (
	MaterialBoxTypeStandard    MaterialBoxType = "standard"     // 标准料盒
	MaterialBoxTypeCustom      MaterialBoxType = "custom"       // 定制料盒
	MaterialBoxTypeTemporary   MaterialBoxType = "temporary"    // 临时料盒
	MaterialBoxTypeVirtual     MaterialBoxType = "virtual"      // 虚拟料盒（用于组装）
)

// MaterialBoxStatus 料盒状态
type MaterialBoxStatus string

const (
	MaterialBoxStatusAvailable   MaterialBoxStatus = "available"    // 可用
	MaterialBoxStatusInUse       MaterialBoxStatus = "in_use"       // 使用中
	MaterialBoxStatusReserved    MaterialBoxStatus = "reserved"     // 预留
	MaterialBoxStatusEmpty       MaterialBoxStatus = "empty"        // 空料盒
	MaterialBoxStatusAssembling  MaterialBoxStatus = "assembling"   // 组装中
	MaterialBoxStatusTransit     MaterialBoxStatus = "transit"      // 运输中
	MaterialBoxStatusMaintenance MaterialBoxStatus = "maintenance"  // 维护中
)

// MaterialBoxSpec 料盒规格
type MaterialBoxSpec struct {
	Width        int     `json:"width"`         // 宽度(mm)
	Height       int     `json:"height"`        // 高度(mm)
	Depth        int     `json:"depth"`         // 深度(mm)
	Weight       float64 `json:"weight"`        // 自重(g)
	MaxLoad      float64 `json:"max_load"`      // 最大承重(g)
	Material     string  `json:"material"`      // 材质
	Color        string  `json:"color"`         // 颜色
	HasDividers  bool    `json:"has_dividers"`  // 是否有分隔
	IsStackable  bool    `json:"is_stackable"`  // 是否可堆叠
}

// MaterialContent 料盒内容
type MaterialContent struct {
	ItemID       string                 `json:"item_id"`        // 物料ID
	ItemCode     string                 `json:"item_code"`      // 物料编码
	ItemName     string                 `json:"item_name"`      // 物料名称
	Quantity     int                    `json:"quantity"`       // 数量
	Unit         string                 `json:"unit"`           // 单位
	BatchNumber  string                 `json:"batch_number"`   // 批次号
	ExpiryDate   *time.Time             `json:"expiry_date,omitempty"` // 有效期
	Properties   map[string]interface{} `json:"properties"`     // 物料属性
	QualityCheck QualityCheckResult     `json:"quality_check"`  // 质检结果
	StoredAt     time.Time              `json:"stored_at"`      // 入库时间
}

// MaterialBoxPosition 料盒位置
type MaterialBoxPosition struct {
	TrayID       *string    `json:"tray_id,omitempty"`        // 所在托盘ID
	StorageUnitID *string   `json:"storage_unit_id,omitempty"` // 所在库位ID
	PositionType PositionType `json:"position_type"`          // 位置类型
	Coordinates  Coordinates  `json:"coordinates"`            // 坐标
	UpdatedAt    time.Time    `json:"updated_at"`             // 位置更新时间
}

// PositionType 位置类型
type PositionType string

const (
	PositionTypeInTray     PositionType = "in_tray"      // 在托盘中
	PositionTypeAtExit     PositionType = "at_exit"      // 在出口
	PositionTypeInAssembly PositionType = "in_assembly"  // 在组装区
	PositionTypeExternal   PositionType = "external"     // 外部
)

// Coordinates 坐标
type Coordinates struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	Z float64 `json:"z"`
}

// QualityCheckResult 质检结果
type QualityCheckResult struct {
	Status       QualityStatus `json:"status"`        // 质检状态
	CheckDate    time.Time     `json:"check_date"`    // 检查日期
	Inspector    string        `json:"inspector"`     // 检查员
	Notes        string        `json:"notes"`         // 备注
	TestResults  []TestResult  `json:"test_results"`  // 测试结果
}

// QualityStatus 质检状态
type QualityStatus string

const (
	QualityStatusPassed  QualityStatus = "passed"   // 通过
	QualityStatusFailed  QualityStatus = "failed"   // 失败
	QualityStatusPending QualityStatus = "pending"  // 待检
)

// TestResult 测试结果
type TestResult struct {
	TestName   string      `json:"test_name"`   // 测试名称
	TestValue  interface{} `json:"test_value"`  // 测试值
	Standard   interface{} `json:"standard"`    // 标准值
	Result     bool        `json:"result"`      // 是否通过
}

// AssemblyRequest 组装请求
type AssemblyRequest struct {
	ID               string                    `json:"id" gorm:"primaryKey"`
	RequestID        string                    `json:"request_id"`         // 请求编号
	MaterialBoxIDs   []string                  `json:"material_box_ids"`   // 需要的料盒ID列表
	TargetTrayID     string                    `json:"target_tray_id"`     // 目标托盘ID（空托盘）
	AssemblyRules    []AssemblyRule            `json:"assembly_rules"`     // 组装规则
	Status           AssemblyRequestStatus     `json:"status"`             // 请求状态
	Priority         int                       `json:"priority"`           // 优先级
	RequestedBy      string                    `json:"requested_by"`       // 请求者
	RequestedAt      time.Time                 `json:"requested_at"`       // 请求时间
	StartedAt        *time.Time                `json:"started_at,omitempty"` // 开始时间
	CompletedAt      *time.Time                `json:"completed_at,omitempty"` // 完成时间
	EstimatedDuration int                      `json:"estimated_duration"` // 预计耗时(秒)
	ActualDuration   *int                      `json:"actual_duration,omitempty"` // 实际耗时(秒)
	AssemblySteps    []AssemblyStep            `json:"assembly_steps"`     // 组装步骤
	Metadata         map[string]interface{}    `json:"metadata,omitempty"`
}

// AssemblyRequestStatus 组装请求状态
type AssemblyRequestStatus string

const (
	AssemblyStatusQueued      AssemblyRequestStatus = "queued"       // 排队中
	AssemblyStatusPlanning    AssemblyRequestStatus = "planning"     // 规划中
	AssemblyStatusExecuting   AssemblyRequestStatus = "executing"    // 执行中
	AssemblyStatusCompleted   AssemblyRequestStatus = "completed"    // 已完成
	AssemblyStatusFailed      AssemblyRequestStatus = "failed"       // 失败
	AssemblyStatusCancelled   AssemblyRequestStatus = "cancelled"    // 取消
)

// AssemblyStep 组装步骤
type AssemblyStep struct {
	StepID           string                 `json:"step_id"`           // 步骤ID
	StepOrder        int                    `json:"step_order"`        // 步骤顺序
	MaterialBoxID    string                 `json:"material_box_id"`   // 料盒ID
	SourceTrayID     string                 `json:"source_tray_id"`    // 来源托盘ID
	SourceUnitID     string                 `json:"source_unit_id"`    // 来源库位ID
	TargetPosition   TargetPosition         `json:"target_position"`   // 目标位置
	Action           AssemblyAction         `json:"action"`            // 操作动作
	Status           AssemblyStepStatus     `json:"status"`            // 步骤状态
	EstimatedTime    int                    `json:"estimated_time"`    // 预计时间
	ActualTime       *int                   `json:"actual_time,omitempty"` // 实际时间
	ExecutedAt       *time.Time             `json:"executed_at,omitempty"` // 执行时间
	Metadata         map[string]interface{} `json:"metadata,omitempty"`
}

// TargetPosition 目标位置
type TargetPosition struct {
	X        float64 `json:"x"`         // X坐标
	Y        float64 `json:"y"`         // Y坐标
	Z        float64 `json:"z"`         // Z坐标
	Rotation float64 `json:"rotation"`  // 旋转角度
}

// AssemblyAction 组装动作
type AssemblyAction string

const (
	AssemblyActionRetrieve AssemblyAction = "retrieve" // 取出
	AssemblyActionPlace    AssemblyAction = "place"    // 放置
	AssemblyActionMove     AssemblyAction = "move"     // 移动
	AssemblyActionAlign    AssemblyAction = "align"    // 对齐
)

// AssemblyStepStatus 组装步骤状态
type AssemblyStepStatus string

const (
	StepStatusPending   AssemblyStepStatus = "pending"   // 等待
	StepStatusExecuting AssemblyStepStatus = "executing" // 执行中
	StepStatusCompleted AssemblyStepStatus = "completed" // 完成
	StepStatusFailed    AssemblyStepStatus = "failed"    // 失败
	StepStatusSkipped   AssemblyStepStatus = "skipped"   // 跳过
)

// DisassemblyRequest 拆装请求
type DisassemblyRequest struct {
	ID                  string                     `json:"id" gorm:"primaryKey"`
	RequestID           string                     `json:"request_id"`             // 请求编号
	SourceTrayID        string                     `json:"source_tray_id"`         // 来源托盘ID（包含料盒的空托盘）
	MaterialBoxIDs      []string                   `json:"material_box_ids"`       // 需要拆分的料盒ID
	RestockingRules     []RestockingRule           `json:"restocking_rules"`       // 补货规则
	Status              DisassemblyRequestStatus   `json:"status"`                 // 状态
	Priority            int                        `json:"priority"`               // 优先级
	RequestedBy         string                     `json:"requested_by"`           // 请求者
	RequestedAt         time.Time                  `json:"requested_at"`           // 请求时间
	StartedAt           *time.Time                 `json:"started_at,omitempty"`   // 开始时间
	CompletedAt         *time.Time                 `json:"completed_at,omitempty"` // 完成时间
	DisassemblySteps    []DisassemblyStep          `json:"disassembly_steps"`      // 拆装步骤
	Metadata            map[string]interface{}     `json:"metadata,omitempty"`
}

// DisassemblyRequestStatus 拆装请求状态
type DisassemblyRequestStatus string

const (
	DisassemblyStatusQueued     DisassemblyRequestStatus = "queued"      // 排队中
	DisassemblyStatusPlanning   DisassemblyRequestStatus = "planning"    // 规划中
	DisassemblyStatusExecuting  DisassemblyRequestStatus = "executing"   // 执行中
	DisassemblyStatusCompleted  DisassemblyRequestStatus = "completed"   // 已完成
	DisassemblyStatusFailed     DisassemblyRequestStatus = "failed"      // 失败
	DisassemblyStatusCancelled  DisassemblyRequestStatus = "cancelled"   // 取消
)

// RestockingRule 补货规则
type RestockingRule struct {
	MaterialBoxID     string                 `json:"material_box_id"`      // 料盒ID
	TargetTrayID      string                 `json:"target_tray_id"`       // 目标托盘ID
	TargetUnitID      string                 `json:"target_unit_id"`       // 目标库位ID
	Priority          int                    `json:"priority"`             // 优先级
	Conditions        map[string]interface{} `json:"conditions"`           // 条件
	SpaceRequirement  SpaceRequirement       `json:"space_requirement"`    // 空间需求
}

// SpaceRequirement 空间需求
type SpaceRequirement struct {
	MinWidth   int  `json:"min_width"`    // 最小宽度
	MinHeight  int  `json:"min_height"`   // 最小高度
	MinDepth   int  `json:"min_depth"`    // 最小深度
	RequireEmpty bool `json:"require_empty"` // 需要空库位
}

// DisassemblyStep 拆装步骤
type DisassemblyStep struct {
	StepID         string                 `json:"step_id"`           // 步骤ID
	StepOrder      int                    `json:"step_order"`        // 步骤顺序
	MaterialBoxID  string                 `json:"material_box_id"`   // 料盒ID
	TargetTrayID   string                 `json:"target_tray_id"`    // 目标托盘ID
	TargetUnitID   string                 `json:"target_unit_id"`    // 目标库位ID
	Action         DisassemblyAction      `json:"action"`            // 拆装动作
	Status         DisassemblyStepStatus  `json:"status"`            // 步骤状态
	EstimatedTime  int                    `json:"estimated_time"`    // 预计时间
	ActualTime     *int                   `json:"actual_time,omitempty"` // 实际时间
	ExecutedAt     *time.Time             `json:"executed_at,omitempty"` // 执行时间
	Metadata       map[string]interface{} `json:"metadata,omitempty"`
}

// DisassemblyAction 拆装动作
type DisassemblyAction string

const (
	DisassemblyActionRemove DisassemblyAction = "remove" // 移除
	DisassemblyActionStore  DisassemblyAction = "store"  // 存储
	DisassemblyActionSort   DisassemblyAction = "sort"   // 分拣
)

// DisassemblyStepStatus 拆装步骤状态
type DisassemblyStepStatus string

const (
	DisStepStatusPending   DisassemblyStepStatus = "pending"   // 等待
	DisStepStatusExecuting DisassemblyStepStatus = "executing" // 执行中
	DisStepStatusCompleted DisassemblyStepStatus = "completed" // 完成
	DisStepStatusFailed    DisassemblyStepStatus = "failed"    // 失败
	DisStepStatusSkipped   DisassemblyStepStatus = "skipped"   // 跳过
)

// 业务方法

// CanBeAssembled 检查料盒是否可以被组装
func (mb *MaterialBox) CanBeAssembled() bool {
	return mb.Status == MaterialBoxStatusAvailable &&
		   mb.Position != nil &&
		   mb.Position.PositionType == PositionTypeInTray
}

// UpdatePosition 更新料盒位置
func (mb *MaterialBox) UpdatePosition(position MaterialBoxPosition) {
	mb.Position = &position
	mb.UpdatedAt = time.Now()
}

// SetStatus 设置料盒状态
func (mb *MaterialBox) SetStatus(status MaterialBoxStatus) {
	mb.Status = status
	mb.UpdatedAt = time.Now()
}

// GetWeight 获取料盒总重量
func (mb *MaterialBox) GetWeight() float64 {
	totalWeight := mb.Specifications.Weight
	if mb.Content != nil {
		// 这里可以根据内容计算重量
		// 简化处理，假设有重量属性
		if weight, exists := mb.Content.Properties["weight"]; exists {
			if w, ok := weight.(float64); ok {
				totalWeight += w
			}
		}
	}
	return totalWeight
}

// CreateAssemblyRequest 创建组装请求
func CreateAssemblyRequest(materialBoxIDs []string, targetTrayID string, requestedBy string) *AssemblyRequest {
	return &AssemblyRequest{
		ID:               generateID(),
		RequestID:        generateRequestID(),
		MaterialBoxIDs:   materialBoxIDs,
		TargetTrayID:     targetTrayID,
		Status:           AssemblyStatusQueued,
		Priority:         5, // 默认优先级
		RequestedBy:      requestedBy,
		RequestedAt:      time.Now(),
		AssemblySteps:    []AssemblyStep{},
		Metadata:         make(map[string]interface{}),
	}
}

// PlanAssembly 规划组装步骤
func (ar *AssemblyRequest) PlanAssembly(materialBoxes []MaterialBox, targetTray Tray) error {
	ar.Status = AssemblyStatusPlanning

	var steps []AssemblyStep
	stepOrder := 1

	for _, boxID := range ar.MaterialBoxIDs {
		// 找到对应的料盒
		var materialBox *MaterialBox
		for _, mb := range materialBoxes {
			if mb.ID == boxID {
				materialBox = &mb
				break
			}
		}

		if materialBox == nil {
			return fmt.Errorf("material box %s not found", boxID)
		}

		if !materialBox.CanBeAssembled() {
			return fmt.Errorf("material box %s cannot be assembled", boxID)
		}

		// 创建组装步骤
		step := AssemblyStep{
			StepID:         generateStepID(),
			StepOrder:      stepOrder,
			MaterialBoxID:  boxID,
			SourceTrayID:   *materialBox.Position.TrayID,
			SourceUnitID:   *materialBox.Position.StorageUnitID,
			Action:         AssemblyActionRetrieve,
			Status:         StepStatusPending,
			EstimatedTime:  30, // 预计30秒
			Metadata:       make(map[string]interface{}),
		}

		// 计算目标位置
		targetPosition := ar.calculateTargetPosition(stepOrder, targetTray)
		step.TargetPosition = targetPosition

		steps = append(steps, step)
		stepOrder++
	}

	ar.AssemblySteps = steps
	ar.EstimatedDuration = len(steps) * 30 // 预计总时间
	ar.UpdatedAt = time.Now()

	return nil
}

// calculateTargetPosition 计算目标位置
func (ar *AssemblyRequest) calculateTargetPosition(stepOrder int, targetTray Tray) TargetPosition {
	// 简化处理：按顺序排列
	return TargetPosition{
		X:        float64(stepOrder * 50), // 每个料盒间隔50mm
		Y:        0,
		Z:        0,
		Rotation: 0,
	}
}

// ExecuteStep 执行组装步骤
func (ar *AssemblyRequest) ExecuteStep(stepID string) error {
	for i, step := range ar.AssemblySteps {
		if step.StepID == stepID {
			if step.Status != StepStatusPending {
				return fmt.Errorf("step %s is not in pending status", stepID)
			}

			// 开始执行
			ar.AssemblySteps[i].Status = StepStatusExecuting
			now := time.Now()
			ar.AssemblySteps[i].ExecutedAt = &now

			// 这里会调用PLC执行实际的组装动作
			// 简化处理，假设执行成功
			ar.AssemblySteps[i].Status = StepStatusCompleted
			actualTime := 25 // 实际用时25秒
			ar.AssemblySteps[i].ActualTime = &actualTime

			// 检查是否所有步骤都完成
			allCompleted := true
			for _, s := range ar.AssemblySteps {
				if s.Status != StepStatusCompleted {
					allCompleted = false
					break
				}
			}

			if allCompleted {
				ar.Status = AssemblyStatusCompleted
				now := time.Now()
				ar.CompletedAt = &now
				ar.calculateActualDuration()
			}

			return nil
		}
	}

	return fmt.Errorf("step %s not found", stepID)
}

// calculateActualDuration 计算实际持续时间
func (ar *AssemblyRequest) calculateActualDuration() {
	if ar.StartedAt != nil && ar.CompletedAt != nil {
		duration := int(ar.CompletedAt.Sub(*ar.StartedAt).Seconds())
		ar.ActualDuration = &duration
	}
}

// GetProgress 获取组装进度
func (ar *AssemblyRequest) GetProgress() float64 {
	if len(ar.AssemblySteps) == 0 {
		return 0
	}

	completed := 0
	for _, step := range ar.AssemblySteps {
		if step.Status == StepStatusCompleted {
			completed++
		}
	}

	return float64(completed) / float64(len(ar.AssemblySteps)) * 100
}

// 辅助函数
func generateID() string {
	return fmt.Sprintf("mb_%d", time.Now().UnixNano())
}

func generateRequestID() string {
	return fmt.Sprintf("REQ_%d", time.Now().UnixNano())
}

func generateStepID() string {
	return fmt.Sprintf("step_%d", time.Now().UnixNano())
}