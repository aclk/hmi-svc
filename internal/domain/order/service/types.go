package service

import (
	"context"
	"fmt"
	"time"

	"go-backend/internal/domain/order/entity"
)

// 请求类型定义

// CreateOrderRequest 创建订单请求
type CreateOrderRequest struct {
	OrderNumber      string                     `json:"order_number" binding:"required"`
	ExternalOrderID  string                     `json:"external_order_id"`
	Type             entity.OrderType           `json:"type" binding:"required"`
	Priority         entity.OrderPriority       `json:"priority" binding:"required"`
	CustomerID       string                     `json:"customer_id" binding:"required"`
	CustomerName     string                     `json:"customer_name" binding:"required"`
	CustomerContact  entity.CustomerContact     `json:"customer_contact"`
	ShippingAddress  entity.Address             `json:"shipping_address"`
	BillingAddress   entity.Address             `json:"billing_address"`
	DeliveryMethod   entity.DeliveryMethod      `json:"delivery_method" binding:"required"`
	RequestedDate    *time.Time                 `json:"requested_date,omitempty"`
	Items            []CreateOrderItemRequest   `json:"items" binding:"required,min=1"`
	Notes            string                     `json:"notes"`
	Instructions     string                     `json:"instructions"`
	CreatedBy        string                     `json:"created_by" binding:"required"`
	Metadata         map[string]interface{}     `json:"metadata,omitempty"`
}

// CreateOrderItemRequest 创建订单项目请求
type CreateOrderItemRequest struct {
	ItemCode         string                     `json:"item_code" binding:"required"`
	ItemName         string                     `json:"item_name" binding:"required"`
	ItemBarcode      string                     `json:"item_barcode"`
	ItemDescription  string                     `json:"item_description"`
	RequestedQty     int                        `json:"requested_qty" binding:"required,min=1"`
	UnitOfMeasure    string                     `json:"unit_of_measure" binding:"required"`
	UnitWeight       float64                    `json:"unit_weight"`
	UnitVolume       float64                    `json:"unit_volume"`
	UnitPrice        float64                    `json:"unit_price" binding:"required,min=0"`
	StorageRequirements entity.StorageRequirements `json:"storage_requirements"`
	PickingStrategy  entity.PickingStrategy     `json:"picking_strategy"`
	PackingRequirements entity.PackingRequirements `json:"packing_requirements"`
	QualityRequirements entity.QualityRequirements `json:"quality_requirements"`
	LotControl       entity.LotControl          `json:"lot_control"`
	Notes            string                     `json:"notes"`
	SpecialHandling  []string                   `json:"special_handling"`
	Metadata         map[string]interface{}     `json:"metadata,omitempty"`
}

// UpdateOrderRequest 更新订单请求
type UpdateOrderRequest struct {
	Priority         *entity.OrderPriority      `json:"priority,omitempty"`
	CustomerContact  *entity.CustomerContact    `json:"customer_contact,omitempty"`
	ShippingAddress  *entity.Address            `json:"shipping_address,omitempty"`
	BillingAddress   *entity.Address            `json:"billing_address,omitempty"`
	DeliveryMethod   *entity.DeliveryMethod     `json:"delivery_method,omitempty"`
	RequestedDate    *time.Time                 `json:"requested_date,omitempty"`
	PromisedDate     *time.Time                 `json:"promised_date,omitempty"`
	Notes            *string                    `json:"notes,omitempty"`
	Instructions     *string                    `json:"instructions,omitempty"`
	UpdatedBy        string                     `json:"updated_by" binding:"required"`
	Metadata         map[string]interface{}     `json:"metadata,omitempty"`
}

// ChangeOrderStatusRequest 更改订单状态请求
type ChangeOrderStatusRequest struct {
	NewStatus        entity.OrderStatus         `json:"new_status" binding:"required"`
	Reason           string                     `json:"reason" binding:"required"`
	ChangedBy        string                     `json:"changed_by" binding:"required"`
	Metadata         map[string]interface{}     `json:"metadata,omitempty"`
}

// AllocateInventoryRequest 分配库存请求
type AllocateInventoryRequest struct {
	Allocations      map[string][]AllocationRequest `json:"allocations" binding:"required"`
	AllocatedBy      string                     `json:"allocated_by" binding:"required"`
	AutoCreate       bool                       `json:"auto_create"`         // 自动创建工作流
	PreferredZones   []string                   `json:"preferred_zones"`     // 偏好区域
	AllocationStrategy string                   `json:"allocation_strategy"` // 分配策略
}

