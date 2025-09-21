package entity

import (
	"fmt"
	"time"
)

// InventoryStatus 库存状态
type InventoryStatus string

const (
	InventoryStatusAvailable  InventoryStatus = "available"  // 可用
	InventoryStatusReserved   InventoryStatus = "reserved"   // 已预留
	InventoryStatusAllocated  InventoryStatus = "allocated"  // 已分配
	InventoryStatusPicked     InventoryStatus = "picked"     // 已拣货
	InventoryStatusHold       InventoryStatus = "hold"       // 暂停
	InventoryStatusQuarantine InventoryStatus = "quarantine" // 隔离
	InventoryStatusDamaged    InventoryStatus = "damaged"    // 损坏
	InventoryStatusExpired    InventoryStatus = "expired"    // 过期
)

// InventoryMovementType 库存移动类型
type InventoryMovementType string

const (
	MovementTypeInbound    InventoryMovementType = "inbound"    // 入库
	MovementTypeOutbound   InventoryMovementType = "outbound"   // 出库
	MovementTypeTransfer   InventoryMovementType = "transfer"   // 调拨
	MovementTypeAdjustment InventoryMovementType = "adjustment" // 调整
	MovementTypeCount      InventoryMovementType = "count"      // 盘点
	MovementTypeReserve    InventoryMovementType = "reserve"    // 预留
	MovementTypeRelease    InventoryMovementType = "release"    // 释放
	MovementTypeAllocate   InventoryMovementType = "allocate"   // 分配
	MovementTypePick       InventoryMovementType = "pick"       // 拣货
	MovementTypePut        InventoryMovementType = "put"        // 上架
)

// AllocationStrategy 分配策略
type AllocationStrategy string

const (
	StrategyFIFO           AllocationStrategy = "fifo"            // 先进先出
	StrategyLIFO           AllocationStrategy = "lifo"            // 后进先出
	StrategyFEFO           AllocationStrategy = "fefo"            // 先到期先出
	StrategyNearestFirst   AllocationStrategy = "nearest_first"   // 最近优先
	StrategyHighestFirst   AllocationStrategy = "highest_first"   // 高位优先
	StrategyLowestFirst    AllocationStrategy = "lowest_first"    // 低位优先
	StrategyZoneOptimized  AllocationStrategy = "zone_optimized"  // 区域优化
	StrategyABCOptimized   AllocationStrategy = "abc_optimized"   // ABC分类优化
)

