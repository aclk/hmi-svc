package entity

import (
	"fmt"
	"time"
)

// OrderType 订单类型
type OrderType string

const (
	OrderTypeInbound  OrderType = "inbound"  // 入库订单
	OrderTypeOutbound OrderType = "outbound" // 出库订单
	OrderTypeTransfer OrderType = "transfer" // 调拨订单
	OrderTypeCount    OrderType = "count"    // 盘点订单
	OrderTypeReturn   OrderType = "return"   // 退货订单
)

// OrderStatus 订单状态
type OrderStatus string

const (
	OrderStatusDraft      OrderStatus = "draft"       // 草稿
	OrderStatusPending    OrderStatus = "pending"     // 待处理
	OrderStatusPlanning   OrderStatus = "planning"    // 计划中
	OrderStatusAllocated  OrderStatus = "allocated"   // 已分配
	OrderStatusPicking    OrderStatus = "picking"     // 拣货中
	OrderStatusPicked     OrderStatus = "picked"      // 已拣货
	OrderStatusPacking    OrderStatus = "packing"     // 包装中
	OrderStatusPacked     OrderStatus = "packed"      // 已包装
	OrderStatusShipping   OrderStatus = "shipping"    // 发货中
	OrderStatusShipped    OrderStatus = "shipped"     // 已发货
	OrderStatusDelivered  OrderStatus = "delivered"   // 已送达
	OrderStatusCompleted  OrderStatus = "completed"   // 已完成
	OrderStatusCancelled  OrderStatus = "cancelled"   // 已取消
	OrderStatusFailed     OrderStatus = "failed"      // 失败
	OrderStatusOnHold     OrderStatus = "on_hold"     // 暂停
)

// OrderPriority 订单优先级
type OrderPriority string

const (
	OrderPriorityLow      OrderPriority = "low"      // 低优先级
	OrderPriorityNormal   OrderPriority = "normal"   // 正常优先级
	OrderPriorityHigh     OrderPriority = "high"     // 高优先级
	OrderPriorityCritical OrderPriority = "critical" // 紧急优先级
	OrderPriorityRush     OrderPriority = "rush"     // 加急优先级
)

// DeliveryMethod 配送方式
type DeliveryMethod string

const (
	DeliveryMethodStandard DeliveryMethod = "standard" // 标准配送
	DeliveryMethodExpress  DeliveryMethod = "express"  // 快速配送
	DeliveryMethodPickup   DeliveryMethod = "pickup"   // 自提
	DeliveryMethodSameDay  DeliveryMethod = "same_day" // 当日配送
	DeliveryMethodNext     DeliveryMethod = "next_day" // 次日配送
)

