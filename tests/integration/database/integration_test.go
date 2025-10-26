//go:build integration
// +build integration

package database_test

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"gorm.io/gorm"

	"go-backend/internal/domain/device/entity"
	"go-backend/internal/domain/inventory/entity"
	"go-backend/internal/domain/order/entity"
	"go-backend/internal/infrastructure/database"
	"go-backend/internal/infrastructure/logging"
	"go-backend/internal/testing/framework"
)

// DatabaseIntegrationTestSuite 数据库集成测试套件
type DatabaseIntegrationTestSuite struct {
	framework.TestSuite

	// 数据库相关
	transactionManager *database.TransactionManager
}

// SetupSuite 设置测试套件
func (suite *DatabaseIntegrationTestSuite) SetupSuite() {
	suite.Framework = framework.NewTestFramework(suite.T(), &framework.TestOptions{
		UseInMemoryDB:    false, // 使用真实数据库文件
		DatabasePath:     ":memory:", // 但每次测试都是新的内存数据库
		AutoMigrate:      true,
		LoadFixtures:     true,
		FixtureSets:      []string{"machines", "inventory", "orders"},
		EnableWebSocket:  false,
		EnablePLCMock:    false,
	})

	// 创建事务管理器
	suite.transactionManager = database.NewTransactionManager(suite.Framework.DB)
}

// SetupTest 设置每个测试
func (suite *DatabaseIntegrationTestSuite) SetupTest() {
	// 确保数据库是干净的
	suite.cleanupDatabase()
}

// TearDownTest 清理每个测试
func (suite *DatabaseIntegrationTestSuite) TearDownTest() {
	suite.cleanupDatabase()
}

// cleanupDatabase 清理数据库
func (suite *DatabaseIntegrationTestSuite) cleanupDatabase() {
	// 清理所有表数据（保持表结构）
	tables := []string{
		"orders", "order_items", "inventory_items", "inventory_transactions",
		"machines", "machine_status_history", "machine_health_metrics",
		"users", "user_sessions", "audit_logs",
	}

	for _, table := range tables {
		suite.Framework.DB.Exec(fmt.Sprintf("DELETE FROM %s", table))
	}
}

// TestDatabaseConnection 测试数据库连接
func (suite *DatabaseIntegrationTestSuite) TestDatabaseConnection() {
	// 测试基本连接
	sqlDB, err := suite.Framework.DB.DB()
	require.NoError(suite.T(), err)

	// 测试ping
	err = sqlDB.Ping()
	assert.NoError(suite.T(), err)

	// 测试连接池设置
	stats := sqlDB.Stats()
	assert.Greater(suite.T(), stats.MaxOpenConnections, 0)
	assert.Greater(suite.T(), stats.MaxIdleConnections, 0)
}

// TestMachineRepositoryOperations 测试机器仓储操作
func (suite *DatabaseIntegrationTestSuite) TestMachineRepositoryOperations() {
	ctx := context.Background()

	// 创建机器仓储
	machineRepo := database.NewMachineRepository(suite.Framework.DB, suite.Framework.Logger)

	// 创建测试机器
	machine, err := entity.NewMachine(entity.CreateMachineInput{
		Name:        "VLM-001",
		Type:        "VerticalLiftModule",
		Code:        "VLM001",
		Description: "Test machine for integration",
		Location:    "Warehouse A",
	})
	require.NoError(suite.T(), err)

	// 测试创建
	err = machineRepo.Create(ctx, machine)
	assert.NoError(suite.T(), err)

	// 测试通过ID查找
	found, err := machineRepo.FindByID(ctx, machine.ID)
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), found)
	assert.Equal(suite.T(), machine.ID, found.ID)
	assert.Equal(suite.T(), machine.Name, found.Name)

	// 测试通过代码查找
	foundByCode, err := machineRepo.FindByCode(ctx, machine.Code)
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), foundByCode)
	assert.Equal(suite.T(), machine.ID, foundByCode.ID)

	// 测试检查存在性
	exists, err := machineRepo.ExistsByCode(ctx, machine.Code)
	assert.NoError(suite.T(), err)
	assert.True(suite.T(), exists)

	exists, err = machineRepo.ExistsByCode(ctx, "NONEXISTENT")
	assert.NoError(suite.T(), err)
	assert.False(suite.T(), exists)

	// 测试更新
	machine.SetProperty("capacity", 100)
	machine.SetProperty("temperature", 25.5)
	err = machineRepo.Update(ctx, machine)
	assert.NoError(suite.T(), err)

	// 验证更新
	updated, err := machineRepo.FindByID(ctx, machine.ID)
	assert.NoError(suite.T(), err)
	capacity, exists := updated.GetProperty("capacity")
	assert.True(suite.T(), exists)
	assert.Equal(suite.T(), 100, capacity)

	// 测试分页查询
	machines, total, err := machineRepo.FindAll(ctx, 1, 10)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), int64(1), total)
	assert.Len(suite.T(), machines, 1)

	// 测试删除
	err = machineRepo.Delete(ctx, machine.ID)
	assert.NoError(suite.T(), err)

	// 验证删除
	deleted, err := machineRepo.FindByID(ctx, machine.ID)
	assert.NoError(suite.T(), err)
	assert.Nil(suite.T(), deleted)
}