// InventoryItem 库存项目
type InventoryItem struct {
	ID                 string                    `json:"id"`
	ItemCode           string                    `json:"item_code"`           // 物料编码
	ItemName           string                    `json:"item_name"`           // 物料名称
	ItemBarcode        string                    `json:"item_barcode"`        // 物料条码
	ItemDescription    string                    `json:"item_description"`    // 物料描述

	// 位置信息
	LocationID         string                    `json:"location_id"`         // 位置ID
	TrayID             string                    `json:"tray_id"`             // 托盘ID
	TrayPosition       string                    `json:"tray_position"`       // 托盘位置
	Zone               string                    `json:"zone"`                // 区域
	Aisle              string                    `json:"aisle"`               // 巷道
	Level              int                       `json:"level"`               // 层级
	Position           int                       `json:"position"`            // 位置

	// 数量信息
	TotalQuantity      int                       `json:"total_quantity"`      // 总数量
	AvailableQuantity  int                       `json:"available_quantity"`  // 可用数量
	ReservedQuantity   int                       `json:"reserved_quantity"`   // 预留数量
	AllocatedQuantity  int                       `json:"allocated_quantity"`  // 已分配数量
	PickedQuantity     int                       `json:"picked_quantity"`     // 已拣货数量
	UnitOfMeasure      string                    `json:"unit_of_measure"`     // 计量单位

	// 批次信息
	LotNumber          string                    `json:"lot_number"`          // 批次号
	SerialNumber       string                    `json:"serial_number"`       // 序列号
	ManufacturingDate  *time.Time                `json:"manufacturing_date,omitempty"` // 生产日期
	ExpiryDate         *time.Time                `json:"expiry_date,omitempty"`        // 过期日期
	ReceiptDate        time.Time                 `json:"receipt_date"`        // 收货日期

	// 状态信息
	Status             InventoryStatus           `json:"status"`              // 状态
	QualityStatus      string                    `json:"quality_status"`      // 质量状态
	ConditionStatus    string                    `json:"condition_status"`    // 条件状态

	// 分类信息
	Category           string                    `json:"category"`            // 类别
	ABCClassification  string                    `json:"abc_classification"`  // ABC分类
	FastMoving         bool                      `json:"fast_moving"`         // 快速流动
	Seasonal           bool                      `json:"seasonal"`            // 季节性

	// 物理属性
	UnitWeight         float64                   `json:"unit_weight"`         // 单位重量
	UnitVolume         float64                   `json:"unit_volume"`         // 单位体积
	UnitValue          float64                   `json:"unit_value"`          // 单位价值
	TotalWeight        float64                   `json:"total_weight"`        // 总重量
	TotalVolume        float64                   `json:"total_volume"`        // 总体积
	TotalValue         float64                   `json:"total_value"`         // 总价值

	// 存储要求
	StorageRequirements StorageRequirements      `json:"storage_requirements"` // 存储要求
	HandlingRequirements HandlingRequirements   `json:"handling_requirements"` // 处理要求

	// 分配信息
	Allocations        []Allocation              `json:"allocations"`         // 分配记录
	Reservations       []Reservation             `json:"reservations"`        // 预留记录

	// 移动历史
	MovementHistory    []InventoryMovement       `json:"movement_history"`    // 移动历史

	// 元数据
	Metadata           map[string]interface{}    `json:"metadata,omitempty"`
	CreatedAt          time.Time                 `json:"created_at"`
	UpdatedAt          time.Time                 `json:"updated_at"`
	CreatedBy          string                    `json:"created_by"`
	UpdatedBy          string                    `json:"updated_by"`
}

// StorageRequirements 存储要求
type StorageRequirements struct {
	TemperatureMin     float64                   `json:"temperature_min"`     // 最低温度
	TemperatureMax     float64                   `json:"temperature_max"`     // 最高温度
	HumidityMin        float64                   `json:"humidity_min"`        // 最低湿度
	HumidityMax        float64                   `json:"humidity_max"`        // 最高湿度
	LightSensitive     bool                      `json:"light_sensitive"`     // 光敏
	StackingLimit      int                       `json:"stacking_limit"`      // 堆叠限制
	OrientationFixed   bool                      `json:"orientation_fixed"`   // 固定方向
	VibrationSensitive bool                      `json:"vibration_sensitive"` // 震动敏感
	HazardousClass     string                    `json:"hazardous_class"`     // 危险品等级
	StorageZone        string                    `json:"storage_zone"`        // 存储区域
	CompatibleItems    []string                  `json:"compatible_items"`    // 兼容物料
	IncompatibleItems  []string                  `json:"incompatible_items"`  // 不兼容物料
}

// HandlingRequirements 处理要求
type HandlingRequirements struct {
	Fragile            bool                      `json:"fragile"`             // 易碎
	Heavy              bool                      `json:"heavy"`               // 重物
	Special            bool                      `json:"special"`             // 特殊处理
	EquipmentRequired  []string                  `json:"equipment_required"`  // 所需设备
	SkillRequired      []string                  `json:"skill_required"`      // 所需技能
	SafetyPrecautions  []string                  `json:"safety_precautions"`  // 安全预防措施
	HandlingInstructions string                  `json:"handling_instructions"` // 处理说明
}