// Order 订单实体
type Order struct {
	ID               string          `json:"id"`
	OrderNumber      string          `json:"order_number"`      // 订单号
	ExternalOrderID  string          `json:"external_order_id"` // 外部订单ID
	Type             OrderType       `json:"type"`              // 订单类型
	Status           OrderStatus     `json:"status"`            // 订单状态
	Priority         OrderPriority   `json:"priority"`          // 优先级

	// 客户信息
	CustomerID       string          `json:"customer_id"`       // 客户ID
	CustomerName     string          `json:"customer_name"`     // 客户名称
	CustomerContact  CustomerContact `json:"customer_contact"`  // 客户联系方式

	// 地址信息
	ShippingAddress  Address         `json:"shipping_address"`  // 收货地址
	BillingAddress   Address         `json:"billing_address"`   // 账单地址

	// 配送信息
	DeliveryMethod   DeliveryMethod  `json:"delivery_method"`   // 配送方式
	RequestedDate    *time.Time      `json:"requested_date,omitempty"` // 要求日期
	PromisedDate     *time.Time      `json:"promised_date,omitempty"`  // 承诺日期
	EstimatedDate    *time.Time      `json:"estimated_date,omitempty"` // 预计日期

	// 订单明细
	Items            []OrderItem     `json:"items"`             // 订单项目
	TotalQuantity    int             `json:"total_quantity"`    // 总数量
	TotalWeight      float64         `json:"total_weight"`      // 总重量(kg)
	TotalVolume      float64         `json:"total_volume"`      // 总体积(m³)

	// 费用信息
	Pricing          OrderPricing    `json:"pricing"`           // 价格信息

	// 执行信息
	WaveID           *string         `json:"wave_id,omitempty"`     // 波次ID
	Workflows        []string        `json:"workflows"`             // 关联工作流
	AllocatedItems   []AllocatedItem `json:"allocated_items"`       // 已分配物料
	ExecutionPlan    ExecutionPlan   `json:"execution_plan"`        // 执行计划

	// 进度跟踪
	Progress         OrderProgress   `json:"progress"`          // 订单进度
	Timeline         []OrderEvent    `json:"timeline"`          // 时间线
	Milestones       []Milestone     `json:"milestones"`        // 里程碑

	// 质量和合规
	QualityChecks    []QualityCheck  `json:"quality_checks"`    // 质量检查
	ComplianceInfo   ComplianceInfo  `json:"compliance_info"`   // 合规信息

	// 备注和附件
	Notes            string                     `json:"notes"`            // 备注
	Instructions     string                     `json:"instructions"`     // 特殊指令
	Attachments      []Attachment               `json:"attachments"`      // 附件
	Metadata         map[string]interface{}     `json:"metadata,omitempty"`

	// 审计信息
	CreatedAt        time.Time       `json:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at"`
	CreatedBy        string          `json:"created_by"`
	UpdatedBy        string          `json:"updated_by"`
	ProcessedAt      *time.Time      `json:"processed_at,omitempty"`
	CompletedAt      *time.Time      `json:"completed_at,omitempty"`
}

// OrderItem 订单项目
type OrderItem struct {
	ID               string                     `json:"id"`
	ItemCode         string                     `json:"item_code"`         // 物料编码
	ItemName         string                     `json:"item_name"`         // 物料名称
	ItemBarcode      string                     `json:"item_barcode"`      // 物料条码
	ItemDescription  string                     `json:"item_description"`  // 物料描述

	// 数量信息
	RequestedQty     int                        `json:"requested_qty"`     // 请求数量
	AllocatedQty     int                        `json:"allocated_qty"`     // 已分配数量
	PickedQty        int                        `json:"picked_qty"`        // 已拣货数量
	ShippedQty       int                        `json:"shipped_qty"`       // 已发货数量
	BackorderQty     int                        `json:"backorder_qty"`     // 缺货数量

	// 规格信息
	UnitOfMeasure    string                     `json:"unit_of_measure"`   // 计量单位
	UnitWeight       float64                    `json:"unit_weight"`       // 单位重量
	UnitVolume       float64                    `json:"unit_volume"`       // 单位体积

	// 价格信息
	UnitPrice        float64                    `json:"unit_price"`        // 单价
	TotalPrice       float64                    `json:"total_price"`       // 总价

	// 存储要求
	StorageRequirements StorageRequirements     `json:"storage_requirements"` // 存储要求

	// 执行信息
	PickingStrategy  PickingStrategy            `json:"picking_strategy"`  // 拣货策略
	PackingRequirements PackingRequirements     `json:"packing_requirements"` // 包装要求

	// 质量控制
	QualityRequirements QualityRequirements     `json:"quality_requirements"` // 质量要求
	LotControl       LotControl                 `json:"lot_control"`       // 批次控制

	// 备注和特殊指令
	Notes            string                     `json:"notes"`
	SpecialHandling  []string                   `json:"special_handling"`  // 特殊处理要求
	Metadata         map[string]interface{}     `json:"metadata,omitempty"`
}

// CustomerContact 客户联系方式
type CustomerContact struct {
	Phone            string `json:"phone"`             // 电话
	Email            string `json:"email"`             // 邮箱
	ContactPerson    string `json:"contact_person"`    // 联系人
	AlternatePhone   string `json:"alternate_phone"`   // 备用电话
	WeChat           string `json:"wechat"`            // 微信
	QQ               string `json:"qq"`                // QQ
}

