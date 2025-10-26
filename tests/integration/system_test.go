//go:build integration
// +build integration

package integration

import (
	"testing"
	"time"

	"go-backend/internal/application/services"
)

// TestFullSystemWorkflow 测试完整的系统工作流程
func TestFullSystemWorkflow(t *testing.T) {
	suite := SetupTestSuite(t)
	defer suite.TeardownTestSuite(t)

	ctx := suite.createTestContext("TestFullSystemWorkflow")

	// 1. 健康检查 - 确保系统正常运行
	t.Run("SystemHealthCheck", func(t *testing.T) {
		health, err := suite.HealthService.CheckHealth(ctx)
		if err != nil {
			t.Fatalf("Health check failed: %v", err)
		}

		if !suite.HealthService.IsHealthy(ctx) {
			t.Fatalf("System is not healthy: %+v", health)
		}

		t.Logf("System health check passed. Status: %s", health.Status)
	})

	// 2. 用户认证 - 用户登录系统
	var authResult *services.AuthenticateUserResult
	t.Run("UserAuthentication", func(t *testing.T) {
		authCmd := &services.AuthenticateUserCommand{
			Username: "operator",
			Password: "password123",
			ClientIP: "192.168.1.100",
		}

		var err error
		authResult, err = suite.UserService.AuthenticateUser(ctx, authCmd)
		if err != nil {
			t.Fatalf("User authentication failed: %v", err)
		}

		if authResult.Token == "" {
			t.Fatalf("Authentication token is empty")
		}

		t.Logf("User authenticated successfully. User ID: %s, Role: %s", authResult.UserID, authResult.Role)
	})

	// 3. 创建仓库 - 设置仓库环境
	var warehouseID string
	t.Run("CreateWarehouse", func(t *testing.T) {
		createCmd := &services.CreateWarehouseCommand{
			ID:       "warehouse_system_test",
			Name:     "系统测试仓库",
			Location: "测试区域",
			Type:     "vlm",
			Capacity: 1000,
		}

		result, err := suite.WarehouseService.CreateWarehouse(ctx, createCmd)
		if err != nil {
			t.Fatalf("Create warehouse failed: %v", err)
		}

		warehouseID = result.ID
		t.Logf("Warehouse created successfully. ID: %s, Name: %s", result.ID, result.Name)
	})

	// 4. 检查机器状态 - 确保机器可用
	var machineID string
	t.Run("CheckMachineStatus", func(t *testing.T) {
		machineID = "machine_system_test"
		statusQuery := &services.GetMachineStatusQuery{
			MachineID: machineID,
		}

		status, err := suite.MachineService.GetMachineStatus(ctx, statusQuery)
		if err != nil {
			t.Fatalf("Get machine status failed: %v", err)
		}

		t.Logf("Machine status: %s, Position: (%.1f, %.1f, %.1f)",
			status.Status, status.Position.X, status.Position.Y, status.Position.Z)
	})

	// 5. 启动机器 - 准备进行操作
	t.Run("StartMachine", func(t *testing.T) {
		startCmd := &services.OperateMachineCommand{
			MachineID: machineID,
			Operation: "start",
			UserID:    authResult.UserID,
		}

		result, err := suite.MachineService.OperateMachine(ctx, startCmd)
		if err != nil {
			t.Fatalf("Start machine failed: %v", err)
		}

		if result.Status != "success" {
			t.Fatalf("Machine start operation failed: %s", result.Message)
		}

		t.Logf("Machine started successfully. Duration: %v", result.Duration)
	})

	// 6. 机器移动到拾取位置
	t.Run("MoveMachineToPickupPosition", func(t *testing.T) {
		moveCmd := &services.OperateMachineCommand{
			MachineID: machineID,
			Operation: "move",
			UserID:    authResult.UserID,
			Parameters: map[string]interface{}{
				"x": 100.0,
				"y": 200.0,
				"z": 50.0,
			},
		}

		result, err := suite.MachineService.OperateMachine(ctx, moveCmd)
		if err != nil {
			t.Fatalf("Move machine failed: %v", err)
		}

		if result.Status != "success" {
			t.Fatalf("Machine move operation failed: %s", result.Message)
		}

		t.Logf("Machine moved to pickup position. Duration: %v", result.Duration)
	})

	// 7. 拾取托盘
	var trayCode string
	t.Run("PickupTray", func(t *testing.T) {
		trayCode = "TRAY_SYSTEM_TEST_001"
		pickupCmd := &services.OperateMachineCommand{
			MachineID: machineID,
			Operation: "pickup",
			UserID:    authResult.UserID,
			Parameters: map[string]interface{}{
				"tray_code": trayCode,
			},
		}

		result, err := suite.MachineService.OperateMachine(ctx, pickupCmd)
		if err != nil {
			t.Fatalf("Pickup tray failed: %v", err)
		}

		if result.Status != "success" {
			t.Fatalf("Tray pickup operation failed: %s", result.Message)
		}

		t.Logf("Tray picked up successfully. Tray: %s, Duration: %v", trayCode, result.Duration)
	})

	// 8. 机器移动到存储位置
	t.Run("MoveMachineToStoragePosition", func(t *testing.T) {
		moveCmd := &services.OperateMachineCommand{
			MachineID: machineID,
			Operation: "move",
			UserID:    authResult.UserID,
			Parameters: map[string]interface{}{
				"x": 300.0,
				"y": 400.0,
				"z": 150.0,
			},
		}

		result, err := suite.MachineService.OperateMachine(ctx, moveCmd)
		if err != nil {
			t.Fatalf("Move machine to storage failed: %v", err)
		}

		t.Logf("Machine moved to storage position. Duration: %v", result.Duration)
	})

	// 9. 放置托盘到指定网格
	var gridCode string
	t.Run("PlaceTrayInGrid", func(t *testing.T) {
		gridCode = "A-01-01"
		placeCmd := &services.OperateMachineCommand{
			MachineID: machineID,
			Operation: "place",
			UserID:    authResult.UserID,
			Parameters: map[string]interface{}{
				"grid_code": gridCode,
			},
		}

		result, err := suite.MachineService.OperateMachine(ctx, placeCmd)
		if err != nil {
			t.Fatalf("Place tray failed: %v", err)
		}

		if result.Status != "success" {
			t.Fatalf("Tray place operation failed: %s", result.Message)
		}

		t.Logf("Tray placed successfully. Grid: %s, Duration: %v", gridCode, result.Duration)
	})

	// 10. 在仓库系统中记录托盘存储
	t.Run("StoreTrayInWarehouse", func(t *testing.T) {
		storeCmd := &services.StoreTrayCommand{
			WarehouseID: warehouseID,
			TrayCode:    trayCode,
			GridCode:    gridCode,
			UserID:      authResult.UserID,
		}

		err := suite.WarehouseService.StoreTray(ctx, storeCmd)
		if err != nil {
			t.Fatalf("Store tray in warehouse failed: %v", err)
		}

		t.Logf("Tray stored in warehouse system. Warehouse: %s, Tray: %s, Grid: %s",
			warehouseID, trayCode, gridCode)
	})

	// 11. 获取库存状态
	t.Run("CheckInventoryStatus", func(t *testing.T) {
		inventoryQuery := &services.GetInventoryQuery{
			WarehouseID: warehouseID,
			Page:        1,
			PageSize:    10,
		}

		inventory, err := suite.WarehouseService.GetInventory(ctx, inventoryQuery)
		if err != nil {
			t.Fatalf("Get inventory failed: %v", err)
		}

		t.Logf("Inventory check completed. Total items: %d", inventory.Total)
		for _, item := range inventory.Items {
			t.Logf("  Item: %s, Tray: %s, Grid: %s, Quantity: %d",
				item.ItemCode, item.TrayCode, item.GridCode, item.Quantity)
		}
	})

	// 12. 获取仓库状态
	t.Run("CheckWarehouseStatus", func(t *testing.T) {
		statusQuery := &services.GetWarehouseStatusQuery{
			WarehouseID: warehouseID,
		}

		status, err := suite.WarehouseService.GetWarehouseStatus(ctx, statusQuery)
		if err != nil {
			t.Fatalf("Get warehouse status failed: %v", err)
		}

		t.Logf("Warehouse status: %s, Occupancy: %.1f%%, Total Grids: %d, Occupied: %d",
			status.Status, status.OccupancyRate*100, status.TotalGrids, status.OccupiedGrids)
	})

	// 13. 取出托盘 - 逆向操作
	t.Run("RetrieveTray", func(t *testing.T) {
		retrieveCmd := &services.RetrieveTrayCommand{
			WarehouseID: warehouseID,
			TrayCode:    trayCode,
			UserID:      authResult.UserID,
		}

		result, err := suite.WarehouseService.RetrieveTray(ctx, retrieveCmd)
		if err != nil {
			t.Fatalf("Retrieve tray failed: %v", err)
		}

		t.Logf("Tray retrieved successfully. Tray: %s, From Grid: %s",
			result.TrayCode, result.FromGridCode)
	})

	// 14. 机器复位
	t.Run("ResetMachine", func(t *testing.T) {
		resetCmd := &services.OperateMachineCommand{
			MachineID: machineID,
			Operation: "reset",
			UserID:    authResult.UserID,
		}

		result, err := suite.MachineService.OperateMachine(ctx, resetCmd)
		if err != nil {
			t.Fatalf("Reset machine failed: %v", err)
		}

		if result.Status != "success" {
			t.Fatalf("Machine reset operation failed: %s", result.Message)
		}

		t.Logf("Machine reset successfully. Duration: %v", result.Duration)
	})

	// 15. 最终健康检查
	t.Run("FinalHealthCheck", func(t *testing.T) {
		health, err := suite.HealthService.CheckHealth(ctx)
		if err != nil {
			t.Fatalf("Final health check failed: %v", err)
		}

		if !suite.HealthService.IsHealthy(ctx) {
			t.Fatalf("System is not healthy after operations: %+v", health)
		}

		t.Logf("Final health check passed. System remains healthy after full workflow.")
	})

	// 等待所有事件处理完成
	suite.waitForEvents(1 * time.Second)

	t.Logf("Full system workflow completed successfully!")
}