// Allocation 分配记录
type Allocation struct {
	ID                 string                    `json:"id"`
	OrderID            string                    `json:"order_id"`            // 订单ID
	WorkflowID         string                    `json:"workflow_id"`         // 工作流ID
	Quantity           int                       `json:"quantity"`            // 分配数量
	AllocatedAt        time.Time                 `json:"allocated_at"`        // 分配时间
	AllocatedBy        string                    `json:"allocated_by"`        // 分配人
	Priority           int                       `json:"priority"`            // 优先级
	ExpiryTime         *time.Time                `json:"expiry_time,omitempty"` // 过期时间
	Status             string                    `json:"status"`              // 状态
	Notes              string                    `json:"notes"`               // 备注
}

// Reservation 预留记录
type Reservation struct {
	ID                 string                    `json:"id"`
	OrderID            string                    `json:"order_id"`            // 订单ID
	Quantity           int                       `json:"quantity"`            // 预留数量
	ReservedAt         time.Time                 `json:"reserved_at"`         // 预留时间
	ReservedBy         string                    `json:"reserved_by"`         // 预留人
	ExpiryTime         time.Time                 `json:"expiry_time"`         // 过期时间
	AutoRelease        bool                      `json:"auto_release"`        // 自动释放
	Status             string                    `json:"status"`              // 状态
	Notes              string                    `json:"notes"`               // 备注
}

// InventoryMovement 库存移动
type InventoryMovement struct {
	ID                 string                    `json:"id"`
	MovementType       InventoryMovementType     `json:"movement_type"`       // 移动类型
	ReferenceID        string                    `json:"reference_id"`        // 参考ID
	ReferenceType      string                    `json:"reference_type"`      // 参考类型

	// 移动详情
	FromLocationID     string                    `json:"from_location_id"`    // 源位置ID
	ToLocationID       string                    `json:"to_location_id"`      // 目标位置ID
	FromTrayID         string                    `json:"from_tray_id"`        // 源托盘ID
	ToTrayID           string                    `json:"to_tray_id"`          // 目标托盘ID

	// 数量信息
	Quantity           int                       `json:"quantity"`            // 移动数量
	UnitOfMeasure      string                    `json:"unit_of_measure"`     // 计量单位

	// 批次信息
	LotNumber          string                    `json:"lot_number"`          // 批次号
	SerialNumber       string                    `json:"serial_number"`       // 序列号

	// 时间信息
	RequestedAt        time.Time                 `json:"requested_at"`        // 请求时间
	ExecutedAt         *time.Time                `json:"executed_at,omitempty"` // 执行时间
	CompletedAt        *time.Time                `json:"completed_at,omitempty"` // 完成时间

	// 操作信息
	RequestedBy        string                    `json:"requested_by"`        // 请求人
	ExecutedBy         string                    `json:"executed_by"`         // 执行人
	ApprovedBy         string                    `json:"approved_by"`         // 批准人

	// 状态和结果
	Status             string                    `json:"status"`              // 状态
	Result             string                    `json:"result"`              // 结果
	ErrorMessage       string                    `json:"error_message"`       // 错误信息
	Notes              string                    `json:"notes"`               // 备注

	// 元数据
	Metadata           map[string]interface{}    `json:"metadata,omitempty"`
}