// Address 地址信息
type Address struct {
	Name             string  `json:"name"`              // 收件人姓名
	Phone            string  `json:"phone"`             // 电话
	Country          string  `json:"country"`           // 国家
	Province         string  `json:"province"`          // 省份
	City             string  `json:"city"`              // 城市
	District         string  `json:"district"`          // 区县
	Street           string  `json:"street"`            // 街道
	DetailedAddress  string  `json:"detailed_address"`  // 详细地址
	PostalCode       string  `json:"postal_code"`       // 邮政编码
	Latitude         float64 `json:"latitude"`          // 纬度
	Longitude        float64 `json:"longitude"`         // 经度
	DeliveryInstructions string `json:"delivery_instructions"` // 配送说明
}

// OrderPricing 订单价格信息
type OrderPricing struct {
	SubTotal         float64 `json:"sub_total"`         // 小计
	TaxAmount        float64 `json:"tax_amount"`        // 税额
	ShippingFee      float64 `json:"shipping_fee"`      // 运费
	HandlingFee      float64 `json:"handling_fee"`      // 处理费
	DiscountAmount   float64 `json:"discount_amount"`   // 折扣金额
	CouponAmount     float64 `json:"coupon_amount"`     // 优惠券金额
	TotalAmount      float64 `json:"total_amount"`      // 总金额
	Currency         string  `json:"currency"`          // 币种
	ExchangeRate     float64 `json:"exchange_rate"`     // 汇率
}

// AllocatedItem 已分配物料
type AllocatedItem struct {
	ItemCode         string                  `json:"item_code"`
	RequestedQty     int                     `json:"requested_qty"`
	AllocatedQty     int                     `json:"allocated_qty"`
	Allocations      []InventoryAllocation   `json:"allocations"`
	AllocationTime   time.Time               `json:"allocation_time"`
	AllocatedBy      string                  `json:"allocated_by"`
}

// InventoryAllocation 库存分配
type InventoryAllocation struct {
	LocationID       string    `json:"location_id"`       // 位置ID
	TrayID           string    `json:"tray_id"`           // 托盘ID
	LotNumber        string    `json:"lot_number"`        // 批次号
	ExpiryDate       *time.Time `json:"expiry_date,omitempty"` // 过期日期
	Quantity         int       `json:"quantity"`          // 数量
	ReservedAt       time.Time `json:"reserved_at"`       // 预留时间
	ReservedBy       string    `json:"reserved_by"`       // 预留人
}

// ExecutionPlan 执行计划
type ExecutionPlan struct {
	PlanID           string                    `json:"plan_id"`
	EstimatedStart   time.Time                 `json:"estimated_start"`   // 预计开始时间
	EstimatedEnd     time.Time                 `json:"estimated_end"`     // 预计结束时间
	WorkStations     []string                  `json:"work_stations"`     // 工作站
	RequiredOperators int                      `json:"required_operators"` // 需要操作员数量
	EstimatedDuration int                      `json:"estimated_duration"` // 预计时长(分钟)
	PickingZones     []string                  `json:"picking_zones"`     // 拣货区域
	PackingStations  []string                  `json:"packing_stations"`  // 包装站
	ShippingDock     string                    `json:"shipping_dock"`     // 发货码头
	RoutingPlan      RoutingPlan               `json:"routing_plan"`      // 路线规划
	ResourceRequirements ResourceRequirements  `json:"resource_requirements"` // 资源需求
}

// RoutingPlan 路线规划
type RoutingPlan struct {
	RouteID          string               `json:"route_id"`
	TotalDistance    float64              `json:"total_distance"`    // 总距离(米)
	EstimatedTime    int                  `json:"estimated_time"`    // 预计时间(分钟)
	Waypoints        []Waypoint           `json:"waypoints"`         // 路径点
	OptimizedOrder   []string             `json:"optimized_order"`   // 优化后的顺序
}

// Waypoint 路径点
type Waypoint struct {
	LocationID       string    `json:"location_id"`
	ItemCodes        []string  `json:"item_codes"`
	EstimatedTime    int       `json:"estimated_time"`
	Instructions     string    `json:"instructions"`
	Order            int       `json:"order"`
}

// ResourceRequirements 资源需求
type ResourceRequirements struct {
	Equipment        []EquipmentRequirement `json:"equipment"`         // 设备需求
	Materials        []MaterialRequirement  `json:"materials"`         // 材料需求
	Space            SpaceRequirement       `json:"space"`             // 空间需求
	Skills           []SkillRequirement     `json:"skills"`            // 技能需求
}

