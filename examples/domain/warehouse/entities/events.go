package entities

import (
	"time"

	"go-backend/examples/domain/warehouse/values"
)

// WarehouseCreatedEvent 仓库创建事件
type WarehouseCreatedEvent struct {
	WarehouseID values.WarehouseID `json:"warehouse_id"`
	Name        string             `json:"name"`
	Location    string             `json:"location"`
	OccurredAt  time.Time          `json:"occurred_at"`
}

// EventType 事件类型
func (e *WarehouseCreatedEvent) EventType() string {
	return "warehouse.created"
}

// AggregateID 聚合ID
func (e *WarehouseCreatedEvent) AggregateID() interface{} {
	return e.WarehouseID
}

// OccurredAt 发生时间
func (e *WarehouseCreatedEvent) OccurredAt() time.Time {
	return e.OccurredAt
}

// EventData 事件数据
func (e *WarehouseCreatedEvent) EventData() interface{} {
	return e
}

// GridAddedEvent 格位添加事件
type GridAddedEvent struct {
	WarehouseID values.WarehouseID `json:"warehouse_id"`
	GridCode    values.GridCode    `json:"grid_code"`
	OccurredAt  time.Time          `json:"occurred_at"`
}

// EventType 事件类型
func (e *GridAddedEvent) EventType() string {
	return "warehouse.grid.added"
}

// AggregateID 聚合ID
func (e *GridAddedEvent) AggregateID() interface{} {
	return e.WarehouseID
}

// OccurredAt 发生时间
func (e *GridAddedEvent) OccurredAt() time.Time {
	return e.OccurredAt
}

// EventData 事件数据
func (e *GridAddedEvent) EventData() interface{} {
	return e
}

// GridRemovedEvent 格位移除事件
type GridRemovedEvent struct {
	WarehouseID values.WarehouseID `json:"warehouse_id"`
	GridCode    values.GridCode    `json:"grid_code"`
	OccurredAt  time.Time          `json:"occurred_at"`
}

// EventType 事件类型
func (e *GridRemovedEvent) EventType() string {
	return "warehouse.grid.removed"
}

// AggregateID 聚合ID
func (e *GridRemovedEvent) AggregateID() interface{} {
	return e.WarehouseID
}

// OccurredAt 发生时间
func (e *GridRemovedEvent) OccurredAt() time.Time {
	return e.OccurredAt
}

// EventData 事件数据
func (e *GridRemovedEvent) EventData() interface{} {
	return e
}

// TrayStoredEvent 托盘存储事件
type TrayStoredEvent struct {
	WarehouseID values.WarehouseID `json:"warehouse_id"`
	TrayCode    values.TrayCode    `json:"tray_code"`
	GridCode    values.GridCode    `json:"grid_code"`
	UserID      string             `json:"user_id"`
	OccurredAt  time.Time          `json:"occurred_at"`
}

// EventType 事件类型
func (e *TrayStoredEvent) EventType() string {
	return "warehouse.tray.stored"
}

// AggregateID 聚合ID
func (e *TrayStoredEvent) AggregateID() interface{} {
	return e.WarehouseID
}

// OccurredAt 发生时间
func (e *TrayStoredEvent) OccurredAt() time.Time {
	return e.OccurredAt
}

// EventData 事件数据
func (e *TrayStoredEvent) EventData() interface{} {
	return e
}

// TrayRetrievedEvent 托盘取出事件
type TrayRetrievedEvent struct {
	WarehouseID values.WarehouseID `json:"warehouse_id"`
	TrayCode    values.TrayCode    `json:"tray_code"`
	GridCode    values.GridCode    `json:"grid_code"`
	UserID      string             `json:"user_id"`
	OccurredAt  time.Time          `json:"occurred_at"`
}

// EventType 事件类型
func (e *TrayRetrievedEvent) EventType() string {
	return "warehouse.tray.retrieved"
}

// AggregateID 聚合ID
func (e *TrayRetrievedEvent) AggregateID() interface{} {
	return e.WarehouseID
}

// OccurredAt 发生时间
func (e *TrayRetrievedEvent) OccurredAt() time.Time {
	return e.OccurredAt
}