// InventoryLocation 库存位置
type InventoryLocation struct {
	ID                 string                    `json:"id"`
	LocationCode       string                    `json:"location_code"`       // 位置编码
	LocationName       string                    `json:"location_name"`       // 位置名称
	LocationType       string                    `json:"location_type"`       // 位置类型

	// 物理属性
	Zone               string                    `json:"zone"`                // 区域
	Aisle              string                    `json:"aisle"`               // 巷道
	Level              int                       `json:"level"`               // 层级
	Position           int                       `json:"position"`            // 位置
	X                  float64                   `json:"x"`                   // X坐标
	Y                  float64                   `json:"y"`                   // Y坐标
	Z                  float64                   `json:"z"`                   // Z坐标

	// 容量信息
	MaxWeight          float64                   `json:"max_weight"`          // 最大重量
	MaxVolume          float64                   `json:"max_volume"`          // 最大体积
	MaxItems           int                       `json:"max_items"`           // 最大物料数
	CurrentWeight      float64                   `json:"current_weight"`      // 当前重量
	CurrentVolume      float64                   `json:"current_volume"`      // 当前体积
	CurrentItems       int                       `json:"current_items"`       // 当前物料数

	// 状态信息
	Status             string                    `json:"status"`              // 状态
	Available          bool                      `json:"available"`           // 是否可用
	Reserved           bool                      `json:"reserved"`            // 是否预留
	Blocked            bool                      `json:"blocked"`             // 是否封锁

	// 特殊属性
	ABCZone            string                    `json:"abc_zone"`            // ABC区域
	Temperature        float64                   `json:"temperature"`         // 温度
	Humidity           float64                   `json:"humidity"`            // 湿度
	LightLevel         float64                   `json:"light_level"`         // 光照等级

	// 设备信息
	TrayIDs            []string                  `json:"tray_ids"`            // 托盘ID列表
	EquipmentIDs       []string                  `json:"equipment_ids"`       // 设备ID列表

	// 访问控制
	AccessRestrictions []AccessRestriction       `json:"access_restrictions"` // 访问限制

	// 维护信息
	LastMaintenanceDate *time.Time               `json:"last_maintenance_date,omitempty"` // 最后维护日期
	NextMaintenanceDate *time.Time               `json:"next_maintenance_date,omitempty"` // 下次维护日期
	MaintenanceStatus   string                   `json:"maintenance_status"`  // 维护状态

	// 元数据
	Metadata           map[string]interface{}    `json:"metadata,omitempty"`
	CreatedAt          time.Time                 `json:"created_at"`
	UpdatedAt          time.Time                 `json:"updated_at"`
	CreatedBy          string                    `json:"created_by"`
	UpdatedBy          string                    `json:"updated_by"`
}

// AccessRestriction 访问限制
type AccessRestriction struct {
	Type               string                    `json:"type"`                // 限制类型
	Value              string                    `json:"value"`               // 限制值
	Description        string                    `json:"description"`         // 描述
	StartTime          *time.Time                `json:"start_time,omitempty"` // 开始时间
	EndTime            *time.Time                `json:"end_time,omitempty"`   // 结束时间
}

// AllocationRequest 分配请求
type AllocationRequest struct {
	ID                 string                    `json:"id"`
	OrderID            string                    `json:"order_id"`            // 订单ID
	ItemCode           string                    `json:"item_code"`           // 物料编码
	RequestedQuantity  int                       `json:"requested_quantity"`  // 请求数量
	Priority           int                       `json:"priority"`            // 优先级
	Strategy           AllocationStrategy        `json:"strategy"`            // 分配策略
	PreferredZones     []string                  `json:"preferred_zones"`     // 偏好区域
	PreferredLocations []string                  `json:"preferred_locations"` // 偏好位置
	ExcludedZones      []string                  `json:"excluded_zones"`      // 排除区域
	ExcludedLocations  []string                  `json:"excluded_locations"`  // 排除位置
	RequiredLotNumber  string                    `json:"required_lot_number"` // 要求批次号
	MaxAge             *int                      `json:"max_age,omitempty"`   // 最大年龄(天)
	MinExpiryDays      *int                      `json:"min_expiry_days,omitempty"` // 最小过期天数
	AllowPartial       bool                      `json:"allow_partial"`       // 允许部分分配
	AllowMixedLots     bool                      `json:"allow_mixed_lots"`    // 允许混合批次
	RequestedBy        string                    `json:"requested_by"`        // 请求人
	RequestedAt        time.Time                 `json:"requested_at"`        // 请求时间
	ExpiryTime         *time.Time                `json:"expiry_time,omitempty"` // 过期时间
	Metadata           map[string]interface{}    `json:"metadata,omitempty"`
}