// AllocationRequest 分配请求
type AllocationRequest struct {
	LocationID       string     `json:"location_id" binding:"required"`
	TrayID           string     `json:"tray_id" binding:"required"`
	LotNumber        string     `json:"lot_number"`
	ExpiryDate       *time.Time `json:"expiry_date,omitempty"`
	Quantity         int        `json:"quantity" binding:"required,min=1"`
}

// CreateWorkflowsRequest 创建工作流请求
type CreateWorkflowsRequest struct {
	WorkflowType     string                     `json:"workflow_type" binding:"required"` // pick, put, etc.
	Priority         entity.OrderPriority       `json:"priority"`
	WorkStations     []string                   `json:"work_stations"`
	PreferredOperators []string                 `json:"preferred_operators"`
	ScheduledStart   *time.Time                 `json:"scheduled_start,omitempty"`
	CreatedBy        string                     `json:"created_by" binding:"required"`
	Metadata         map[string]interface{}     `json:"metadata,omitempty"`
}

// UpdateProgressRequest 更新进度请求
type UpdateProgressRequest struct {
	Stage            string                     `json:"stage" binding:"required"`
	CompletionRate   float64                    `json:"completion_rate" binding:"required,min=0,max=100"`
	ItemsProcessed   int                        `json:"items_processed"`
	ItemsRemaining   int                        `json:"items_remaining"`
	UpdatedBy        string                     `json:"updated_by" binding:"required"`
	Notes            string                     `json:"notes"`
}

// AddMilestoneRequest 添加里程碑请求
type AddMilestoneRequest struct {
	Name             string     `json:"name" binding:"required"`
	Description      string     `json:"description"`
	TargetDate       time.Time  `json:"target_date" binding:"required"`
	CriticalPath     bool       `json:"critical_path"`
	Dependencies     []string   `json:"dependencies"`
	CreatedBy        string     `json:"created_by" binding:"required"`
}

// UpdateMilestoneRequest 更新里程碑请求
type UpdateMilestoneRequest struct {
	CompletionRate   float64    `json:"completion_rate" binding:"required,min=0,max=100"`
	ActualDate       *time.Time `json:"actual_date,omitempty"`
	Status           string     `json:"status"`
	UpdatedBy        string     `json:"updated_by" binding:"required"`
	Notes            string     `json:"notes"`
}

// OrderPickRequest 订单拣货请求
type OrderPickRequest struct {
	ItemCode         string                     `json:"item_code" binding:"required"`
	PickedQty        int                        `json:"picked_qty" binding:"required,min=0"`
	LocationID       string                     `json:"location_id" binding:"required"`
	TrayID           string                     `json:"tray_id" binding:"required"`
	LotNumber        string                     `json:"lot_number"`
	OperatorID       string                     `json:"operator_id" binding:"required"`
	VerificationData map[string]interface{}     `json:"verification_data,omitempty"`
	Notes            string                     `json:"notes"`
}

// OrderPackRequest 订单包装请求
type OrderPackRequest struct {
	PackingMaterial  string                     `json:"packing_material" binding:"required"`
	PackingMethod    string                     `json:"packing_method" binding:"required"`
	PackageCount     int                        `json:"package_count" binding:"required,min=1"`
	TotalWeight      float64                    `json:"total_weight"`
	TotalVolume      float64                    `json:"total_volume"`
	PackedBy         string                     `json:"packed_by" binding:"required"`
	QualityCheck     bool                       `json:"quality_check"`
	Notes            string                     `json:"notes"`
}

// OrderShipRequest 订单发货请求
type OrderShipRequest struct {
	CarrierID        string                     `json:"carrier_id" binding:"required"`
	TrackingNumber   string                     `json:"tracking_number" binding:"required"`
	ShippingMethod   string                     `json:"shipping_method" binding:"required"`
	EstimatedDelivery *time.Time                `json:"estimated_delivery,omitempty"`
	ShippingCost     float64                    `json:"shipping_cost"`
	ShippedBy        string                     `json:"shipped_by" binding:"required"`
	Notes            string                     `json:"notes"`
}