// EquipmentRequirement 设备需求
type EquipmentRequirement struct {
	EquipmentType    string    `json:"equipment_type"`
	Quantity         int       `json:"quantity"`
	Duration         int       `json:"duration"`
	SpecialFeatures  []string  `json:"special_features"`
}

// MaterialRequirement 材料需求
type MaterialRequirement struct {
	MaterialType     string  `json:"material_type"`
	Quantity         int     `json:"quantity"`
	Specifications   string  `json:"specifications"`
}

// SpaceRequirement 空间需求
type SpaceRequirement struct {
	AreaRequired     float64   `json:"area_required"`     // 所需面积(m²)
	HeightRequired   float64   `json:"height_required"`   // 所需高度(m)
	TemperatureRange string    `json:"temperature_range"` // 温度范围
	HumidityRange    string    `json:"humidity_range"`    // 湿度范围
	SpecialConditions []string `json:"special_conditions"` // 特殊条件
}

// SkillRequirement 技能需求
type SkillRequirement struct {
	SkillType        string `json:"skill_type"`
	MinLevel         string `json:"min_level"`
	Required         bool   `json:"required"`
	PreferredLevel   string `json:"preferred_level"`
}

// OrderProgress 订单进度
type OrderProgress struct {
	CurrentStage     string    `json:"current_stage"`     // 当前阶段
	CompletionRate   float64   `json:"completion_rate"`   // 完成率(%)
	ItemsProcessed   int       `json:"items_processed"`   // 已处理项目数
	ItemsRemaining   int       `json:"items_remaining"`   // 剩余项目数
	StageProgress    map[string]float64 `json:"stage_progress"` // 各阶段进度
	LastUpdated      time.Time `json:"last_updated"`      // 最后更新时间
	UpdatedBy        string    `json:"updated_by"`        // 更新人
}

// OrderEvent 订单事件
type OrderEvent struct {
	ID               string                     `json:"id"`
	EventType        string                     `json:"event_type"`        // 事件类型
	EventName        string                     `json:"event_name"`        // 事件名称
	Description      string                     `json:"description"`       // 描述
	Timestamp        time.Time                  `json:"timestamp"`         // 时间戳
	Actor            string                     `json:"actor"`             // 执行者
	ActorType        string                     `json:"actor_type"`        // 执行者类型(user/system)
	OldValue         interface{}                `json:"old_value,omitempty"` // 旧值
	NewValue         interface{}                `json:"new_value,omitempty"` // 新值
	Metadata         map[string]interface{}     `json:"metadata,omitempty"`
}

// Milestone 里程碑
type Milestone struct {
	ID               string     `json:"id"`
	Name             string     `json:"name"`              // 里程碑名称
	Description      string     `json:"description"`       // 描述
	TargetDate       time.Time  `json:"target_date"`       // 目标日期
	ActualDate       *time.Time `json:"actual_date,omitempty"` // 实际日期
	Status           string     `json:"status"`            // 状态
	CriticalPath     bool       `json:"critical_path"`     // 是否关键路径
	Dependencies     []string   `json:"dependencies"`      // 依赖项
	CompletionRate   float64    `json:"completion_rate"`   // 完成率
}

// QualityCheck 质量检查
type QualityCheck struct {
	ID               string                     `json:"id"`
	CheckType        string                     `json:"check_type"`        // 检查类型
	CheckPoint       string                     `json:"check_point"`       // 检查点
	Status           string                     `json:"status"`            // 状态
	Result           string                     `json:"result"`            // 结果
	Defects          []QualityDefect            `json:"defects"`           // 缺陷
	Inspector        string                     `json:"inspector"`         // 检查员
	InspectionTime   time.Time                  `json:"inspection_time"`   // 检查时间
	Notes            string                     `json:"notes"`             // 备注
}