// AllocationResult 分配结果
type AllocationResult struct {
	RequestID          string                    `json:"request_id"`          // 请求ID
	Success            bool                      `json:"success"`             // 是否成功
	TotalAllocated     int                       `json:"total_allocated"`     // 总分配数量
	TotalRequested     int                       `json:"total_requested"`     // 总请求数量
	PartialAllocation  bool                      `json:"partial_allocation"`  // 是否部分分配
	Allocations        []AllocationDetail        `json:"allocations"`         // 分配详情
	Warnings           []string                  `json:"warnings"`            // 警告信息
	Errors             []string                  `json:"errors"`              // 错误信息
	ProcessingTime     time.Duration             `json:"processing_time"`     // 处理时间
	AllocatedAt        time.Time                 `json:"allocated_at"`        // 分配时间
	AllocatedBy        string                    `json:"allocated_by"`        // 分配人
}

// AllocationDetail 分配详情
type AllocationDetail struct {
	InventoryItemID    string                    `json:"inventory_item_id"`   // 库存项目ID
	LocationID         string                    `json:"location_id"`         // 位置ID
	TrayID             string                    `json:"tray_id"`             // 托盘ID
	ItemCode           string                    `json:"item_code"`           // 物料编码
	LotNumber          string                    `json:"lot_number"`          // 批次号
	Quantity           int                       `json:"quantity"`            // 分配数量
	Priority           int                       `json:"priority"`            // 优先级
	Distance           float64                   `json:"distance"`            // 距离
	EstimatedTime      int                       `json:"estimated_time"`      // 预估时间(秒)
	AllocationScore    float64                   `json:"allocation_score"`    // 分配评分
	ExpiryDate         *time.Time                `json:"expiry_date,omitempty"` // 过期日期
	ManufacturingDate  *time.Time                `json:"manufacturing_date,omitempty"` // 生产日期
	QualityStatus      string                    `json:"quality_status"`      // 质量状态
}

// 业务方法

// IsAvailable 检查库存是否可用
func (i *InventoryItem) IsAvailable() bool {
	return i.Status == InventoryStatusAvailable && i.AvailableQuantity > 0
}

// IsExpired 检查是否过期
func (i *InventoryItem) IsExpired() bool {
	if i.ExpiryDate == nil {
		return false
	}
	return time.Now().After(*i.ExpiryDate)
}

// GetAge 获取库存年龄(天)
func (i *InventoryItem) GetAge() int {
	return int(time.Since(i.ReceiptDate).Hours() / 24)
}

// GetExpiryDays 获取距离过期天数
func (i *InventoryItem) GetExpiryDays() *int {
	if i.ExpiryDate == nil {
		return nil
	}
	days := int(i.ExpiryDate.Sub(time.Now()).Hours() / 24)
	return &days
}

// CanAllocate 检查是否可以分配指定数量
func (i *InventoryItem) CanAllocate(quantity int) bool {
	return i.IsAvailable() && i.AvailableQuantity >= quantity
}

// Reserve 预留库存
func (i *InventoryItem) Reserve(reservation Reservation) error {
	if !i.CanAllocate(reservation.Quantity) {
		return fmt.Errorf("insufficient available quantity for reservation")
	}

	i.AvailableQuantity -= reservation.Quantity
	i.ReservedQuantity += reservation.Quantity
	i.Reservations = append(i.Reservations, reservation)
	i.UpdatedAt = time.Now()

	return nil
}

// ReleaseReservation 释放预留
func (i *InventoryItem) ReleaseReservation(reservationID string) error {
	for idx, reservation := range i.Reservations {
		if reservation.ID == reservationID {
			i.AvailableQuantity += reservation.Quantity
			i.ReservedQuantity -= reservation.Quantity
			i.Reservations = append(i.Reservations[:idx], i.Reservations[idx+1:]...)
			i.UpdatedAt = time.Now()
			return nil
		}
	}
	return fmt.Errorf("reservation not found: %s", reservationID)
}

// Allocate 分配库存
func (i *InventoryItem) Allocate(allocation Allocation) error {
	if !i.CanAllocate(allocation.Quantity) {
		return fmt.Errorf("insufficient available quantity for allocation")
	}

	i.AvailableQuantity -= allocation.Quantity
	i.AllocatedQuantity += allocation.Quantity
	i.Allocations = append(i.Allocations, allocation)
	i.UpdatedAt = time.Now()

	// 如果全部分配，更新状态
	if i.AvailableQuantity == 0 && i.ReservedQuantity == 0 {
		i.Status = InventoryStatusAllocated
	}

	return nil
}