// EventData 事件数据
func (e *TrayRetrievedEvent) EventData() interface{} {
	return e
}

// GridStatusChangedEvent 格位状态变更事件
type GridStatusChangedEvent struct {
	WarehouseID values.WarehouseID `json:"warehouse_id"`
	GridCode    values.GridCode    `json:"grid_code"`
	OldStatus   values.GridStatus  `json:"old_status"`
	NewStatus   values.GridStatus  `json:"new_status"`
	UserID      string             `json:"user_id"`
	Reason      string             `json:"reason"`
	OccurredAt  time.Time          `json:"occurred_at"`
}

// EventType 事件类型
func (e *GridStatusChangedEvent) EventType() string {
	return "warehouse.grid.status.changed"
}

// AggregateID 聚合ID
func (e *GridStatusChangedEvent) AggregateID() interface{} {
	return e.WarehouseID
}

// OccurredAt 发生时间
func (e *GridStatusChangedEvent) OccurredAt() time.Time {
	return e.OccurredAt
}

// EventData 事件数据
func (e *GridStatusChangedEvent) EventData() interface{} {
	return e
}

// GridReservedEvent 格位预留事件
type GridReservedEvent struct {
	WarehouseID values.WarehouseID `json:"warehouse_id"`
	GridCode    values.GridCode    `json:"grid_code"`
	UserID      string             `json:"user_id"`
	ReservedBy  string             `json:"reserved_by"`
	ExpiresAt   *time.Time         `json:"expires_at,omitempty"`
	OccurredAt  time.Time          `json:"occurred_at"`
}

// EventType 事件类型
func (e *GridReservedEvent) EventType() string {
	return "warehouse.grid.reserved"
}

// AggregateID 聚合ID
func (e *GridReservedEvent) AggregateID() interface{} {
	return e.WarehouseID
}

// OccurredAt 发生时间
func (e *GridReservedEvent) OccurredAt() time.Time {
	return e.OccurredAt
}

// EventData 事件数据
func (e *GridReservedEvent) EventData() interface{} {
	return e
}

// GridReservationReleasedEvent 格位预留释放事件
type GridReservationReleasedEvent struct {
	WarehouseID values.WarehouseID `json:"warehouse_id"`
	GridCode    values.GridCode    `json:"grid_code"`
	UserID      string             `json:"user_id"`
	ReleasedBy  string             `json:"released_by"`
	Reason      string             `json:"reason"`
	OccurredAt  time.Time          `json:"occurred_at"`
}

// EventType 事件类型
func (e *GridReservationReleasedEvent) EventType() string {
	return "warehouse.grid.reservation.released"
}

// AggregateID 聚合ID
func (e *GridReservationReleasedEvent) AggregateID() interface{} {
	return e.WarehouseID
}

// OccurredAt 发生时间
func (e *GridReservationReleasedEvent) OccurredAt() time.Time {
	return e.OccurredAt
}

// EventData 事件数据
func (e *GridReservationReleasedEvent) EventData() interface{} {
	return e
}

// TrayCreatedEvent 托盘创建事件
type TrayCreatedEvent struct {
	WarehouseID values.WarehouseID `json:"warehouse_id"`
	TrayCode    values.TrayCode    `json:"tray_code"`
	Weight      values.Weight      `json:"weight"`
	Dimensions  values.Dimensions  `json:"dimensions"`
	CreatedBy   string             `json:"created_by"`
	OccurredAt  time.Time          `json:"occurred_at"`
}

// EventType 事件类型
func (e *TrayCreatedEvent) EventType() string {
	return "warehouse.tray.created"
}

// AggregateID 聚合ID
func (e *TrayCreatedEvent) AggregateID() interface{} {
	return e.TrayCode
}

// OccurredAt 发生时间
func (e *TrayCreatedEvent) OccurredAt() time.Time {
	return e.OccurredAt
}

// EventData 事件数据
func (e *TrayCreatedEvent) EventData() interface{} {
	return e
}

// TrayItemAddedEvent 托盘物品添加事件
type TrayItemAddedEvent struct {
	TrayCode   values.TrayCode `json:"tray_code"`
	ItemCode   values.ItemCode `json:"item_code"`
	Quantity   int             `json:"quantity"`
	Weight     values.Weight   `json:"weight"`
	AddedBy    string          `json:"added_by"`
	OccurredAt time.Time       `json:"occurred_at"`
}