// QualityCheckRequest 质量检查请求
type QualityCheckRequest struct {
	CheckType        string                     `json:"check_type" binding:"required"`
	CheckPoint       string                     `json:"check_point" binding:"required"`
	Inspector        string                     `json:"inspector" binding:"required"`
	Results          map[string]interface{}     `json:"results"`
	Defects          []QualityDefectRequest     `json:"defects"`
	Notes            string                     `json:"notes"`
}

// QualityDefectRequest 质量缺陷请求
type QualityDefectRequest struct {
	DefectType       string `json:"defect_type" binding:"required"`
	Severity         string `json:"severity" binding:"required"`
	Description      string `json:"description" binding:"required"`
	Location         string `json:"location"`
	CorrectiveAction string `json:"corrective_action"`
}

// 响应类型定义

// OrderInfo 订单信息
type OrderInfo struct {
	ID               string                     `json:"id"`
	OrderNumber      string                     `json:"order_number"`
	ExternalOrderID  string                     `json:"external_order_id"`
	Type             entity.OrderType           `json:"type"`
	Status           entity.OrderStatus         `json:"status"`
	Priority         entity.OrderPriority       `json:"priority"`
	CustomerID       string                     `json:"customer_id"`
	CustomerName     string                     `json:"customer_name"`
	TotalQuantity    int                        `json:"total_quantity"`
	TotalWeight      float64                    `json:"total_weight"`
	TotalVolume      float64                    `json:"total_volume"`
	TotalAmount      float64                    `json:"total_amount"`
	Currency         string                     `json:"currency"`
	RequestedDate    *time.Time                 `json:"requested_date,omitempty"`
	PromisedDate     *time.Time                 `json:"promised_date,omitempty"`
	EstimatedDate    *time.Time                 `json:"estimated_date,omitempty"`
	CompletionRate   float64                    `json:"completion_rate"`
	CurrentStage     string                     `json:"current_stage"`
	ItemCount        int                        `json:"item_count"`
	WorkflowCount    int                        `json:"workflow_count"`
	CreatedAt        time.Time                  `json:"created_at"`
	UpdatedAt        time.Time                  `json:"updated_at"`
	CreatedBy        string                     `json:"created_by"`
}

// OrderDetail 订单详细信息
type OrderDetail struct {
	OrderInfo
	CustomerContact  entity.CustomerContact     `json:"customer_contact"`
	ShippingAddress  entity.Address             `json:"shipping_address"`
	BillingAddress   entity.Address             `json:"billing_address"`
	DeliveryMethod   entity.DeliveryMethod      `json:"delivery_method"`
	Items            []OrderItemInfo            `json:"items"`
	Pricing          entity.OrderPricing        `json:"pricing"`
	Progress         entity.OrderProgress       `json:"progress"`
	ExecutionPlan    entity.ExecutionPlan       `json:"execution_plan"`
	Workflows        []string                   `json:"workflows"`
	Timeline         []entity.OrderEvent        `json:"timeline"`
	Milestones       []entity.Milestone         `json:"milestones"`
	QualityChecks    []entity.QualityCheck      `json:"quality_checks"`
	Notes            string                     `json:"notes"`
	Instructions     string                     `json:"instructions"`
	Attachments      []entity.Attachment        `json:"attachments"`
	Metadata         map[string]interface{}     `json:"metadata,omitempty"`
}

// OrderItemInfo 订单项目信息
type OrderItemInfo struct {
	ID               string                     `json:"id"`
	ItemCode         string                     `json:"item_code"`
	ItemName         string                     `json:"item_name"`
	ItemBarcode      string                     `json:"item_barcode"`
	ItemDescription  string                     `json:"item_description"`
	RequestedQty     int                        `json:"requested_qty"`
	AllocatedQty     int                        `json:"allocated_qty"`
	PickedQty        int                        `json:"picked_qty"`
	ShippedQty       int                        `json:"shipped_qty"`
	BackorderQty     int                        `json:"backorder_qty"`
	UnitOfMeasure    string                     `json:"unit_of_measure"`
	UnitPrice        float64                    `json:"unit_price"`
	TotalPrice       float64                    `json:"total_price"`
	CompletionRate   float64                    `json:"completion_rate"`
	Status           string                     `json:"status"`
	Notes            string                     `json:"notes"`
}