// ReleaseAllocation 释放分配
func (i *InventoryItem) ReleaseAllocation(allocationID string) error {
	for idx, allocation := range i.Allocations {
		if allocation.ID == allocationID {
			i.AvailableQuantity += allocation.Quantity
			i.AllocatedQuantity -= allocation.Quantity
			i.Allocations = append(i.Allocations[:idx], i.Allocations[idx+1:]...)
			i.UpdatedAt = time.Now()

			// 如果有可用库存，恢复可用状态
			if i.AvailableQuantity > 0 && i.Status == InventoryStatusAllocated {
				i.Status = InventoryStatusAvailable
			}

			return nil
		}
	}
	return fmt.Errorf("allocation not found: %s", allocationID)
}

// Pick 拣货
func (i *InventoryItem) Pick(quantity int, pickedBy string) error {
	if i.AllocatedQuantity < quantity {
		return fmt.Errorf("insufficient allocated quantity for picking")
	}

	i.AllocatedQuantity -= quantity
	i.PickedQuantity += quantity
	i.UpdatedAt = time.Now()

	// 记录移动
	movement := InventoryMovement{
		ID:             fmt.Sprintf("pick_%d", time.Now().Unix()),
		MovementType:   MovementTypePick,
		FromLocationID: i.LocationID,
		FromTrayID:     i.TrayID,
		Quantity:       quantity,
		ExecutedAt:     &i.UpdatedAt,
		ExecutedBy:     pickedBy,
		Status:         "completed",
		Notes:          "Picked for order fulfillment",
	}
	i.MovementHistory = append(i.MovementHistory, movement)

	// 如果全部拣货，更新状态
	if i.TotalQuantity == i.PickedQuantity {
		i.Status = InventoryStatusPicked
	}

	return nil
}

// Move 移动库存
func (i *InventoryItem) Move(toLocationID, toTrayID string, movedBy string) error {
	if i.Status == InventoryStatusPicked {
		return fmt.Errorf("cannot move picked inventory")
	}

	fromLocationID := i.LocationID
	fromTrayID := i.TrayID

	i.LocationID = toLocationID
	i.TrayID = toTrayID
	i.UpdatedAt = time.Now()
	i.UpdatedBy = movedBy

	// 记录移动
	movement := InventoryMovement{
		ID:             fmt.Sprintf("move_%d", time.Now().Unix()),
		MovementType:   MovementTypeTransfer,
		FromLocationID: fromLocationID,
		ToLocationID:   toLocationID,
		FromTrayID:     fromTrayID,
		ToTrayID:       toTrayID,
		Quantity:       i.TotalQuantity,
		ExecutedAt:     &i.UpdatedAt,
		ExecutedBy:     movedBy,
		Status:         "completed",
		Notes:          "Inventory location transfer",
	}
	i.MovementHistory = append(i.MovementHistory, movement)

	return nil
}

// AdjustQuantity 调整数量
func (i *InventoryItem) AdjustQuantity(newQuantity int, reason string, adjustedBy string) error {
	if newQuantity < 0 {
		return fmt.Errorf("quantity cannot be negative")
	}

	if newQuantity < i.AllocatedQuantity+i.ReservedQuantity+i.PickedQuantity {
		return fmt.Errorf("new quantity cannot be less than allocated/reserved/picked quantity")
	}

	oldQuantity := i.TotalQuantity
	difference := newQuantity - oldQuantity

	i.TotalQuantity = newQuantity
	i.AvailableQuantity += difference
	i.TotalWeight = i.UnitWeight * float64(newQuantity)
	i.TotalVolume = i.UnitVolume * float64(newQuantity)
	i.TotalValue = i.UnitValue * float64(newQuantity)
	i.UpdatedAt = time.Now()
	i.UpdatedBy = adjustedBy

	// 记录移动
	movementType := MovementTypeAdjustment
	movement := InventoryMovement{
		ID:           fmt.Sprintf("adjust_%d", time.Now().Unix()),
		MovementType: movementType,
		Quantity:     abs(difference),
		ExecutedAt:   &i.UpdatedAt,
		ExecutedBy:   adjustedBy,
		Status:       "completed",
		Notes:        fmt.Sprintf("Quantity adjustment: %s. Reason: %s", fmt.Sprintf("%d -> %d", oldQuantity, newQuantity), reason),
	}
	i.MovementHistory = append(i.MovementHistory, movement)

	return nil
}

