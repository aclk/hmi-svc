package warehouseservice

import (
	"context"
	"fmt"
	"time"

	"go-backend/internal/shared/types"
	"go-backend/pkg/response"
)

type Service struct {
	db     types.Database
	logger types.Logger
	config types.Config
}

type WarehouseItem struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	SKU         string    `json:"sku"`
	Quantity    int       `json:"quantity"`
	Location    string    `json:"location"`
	Status      string    `json:"status"`
	LastUpdate  time.Time `json:"lastUpdate"`
}

type Inventory struct {
	TotalItems    int `json:"totalItems"`
	TotalQuantity int `json:"totalQuantity"`
	LowStockItems int `json:"lowStockItems"`
}

type StockMovement struct {
	ID        string    `json:"id"`
	ItemID    string    `json:"itemId"`
	Type      string    `json:"type"` // in, out, transfer
	Quantity  int       `json:"quantity"`
	FromLocation string `json:"fromLocation,omitempty"`
	ToLocation   string `json:"toLocation,omitempty"`
	Timestamp    time.Time `json:"timestamp"`
	Operator     string `json:"operator"`
}

func NewWarehouseService(db types.Database, logger types.Logger, config types.Config) *Service {
	return &Service{
		db:     db,
		logger: logger,
		config: config,
	}
}

func (s *Service) GetInventory(ctx context.Context) (*response.Response[Inventory], error) {
	inventory := Inventory{
		TotalItems:    150,
		TotalQuantity: 2350,
		LowStockItems: 5,
	}

	s.logger.Info("获取库存统计")
	return response.SuccessWithData(inventory, "获取库存统计成功"), nil
}

func (s *Service) GetItems(ctx context.Context) (*response.Response[[]WarehouseItem], error) {
	items := []WarehouseItem{
		{
			ID:         "ITM001",
			Name:       "电子元件A",
			SKU:        "SKU-001",
			Quantity:   100,
			Location:   "A001",
			Status:     "available",
			LastUpdate: time.Now(),
		},
		{
			ID:         "ITM002",
			Name:       "电子元件B",
			SKU:        "SKU-002",
			Quantity:   50,
			Location:   "A002",
			Status:     "available",
			LastUpdate: time.Now(),
		},
		{
			ID:         "ITM003",
			Name:       "电子元件C",
			SKU:        "SKU-003",
			Quantity:   5,
			Location:   "B001",
			Status:     "low_stock",
			LastUpdate: time.Now(),
		},
	}

	s.logger.Info("获取仓库物品列表")
	return response.SuccessWithData(items, "获取物品列表成功"), nil
}

func (s *Service) GetItemByID(ctx context.Context, itemID string) (*response.Response[WarehouseItem], error) {
	if itemID == "" {
		return response.ErrorWithMessage[WarehouseItem]("物品ID不能为空", "INVALID_ITEM_ID"), nil
	}

	item := WarehouseItem{
		ID:         itemID,
		Name:       fmt.Sprintf("物品-%s", itemID),
		SKU:        fmt.Sprintf("SKU-%s", itemID),
		Quantity:   100,
		Location:   "A001",
		Status:     "available",
		LastUpdate: time.Now(),
	}

	s.logger.Info(fmt.Sprintf("获取物品详情: %s", itemID))
	return response.SuccessWithData(item, "获取物品详情成功"), nil
}

func (s *Service) UpdateStock(ctx context.Context, itemID string, quantity int, operation string) (*response.Response[string], error) {
	if itemID == "" {
		return response.ErrorWithMessage[string]("物品ID不能为空", "INVALID_ITEM_ID"), nil
	}

	s.logger.Info(fmt.Sprintf("更新库存: %s, 操作: %s, 数量: %d", itemID, operation, quantity))
	return response.SuccessWithData("OK", "库存更新成功"), nil
}

func (s *Service) GetStockMovements(ctx context.Context, itemID string) (*response.Response[[]StockMovement], error) {
	movements := []StockMovement{
		{
			ID:         "MOV001",
			ItemID:     itemID,
			Type:       "in",
			Quantity:   50,
			ToLocation: "A001",
			Timestamp:  time.Now().Add(-2 * time.Hour),
			Operator:   "admin",
		},
		{
			ID:           "MOV002",
			ItemID:       itemID,
			Type:         "transfer",
			Quantity:     10,
			FromLocation: "A001",
			ToLocation:   "B002",
			Timestamp:    time.Now().Add(-1 * time.Hour),
			Operator:     "admin",
		},
	}

	s.logger.Info(fmt.Sprintf("获取库存变动记录: %s", itemID))
	return response.SuccessWithData(movements, "获取库存变动记录成功"), nil
}

func (s *Service) CreateStockMovement(ctx context.Context, movement *StockMovement) (*response.Response[string], error) {
	if movement.ItemID == "" || movement.Type == "" {
		return response.ErrorWithMessage[string]("物品ID和操作类型不能为空", "INVALID_MOVEMENT"), nil
	}

	movement.ID = fmt.Sprintf("MOV%d", time.Now().Unix())
	movement.Timestamp = time.Now()

	s.logger.Info(fmt.Sprintf("创建库存变动: %s", movement.ID))
	return response.SuccessWithData(movement.ID, "库存变动创建成功"), nil
}

func (s *Service) GetLowStockItems(ctx context.Context) (*response.Response[[]WarehouseItem], error) {
	items := []WarehouseItem{
		{
			ID:         "ITM003",
			Name:       "电子元件C",
			SKU:        "SKU-003",
			Quantity:   5,
			Location:   "B001",
			Status:     "low_stock",
			LastUpdate: time.Now(),
		},
		{
			ID:         "ITM004",
			Name:       "电子元件D",
			SKU:        "SKU-004",
			Quantity:   3,
			Location:   "B002",
			Status:     "low_stock",
			LastUpdate: time.Now(),
		},
	}

	s.logger.Info("获取低库存物品")
	return response.SuccessWithData(items, "获取低库存物品成功"), nil
}