// OrderStatistics 订单统计
type OrderStatistics struct {
	TotalOrders      int64                      `json:"total_orders"`
	OrdersByStatus   map[string]int64           `json:"orders_by_status"`
	OrdersByType     map[string]int64           `json:"orders_by_type"`
	OrdersByPriority map[string]int64           `json:"orders_by_priority"`

	AverageOrderValue float64                   `json:"average_order_value"`
	AverageItems      float64                   `json:"average_items"`
	AverageWeight     float64                   `json:"average_weight"`
	AverageVolume     float64                   `json:"average_volume"`

	CompletionRate    float64                   `json:"completion_rate"`
	OnTimeDeliveryRate float64                  `json:"on_time_delivery_rate"`
	AverageProcessingTime float64               `json:"average_processing_time"` // 小时

	TodayOrders       int64                     `json:"today_orders"`
	WeekOrders        int64                     `json:"week_orders"`
	MonthOrders       int64                     `json:"month_orders"`

	UrgentOrders      int64                     `json:"urgent_orders"`
	OverdueOrders     int64                     `json:"overdue_orders"`
	OnHoldOrders      int64                     `json:"on_hold_orders"`

	TopCustomers      []CustomerStatistics      `json:"top_customers"`
	TopItems          []ItemStatistics          `json:"top_items"`

	CreatedAt         time.Time                 `json:"created_at"`
}

// CustomerStatistics 客户统计
type CustomerStatistics struct {
	CustomerID       string  `json:"customer_id"`
	CustomerName     string  `json:"customer_name"`
	OrderCount       int64   `json:"order_count"`
	TotalValue       float64 `json:"total_value"`
	AverageValue     float64 `json:"average_value"`
	LastOrderDate    time.Time `json:"last_order_date"`
}

// ItemStatistics 物料统计
type ItemStatistics struct {
	ItemCode         string  `json:"item_code"`
	ItemName         string  `json:"item_name"`
	OrderCount       int64   `json:"order_count"`
	TotalQuantity    int64   `json:"total_quantity"`
	TotalValue       float64 `json:"total_value"`
	LastOrderDate    time.Time `json:"last_order_date"`
}

// OrderPerformance 订单绩效
type OrderPerformance struct {
	OrderID          string    `json:"order_id"`
	OrderNumber      string    `json:"order_number"`
	ProcessingTime   float64   `json:"processing_time"`   // 处理时间(小时)
	PickingTime      float64   `json:"picking_time"`      // 拣货时间(小时)
	PackingTime      float64   `json:"packing_time"`      // 包装时间(小时)
	ShippingTime     float64   `json:"shipping_time"`     // 发货时间(小时)
	TotalTime        float64   `json:"total_time"`        // 总时间(小时)
	OnTimeDelivery   bool      `json:"on_time_delivery"`  // 准时配送
	QualityScore     float64   `json:"quality_score"`     // 质量评分
	CustomerSatisfaction float64 `json:"customer_satisfaction"` // 客户满意度
	EfficiencyScore  float64   `json:"efficiency_score"`  // 效率评分
	CreatedAt        time.Time `json:"created_at"`
}

// 过滤器定义

// OrderFilter 订单过滤器
type OrderFilter struct {
	Status           *entity.OrderStatus        `json:"status,omitempty"`
	Type             *entity.OrderType          `json:"type,omitempty"`
	Priority         *entity.OrderPriority      `json:"priority,omitempty"`
	CustomerID       *string                    `json:"customer_id,omitempty"`
	CustomerName     *string                    `json:"customer_name,omitempty"`
	OrderNumber      *string                    `json:"order_number,omitempty"`
	ExternalOrderID  *string                    `json:"external_order_id,omitempty"`
	WaveID           *string                    `json:"wave_id,omitempty"`
	CurrentStage     *string                    `json:"current_stage,omitempty"`

	// 日期过滤
	CreatedAfter     *time.Time                 `json:"created_after,omitempty"`
	CreatedBefore    *time.Time                 `json:"created_before,omitempty"`
	RequestedAfter   *time.Time                 `json:"requested_after,omitempty"`
	RequestedBefore  *time.Time                 `json:"requested_before,omitempty"`
	CompletedAfter   *time.Time                 `json:"completed_after,omitempty"`
	CompletedBefore  *time.Time                 `json:"completed_before,omitempty"`

	// 数值过滤
	MinAmount        *float64                   `json:"min_amount,omitempty"`
	MaxAmount        *float64                   `json:"max_amount,omitempty"`
	MinItems         *int                       `json:"min_items,omitempty"`
	MaxItems         *int                       `json:"max_items,omitempty"`

	// 状态过滤
	IsActive         *bool                      `json:"is_active,omitempty"`
	IsOverdue        *bool                      `json:"is_overdue,omitempty"`
	IsExpedite       *bool                      `json:"is_expedite,omitempty"`
	HasBackorder     *bool                      `json:"has_backorder,omitempty"`

	// 搜索
	SearchKeyword    string                     `json:"search_keyword,omitempty"`
	ItemCode         *string                    `json:"item_code,omitempty"`

	// 排序
	SortBy           string                     `json:"sort_by,omitempty"`
	SortOrder        string                     `json:"sort_order,omitempty"`
}