// QualityDefect 质量缺陷
type QualityDefect struct {
	DefectType       string    `json:"defect_type"`       // 缺陷类型
	Severity         string    `json:"severity"`          // 严重程度
	Description      string    `json:"description"`       // 描述
	Location         string    `json:"location"`          // 位置
	CorrectiveAction string    `json:"corrective_action"` // 纠正措施
	DetectedAt       time.Time `json:"detected_at"`       // 发现时间
	DetectedBy       string    `json:"detected_by"`       // 发现人
}

// ComplianceInfo 合规信息
type ComplianceInfo struct {
	Regulations      []string               `json:"regulations"`       // 适用法规
	Certifications   []string               `json:"certifications"`    // 认证要求
	Permits          []string               `json:"permits"`           // 许可证
	Restrictions     []ComplianceRestriction `json:"restrictions"`     // 限制条件
	Documentation    []string               `json:"documentation"`     // 所需文档
	ComplianceStatus string                 `json:"compliance_status"` // 合规状态
	LastChecked      time.Time              `json:"last_checked"`      // 最后检查时间
	CheckedBy        string                 `json:"checked_by"`        // 检查人
}

// ComplianceRestriction 合规限制
type ComplianceRestriction struct {
	Type             string `json:"type"`              // 限制类型
	Description      string `json:"description"`       // 描述
	Requirement      string `json:"requirement"`       // 要求
	Verification     string `json:"verification"`      // 验证方法
}

// Attachment 附件
type Attachment struct {
	ID               string    `json:"id"`
	FileName         string    `json:"file_name"`         // 文件名
	FileType         string    `json:"file_type"`         // 文件类型
	FileSize         int64     `json:"file_size"`         // 文件大小
	FilePath         string    `json:"file_path"`         // 文件路径
	Description      string    `json:"description"`       // 描述
	UploadedAt       time.Time `json:"uploaded_at"`       // 上传时间
	UploadedBy       string    `json:"uploaded_by"`       // 上传人
}

// StorageRequirements 存储要求
type StorageRequirements struct {
	TemperatureMin   float64  `json:"temperature_min"`   // 最低温度
	TemperatureMax   float64  `json:"temperature_max"`   // 最高温度
	HumidityMin      float64  `json:"humidity_min"`      // 最低湿度
	HumidityMax      float64  `json:"humidity_max"`      // 最高湿度
	LightSensitive   bool     `json:"light_sensitive"`   // 光敏
	Fragile          bool     `json:"fragile"`           // 易碎
	Hazardous        bool     `json:"hazardous"`         // 危险品
	StorageZone      string   `json:"storage_zone"`      // 存储区域
	StackingLimit    int      `json:"stacking_limit"`    // 堆叠限制
	SpecialHandling  []string `json:"special_handling"`  // 特殊处理
}

// PickingStrategy 拣货策略
type PickingStrategy struct {
	Method           string   `json:"method"`            // 拣货方法
	Priority         int      `json:"priority"`          // 优先级
	BatchingAllowed  bool     `json:"batching_allowed"`  // 允许批次拣货
	ZoneRestriction  []string `json:"zone_restriction"`  // 区域限制
	EquipmentNeeded  []string `json:"equipment_needed"`  // 所需设备
}

// PackingRequirements 包装要求
type PackingRequirements struct {
	PackingMaterial  string   `json:"packing_material"`  // 包装材料
	PackingMethod    string   `json:"packing_method"`    // 包装方法
	ProtectionLevel  string   `json:"protection_level"`  // 保护等级
	LabelRequirements []string `json:"label_requirements"` // 标签要求
	PackingInstructions string `json:"packing_instructions"` // 包装说明
}

// QualityRequirements 质量要求
type QualityRequirements struct {
	InspectionLevel  string   `json:"inspection_level"`  // 检查等级
	TestingRequired  []string `json:"testing_required"`  // 所需测试
	Tolerances       map[string]float64 `json:"tolerances"` // 公差
	SamplingRate     float64  `json:"sampling_rate"`     // 抽样率
	AcceptanceCriteria string `json:"acceptance_criteria"` // 验收标准
}