// UpdateStatus 更新状态
func (i *InventoryItem) UpdateStatus(newStatus InventoryStatus, reason string, updatedBy string) error {
	oldStatus := i.Status
	i.Status = newStatus
	i.UpdatedAt = time.Now()
	i.UpdatedBy = updatedBy

	// 记录状态变更
	movement := InventoryMovement{
		ID:           fmt.Sprintf("status_%d", time.Now().Unix()),
		MovementType: MovementTypeAdjustment,
		ExecutedAt:   &i.UpdatedAt,
		ExecutedBy:   updatedBy,
		Status:       "completed",
		Notes:        fmt.Sprintf("Status changed from %s to %s. Reason: %s", oldStatus, newStatus, reason),
	}
	i.MovementHistory = append(i.MovementHistory, movement)

	return nil
}

// GetUtilizationRate 获取利用率
func (l *InventoryLocation) GetUtilizationRate() float64 {
	if l.MaxItems == 0 {
		return 0
	}
	return float64(l.CurrentItems) / float64(l.MaxItems) * 100
}

// GetWeightUtilization 获取重量利用率
func (l *InventoryLocation) GetWeightUtilization() float64 {
	if l.MaxWeight == 0 {
		return 0
	}
	return l.CurrentWeight / l.MaxWeight * 100
}

// GetVolumeUtilization 获取体积利用率
func (l *InventoryLocation) GetVolumeUtilization() float64 {
	if l.MaxVolume == 0 {
		return 0
	}
	return l.CurrentVolume / l.MaxVolume * 100
}

// IsAvailable 检查位置是否可用
func (l *InventoryLocation) IsAvailable() bool {
	return l.Available && !l.Reserved && !l.Blocked && l.Status == "active"
}

// CanAccommodate 检查是否能容纳指定的库存
func (l *InventoryLocation) CanAccommodate(weight, volume float64, itemCount int) bool {
	if !l.IsAvailable() {
		return false
	}

	return l.CurrentWeight+weight <= l.MaxWeight &&
		   l.CurrentVolume+volume <= l.MaxVolume &&
		   l.CurrentItems+itemCount <= l.MaxItems
}

// AddInventory 添加库存到位置
func (l *InventoryLocation) AddInventory(weight, volume float64, itemCount int) error {
	if !l.CanAccommodate(weight, volume, itemCount) {
		return fmt.Errorf("location cannot accommodate the inventory")
	}

	l.CurrentWeight += weight
	l.CurrentVolume += volume
	l.CurrentItems += itemCount
	l.UpdatedAt = time.Now()

	return nil
}

// RemoveInventory 从位置移除库存
func (l *InventoryLocation) RemoveInventory(weight, volume float64, itemCount int) error {
	if l.CurrentWeight < weight || l.CurrentVolume < volume || l.CurrentItems < itemCount {
		return fmt.Errorf("insufficient inventory in location")
	}

	l.CurrentWeight -= weight
	l.CurrentVolume -= volume
	l.CurrentItems -= itemCount
	l.UpdatedAt = time.Now()

	return nil
}

// CalculateDistance 计算到另一个位置的距离
func (l *InventoryLocation) CalculateDistance(other *InventoryLocation) float64 {
	// 简化的3D距离计算
	dx := l.X - other.X
	dy := l.Y - other.Y
	dz := l.Z - other.Z
	return dx*dx + dy*dy + dz*dz // 不开方，用于比较足够
}