// TestInventoryRepositoryOperations 测试库存仓储操作
func (suite *DatabaseIntegrationTestSuite) TestInventoryRepositoryOperations() {
	ctx := context.Background()

	// 创建库存仓储
	inventoryRepo := database.NewInventoryRepository(suite.Framework.DB, suite.Framework.Logger)

	// 创建测试库存项
	inventoryItem, err := entity.NewInventoryItem(entity.CreateInventoryItemInput{
		SKU:         "TEST-001",
		Name:        "Test Item",
		Description: "Test item for integration",
		Category:    "Electronics",
		Unit:        "Piece",
		Quantity:    100,
		MinQuantity: 10,
		MaxQuantity: 1000,
		Location:    "A1-B2",
	})
	require.NoError(suite.T(), err)

	// 测试创建
	err = inventoryRepo.Create(ctx, inventoryItem)
	assert.NoError(suite.T(), err)

	// 测试查找
	found, err := inventoryRepo.FindBySKU(ctx, inventoryItem.SKU)
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), found)
	assert.Equal(suite.T(), inventoryItem.SKU, found.SKU)

	// 测试库存更新
	transaction := entity.NewInventoryTransaction(
		inventoryItem.ID,
		entity.TransactionTypeOut,
		20,
		"Order fulfillment",
		"order123",
	)

	err = inventoryRepo.UpdateInventory(ctx, transaction)
	assert.NoError(suite.T(), err)

	// 验证库存更新
	updated, err := inventoryRepo.FindBySKU(ctx, inventoryItem.SKU)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), 80, updated.Quantity)

	// 测试库存历史
	transactions, err := inventoryRepo.GetTransactionHistory(ctx, inventoryItem.ID, 10, 0)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), transactions, 1)
	assert.Equal(suite.T(), entity.TransactionTypeOut, transactions[0].Type)
	assert.Equal(suite.T(), 20, transactions[0].Quantity)

	// 测试低库存查询
	lowStockItems, err := inventoryRepo.FindLowStockItems(ctx)
	assert.NoError(suite.T(), err)
	// 应该不包含我们的项目，因为还有80个库存
	for _, item := range lowStockItems {
		assert.NotEqual(suite.T(), inventoryItem.SKU, item.SKU)
	}
}

// TestOrderRepositoryOperations 测试订单仓储操作
func (suite *DatabaseIntegrationTestSuite) TestOrderRepositoryOperations() {
	ctx := context.Background()

	// 创建订单仓储
	orderRepo := database.NewOrderRepository(suite.Framework.DB, suite.Framework.Logger)

	// 创建测试订单
	order, err := entity.NewOrder(entity.CreateOrderInput{
		CustomerID:  "customer123",
		Type:        entity.OrderTypeOutbound,
		Priority:    entity.OrderPriorityNormal,
		Items: []entity.OrderItemInput{
			{
				SKU:      "TEST-001",
				Quantity: 5,
				Location: "A1-B2",
			},
		},
	})
	require.NoError(suite.T(), err)

	// 测试创建
	err = orderRepo.Create(ctx, order)
	assert.NoError(suite.T(), err)

	// 测试查找
	found, err := orderRepo.FindByID(ctx, order.ID)
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), found)
	assert.Equal(suite.T(), order.ID, found.ID)

	// 测试订单状态更新
	err = orderRepo.UpdateStatus(ctx, order.ID, entity.OrderStatusProcessing)
	assert.NoError(suite.T(), err)

	// 验证状态更新
	updated, err := orderRepo.FindByID(ctx, order.ID)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), entity.OrderStatusProcessing, updated.Status)

	// 测试订单查询
	orders, total, err := orderRepo.FindByStatus(ctx, entity.OrderStatusProcessing, 1, 10)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), int64(1), total)
	assert.Len(suite.T(), orders, 1)
	assert.Equal(suite.T(), order.ID, orders[0].ID)

	// 测试按客户查询
	customerOrders, err := orderRepo.FindByCustomer(ctx, "customer123", 1, 10)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), customerOrders, 1)
}