// LotControl 批次控制
type LotControl struct {
	TrackingRequired bool      `json:"tracking_required"` // 需要批次跟踪
	LotNumber        string    `json:"lot_number"`        // 批次号
	ExpiryDate       *time.Time `json:"expiry_date,omitempty"` // 过期日期
	ManufacturingDate *time.Time `json:"manufacturing_date,omitempty"` // 生产日期
	FIFO             bool      `json:"fifo"`              // 先进先出
	FEFO             bool      `json:"fefo"`              // 先过期先出
}

// 业务方法

// IsActive 检查订单是否活跃
func (o *Order) IsActive() bool {
	return o.Status != OrderStatusCompleted &&
		   o.Status != OrderStatusCancelled &&
		   o.Status != OrderStatusFailed
}

// CanBeCancelled 检查订单是否可以取消
func (o *Order) CanBeCancelled() bool {
	return o.Status == OrderStatusDraft ||
		   o.Status == OrderStatusPending ||
		   o.Status == OrderStatusPlanning ||
		   o.Status == OrderStatusAllocated
}

// GetTotalItems 获取订单项目总数
func (o *Order) GetTotalItems() int {
	return len(o.Items)
}

// CalculateTotalQuantity 计算总数量
func (o *Order) CalculateTotalQuantity() int {
	total := 0
	for _, item := range o.Items {
		total += item.RequestedQty
	}
	return total
}

// CalculateTotalWeight 计算总重量
func (o *Order) CalculateTotalWeight() float64 {
	total := 0.0
	for _, item := range o.Items {
		total += item.UnitWeight * float64(item.RequestedQty)
	}
	return total
}

// CalculateTotalVolume 计算总体积
func (o *Order) CalculateTotalVolume() float64 {
	total := 0.0
	for _, item := range o.Items {
		total += item.UnitVolume * float64(item.RequestedQty)
	}
	return total
}

// UpdateProgress 更新订单进度
func (o *Order) UpdateProgress(stage string, rate float64, updatedBy string) {
	now := time.Now()
	o.Progress.CurrentStage = stage
	o.Progress.CompletionRate = rate
	o.Progress.LastUpdated = now
	o.Progress.UpdatedBy = updatedBy
	o.UpdatedAt = now
	o.UpdatedBy = updatedBy

	// 记录进度事件
	event := OrderEvent{
		ID:          fmt.Sprintf("progress_%d", now.Unix()),
		EventType:   "progress_update",
		EventName:   "Progress Updated",
		Description: fmt.Sprintf("Order progress updated to %.2f%% in stage %s", rate, stage),
		Timestamp:   now,
		Actor:       updatedBy,
		ActorType:   "user",
		NewValue:    map[string]interface{}{"stage": stage, "rate": rate},
	}
	o.Timeline = append(o.Timeline, event)
}

// ChangeStatus 更改订单状态
func (o *Order) ChangeStatus(newStatus OrderStatus, reason string, changedBy string) error {
	if !o.isValidStatusTransition(newStatus) {
		return fmt.Errorf("invalid status transition from %s to %s", o.Status, newStatus)
	}

	oldStatus := o.Status
	now := time.Now()

	o.Status = newStatus
	o.UpdatedAt = now
	o.UpdatedBy = changedBy

	// 设置完成时间
	if newStatus == OrderStatusCompleted {
		o.CompletedAt = &now
	}

	// 记录状态变更事件
	event := OrderEvent{
		ID:          fmt.Sprintf("status_%d", now.Unix()),
		EventType:   "status_change",
		EventName:   "Status Changed",
		Description: fmt.Sprintf("Order status changed from %s to %s. Reason: %s", oldStatus, newStatus, reason),
		Timestamp:   now,
		Actor:       changedBy,
		ActorType:   "user",
		OldValue:    oldStatus,
		NewValue:    newStatus,
		Metadata:    map[string]interface{}{"reason": reason},
	}
	o.Timeline = append(o.Timeline, event)

	return nil
}

