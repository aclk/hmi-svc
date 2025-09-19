package entities

import (
	"fmt"
	"time"

	"go-backend/examples/domain/warehouse/values"
	"go-backend/internal/shared/types"
)

// Warehouse 仓库聚合根
type Warehouse struct {
	id          values.WarehouseID
	name        string
	description string
	location    string
	capacity    WarehouseCapacity
	grids       map[string]*Grid
	trays       map[string]*Tray
	items       map[string]*Item
	events      []types.DomainEvent
	version     int
	createdAt   time.Time
	updatedAt   time.Time
	isActive    bool
}

// WarehouseCapacity 仓库容量信息
type WarehouseCapacity struct {
	TotalGrids     int     `json:"total_grids"`
	AvailableGrids int     `json:"available_grids"`
	OccupiedGrids  int     `json:"occupied_grids"`
	ReservedGrids  int     `json:"reserved_grids"`
	UtilizationRate float64 `json:"utilization_rate"`
}

// Grid 格位实体
type Grid struct {
	code        values.GridCode
	warehouseID values.WarehouseID
	status      values.GridStatus
	capacity    GridCapacity
	currentTray *values.TrayCode
	position    GridPosition
	restrictions GridRestrictions
	history     []GridHistoryEntry
	createdAt   time.Time
	updatedAt   time.Time
}

// GridCapacity 格位容量
type GridCapacity struct {
	MaxWeight     values.Weight     `json:"max_weight"`
	MaxDimensions values.Dimensions `json:"max_dimensions"`
	MaxItems      int               `json:"max_items"`
}