// TestTransactionManager 测试事务管理器
func (suite *DatabaseIntegrationTestSuite) TestTransactionManager() {
	ctx := context.Background()

	// 创建仓储
	machineRepo := database.NewMachineRepository(suite.Framework.DB, suite.Framework.Logger)
	inventoryRepo := database.NewInventoryRepository(suite.Framework.DB, suite.Framework.Logger)

	// 创建测试数据
	machine, _ := entity.NewMachine(entity.CreateMachineInput{
		Name:        "VLM-002",
		Type:        "VerticalLiftModule",
		Code:        "VLM002",
		Description: "Test machine for transaction",
		Location:    "Warehouse B",
	})

	inventoryItem, _ := entity.NewInventoryItem(entity.CreateInventoryItemInput{
		SKU:         "TEST-002",
		Name:        "Test Item 2",
		Description: "Test item for transaction",
		Category:    "Electronics",
		Unit:        "Piece",
		Quantity:    50,
		MinQuantity: 5,
		MaxQuantity: 500,
		Location:    "C3-D4",
	})

	// 测试成功事务
	err := suite.transactionManager.Execute(ctx, func(tx *gorm.DB) error {
		// 在事务中创建机器
		if err := machineRepo.CreateWithTx(ctx, tx, machine); err != nil {
			return err
		}

		// 在事务中创建库存项
		if err := inventoryRepo.CreateWithTx(ctx, tx, inventoryItem); err != nil {
			return err
		}

		return nil
	})

	assert.NoError(suite.T(), err)

	// 验证数据已提交
	foundMachine, err := machineRepo.FindByID(ctx, machine.ID)
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), foundMachine)

	foundInventory, err := inventoryRepo.FindBySKU(ctx, inventoryItem.SKU)
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), foundInventory)

	// 测试失败事务（回滚）
	anotherMachine, _ := entity.NewMachine(entity.CreateMachineInput{
		Name:        "VLM-003",
		Type:        "VerticalLiftModule",
		Code:        "VLM003",
		Description: "Test machine for rollback",
		Location:    "Warehouse C",
	})

	err = suite.transactionManager.Execute(ctx, func(tx *gorm.DB) error {
		// 在事务中创建机器
		if err := machineRepo.CreateWithTx(ctx, tx, anotherMachine); err != nil {
			return err
		}

		// 模拟错误
		return fmt.Errorf("simulated error for rollback")
	})

	assert.Error(suite.T(), err)

	// 验证数据已回滚
	rolledBackMachine, err := machineRepo.FindByID(ctx, anotherMachine.ID)
	assert.NoError(suite.T(), err)
	assert.Nil(suite.T(), rolledBackMachine)
}

// TestDatabaseConstraints 测试数据库约束
func (suite *DatabaseIntegrationTestSuite) TestDatabaseConstraints() {
	ctx := context.Background()

	machineRepo := database.NewMachineRepository(suite.Framework.DB, suite.Framework.Logger)

	// 创建第一个机器
	machine1, _ := entity.NewMachine(entity.CreateMachineInput{
		Name:        "VLM-004",
		Type:        "VerticalLiftModule",
		Code:        "VLM004",
		Description: "First machine",
		Location:    "Warehouse D",
	})

	err := machineRepo.Create(ctx, machine1)
	require.NoError(suite.T(), err)

	// 尝试创建具有相同代码的第二个机器（应该失败）
	machine2, _ := entity.NewMachine(entity.CreateMachineInput{
		Name:        "VLM-005",
		Type:        "VerticalLiftModule",
		Code:        "VLM004", // 相同代码
		Description: "Second machine",
		Location:    "Warehouse E",
	})

	err = machineRepo.Create(ctx, machine2)
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "UNIQUE")
}

// TestDatabaseIndexes 测试数据库索引
func (suite *DatabaseIntegrationTestSuite) TestDatabaseIndexes() {
	ctx := context.Background()

	machineRepo := database.NewMachineRepository(suite.Framework.DB, suite.Framework.Logger)

	// 创建多个机器用于测试索引
	machines := make([]*entity.Machine, 100)
	for i := 0; i < 100; i++ {
		machine, _ := entity.NewMachine(entity.CreateMachineInput{
			Name:        fmt.Sprintf("VLM-%03d", i),
			Type:        "VerticalLiftModule",
			Code:        fmt.Sprintf("VLM%03d", i),
			Description: fmt.Sprintf("Test machine %d", i),
			Location:    fmt.Sprintf("Warehouse %c", 'A'+(i%5)),
		})
		machines[i] = machine

		err := machineRepo.Create(ctx, machine)
		require.NoError(suite.T(), err)
	}

	// 测试按代码查询（应该使用索引）
	start := time.Now()
	found, err := machineRepo.FindByCode(ctx, "VLM050")
	duration := time.Since(start)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), found)
	assert.Equal(suite.T(), "VLM050", found.Code)

	// 索引查询应该很快（< 10ms）
	assert.Less(suite.T(), duration.Milliseconds(), int64(10), "Index lookup should be fast")

	// 测试分页查询性能
	start = time.Now()
	machines, total, err := machineRepo.FindAll(ctx, 1, 20)
	duration = time.Since(start)

	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), int64(100), total)
	assert.Len(suite.T(), machines, 20)

	// 分页查询应该很快（< 50ms）
	assert.Less(suite.T(), duration.Milliseconds(), int64(50), "Paginated query should be fast")
}