// EventType 事件类型
func (e *TrayItemAddedEvent) EventType() string {
	return "warehouse.tray.item.added"
}

// AggregateID 聚合ID
func (e *TrayItemAddedEvent) AggregateID() interface{} {
	return e.TrayCode
}

// OccurredAt 发生时间
func (e *TrayItemAddedEvent) OccurredAt() time.Time {
	return e.OccurredAt
}

// EventData 事件数据
func (e *TrayItemAddedEvent) EventData() interface{} {
	return e
}

// TrayItemRemovedEvent 托盘物品移除事件
type TrayItemRemovedEvent struct {
	TrayCode    values.TrayCode `json:"tray_code"`
	ItemCode    values.ItemCode `json:"item_code"`
	Quantity    int             `json:"quantity"`
	RemovedBy   string          `json:"removed_by"`
	Reason      string          `json:"reason"`
	OccurredAt  time.Time       `json:"occurred_at"`
}

// EventType 事件类型
func (e *TrayItemRemovedEvent) EventType() string {
	return "warehouse.tray.item.removed"
}

// AggregateID 聚合ID
func (e *TrayItemRemovedEvent) AggregateID() interface{} {
	return e.TrayCode
}

// OccurredAt 发生时间
func (e *TrayItemRemovedEvent) OccurredAt() time.Time {
	return e.OccurredAt
}

// EventData 事件数据
func (e *TrayItemRemovedEvent) EventData() interface{} {
	return e
}

// TrayItemQuantityUpdatedEvent 托盘物品数量更新事件
type TrayItemQuantityUpdatedEvent struct {
	TrayCode    values.TrayCode `json:"tray_code"`
	ItemCode    values.ItemCode `json:"item_code"`
	OldQuantity int             `json:"old_quantity"`
	NewQuantity int             `json:"new_quantity"`
	UpdatedBy   string          `json:"updated_by"`
	Reason      string          `json:"reason"`
	OccurredAt  time.Time       `json:"occurred_at"`
}

// EventType 事件类型
func (e *TrayItemQuantityUpdatedEvent) EventType() string {
	return "warehouse.tray.item.quantity.updated"
}

// AggregateID 聚合ID
func (e *TrayItemQuantityUpdatedEvent) AggregateID() interface{} {
	return e.TrayCode
}

// OccurredAt 发生时间
func (e *TrayItemQuantityUpdatedEvent) OccurredAt() time.Time {
	return e.OccurredAt
}

// EventData 事件数据
func (e *TrayItemQuantityUpdatedEvent) EventData() interface{} {
	return e
}

// ItemCreatedEvent 物品创建事件
type ItemCreatedEvent struct {
	ItemCode    values.ItemCode   `json:"item_code"`
	Name        string            `json:"name"`
	Category    string            `json:"category"`
	Weight      values.Weight     `json:"weight"`
	Dimensions  values.Dimensions `json:"dimensions"`
	CreatedBy   string            `json:"created_by"`
	OccurredAt  time.Time         `json:"occurred_at"`
}

// EventType 事件类型
func (e *ItemCreatedEvent) EventType() string {
	return "warehouse.item.created"
}

// AggregateID 聚合ID
func (e *ItemCreatedEvent) AggregateID() interface{} {
	return e.ItemCode
}

// OccurredAt 发生时间
func (e *ItemCreatedEvent) OccurredAt() time.Time {
	return e.OccurredAt
}

// EventData 事件数据
func (e *ItemCreatedEvent) EventData() interface{} {
	return e
}

// ItemUpdatedEvent 物品更新事件
type ItemUpdatedEvent struct {
	ItemCode    values.ItemCode `json:"item_code"`
	Field       string          `json:"field"`
	OldValue    interface{}     `json:"old_value"`
	NewValue    interface{}     `json:"new_value"`
	UpdatedBy   string          `json:"updated_by"`
	OccurredAt  time.Time       `json:"occurred_at"`
}

// EventType 事件类型
func (e *ItemUpdatedEvent) EventType() string {
	return "warehouse.item.updated"
}