// GridPosition 格位位置
type GridPosition struct {
	Area   string  `json:"area"`
	Row    int     `json:"row"`
	Column int     `json:"column"`
	Level  int     `json:"level"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Z      float64 `json:"z"`
}

// GridRestrictions 格位限制
type GridRestrictions struct {
	AllowedItemTypes []string          `json:"allowed_item_types"`
	ForbiddenItems   []string          `json:"forbidden_items"`
	TemperatureRange *TemperatureRange `json:"temperature_range,omitempty"`
	HumidityRange    *HumidityRange    `json:"humidity_range,omitempty"`
	SpecialHandling  []string          `json:"special_handling"`
}

// TemperatureRange 温度范围
type TemperatureRange struct {
	Min  float64 `json:"min"`
	Max  float64 `json:"max"`
	Unit string  `json:"unit"`
}

// HumidityRange 湿度范围
type HumidityRange struct {
	Min float64 `json:"min"`
	Max float64 `json:"max"`
}

// GridHistoryEntry 格位历史记录
type GridHistoryEntry struct {
	Operation   string              `json:"operation"`
	TrayCode    *values.TrayCode    `json:"tray_code,omitempty"`
	ItemCode    *values.ItemCode    `json:"item_code,omitempty"`
	UserID      string              `json:"user_id"`
	Timestamp   time.Time           `json:"timestamp"`
	Description string              `json:"description"`
	OldStatus   values.GridStatus   `json:"old_status"`
	NewStatus   values.GridStatus   `json:"new_status"`
}

// Tray 托盘实体
type Tray struct {
	code        values.TrayCode
	warehouseID values.WarehouseID
	gridCode    *values.GridCode
	weight      values.Weight
	dimensions  values.Dimensions
	items       []TrayItem
	status      TrayStatus
	properties  TrayProperties
	history     []TrayHistoryEntry
	createdAt   time.Time
	updatedAt   time.Time
}

// TrayItem 托盘物品
type TrayItem struct {
	ItemCode    values.ItemCode `json:"item_code"`
	Quantity    int             `json:"quantity"`
	Weight      values.Weight   `json:"weight"`
	BatchNumber string          `json:"batch_number,omitempty"`
	ExpiryDate  *time.Time      `json:"expiry_date,omitempty"`
	Properties  map[string]interface{} `json:"properties,omitempty"`
}

// TrayStatus 托盘状态
type TrayStatus struct {
	Current     string    `json:"current"`
	LastChecked time.Time `json:"last_checked"`
	CheckedBy   string    `json:"checked_by"`
	Issues      []string  `json:"issues,omitempty"`
}

// TrayProperties 托盘属性
type TrayProperties struct {
	Material       string                 `json:"material"`
	Color          string                 `json:"color"`
	RFID           string                 `json:"rfid,omitempty"`
	Barcode        string                 `json:"barcode,omitempty"`
	CustomFields   map[string]interface{} `json:"custom_fields,omitempty"`
}

// TrayHistoryEntry 托盘历史记录
type TrayHistoryEntry struct {
	Operation   string           `json:"operation"`
	FromGrid    *values.GridCode `json:"from_grid,omitempty"`
	ToGrid      *values.GridCode `json:"to_grid,omitempty"`
	UserID      string           `json:"user_id"`
	Timestamp   time.Time        `json:"timestamp"`
	Description string           `json:"description"`
	ItemChanges []TrayItemChange `json:"item_changes,omitempty"`
}

// TrayItemChange 托盘物品变更
type TrayItemChange struct {
	ItemCode     values.ItemCode `json:"item_code"`
	ChangeType   string          `json:"change_type"` // add, remove, update
	OldQuantity  int             `json:"old_quantity"`
	NewQuantity  int             `json:"new_quantity"`
	Reason       string          `json:"reason"`
}

// Item 物品实体
type Item struct {
	code        values.ItemCode
	name        string
	description string
	category    string
	weight      values.Weight
	dimensions  values.Dimensions
	properties  ItemProperties
	restrictions ItemRestrictions
	version     int
	createdAt   time.Time
	updatedAt   time.Time
	isActive    bool
}

// ItemProperties 物品属性
type ItemProperties struct {
	SKU           string                 `json:"sku"`
	Barcode       string                 `json:"barcode"`
	QRCode        string                 `json:"qr_code,omitempty"`
	Material      string                 `json:"material"`
	Color         string                 `json:"color"`
	Manufacturer  string                 `json:"manufacturer"`
	CountryOrigin string                 `json:"country_origin"`
	HSCode        string                 `json:"hs_code,omitempty"`
	CustomFields  map[string]interface{} `json:"custom_fields,omitempty"`
}

// ItemRestrictions 物品限制
type ItemRestrictions struct {
	IsFragile          bool              `json:"is_fragile"`
	IsHazardous        bool              `json:"is_hazardous"`
	RequiredCertificates []string        `json:"required_certificates,omitempty"`
	StorageTemperature *TemperatureRange `json:"storage_temperature,omitempty"`
	StorageHumidity    *HumidityRange    `json:"storage_humidity,omitempty"`
	ShelfLife          *time.Duration    `json:"shelf_life,omitempty"`
	SpecialInstructions []string         `json:"special_instructions,omitempty"`
}

// NewWarehouse 创建新仓库
func NewWarehouse(
	id values.WarehouseID,
	name, description, location string,
) (*Warehouse, error) {
	if err := id.Validate(); err != nil {
		return nil, err
	}

	if name == "" {
		return nil, fmt.Errorf("warehouse name cannot be empty")
	}

	warehouse := &Warehouse{
		id:          id,
		name:        name,
		description: description,
		location:    location,
		capacity:    WarehouseCapacity{},
		grids:       make(map[string]*Grid),
		trays:       make(map[string]*Tray),
		items:       make(map[string]*Item),
		events:      make([]types.DomainEvent, 0),
		version:     1,
		createdAt:   time.Now(),
		updatedAt:   time.Now(),
		isActive:    true,
	}

	// 发布仓库创建事件
	warehouse.addEvent(&WarehouseCreatedEvent{
		WarehouseID: id,
		Name:        name,
		Location:    location,
		OccurredAt:  time.Now(),
	})

	return warehouse, nil
}

// NewGrid 创建新格位
func NewGrid(
	code values.GridCode,
	warehouseID values.WarehouseID,
	capacity GridCapacity,
	position GridPosition,
	restrictions GridRestrictions,
) (*Grid, error) {
	if err := code.Validate(); err != nil {
		return nil, err
	}

	if err := warehouseID.Validate(); err != nil {
		return nil, err
	}

	grid := &Grid{
		code:         code,
		warehouseID:  warehouseID,
		status:       values.GridStatus{},
		capacity:     capacity,
		position:     position,
		restrictions: restrictions,
		history:      make([]GridHistoryEntry, 0),
		createdAt:    time.Now(),
		updatedAt:    time.Now(),
	}

	// 设置默认状态
	grid.status, _ = values.NewGridStatus(values.GridStatusEmpty)

	return grid, nil
}

// NewTray 创建新托盘
func NewTray(
	code values.TrayCode,
	warehouseID values.WarehouseID,
	weight values.Weight,
	dimensions values.Dimensions,
	properties TrayProperties,
) (*Tray, error) {
	if err := code.Validate(); err != nil {
		return nil, err
	}

	if err := warehouseID.Validate(); err != nil {
		return nil, err
	}

	tray := &Tray{
		code:        code,
		warehouseID: warehouseID,
		weight:      weight,
		dimensions:  dimensions,
		items:       make([]TrayItem, 0),
		status:      TrayStatus{Current: "available", LastChecked: time.Now()},
		properties:  properties,
		history:     make([]TrayHistoryEntry, 0),
		createdAt:   time.Now(),
		updatedAt:   time.Now(),
	}

	return tray, nil
}

// NewItem 创建新物品
func NewItem(
	code values.ItemCode,
	name, description, category string,
	weight values.Weight,
	dimensions values.Dimensions,
	properties ItemProperties,
	restrictions ItemRestrictions,
) (*Item, error) {
	if err := code.Validate(); err != nil {
		return nil, err
	}

	if name == "" {
		return nil, fmt.Errorf("item name cannot be empty")
	}

	item := &Item{
		code:         code,
		name:         name,
		description:  description,
		category:     category,
		weight:       weight,
		dimensions:   dimensions,
		properties:   properties,
		restrictions: restrictions,
		version:      1,
		createdAt:    time.Now(),
		updatedAt:    time.Now(),
		isActive:     true,
	}

	return item, nil
}

// 仓库聚合根方法

// ID 获取仓库ID
func (w *Warehouse) ID() interface{} {
	return w.id
}

// Version 获取版本号
func (w *Warehouse) Version() int {
	return w.version
}

// DomainEvents 获取领域事件
func (w *Warehouse) DomainEvents() []types.DomainEvent {
	return w.events
}

// ClearDomainEvents 清除领域事件
func (w *Warehouse) ClearDomainEvents() {
	w.events = make([]types.DomainEvent, 0)
}

// GetID 获取仓库ID
func (w *Warehouse) GetID() values.WarehouseID {
	return w.id
}

// GetName 获取仓库名称
func (w *Warehouse) GetName() string {
	return w.name
}

// GetLocation 获取仓库位置
func (w *Warehouse) GetLocation() string {
	return w.location
}

// GetCapacity 获取仓库容量
func (w *Warehouse) GetCapacity() WarehouseCapacity {
	return w.capacity
}

// GetGrids 获取格位
func (w *Warehouse) GetGrids() map[string]*Grid {
	return w.grids
}

// GetTrays 获取托盘
func (w *Warehouse) GetTrays() map[string]*Tray {
	return w.trays
}

// GetItems 获取物品
func (w *Warehouse) GetItems() map[string]*Item {
	return w.items
}

// IsActive 是否激活
func (w *Warehouse) IsActive() bool {
	return w.isActive
}

// AddGrid 添加格位
func (w *Warehouse) AddGrid(grid *Grid) error {
	if grid == nil {
		return fmt.Errorf("grid cannot be nil")
	}

	if grid.warehouseID != w.id {
		return fmt.Errorf("grid does not belong to this warehouse")
	}

	if _, exists := w.grids[grid.code.String()]; exists {
		return fmt.Errorf("grid already exists: %s", grid.code.String())
	}

	w.grids[grid.code.String()] = grid
	w.updateCapacity()
	w.updatedAt = time.Now()
	w.version++

	w.addEvent(&GridAddedEvent{
		WarehouseID: w.id,
		GridCode:    grid.code,
		OccurredAt:  time.Now(),
	})

	return nil
}

// RemoveGrid 移除格位
func (w *Warehouse) RemoveGrid(gridCode values.GridCode) error {
	grid, exists := w.grids[gridCode.String()]
	if !exists {
		return fmt.Errorf("grid not found: %s", gridCode.String())
	}

	if !grid.status.IsEmpty() {
		return fmt.Errorf("cannot remove occupied grid: %s", gridCode.String())
	}

	delete(w.grids, gridCode.String())
	w.updateCapacity()
	w.updatedAt = time.Now()
	w.version++

	w.addEvent(&GridRemovedEvent{
		WarehouseID: w.id,
		GridCode:    gridCode,
		OccurredAt:  time.Now(),
	})

	return nil
}

// StoreTray 存储托盘
func (w *Warehouse) StoreTray(trayCode values.TrayCode, gridCode values.GridCode, userID string) error {
	grid, exists := w.grids[gridCode.String()]
	if !exists {
		return fmt.Errorf("grid not found: %s", gridCode.String())
	}

	tray, exists := w.trays[trayCode.String()]
	if !exists {
		return fmt.Errorf("tray not found: %s", trayCode.String())
	}

	if !grid.status.CanStore() {
		return fmt.Errorf("grid cannot store items, status: %s", grid.status.String())
	}

	// 检查容量限制
	if err := w.validateTrayFitsInGrid(tray, grid); err != nil {
		return err
	}

	// 更新格位状态
	grid.status, _ = values.NewGridStatus(values.GridStatusOccupied)
	grid.currentTray = &trayCode
	grid.updatedAt = time.Now()

	// 添加历史记录
	grid.history = append(grid.history, GridHistoryEntry{
		Operation:   "store",
		TrayCode:    &trayCode,
		UserID:      userID,
		Timestamp:   time.Now(),
		Description: "Tray stored in grid",
		OldStatus:   values.GridStatus{},
		NewStatus:   grid.status,
	})

	// 更新托盘位置
	tray.gridCode = &gridCode
	tray.updatedAt = time.Now()

	// 添加托盘历史
	tray.history = append(tray.history, TrayHistoryEntry{
		Operation:   "store",
		ToGrid:      &gridCode,
		UserID:      userID,
		Timestamp:   time.Now(),
		Description: "Tray stored in grid",
	})

	w.updateCapacity()
	w.updatedAt = time.Now()
	w.version++

	w.addEvent(&TrayStoredEvent{
		WarehouseID: w.id,
		TrayCode:    trayCode,
		GridCode:    gridCode,
		UserID:      userID,
		OccurredAt:  time.Now(),
	})

	return nil
}

// RetrieveTray 取出托盘
func (w *Warehouse) RetrieveTray(gridCode values.GridCode, userID string) (*Tray, error) {
	grid, exists := w.grids[gridCode.String()]
	if !exists {
		return nil, fmt.Errorf("grid not found: %s", gridCode.String())
	}

	if !grid.status.CanRetrieve() {
		return nil, fmt.Errorf("grid cannot retrieve items, status: %s", grid.status.String())
	}

	if grid.currentTray == nil {
		return nil, fmt.Errorf("no tray in grid: %s", gridCode.String())
	}

	tray, exists := w.trays[grid.currentTray.String()]
	if !exists {
		return nil, fmt.Errorf("tray not found: %s", grid.currentTray.String())
	}

	// 更新格位状态
	oldStatus := grid.status
	grid.status, _ = values.NewGridStatus(values.GridStatusEmpty)
	trayCode := *grid.currentTray
	grid.currentTray = nil
	grid.updatedAt = time.Now()

	// 添加历史记录
	grid.history = append(grid.history, GridHistoryEntry{
		Operation:   "retrieve",
		TrayCode:    &trayCode,
		UserID:      userID,
		Timestamp:   time.Now(),
		Description: "Tray retrieved from grid",
		OldStatus:   oldStatus,
		NewStatus:   grid.status,
	})

	// 更新托盘位置
	oldGridCode := tray.gridCode
	tray.gridCode = nil
	tray.updatedAt = time.Now()

	// 添加托盘历史
	tray.history = append(tray.history, TrayHistoryEntry{
		Operation:   "retrieve",
		FromGrid:    oldGridCode,
		UserID:      userID,
		Timestamp:   time.Now(),
		Description: "Tray retrieved from grid",
	})

	w.updateCapacity()
	w.updatedAt = time.Now()
	w.version++

	w.addEvent(&TrayRetrievedEvent{
		WarehouseID: w.id,
		TrayCode:    trayCode,
		GridCode:    gridCode,
		UserID:      userID,
		OccurredAt:  time.Now(),
	})

	return tray, nil
}

// validateTrayFitsInGrid 验证托盘是否适合格位
func (w *Warehouse) validateTrayFitsInGrid(tray *Tray, grid *Grid) error {
	// 检查重量限制
	if tray.weight.Value() > grid.capacity.MaxWeight.Value() {
		return fmt.Errorf("tray weight exceeds grid capacity")
	}

	// 检查尺寸限制
	if tray.dimensions.Length() > grid.capacity.MaxDimensions.Length() ||
		tray.dimensions.Width() > grid.capacity.MaxDimensions.Width() ||
		tray.dimensions.Height() > grid.capacity.MaxDimensions.Height() {
		return fmt.Errorf("tray dimensions exceed grid capacity")
	}

	// 检查物品数量限制
	if len(tray.items) > grid.capacity.MaxItems {
		return fmt.Errorf("tray items exceed grid capacity")
	}

	// 检查物品类型限制
	if len(grid.restrictions.AllowedItemTypes) > 0 {
		for _, item := range tray.items {
			itemEntity, exists := w.items[item.ItemCode.String()]
			if !exists {
				continue
			}

			allowed := false
			for _, allowedType := range grid.restrictions.AllowedItemTypes {
				if itemEntity.category == allowedType {
					allowed = true
					break
				}
			}

			if !allowed {
				return fmt.Errorf("item type not allowed in this grid: %s", itemEntity.category)
			}
		}
	}

	// 检查禁止物品
	for _, item := range tray.items {
		for _, forbiddenItem := range grid.restrictions.ForbiddenItems {
			if item.ItemCode.String() == forbiddenItem {
				return fmt.Errorf("forbidden item in tray: %s", item.ItemCode.String())
			}
		}
	}

	return nil
}

// updateCapacity 更新容量信息
func (w *Warehouse) updateCapacity() {
	totalGrids := len(w.grids)
	occupiedGrids := 0
	reservedGrids := 0

	for _, grid := range w.grids {
		switch {
		case grid.status.IsOccupied():
			occupiedGrids++
		case grid.status.IsReserved():
			reservedGrids++
		}
	}

	availableGrids := totalGrids - occupiedGrids - reservedGrids

	var utilizationRate float64
	if totalGrids > 0 {
		utilizationRate = float64(occupiedGrids) / float64(totalGrids) * 100
	}

	w.capacity = WarehouseCapacity{
		TotalGrids:      totalGrids,
		AvailableGrids:  availableGrids,
		OccupiedGrids:   occupiedGrids,
		ReservedGrids:   reservedGrids,
		UtilizationRate: utilizationRate,
	}
}

// addEvent 添加领域事件
func (w *Warehouse) addEvent(event types.DomainEvent) {
	w.events = append(w.events, event)
}

// Equals 比较相等性
func (w *Warehouse) Equals(other types.Entity) bool {
	if otherWarehouse, ok := other.(*Warehouse); ok {
		return w.id.Equals(otherWarehouse.id)
	}
	return false
}

// 格位实体方法

// GetCode 获取格位编码
func (g *Grid) GetCode() values.GridCode {
	return g.code
}

// GetStatus 获取格位状态
func (g *Grid) GetStatus() values.GridStatus {
	return g.status
}

// GetCurrentTray 获取当前托盘
func (g *Grid) GetCurrentTray() *values.TrayCode {
	return g.currentTray
}

// Reserve 预留格位
func (g *Grid) Reserve(userID string) error {
	if !g.status.IsEmpty() {
		return fmt.Errorf("grid is not empty, cannot reserve")
	}

	oldStatus := g.status
	g.status, _ = values.NewGridStatus(values.GridStatusReserved)
	g.updatedAt = time.Now()

	g.history = append(g.history, GridHistoryEntry{
		Operation:   "reserve",
		UserID:      userID,
		Timestamp:   time.Now(),
		Description: "Grid reserved",
		OldStatus:   oldStatus,
		NewStatus:   g.status,
	})

	return nil
}

// Release 释放格位
func (g *Grid) Release(userID string) error {
	if !g.status.IsReserved() {
		return fmt.Errorf("grid is not reserved")
	}

	oldStatus := g.status
	g.status, _ = values.NewGridStatus(values.GridStatusEmpty)
	g.updatedAt = time.Now()

	g.history = append(g.history, GridHistoryEntry{
		Operation:   "release",
		UserID:      userID,
		Timestamp:   time.Now(),
		Description: "Grid reservation released",
		OldStatus:   oldStatus,
		NewStatus:   g.status,
	})

	return nil
}

// 托盘实体方法

// GetCode 获取托盘编码
func (t *Tray) GetCode() values.TrayCode {
	return t.code
}

// GetGridCode 获取格位编码
func (t *Tray) GetGridCode() *values.GridCode {
	return t.gridCode
}

// GetItems 获取物品列表
func (t *Tray) GetItems() []TrayItem {
	return t.items
}

// AddItem 添加物品
func (t *Tray) AddItem(item TrayItem, userID string) error {
	// 检查物品是否已存在
	for i, existingItem := range t.items {
		if existingItem.ItemCode.Equals(item.ItemCode) {
			// 更新数量
			oldQuantity := existingItem.Quantity
			t.items[i].Quantity += item.Quantity
			t.updatedAt = time.Now()

			// 添加历史记录
			t.history = append(t.history, TrayHistoryEntry{
				Operation:   "update_item",
				UserID:      userID,
				Timestamp:   time.Now(),
				Description: "Item quantity updated",
				ItemChanges: []TrayItemChange{
					{
						ItemCode:    item.ItemCode,
						ChangeType:  "update",
						OldQuantity: oldQuantity,
						NewQuantity: t.items[i].Quantity,
						Reason:      "Quantity updated",
					},
				},
			})

			return nil
		}
	}

	// 添加新物品
	t.items = append(t.items, item)
	t.updatedAt = time.Now()

	// 添加历史记录
	t.history = append(t.history, TrayHistoryEntry{
		Operation:   "add_item",
		UserID:      userID,
		Timestamp:   time.Now(),
		Description: "Item added to tray",
		ItemChanges: []TrayItemChange{
			{
				ItemCode:    item.ItemCode,
				ChangeType:  "add",
				OldQuantity: 0,
				NewQuantity: item.Quantity,
				Reason:      "Item added",
			},
		},
	})

	return nil
}

// RemoveItem 移除物品
func (t *Tray) RemoveItem(itemCode values.ItemCode, quantity int, userID string) error {
	for i, item := range t.items {
		if item.ItemCode.Equals(itemCode) {
			if item.Quantity < quantity {
				return fmt.Errorf("insufficient quantity in tray")
			}

			oldQuantity := item.Quantity

			if item.Quantity == quantity {
				// 完全移除物品
				t.items = append(t.items[:i], t.items[i+1:]...)
			} else {
				// 减少数量
				t.items[i].Quantity -= quantity
			}

			t.updatedAt = time.Now()

			// 添加历史记录
			t.history = append(t.history, TrayHistoryEntry{
				Operation:   "remove_item",
				UserID:      userID,
				Timestamp:   time.Now(),
				Description: "Item removed from tray",
				ItemChanges: []TrayItemChange{
					{
						ItemCode:    itemCode,
						ChangeType:  "remove",
						OldQuantity: oldQuantity,
						NewQuantity: item.Quantity - quantity,
						Reason:      "Item removed",
					},
				},
			})

			return nil
		}
	}

	return fmt.Errorf("item not found in tray: %s", itemCode.String())
}

// GetTotalWeight 获取总重量
func (t *Tray) GetTotalWeight() values.Weight {
	totalWeight, _ := values.NewWeight(t.weight.Value(), t.weight.Unit())

	for _, item := range t.items {
		// 这里应该从物品实体获取重量，为简化示例直接使用物品自带的重量
		itemTotalWeight, _ := values.NewWeight(
			item.Weight.Value()*float64(item.Quantity),
			item.Weight.Unit(),
		)

		// 如果单位不同，需要转换
		if totalWeight.Unit() != itemTotalWeight.Unit() {
			convertedWeight, _ := itemTotalWeight.ConvertTo(totalWeight.Unit())
			totalWeight, _ = values.NewWeight(
				totalWeight.Value()+convertedWeight.Value(),
				totalWeight.Unit(),
			)
		} else {
			totalWeight, _ = values.NewWeight(
				totalWeight.Value()+itemTotalWeight.Value(),
				totalWeight.Unit(),
			)
		}
	}

	return totalWeight
}

// 物品实体方法

// GetCode 获取物品编码
func (i *Item) GetCode() values.ItemCode {
	return i.code
}

// GetName 获取物品名称
func (i *Item) GetName() string {
	return i.name
}

// GetCategory 获取物品类别
func (i *Item) GetCategory() string {
	return i.category
}

// GetWeight 获取物品重量
func (i *Item) GetWeight() values.Weight {
	return i.weight
}

// GetDimensions 获取物品尺寸
func (i *Item) GetDimensions() values.Dimensions {
	return i.dimensions
}

// IsActive 是否激活
func (i *Item) IsActive() bool {
	return i.isActive
}

// IsFragile 是否易碎
func (i *Item) IsFragile() bool {
	return i.restrictions.IsFragile
}

// IsHazardous 是否危险品
func (i *Item) IsHazardous() bool {
	return i.restrictions.IsHazardous
}

// UpdateName 更新物品名称
func (i *Item) UpdateName(name string) error {
	if name == "" {
		return fmt.Errorf("item name cannot be empty")
	}

	i.name = name
	i.updatedAt = time.Now()
	i.version++

	return nil
}

// UpdateDescription 更新物品描述
func (i *Item) UpdateDescription(description string) {
	i.description = description
	i.updatedAt = time.Now()
	i.version++
}

// Deactivate 停用物品
func (i *Item) Deactivate() {
	i.isActive = false
	i.updatedAt = time.Now()
	i.version++
}

// Activate 激活物品
func (i *Item) Activate() {
	i.isActive = true
	i.updatedAt = time.Now()
	i.version++
}