// Validate 验证库存项目
func (i *InventoryItem) Validate() error {
	if i.ID == "" {
		return fmt.Errorf("inventory item ID is required")
	}
	if i.ItemCode == "" {
		return fmt.Errorf("item code is required")
	}
	if i.LocationID == "" {
		return fmt.Errorf("location ID is required")
	}
	if i.TrayID == "" {
		return fmt.Errorf("tray ID is required")
	}
	if i.TotalQuantity < 0 {
		return fmt.Errorf("total quantity cannot be negative")
	}
	if i.AvailableQuantity < 0 {
		return fmt.Errorf("available quantity cannot be negative")
	}
	if i.UnitOfMeasure == "" {
		return fmt.Errorf("unit of measure is required")
	}

	// 验证数量关系
	if i.TotalQuantity != i.AvailableQuantity+i.ReservedQuantity+i.AllocatedQuantity+i.PickedQuantity {
		return fmt.Errorf("quantity calculation error: total != available + reserved + allocated + picked")
	}

	return nil
}

// Validate 验证位置
func (l *InventoryLocation) Validate() error {
	if l.ID == "" {
		return fmt.Errorf("location ID is required")
	}
	if l.LocationCode == "" {
		return fmt.Errorf("location code is required")
	}
	if l.MaxWeight < 0 {
		return fmt.Errorf("max weight cannot be negative")
	}
	if l.MaxVolume < 0 {
		return fmt.Errorf("max volume cannot be negative")
	}
	if l.MaxItems < 0 {
		return fmt.Errorf("max items cannot be negative")
	}
	if l.CurrentWeight < 0 {
		return fmt.Errorf("current weight cannot be negative")
	}
	if l.CurrentVolume < 0 {
		return fmt.Errorf("current volume cannot be negative")
	}
	if l.CurrentItems < 0 {
		return fmt.Errorf("current items cannot be negative")
	}

	// 验证当前值不超过最大值
	if l.CurrentWeight > l.MaxWeight {
		return fmt.Errorf("current weight exceeds maximum")
	}
	if l.CurrentVolume > l.MaxVolume {
		return fmt.Errorf("current volume exceeds maximum")
	}
	if l.CurrentItems > l.MaxItems {
		return fmt.Errorf("current items exceed maximum")
	}

	return nil
}

// Validate 验证分配请求
func (r *AllocationRequest) Validate() error {
	if r.ID == "" {
		return fmt.Errorf("allocation request ID is required")
	}
	if r.OrderID == "" {
		return fmt.Errorf("order ID is required")
	}
	if r.ItemCode == "" {
		return fmt.Errorf("item code is required")
	}
	if r.RequestedQuantity <= 0 {
		return fmt.Errorf("requested quantity must be greater than 0")
	}
	if r.Priority < 0 {
		return fmt.Errorf("priority cannot be negative")
	}
	if r.RequestedBy == "" {
		return fmt.Errorf("requested by is required")
	}

	return nil
}

// AllocationPriority 分配优先级
type AllocationPriority string

const (
	AllocationPriorityLow    AllocationPriority = "low"
	AllocationPriorityNormal AllocationPriority = "normal"
	AllocationPriorityHigh   AllocationPriority = "high"
	AllocationPriorityUrgent AllocationPriority = "urgent"
)

// AllocationStatus 分配状态
type AllocationStatus string

const (
	AllocationStatusPending   AllocationStatus = "pending"
	AllocationStatusAllocated AllocationStatus = "allocated"
	AllocationStatusFailed    AllocationStatus = "failed"
	AllocationStatusReleased  AllocationStatus = "released"
)

// ReservationStatus 预留状态
type ReservationStatus string

const (
	ReservationStatusActive   ReservationStatus = "active"
	ReservationStatusExpired  ReservationStatus = "expired"
	ReservationStatusReleased ReservationStatus = "released"
)

// 辅助函数
func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}