// TestDatabaseConnectionPool 测试数据库连接池
func (suite *DatabaseIntegrationTestSuite) TestDatabaseConnectionPool() {
	sqlDB, err := suite.Framework.DB.DB()
	require.NoError(suite.T(), err)

	// 获取初始连接池状态
	initialStats := sqlDB.Stats()

	// 并发执行多个数据库操作
	concurrency := 10
	done := make(chan bool, concurrency)

	for i := 0; i < concurrency; i++ {
		go func(id int) {
			defer func() { done <- true }()

			// 执行一些数据库操作
			for j := 0; j < 5; j++ {
				var result int
				err := suite.Framework.DB.Raw("SELECT 1").Scan(&result).Error
				assert.NoError(suite.T(), err)
				assert.Equal(suite.T(), 1, result)

				// 短暂等待
				time.Sleep(time.Millisecond * 10)
			}
		}(i)
	}

	// 等待所有goroutine完成
	for i := 0; i < concurrency; i++ {
		<-done
	}

	// 检查连接池状态
	finalStats := sqlDB.Stats()

	// 验证连接池工作正常
	assert.GreaterOrEqual(suite.T(), finalStats.MaxOpenConnections, initialStats.MaxOpenConnections)
	assert.GreaterOrEqual(suite.T(), finalStats.MaxIdleConnections, initialStats.MaxIdleConnections)
}

// TestDatabasePerformance 测试数据库性能
func (suite *DatabaseIntegrationTestSuite) TestDatabasePerformance() {
	ctx := context.Background()

	machineRepo := database.NewMachineRepository(suite.Framework.DB, suite.Framework.Logger)

	// 批量插入性能测试
	start := time.Now()
	machines := make([]*entity.Machine, 1000)
	for i := 0; i < 1000; i++ {
		machine, _ := entity.NewMachine(entity.CreateMachineInput{
			Name:        fmt.Sprintf("Perf-VLM-%04d", i),
			Type:        "VerticalLiftModule",
			Code:        fmt.Sprintf("PERF%04d", i),
			Description: fmt.Sprintf("Performance test machine %d", i),
			Location:    fmt.Sprintf("Perf-Warehouse %c", 'A'+(i%10)),
		})
		machines[i] = machine

		err := machineRepo.Create(ctx, machine)
		require.NoError(suite.T(), err)
	}
	insertDuration := time.Since(start)

	// 批量插入应该在合理时间内完成（< 5秒）
	assert.Less(suite.T(), insertDuration.Seconds(), 5.0, "Bulk insert should complete within 5 seconds")

	// 查询性能测试
	start = time.Now()
	for i := 0; i < 100; i++ {
		code := fmt.Sprintf("PERF%04d", i*10)
		_, err := machineRepo.FindByCode(ctx, code)
		assert.NoError(suite.T(), err)
	}
	queryDuration := time.Since(start)

	// 单个查询应该很快（平均 < 1ms）
	avgQueryTime := queryDuration.Milliseconds() / 100
	assert.Less(suite.T(), avgQueryTime, int64(1), "Average query time should be less than 1ms")
}

// TestDatabaseMigration 测试数据库迁移
func (suite *DatabaseIntegrationTestSuite) TestDatabaseMigration() {
	// 检查必要的表是否存在
	tables := []string{
		"machines", "machine_status_history", "machine_health_metrics",
		"inventory_items", "inventory_transactions",
		"orders", "order_items",
		"users", "user_sessions",
	}

	sqlDB, err := suite.Framework.DB.DB()
	require.NoError(suite.T(), err)

	for _, table := range tables {
		var exists bool
		err := sqlDB.QueryRow(fmt.Sprintf(`
			SELECT EXISTS (
				SELECT FROM information_schema.tables
				WHERE table_name = '%s'
			)
		`, table)).Scan(&exists)

		assert.NoError(suite.T(), err, "Failed to check table existence: %s", table)
		assert.True(suite.T(), exists, "Table should exist: %s", table)
	}
}

// TestDatabaseIntegrationTestSuite 运行测试套件
func TestDatabaseIntegrationTestSuite(t *testing.T) {
	suite.Run(t, new(DatabaseIntegrationTestSuite))
}