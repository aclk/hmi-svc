//go:build integration
// +build integration

package integration

import (
	"testing"
	"time"

	"go-backend/internal/application/services"
)

func TestWarehouseService_CreateWarehouse(t *testing.T) {
	suite := SetupTestSuite(t)
	defer suite.TeardownTestSuite(t)

	ctx := suite.createTestContext("TestWarehouseService_CreateWarehouse")

	tests := []struct {
		name    string
		command *services.CreateWarehouseCommand
		wantErr bool
	}{
		{
			name: "成功创建仓库",
			command: &services.CreateWarehouseCommand{
				ID:       "warehouse_001",
				Name:     "主仓库",
				Location: "A区",
				Type:     "vlm",
				Capacity: 1000,
			},
			wantErr: false,
		},
		{
			name: "容量为0",
			command: &services.CreateWarehouseCommand{
				ID:       "warehouse_002",
				Name:     "测试仓库",
				Location: "B区",
				Type:     "vlm",
				Capacity: 0,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := suite.WarehouseService.CreateWarehouse(ctx, tt.command)

			if tt.wantErr {
				if err == nil {
					t.Errorf("CreateWarehouse() expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("CreateWarehouse() unexpected error: %v", err)
				return
			}

			if result == nil {
				t.Errorf("CreateWarehouse() result is nil")
				return
			}

			// 验证结果
			if result.ID != tt.command.ID {
				t.Errorf("CreateWarehouse() ID = %v, want %v", result.ID, tt.command.ID)
			}

			if result.Name != tt.command.Name {
				t.Errorf("CreateWarehouse() name = %v, want %v", result.Name, tt.command.Name)
			}

			if result.Type != tt.command.Type {
				t.Errorf("CreateWarehouse() type = %v, want %v", result.Type, tt.command.Type)
			}

			if result.Capacity != tt.command.Capacity {
				t.Errorf("CreateWarehouse() capacity = %v, want %v", result.Capacity, tt.command.Capacity)
			}

			if result.Status != "active" {
				t.Errorf("CreateWarehouse() status = %v, want active", result.Status)
			}

			if result.CreatedAt == 0 {
				t.Errorf("CreateWarehouse() created_at is zero")
			}
		})
	}

	// 等待事件处理
	suite.waitForEvents(100 * time.Millisecond)
}

func TestWarehouseService_StoreTray(t *testing.T) {
	suite := SetupTestSuite(t)
	defer suite.TeardownTestSuite(t)

	ctx := suite.createTestContext("TestWarehouseService_StoreTray")

	tests := []struct {
		name    string
		command *services.StoreTrayCommand
		wantErr bool
	}{
		{
			name: "成功存储托盘",
			command: &services.StoreTrayCommand{
				WarehouseID: "warehouse_001",
				TrayCode:    "TRAY001",
				GridCode:    "A-01-01",
				UserID:      "user_123",
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := suite.WarehouseService.StoreTray(ctx, tt.command)

			if tt.wantErr {
				if err == nil {
					t.Errorf("StoreTray() expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("StoreTray() unexpected error: %v", err)
				return
			}
		})
	}

	// 等待事件处理
	suite.waitForEvents(100 * time.Millisecond)
}

func TestWarehouseService_RetrieveTray(t *testing.T) {
	suite := SetupTestSuite(t)
	defer suite.TeardownTestSuite(t)

	ctx := suite.createTestContext("TestWarehouseService_RetrieveTray")

	command := &services.RetrieveTrayCommand{
		WarehouseID: "warehouse_001",
		TrayCode:    "TRAY001",
		UserID:      "user_123",
	}

	result, err := suite.WarehouseService.RetrieveTray(ctx, command)
	if err != nil {
		t.Errorf("RetrieveTray() unexpected error: %v", err)
		return
	}

	if result == nil {
		t.Errorf("RetrieveTray() result is nil")
		return
	}

	// 验证结果
	if result.TrayCode != command.TrayCode {
		t.Errorf("RetrieveTray() tray code = %v, want %v", result.TrayCode, command.TrayCode)
	}

	if result.UserID != command.UserID {
		t.Errorf("RetrieveTray() user ID = %v, want %v", result.UserID, command.UserID)
	}

	if result.FromGridCode == "" {
		t.Errorf("RetrieveTray() from grid code is empty")
	}

	if result.RetrievedAt.IsZero() {
		t.Errorf("RetrieveTray() retrieved at is zero")
	}

	// 等待事件处理
	suite.waitForEvents(100 * time.Millisecond)
}

func TestWarehouseService_MoveItem(t *testing.T) {
	suite := SetupTestSuite(t)
	defer suite.TeardownTestSuite(t)

	ctx := suite.createTestContext("TestWarehouseService_MoveItem")

	tests := []struct {
		name    string
		command *services.MoveItemCommand
		wantErr bool
	}{
		{
			name: "成功移动物品",
			command: &services.MoveItemCommand{
				WarehouseID: "warehouse_001",
				ItemCode:    "ITEM001",
				FromTray:    "TRAY001",
				ToTray:      "TRAY002",
				Quantity:    10,
				UserID:      "user_123",
			},
			wantErr: false,
		},
		{
			name: "数量为0",
			command: &services.MoveItemCommand{
				WarehouseID: "warehouse_001",
				ItemCode:    "ITEM001",
				FromTray:    "TRAY001",
				ToTray:      "TRAY002",
				Quantity:    0,
				UserID:      "user_123",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := suite.WarehouseService.MoveItem(ctx, tt.command)

			if tt.wantErr {
				if err == nil {
					t.Errorf("MoveItem() expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("MoveItem() unexpected error: %v", err)
				return
			}
		})
	}

	// 等待事件处理
	suite.waitForEvents(100 * time.Millisecond)
}

func TestWarehouseService_GetInventory(t *testing.T) {
	suite := SetupTestSuite(t)
	defer suite.TeardownTestSuite(t)

	ctx := suite.createTestContext("TestWarehouseService_GetInventory")

	query := &services.GetInventoryQuery{
		WarehouseID: "warehouse_001",
		Page:        1,
		PageSize:    10,
	}

	result, err := suite.WarehouseService.GetInventory(ctx, query)
	if err != nil {
		t.Errorf("GetInventory() unexpected error: %v", err)
		return
	}

	if result == nil {
		t.Errorf("GetInventory() result is nil")
		return
	}

	// 验证分页
	if result.Page != query.Page {
		t.Errorf("GetInventory() page = %v, want %v", result.Page, query.Page)
	}

	if result.PageSize != query.PageSize {
		t.Errorf("GetInventory() page size = %v, want %v", result.PageSize, query.PageSize)
	}

	if result.Total < 0 {
		t.Errorf("GetInventory() total = %v, want >= 0", result.Total)
	}

	// 验证数据
	if len(result.Items) == 0 {
		t.Errorf("GetInventory() items is empty")
	}

	for _, item := range result.Items {
		if item.ItemCode == "" {
			t.Errorf("GetInventory() item code is empty")
		}
		if item.ItemName == "" {
			t.Errorf("GetInventory() item name is empty")
		}
		if item.TrayCode == "" {
			t.Errorf("GetInventory() tray code is empty")
		}
		if item.GridCode == "" {
			t.Errorf("GetInventory() grid code is empty")
		}
		if item.Quantity <= 0 {
			t.Errorf("GetInventory() quantity = %v, want > 0", item.Quantity)
		}
		if item.Status == "" {
			t.Errorf("GetInventory() status is empty")
		}
	}
}

func TestWarehouseService_GetWarehouseStatus(t *testing.T) {
	suite := SetupTestSuite(t)
	defer suite.TeardownTestSuite(t)

	ctx := suite.createTestContext("TestWarehouseService_GetWarehouseStatus")

	query := &services.GetWarehouseStatusQuery{
		WarehouseID: "warehouse_001",
	}

	result, err := suite.WarehouseService.GetWarehouseStatus(ctx, query)
	if err != nil {
		t.Errorf("GetWarehouseStatus() unexpected error: %v", err)
		return
	}

	if result == nil {
		t.Errorf("GetWarehouseStatus() result is nil")
		return
	}

	// 验证结果
	if result.WarehouseID != query.WarehouseID {
		t.Errorf("GetWarehouseStatus() warehouse ID = %v, want %v", result.WarehouseID, query.WarehouseID)
	}

	if result.Name == "" {
		t.Errorf("GetWarehouseStatus() name is empty")
	}

	if result.Status == "" {
		t.Errorf("GetWarehouseStatus() status is empty")
	}

	if result.TotalGrids <= 0 {
		t.Errorf("GetWarehouseStatus() total grids = %v, want > 0", result.TotalGrids)
	}

	if result.OccupiedGrids < 0 {
		t.Errorf("GetWarehouseStatus() occupied grids = %v, want >= 0", result.OccupiedGrids)
	}

	if result.AvailableGrids < 0 {
		t.Errorf("GetWarehouseStatus() available grids = %v, want >= 0", result.AvailableGrids)
	}

	if result.OccupancyRate < 0 || result.OccupancyRate > 1 {
		t.Errorf("GetWarehouseStatus() occupancy rate = %v, want 0-1", result.OccupancyRate)
	}

	if result.LastUpdate == 0 {
		t.Errorf("GetWarehouseStatus() last update is zero")
	}
}

func TestWarehouseService_SyncInventory(t *testing.T) {
	suite := SetupTestSuite(t)
	defer suite.TeardownTestSuite(t)

	ctx := suite.createTestContext("TestWarehouseService_SyncInventory")

	tests := []struct {
		name    string
		command *services.SyncInventoryCommand
		wantErr bool
	}{
		{
			name: "成功同步库存",
			command: &services.SyncInventoryCommand{
				WarehouseID: "warehouse_001",
				ForceSync:   false,
			},
			wantErr: false,
		},
		{
			name: "强制同步库存",
			command: &services.SyncInventoryCommand{
				WarehouseID: "warehouse_001",
				ForceSync:   true,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := suite.WarehouseService.SyncInventory(ctx, tt.command)

			if tt.wantErr {
				if err == nil {
					t.Errorf("SyncInventory() expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("SyncInventory() unexpected error: %v", err)
				return
			}

			if result == nil {
				t.Errorf("SyncInventory() result is nil")
				return
			}

			// 验证结果
			if result.WarehouseID != tt.command.WarehouseID {
				t.Errorf("SyncInventory() warehouse ID = %v, want %v", result.WarehouseID, tt.command.WarehouseID)
			}

			if result.SyncStartTime.IsZero() {
				t.Errorf("SyncInventory() sync start time is zero")
			}

			if result.SyncEndTime.IsZero() {
				t.Errorf("SyncInventory() sync end time is zero")
			}

			if result.SyncEndTime.Before(result.SyncStartTime) {
				t.Errorf("SyncInventory() sync end time before start time")
			}

			if result.ItemsProcessed < 0 {
				t.Errorf("SyncInventory() items processed = %v, want >= 0", result.ItemsProcessed)
			}

			if result.ErrorsCount < 0 {
				t.Errorf("SyncInventory() errors count = %v, want >= 0", result.ErrorsCount)
			}

			if !result.Success {
				t.Errorf("SyncInventory() success = false, want true")
			}
		})
	}

	// 等待事件处理
	suite.waitForEvents(100 * time.Millisecond)
}