// 仓储接口定义

// OrderRepository 订单仓储接口
type OrderRepository interface {
	// 基础操作
	Create(ctx context.Context, order *entity.Order) error
	GetByID(ctx context.Context, id string) (*entity.Order, error)
	GetByOrderNumber(ctx context.Context, orderNumber string) (*entity.Order, error)
	GetByExternalOrderID(ctx context.Context, externalOrderID string) (*entity.Order, error)
	Update(ctx context.Context, order *entity.Order) error
	Delete(ctx context.Context, id string) error

	// 查询操作
	GetByStatus(ctx context.Context, status entity.OrderStatus) ([]*entity.Order, error)
	GetByCustomer(ctx context.Context, customerID string) ([]*entity.Order, error)
	GetByWave(ctx context.Context, waveID string) ([]*entity.Order, error)
	GetActiveOrders(ctx context.Context) ([]*entity.Order, error)
	GetOverdueOrders(ctx context.Context) ([]*entity.Order, error)
	GetExpediteOrders(ctx context.Context) ([]*entity.Order, error)

	// 分页查询
	ListWithPagination(ctx context.Context, filter OrderFilter, offset, limit int) ([]*entity.Order, int64, error)

	// 搜索
	SearchOrders(ctx context.Context, keyword string, limit int) ([]*entity.Order, error)

	// 统计操作
	GetStatistics(ctx context.Context, filter OrderFilter) (*OrderStatistics, error)
	GetPerformanceData(ctx context.Context, orderIDs []string) ([]*OrderPerformance, error)
	GetCustomerStatistics(ctx context.Context, customerID string, days int) (*CustomerStatistics, error)
}

// 验证方法

// Validate 验证创建订单请求
func (r *CreateOrderRequest) Validate() error {
	if r.OrderNumber == "" {
		return fmt.Errorf("order number is required")
	}
	if r.CustomerID == "" {
		return fmt.Errorf("customer ID is required")
	}
	if r.CustomerName == "" {
		return fmt.Errorf("customer name is required")
	}
	if len(r.Items) == 0 {
		return fmt.Errorf("order must have at least one item")
	}
	if r.CreatedBy == "" {
		return fmt.Errorf("created by is required")
	}

	// 验证订单项目
	for i, item := range r.Items {
		if item.ItemCode == "" {
			return fmt.Errorf("item code is required for item %d", i+1)
		}
		if item.ItemName == "" {
			return fmt.Errorf("item name is required for item %d", i+1)
		}
		if item.RequestedQty <= 0 {
			return fmt.Errorf("requested quantity must be greater than 0 for item %d", i+1)
		}
		if item.UnitOfMeasure == "" {
			return fmt.Errorf("unit of measure is required for item %d", i+1)
		}
		if item.UnitPrice < 0 {
			return fmt.Errorf("unit price cannot be negative for item %d", i+1)
		}
	}

	// 验证出库订单的收货地址
	if r.Type == entity.OrderTypeOutbound {
		if r.ShippingAddress.Name == "" {
			return fmt.Errorf("shipping address name is required for outbound orders")
		}
		if r.ShippingAddress.Phone == "" {
			return fmt.Errorf("shipping address phone is required for outbound orders")
		}
		if r.ShippingAddress.DetailedAddress == "" {
			return fmt.Errorf("detailed shipping address is required for outbound orders")
		}
	}

	return nil
}

// Validate 验证更新订单请求
func (r *UpdateOrderRequest) Validate() error {
	if r.UpdatedBy == "" {
		return fmt.Errorf("updated by is required")
	}
	return nil
}