// TestConcurrentOperations 测试并发操作
func TestConcurrentOperations(t *testing.T) {
	suite := SetupTestSuite(t)
	defer suite.TeardownTestSuite(t)

	ctx := suite.createTestContext("TestConcurrentOperations")

	// 并发执行多种操作
	const numGoroutines = 5
	results := make(chan error, numGoroutines*3) // 每个goroutine执行3个操作

	for i := 0; i < numGoroutines; i++ {
		go func(id int) {
			// 用户认证
			authCmd := &services.AuthenticateUserCommand{
				Username: "concurrent_user",
				Password: "password123",
				ClientIP: "192.168.1.100",
			}
			_, err := suite.UserService.AuthenticateUser(ctx, authCmd)
			results <- err

			// 健康检查
			_, err = suite.HealthService.CheckHealth(ctx)
			results <- err

			// 机器状态查询
			statusQuery := &services.GetMachineStatusQuery{
				MachineID: "machine_concurrent_test",
			}
			_, err = suite.MachineService.GetMachineStatus(ctx, statusQuery)
			results <- err
		}(i)
	}

	// 收集结果
	errorCount := 0
	for i := 0; i < numGoroutines*3; i++ {
		if err := <-results; err != nil {
			t.Errorf("Concurrent operation %d failed: %v", i, err)
			errorCount++
		}
	}

	if errorCount > 0 {
		t.Errorf("Total concurrent operation failures: %d", errorCount)
	} else {
		t.Logf("All concurrent operations completed successfully")
	}

	// 等待事件处理
	suite.waitForEvents(500 * time.Millisecond)
}

