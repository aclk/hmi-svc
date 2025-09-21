package entity

import (
	"time"
)

// VLMSystem VLM智能仓库系统聚合根
type VLMSystem struct {
	ID           string                `json:"id" gorm:"primaryKey"`
	Name         string                `json:"name"`
	Model        string                `json:"model"`         // VLM设备型号
	SerialNumber string                `json:"serial_number"` // 设备序列号
	Status       VLMSystemStatus       `json:"status"`
	Mode         VLMOperationMode      `json:"mode"`          // 本地/遥控模式

	// 物理配置
	MaxHeight        int                `json:"max_height"`         // 最大高度
	MaxPositions     int                `json:"max_positions"`      // 最大位置数
	ExitConfiguration ExitConfig        `json:"exit_configuration"` // 出口配置

	// 当前状态
	CurrentPosition  int                `json:"current_position"`   // 当前位置
	ActiveTrays      []TraySlot         `json:"active_trays"`       // 活动托盘槽
	QueuedOperations []VLMOperation     `json:"queued_operations"`  // 排队操作

	// 系统配置
	LaserPositioning bool               `json:"laser_positioning"`  // 是否支持激光定位
	AutoAssembly     bool               `json:"auto_assembly"`      // 是否支持自动组装
	SecurityLevel    SecurityLevel      `json:"security_level"`     // 安全级别

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// VLMSystemStatus VLM系统状态
type VLMSystemStatus string

const (
	VLMStatusOnline      VLMSystemStatus = "online"      // 在线
	VLMStatusOffline     VLMSystemStatus = "offline"     // 离线
	VLMStatusMaintenance VLMSystemStatus = "maintenance" // 维护中
	VLMStatusError       VLMSystemStatus = "error"       // 错误
	VLMStatusEmergency   VLMSystemStatus = "emergency"   // 紧急停止
)

// VLMOperationMode VLM操作模式
type VLMOperationMode string

const (
	VLMModeLocal  VLMOperationMode = "local"  // 本地模式
	VLMModeRemote VLMOperationMode = "remote" // 遥控模式
	VLMModeAuto   VLMOperationMode = "auto"   // 自动模式
)

// ExitConfig 出口配置
type ExitConfig struct {
	UpperExit ExitPosition `json:"upper_exit"` // 上层出口
	LowerExit ExitPosition `json:"lower_exit"` // 下层出口
	Rules     ExitRules    `json:"rules"`      // 出口规则
}

// ExitPosition 出口位置
type ExitPosition struct {
	Level       int  `json:"level"`        // 层级
	Height      int  `json:"height"`       // 高度限制
	IsAvailable bool `json:"is_available"` // 是否可用
	MaxTraySize int  `json:"max_tray_size"` // 最大托盘尺寸
}

// ExitRules 出口规则
type ExitRules struct {
	UpperOnlyAccess     bool `json:"upper_only_access"`      // 只有上层可操作
	RequireSpaceClear   bool `json:"require_space_clear"`    // 需要空间清理
	AutoLowerAdjustment bool `json:"auto_lower_adjustment"`  // 自动下层调整
}

// SecurityLevel 安全级别
type SecurityLevel string

const (
	SecurityLevelBasic    SecurityLevel = "basic"    // 基础安全
	SecurityLevelStandard SecurityLevel = "standard" // 标准安全
	SecurityLevelHigh     SecurityLevel = "high"     // 高安全（带锁）
)

// TraySlot 托盘槽位
type TraySlot struct {
	SlotID     string    `json:"slot_id"`
	Position   int       `json:"position"`
	Height     int       `json:"height"`
	TrayID     *string   `json:"tray_id,omitempty"`     // 托盘ID（可空）
	IsOccupied bool      `json:"is_occupied"`
	LastAccess time.Time `json:"last_access"`
}

// VLMOperation VLM操作
type VLMOperation struct {
	ID           string            `json:"id"`
	Type         VLMOperationType  `json:"type"`
	Priority     int               `json:"priority"`
	TrayID       string            `json:"tray_id"`
	TargetSlot   string            `json:"target_slot"`
	Status       OperationStatus   `json:"status"`
	RequestedAt  time.Time         `json:"requested_at"`
	StartedAt    *time.Time        `json:"started_at,omitempty"`
	CompletedAt  *time.Time        `json:"completed_at,omitempty"`
	Metadata     map[string]interface{} `json:"metadata,omitempty"`
}

// VLMOperationType VLM操作类型
type VLMOperationType string

const (
	VLMOpRetrieve    VLMOperationType = "retrieve"     // 取货
	VLMOpStore       VLMOperationType = "store"        // 存货
	VLMOpAssemble    VLMOperationType = "assemble"     // 组装
	VLMOpDisassemble VLMOperationType = "disassemble"  // 拆装
	VLMOpRestock     VLMOperationType = "restock"      // 补货
	VLMOpMaintenance VLMOperationType = "maintenance"  // 维护
)

// OperationStatus 操作状态
type OperationStatus string

const (
	OpStatusPending    OperationStatus = "pending"     // 等待中
	OpStatusExecuting  OperationStatus = "executing"   // 执行中
	OpStatusCompleted  OperationStatus = "completed"   // 已完成
	OpStatusFailed     OperationStatus = "failed"      // 失败
	OpStatusCancelled  OperationStatus = "cancelled"   // 取消
)

// 业务方法

// CanOperateExit 检查是否可以操作出口
func (v *VLMSystem) CanOperateExit(exitLevel int) bool {
	if exitLevel == 1 { // 上层出口
		return v.ExitConfiguration.UpperExit.IsAvailable
	}

	if exitLevel == 2 { // 下层出口
		// 下层出口需要检查上层空间
		return v.ExitConfiguration.LowerExit.IsAvailable &&
			   v.ExitConfiguration.Rules.RequireSpaceClear &&
			   v.isUpperSpaceClear()
	}

	return false
}

// 检查上层空间是否清理
func (v *VLMSystem) isUpperSpaceClear() bool {
	// 检查上层是否有托盘占用
	for _, slot := range v.ActiveTrays {
		if slot.Position == 1 && slot.IsOccupied {
			return false
		}
	}
	return true
}

// AddOperation 添加操作到队列
func (v *VLMSystem) AddOperation(op VLMOperation) error {
	// 验证操作合法性
	if err := v.validateOperation(op); err != nil {
		return err
	}

	// 根据优先级插入队列
	v.QueuedOperations = append(v.QueuedOperations, op)
	v.sortOperationsByPriority()

	v.UpdatedAt = time.Now()
	return nil
}

// 验证操作
func (v *VLMSystem) validateOperation(op VLMOperation) error {
	switch op.Type {
	case VLMOpRetrieve:
		return v.validateRetrieveOperation(op)
	case VLMOpStore:
		return v.validateStoreOperation(op)
	case VLMOpAssemble:
		return v.validateAssembleOperation(op)
	}
	return nil
}

// 按优先级排序操作
func (v *VLMSystem) sortOperationsByPriority() {
	// 实现优先级排序逻辑
	// 紧急取货 > 组装操作 > 存储操作 > 维护操作
}

// 验证取货操作
func (v *VLMSystem) validateRetrieveOperation(op VLMOperation) error {
	// 检查托盘是否存在
	// 检查出口是否可用
	// 检查系统状态
	return nil
}

// 验证存储操作
func (v *VLMSystem) validateStoreOperation(op VLMOperation) error {
	// 检查存储空间
	// 检查托盘尺寸
	return nil
}

// 验证组装操作
func (v *VLMSystem) validateAssembleOperation(op VLMOperation) error {
	// 检查料盒可用性
	// 检查组装规则
	return nil
}

// GetAvailableSlots 获取可用槽位
func (v *VLMSystem) GetAvailableSlots() []TraySlot {
	var available []TraySlot
	for _, slot := range v.ActiveTrays {
		if !slot.IsOccupied {
			available = append(available, slot)
		}
	}
	return available
}

// UpdateSystemStatus 更新系统状态
func (v *VLMSystem) UpdateSystemStatus(status VLMSystemStatus) {
	v.Status = status
	v.UpdatedAt = time.Now()

	// 如果系统进入错误或紧急状态，清空操作队列
	if status == VLMStatusError || status == VLMStatusEmergency {
		v.QueuedOperations = []VLMOperation{}
	}
}