// isValidStatusTransition 检查状态转换是否有效
func (o *Order) isValidStatusTransition(newStatus OrderStatus) bool {
	validTransitions := map[OrderStatus][]OrderStatus{
		OrderStatusDraft:     {OrderStatusPending, OrderStatusCancelled},
		OrderStatusPending:   {OrderStatusPlanning, OrderStatusOnHold, OrderStatusCancelled},
		OrderStatusPlanning:  {OrderStatusAllocated, OrderStatusOnHold, OrderStatusCancelled},
		OrderStatusAllocated: {OrderStatusPicking, OrderStatusOnHold, OrderStatusCancelled},
		OrderStatusPicking:   {OrderStatusPicked, OrderStatusOnHold, OrderStatusFailed},
		OrderStatusPicked:    {OrderStatusPacking, OrderStatusShipping, OrderStatusCompleted},
		OrderStatusPacking:   {OrderStatusPacked, OrderStatusFailed},
		OrderStatusPacked:    {OrderStatusShipping, OrderStatusCompleted},
		OrderStatusShipping:  {OrderStatusShipped, OrderStatusDelivered, OrderStatusFailed},
		OrderStatusShipped:   {OrderStatusDelivered, OrderStatusCompleted},
		OrderStatusDelivered: {OrderStatusCompleted},
		OrderStatusOnHold:    {OrderStatusPending, OrderStatusPlanning, OrderStatusAllocated, OrderStatusPicking, OrderStatusCancelled},
		OrderStatusFailed:    {OrderStatusPending, OrderStatusCancelled},
	}

	allowedStatuses, exists := validTransitions[o.Status]
	if !exists {
		return false
	}

	for _, allowed := range allowedStatuses {
		if allowed == newStatus {
			return true
		}
	}

	return false
}

// AddItem 添加订单项目
func (o *Order) AddItem(item OrderItem) error {
	// 检查是否已存在相同物料
	for i, existingItem := range o.Items {
		if existingItem.ItemCode == item.ItemCode {
			// 合并数量
			o.Items[i].RequestedQty += item.RequestedQty
			o.Items[i].TotalPrice += item.TotalPrice
			o.recalculateTotals()
			return nil
		}
	}

	// 添加新项目
	o.Items = append(o.Items, item)
	o.recalculateTotals()
	return nil
}

// RemoveItem 移除订单项目
func (o *Order) RemoveItem(itemCode string) error {
	for i, item := range o.Items {
		if item.ItemCode == itemCode {
			o.Items = append(o.Items[:i], o.Items[i+1:]...)
			o.recalculateTotals()
			return nil
		}
	}
	return fmt.Errorf("item with code %s not found", itemCode)
}

// UpdateItem 更新订单项目
func (o *Order) UpdateItem(itemCode string, updatedItem OrderItem) error {
	for i, item := range o.Items {
		if item.ItemCode == itemCode {
			o.Items[i] = updatedItem
			o.recalculateTotals()
			return nil
		}
	}
	return fmt.Errorf("item with code %s not found", itemCode)
}

// recalculateTotals 重新计算总计
func (o *Order) recalculateTotals() {
	o.TotalQuantity = o.CalculateTotalQuantity()
	o.TotalWeight = o.CalculateTotalWeight()
	o.TotalVolume = o.CalculateTotalVolume()

	// 重新计算价格
	subTotal := 0.0
	for _, item := range o.Items {
		subTotal += item.TotalPrice
	}
	o.Pricing.SubTotal = subTotal
	o.Pricing.TotalAmount = subTotal + o.Pricing.TaxAmount + o.Pricing.ShippingFee +
							o.Pricing.HandlingFee - o.Pricing.DiscountAmount - o.Pricing.CouponAmount
}