// TestErrorHandling 测试错误处理
func TestErrorHandling(t *testing.T) {
	suite := SetupTestSuite(t)
	defer suite.TeardownTestSuite(t)

	ctx := suite.createTestContext("TestErrorHandling")

	// 测试各种错误情况
	t.Run("InvalidUserAuthentication", func(t *testing.T) {
		authCmd := &services.AuthenticateUserCommand{
			Username: "",
			Password: "",
			ClientIP: "192.168.1.100",
		}

		_, err := suite.UserService.AuthenticateUser(ctx, authCmd)
		if err == nil {
			t.Errorf("Expected error for invalid authentication, got nil")
		}
	})

	t.Run("InvalidMachineOperation", func(t *testing.T) {
		operateCmd := &services.OperateMachineCommand{
			MachineID: "machine_test",
			Operation: "invalid_operation",
			UserID:    "user_test",
		}

		_, err := suite.MachineService.OperateMachine(ctx, operateCmd)
		if err == nil {
			t.Errorf("Expected error for invalid machine operation, got nil")
		}
	})

	t.Run("InvalidWarehouseCreation", func(t *testing.T) {
		createCmd := &services.CreateWarehouseCommand{
			ID:       "warehouse_test",
			Name:     "Test Warehouse",
			Location: "Test Location",
			Type:     "vlm",
			Capacity: 0, // Invalid capacity
		}

		_, err := suite.WarehouseService.CreateWarehouse(ctx, createCmd)
		if err == nil {
			t.Errorf("Expected error for invalid warehouse creation, got nil")
		}
	})

	t.Logf("Error handling tests completed")
}