// Validate 验证状态更改请求
func (r *ChangeOrderStatusRequest) Validate() error {
	if r.Reason == "" {
		return fmt.Errorf("reason is required")
	}
	if r.ChangedBy == "" {
		return fmt.Errorf("changed by is required")
	}
	return nil
}

// Validate 验证库存分配请求
func (r *AllocateInventoryRequest) Validate() error {
	if len(r.Allocations) == 0 {
		return fmt.Errorf("allocations are required")
	}
	if r.AllocatedBy == "" {
		return fmt.Errorf("allocated by is required")
	}

	// 验证每个分配
	for itemCode, allocations := range r.Allocations {
		if itemCode == "" {
			return fmt.Errorf("item code cannot be empty")
		}
		if len(allocations) == 0 {
			return fmt.Errorf("allocations are required for item %s", itemCode)
		}

		for i, allocation := range allocations {
			if allocation.LocationID == "" {
				return fmt.Errorf("location ID is required for allocation %d of item %s", i+1, itemCode)
			}
			if allocation.TrayID == "" {
				return fmt.Errorf("tray ID is required for allocation %d of item %s", i+1, itemCode)
			}
			if allocation.Quantity <= 0 {
				return fmt.Errorf("quantity must be greater than 0 for allocation %d of item %s", i+1, itemCode)
			}
		}
	}

	return nil
}

// Validate 验证创建工作流请求
func (r *CreateWorkflowsRequest) Validate() error {
	if r.WorkflowType == "" {
		return fmt.Errorf("workflow type is required")
	}
	if r.CreatedBy == "" {
		return fmt.Errorf("created by is required")
	}
	return nil
}

// Validate 验证更新进度请求
func (r *UpdateProgressRequest) Validate() error {
	if r.Stage == "" {
		return fmt.Errorf("stage is required")
	}
	if r.CompletionRate < 0 || r.CompletionRate > 100 {
		return fmt.Errorf("completion rate must be between 0 and 100")
	}
	if r.UpdatedBy == "" {
		return fmt.Errorf("updated by is required")
	}
	return nil
}

// Validate 验证拣货请求
func (r *OrderPickRequest) Validate() error {
	if r.ItemCode == "" {
		return fmt.Errorf("item code is required")
	}
	if r.PickedQty < 0 {
		return fmt.Errorf("picked quantity cannot be negative")
	}
	if r.LocationID == "" {
		return fmt.Errorf("location ID is required")
	}
	if r.TrayID == "" {
		return fmt.Errorf("tray ID is required")
	}
	if r.OperatorID == "" {
		return fmt.Errorf("operator ID is required")
	}
	return nil
}

// Validate 验证包装请求
func (r *OrderPackRequest) Validate() error {
	if r.PackingMaterial == "" {
		return fmt.Errorf("packing material is required")
	}
	if r.PackingMethod == "" {
		return fmt.Errorf("packing method is required")
	}
	if r.PackageCount <= 0 {
		return fmt.Errorf("package count must be greater than 0")
	}
	if r.PackedBy == "" {
		return fmt.Errorf("packed by is required")
	}
	return nil
}

// Validate 验证发货请求
func (r *OrderShipRequest) Validate() error {
	if r.CarrierID == "" {
		return fmt.Errorf("carrier ID is required")
	}
	if r.TrackingNumber == "" {
		return fmt.Errorf("tracking number is required")
	}
	if r.ShippingMethod == "" {
		return fmt.Errorf("shipping method is required")
	}
	if r.ShippedBy == "" {
		return fmt.Errorf("shipped by is required")
	}
	return nil
}

// Validate 验证质量检查请求
func (r *QualityCheckRequest) Validate() error {
	if r.CheckType == "" {
		return fmt.Errorf("check type is required")
	}
	if r.CheckPoint == "" {
		return fmt.Errorf("check point is required")
	}
	if r.Inspector == "" {
		return fmt.Errorf("inspector is required")
	}

	// 验证缺陷
	for i, defect := range r.Defects {
		if defect.DefectType == "" {
			return fmt.Errorf("defect type is required for defect %d", i+1)
		}
		if defect.Severity == "" {
			return fmt.Errorf("severity is required for defect %d", i+1)
		}
		if defect.Description == "" {
			return fmt.Errorf("description is required for defect %d", i+1)
		}
	}

	return nil
}