// AllocateInventory 分配库存
func (o *Order) AllocateInventory(allocations map[string][]InventoryAllocation, allocatedBy string) error {
	if o.Status != OrderStatusPlanning {
		return fmt.Errorf("order must be in planning status to allocate inventory")
	}

	now := time.Now()

	for itemCode, itemAllocations := range allocations {
		// 找到对应的订单项目
		var orderItem *OrderItem
		for i := range o.Items {
			if o.Items[i].ItemCode == itemCode {
				orderItem = &o.Items[i]
				break
			}
		}

		if orderItem == nil {
			return fmt.Errorf("item %s not found in order", itemCode)
		}

		// 计算总分配数量
		totalAllocated := 0
		for _, allocation := range itemAllocations {
			totalAllocated += allocation.Quantity
		}

		// 更新订单项目的分配数量
		orderItem.AllocatedQty = totalAllocated
		if totalAllocated < orderItem.RequestedQty {
			orderItem.BackorderQty = orderItem.RequestedQty - totalAllocated
		}

		// 添加到已分配物料列表
		allocatedItem := AllocatedItem{
			ItemCode:       itemCode,
			RequestedQty:   orderItem.RequestedQty,
			AllocatedQty:   totalAllocated,
			Allocations:    itemAllocations,
			AllocationTime: now,
			AllocatedBy:    allocatedBy,
		}
		o.AllocatedItems = append(o.AllocatedItems, allocatedItem)
	}

	// 检查是否完全分配
	fullyAllocated := true
	for _, item := range o.Items {
		if item.AllocatedQty < item.RequestedQty {
			fullyAllocated = false
			break
		}
	}

	if fullyAllocated {
		o.ChangeStatus(OrderStatusAllocated, "Inventory fully allocated", allocatedBy)
	}

	return nil
}

// CreateWorkflows 创建工作流
func (o *Order) CreateWorkflows(workflowIDs []string) error {
	if o.Status != OrderStatusAllocated {
		return fmt.Errorf("order must be allocated to create workflows")
	}

	o.Workflows = workflowIDs
	return nil
}

// AddMilestone 添加里程碑
func (o *Order) AddMilestone(milestone Milestone) {
	o.Milestones = append(o.Milestones, milestone)
}

// UpdateMilestone 更新里程碑
func (o *Order) UpdateMilestone(milestoneID string, completionRate float64, actualDate *time.Time) error {
	for i, milestone := range o.Milestones {
		if milestone.ID == milestoneID {
			o.Milestones[i].CompletionRate = completionRate
			if actualDate != nil {
				o.Milestones[i].ActualDate = actualDate
				if completionRate >= 100.0 {
					o.Milestones[i].Status = "completed"
				}
			}
			return nil
		}
	}
	return fmt.Errorf("milestone with ID %s not found", milestoneID)
}

// GetOverdueItems 获取超期项目
func (o *Order) GetOverdueItems() []string {
	if o.RequestedDate == nil {
		return nil
	}

	now := time.Now()
	if now.After(*o.RequestedDate) && o.Status != OrderStatusCompleted {
		var overdueItems []string
		for _, item := range o.Items {
			if item.PickedQty < item.RequestedQty {
				overdueItems = append(overdueItems, item.ItemCode)
			}
		}
		return overdueItems
	}

	return nil
}

// IsExpedite 检查是否需要加急处理
func (o *Order) IsExpedite() bool {
	return o.Priority == OrderPriorityRush || o.Priority == OrderPriorityCritical
}

// GetEstimatedCompletionTime 获取预计完成时间
func (o *Order) GetEstimatedCompletionTime() *time.Time {
	if o.ExecutionPlan.EstimatedEnd.IsZero() {
		return nil
	}
	return &o.ExecutionPlan.EstimatedEnd
}

// Validate 验证订单数据
func (o *Order) Validate() error {
	if o.ID == "" {
		return fmt.Errorf("order ID is required")
	}
	if o.OrderNumber == "" {
		return fmt.Errorf("order number is required")
	}
	if o.CustomerID == "" {
		return fmt.Errorf("customer ID is required")
	}
	if len(o.Items) == 0 {
		return fmt.Errorf("order must have at least one item")
	}
	if o.CreatedBy == "" {
		return fmt.Errorf("created by is required")
	}

	// 验证订单项目
	for i, item := range o.Items {
		if item.ItemCode == "" {
			return fmt.Errorf("item code is required for item %d", i+1)
		}
		if item.RequestedQty <= 0 {
			return fmt.Errorf("requested quantity must be greater than 0 for item %d", i+1)
		}
		if item.UnitPrice < 0 {
			return fmt.Errorf("unit price cannot be negative for item %d", i+1)
		}
	}

	// 验证地址信息
	if o.Type == OrderTypeOutbound {
		if o.ShippingAddress.Name == "" {
			return fmt.Errorf("shipping address name is required for outbound orders")
		}
		if o.ShippingAddress.Phone == "" {
			return fmt.Errorf("shipping address phone is required for outbound orders")
		}
	}

	return nil
}