// AggregateID 聚合ID
func (e *ItemUpdatedEvent) AggregateID() interface{} {
	return e.ItemCode
}

// OccurredAt 发生时间
func (e *ItemUpdatedEvent) OccurredAt() time.Time {
	return e.OccurredAt
}

// EventData 事件数据
func (e *ItemUpdatedEvent) EventData() interface{} {
	return e
}

// ItemActivatedEvent 物品激活事件
type ItemActivatedEvent struct {
	ItemCode    values.ItemCode `json:"item_code"`
	ActivatedBy string          `json:"activated_by"`
	OccurredAt  time.Time       `json:"occurred_at"`
}

// EventType 事件类型
func (e *ItemActivatedEvent) EventType() string {
	return "warehouse.item.activated"
}

// AggregateID 聚合ID
func (e *ItemActivatedEvent) AggregateID() interface{} {
	return e.ItemCode
}

// OccurredAt 发生时间
func (e *ItemActivatedEvent) OccurredAt() time.Time {
	return e.OccurredAt
}

// EventData 事件数据
func (e *ItemActivatedEvent) EventData() interface{} {
	return e
}

// ItemDeactivatedEvent 物品停用事件
type ItemDeactivatedEvent struct {
	ItemCode      values.ItemCode `json:"item_code"`
	DeactivatedBy string          `json:"deactivated_by"`
	Reason        string          `json:"reason"`
	OccurredAt    time.Time       `json:"occurred_at"`
}

// EventType 事件类型
func (e *ItemDeactivatedEvent) EventType() string {
	return "warehouse.item.deactivated"
}

// AggregateID 聚合ID
func (e *ItemDeactivatedEvent) AggregateID() interface{} {
	return e.ItemCode
}

// OccurredAt 发生时间
func (e *ItemDeactivatedEvent) OccurredAt() time.Time {
	return e.OccurredAt
}

// EventData 事件数据
func (e *ItemDeactivatedEvent) EventData() interface{} {
	return e
}

// InventoryCountEvent 库存盘点事件
type InventoryCountEvent struct {
	WarehouseID     values.WarehouseID `json:"warehouse_id"`
	CountType       string             `json:"count_type"`       // full, partial, cycle
	GridsCount      int                `json:"grids_count"`
	TraysCount      int                `json:"trays_count"`
	ItemsCount      int                `json:"items_count"`
	Discrepancies   []string           `json:"discrepancies"`
	CountedBy       string             `json:"counted_by"`
	StartedAt       time.Time          `json:"started_at"`
	CompletedAt     time.Time          `json:"completed_at"`
	OccurredAt      time.Time          `json:"occurred_at"`
}

// EventType 事件类型
func (e *InventoryCountEvent) EventType() string {
	return "warehouse.inventory.counted"
}

// AggregateID 聚合ID
func (e *InventoryCountEvent) AggregateID() interface{} {
	return e.WarehouseID
}

// OccurredAt 发生时间
func (e *InventoryCountEvent) OccurredAt() time.Time {
	return e.OccurredAt
}

// EventData 事件数据
func (e *InventoryCountEvent) EventData() interface{} {
	return e
}

// WarehouseCapacityUpdatedEvent 仓库容量更新事件
type WarehouseCapacityUpdatedEvent struct {
	WarehouseID     values.WarehouseID `json:"warehouse_id"`
	OldCapacity     WarehouseCapacity  `json:"old_capacity"`
	NewCapacity     WarehouseCapacity  `json:"new_capacity"`
	TriggerReason   string             `json:"trigger_reason"`
	OccurredAt      time.Time          `json:"occurred_at"`
}

// EventType 事件类型
func (e *WarehouseCapacityUpdatedEvent) EventType() string {
	return "warehouse.capacity.updated"
}

// AggregateID 聚合ID
func (e *WarehouseCapacityUpdatedEvent) AggregateID() interface{} {
	return e.WarehouseID
}

// OccurredAt 发生时间
func (e *WarehouseCapacityUpdatedEvent) OccurredAt() time.Time {
	return e.OccurredAt
}

// EventData 事件数据
func (e *WarehouseCapacityUpdatedEvent) EventData() interface{} {
	return e
}