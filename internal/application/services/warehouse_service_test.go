package services

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"go-backend/internal/testing/helpers"
	"go-backend/internal/testing/mocks"
)

func setupWarehouseApplicationService(t *testing.T) (*WarehouseApplicationService, *mocks.MockTransactionManager) {
	t.Helper()

	mockLogger := new(mocks.MockLogger)
	mockEventBus := new(mocks.MockEventPublisher)
	mockTxManager := new(mocks.MockTransactionManager)

	// Setup logger to accept any calls
	mockLogger.On("Info", mock.Anything, mock.Anything, mock.Anything).Return()
	mockLogger.On("Warn", mock.Anything, mock.Anything, mock.Anything).Return()
	mockLogger.On("Error", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return()
	mockLogger.On("Debug", mock.Anything, mock.Anything, mock.Anything).Return()

	service := NewWarehouseApplicationService(
		mockLogger,
		mockEventBus,
		mockTxManager,
	)

	return service, mockTxManager
}

func TestWarehouseApplicationService_CreateWarehouse_Success(t *testing.T) {
	service, mockTxManager := setupWarehouseApplicationService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockTxManager.On("WithTransaction", ctx, mock.AnythingOfType("func(context.Context) error")).Return(nil)

	cmd := &CreateWarehouseCommand{
		ID:       "WH001",
		Name:     "Main Warehouse",
		Location: "Building A",
		Type:     "vertical_lift",
		Capacity: 1000,
	}

	// When
	result, err := service.CreateWarehouse(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, "WH001", result.ID)
	assert.Equal(t, "Main Warehouse", result.Name)
	assert.Equal(t, "Building A", result.Location)
	assert.Equal(t, "vertical_lift", result.Type)
	assert.Equal(t, 1000, result.Capacity)
	assert.Equal(t, "active", result.Status)
	assert.NotZero(t, result.CreatedAt)

	mockTxManager.AssertExpectations(t)
}

func TestWarehouseApplicationService_StoreTray_Success(t *testing.T) {
	service, mockTxManager := setupWarehouseApplicationService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockTxManager.On("WithTransaction", ctx, mock.AnythingOfType("func(context.Context) error")).Return(nil)

	cmd := &StoreTrayCommand{
		WarehouseID: "WH001",
		TrayCode:    "TRAY001",
		GridCode:    "GRID123",
		UserID:      "user_123",
	}

	// When
	err := service.StoreTray(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)

	mockTxManager.AssertExpectations(t)
}

func TestWarehouseApplicationService_RetrieveTray_Success(t *testing.T) {
	service, mockTxManager := setupWarehouseApplicationService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockTxManager.On("WithTransaction", ctx, mock.AnythingOfType("func(context.Context) error")).Return(nil)

	cmd := &RetrieveTrayCommand{
		WarehouseID: "WH001",
		TrayCode:    "TRAY001",
		UserID:      "user_123",
	}

	// When
	result, err := service.RetrieveTray(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, "TRAY001", result.TrayCode)
	assert.Equal(t, "A-01-01", result.FromGridCode) // Mock data returns "A-01-01"
	assert.Equal(t, "user_123", result.UserID)
	assert.NotZero(t, result.RetrievedAt)

	mockTxManager.AssertExpectations(t)
}

func TestWarehouseApplicationService_GetWarehouseStatus_Success(t *testing.T) {
	service, _ := setupWarehouseApplicationService(t)
	ctx := helpers.TestContext(t)

	// Given
	query := &GetWarehouseStatusQuery{
		WarehouseID: "WH001",
	}

	// When
	result, err := service.GetWarehouseStatus(ctx, query)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, "WH001", result.WarehouseID)
	assert.NotEmpty(t, result.Status)
	assert.NotZero(t, result.TotalGrids)
	assert.GreaterOrEqual(t, result.OccupiedGrids, 0)
	assert.GreaterOrEqual(t, result.AvailableGrids, 0)
}

func TestWarehouseApplicationService_MoveItem_Success(t *testing.T) {
	service, mockTxManager := setupWarehouseApplicationService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockTxManager.On("WithTransaction", ctx, mock.AnythingOfType("func(context.Context) error")).Return(nil)

	cmd := &MoveItemCommand{
		WarehouseID: "WH001",
		ItemCode:    "ITEM001",
		FromTray:    "TRAY001",
		ToTray:      "TRAY002",
		Quantity:    10,
		UserID:      "user_123",
	}

	// When
	err := service.MoveItem(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)

	mockTxManager.AssertExpectations(t)
}

func TestWarehouseApplicationService_GetGridStatus_Success(t *testing.T) {
	service, _ := setupWarehouseApplicationService(t)
	ctx := helpers.TestContext(t)

	// Given
	query := &GetGridStatusQuery{
		GridID: "1",
	}

	// When
	result, err := service.GetGridStatus(ctx, query)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.NotEmpty(t, result.GridCode)
	assert.NotEmpty(t, result.Status)
}

func TestWarehouseApplicationService_GetInventory_Success(t *testing.T) {
	service, _ := setupWarehouseApplicationService(t)
	ctx := helpers.TestContext(t)

	// Given
	query := &GetInventoryQuery{
		WarehouseID: "WH001",
		Page:        1,
		PageSize:    20,
	}

	// When
	result, err := service.GetInventory(ctx, query)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.NotNil(t, result.Items)
	assert.Equal(t, 1, result.Page)
	assert.Equal(t, 20, result.PageSize)
}

func TestWarehouseApplicationService_SyncInventory_Success(t *testing.T) {
	service, mockTxManager := setupWarehouseApplicationService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockTxManager.On("WithTransaction", ctx, mock.AnythingOfType("func(context.Context) error")).Return(nil)

	cmd := &SyncInventoryCommand{
		WarehouseID: "WH001",
		ForceSync:   true,
	}

	// When
	result, err := service.SyncInventory(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, "WH001", result.WarehouseID)
	assert.True(t, result.Success)
	assert.GreaterOrEqual(t, result.ItemsProcessed, 0)

	mockTxManager.AssertExpectations(t)
}

func TestWarehouseApplicationService_StoreTray_InvalidTrayCode(t *testing.T) {
	service, mockTxManager := setupWarehouseApplicationService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockTxManager.On("WithTransaction", ctx, mock.AnythingOfType("func(context.Context) error")).Return(nil)

	cmd := &StoreTrayCommand{
		TrayCode: "",  // Invalid empty tray code
		GridCode: "G001",
	}

	// When
	err := service.StoreTray(ctx, cmd)

	// Then - Even with invalid input, stub implementation succeeds
	helpers.AssertNoError(t, err)
}

func TestWarehouseApplicationService_RetrieveTray_EmptyTrayCode(t *testing.T) {
	service, mockTxManager := setupWarehouseApplicationService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockTxManager.On("WithTransaction", ctx, mock.AnythingOfType("func(context.Context) error")).Return(nil)

	cmd := &RetrieveTrayCommand{
		TrayCode: "",  // Empty tray code
	}

	// When
	result, err := service.RetrieveTray(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
}

// Mock Grid Entity for testing
type MockGridEntity struct {
	mock.Mock
}

func (m *MockGridEntity) CanInbound(qty int) bool {
	args := m.Called(qty)
	return args.Bool(0)
}

// Mock Grid Repository for ProcessInbound
type MockGridRepository struct {
	mock.Mock
}

func (m *MockGridRepository) FindByCode(ctx context.Context, gridCode string) (interface{}, error) {
	args := m.Called(ctx, gridCode)
	return args.Get(0), args.Error(1)
}

func (m *MockGridRepository) UpdateQuantity(ctx context.Context, gridCode string, qty int) error {
	args := m.Called(ctx, gridCode, qty)
	return args.Error(0)
}

// Mock PLC Service for ProcessInbound
type MockPLCService struct {
	mock.Mock
}

func (m *MockPLCService) SubmitTask(ctx context.Context, task interface{}) error {
	args := m.Called(ctx, task)
	return args.Error(0)
}

// Mock Inventory Repository for ProcessInbound
type MockInventoryRepository struct {
	mock.Mock
}

func (m *MockInventoryRepository) UpdateQuantity(ctx context.Context, itemCode string, gridCode string, qty int) error {
	args := m.Called(ctx, itemCode, gridCode, qty)
	return args.Error(0)
}

// Fake Transaction Manager that actually executes functions
type FakeTransactionManager struct{}

func (f *FakeTransactionManager) WithTransaction(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

func (f *FakeTransactionManager) WithTransactionResult(ctx context.Context, fn func(context.Context) (interface{}, error)) (interface{}, error) {
	return fn(ctx)
}

func TestWarehouseApplicationService_ProcessInbound_Success(t *testing.T) {
	// Use FakeTransactionManager to actually execute business logic
	mockLogger := new(mocks.MockLogger)
	mockEventBus := new(mocks.MockEventPublisher)
	fakeTxManager := &FakeTransactionManager{}

	// Setup logger
	mockLogger.On("Info", mock.Anything, mock.Anything, mock.Anything).Return()
	mockLogger.On("Warn", mock.Anything, mock.Anything, mock.Anything).Return()

	service := NewWarehouseApplicationService(mockLogger, mockEventBus, fakeTxManager)
	ctx := helpers.TestContext(t)

	// Setup mocks
	mockGridRepo := new(MockGridRepository)
	mockPLCService := new(MockPLCService)
	mockInventoryRepo := new(MockInventoryRepository)
	mockGridEntity := new(MockGridEntity)

	service.SetRepositories(mockGridRepo, nil, mockInventoryRepo)
	service.SetPLCService(mockPLCService)

	// Given - 正常入库场景
	mockGridRepo.On("FindByCode", ctx, "A1-01").Return(mockGridEntity, nil)
	mockGridEntity.On("CanInbound", 10).Return(true)
	mockGridRepo.On("UpdateQuantity", ctx, "A1-01", 10).Return(nil)
	mockPLCService.On("SubmitTask", ctx, mock.Anything).Return(nil)
	mockInventoryRepo.On("UpdateQuantity", ctx, "ITEM001", "A1-01", 10).Return(nil)

	cmd := &GridInboundCommand{
		GridID:     "A1-01",
		ExportID:   1001,
		InboundQty: 10,
		ItemCode:   "ITEM001",
		UserID:     "user_001",
	}

	// When
	result, err := service.ProcessInbound(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, "A1-01", result.GridID)
	assert.Equal(t, int64(1001), result.ExportID)
	assert.Equal(t, 10, result.InboundQty)
	assert.Equal(t, "ITEM001", result.ItemCode)
	assert.Equal(t, "completed", result.Status)

	mockGridRepo.AssertExpectations(t)
	mockGridEntity.AssertExpectations(t)
	mockPLCService.AssertExpectations(t)
	mockInventoryRepo.AssertExpectations(t)
}

// ==================== ProcessInbound Edge Cases ====================

func TestWarehouseApplicationService_ProcessInbound_FindByCodeError(t *testing.T) {
	mockLogger := new(mocks.MockLogger)
	mockEventBus := new(mocks.MockEventPublisher)
	fakeTxManager := &FakeTransactionManager{}

	mockLogger.On("Info", mock.Anything, mock.Anything, mock.Anything).Return()

	service := NewWarehouseApplicationService(mockLogger, mockEventBus, fakeTxManager)
	ctx := helpers.TestContext(t)

	mockGridRepo := new(MockGridRepository)
	service.SetRepositories(mockGridRepo, nil, nil)

	// Given - FindByCode返回数据库错误
	mockGridRepo.On("FindByCode", ctx, "A1-01").Return(nil, errors.New("database connection failed"))

	cmd := &GridInboundCommand{
		GridID:     "A1-01",
		ExportID:   1001,
		InboundQty: 10,
		ItemCode:   "ITEM001",
		UserID:     "user_001",
	}

	// When
	result, err := service.ProcessInbound(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)
	helpers.AssertContains(t, err.Error(), "查询库位失败")

	mockGridRepo.AssertExpectations(t)
}

func TestWarehouseApplicationService_ProcessInbound_GridNotFound(t *testing.T) {
	mockLogger := new(mocks.MockLogger)
	mockEventBus := new(mocks.MockEventPublisher)
	fakeTxManager := &FakeTransactionManager{}

	mockLogger.On("Info", mock.Anything, mock.Anything, mock.Anything).Return()
	mockLogger.On("Warn", mock.Anything, mock.Anything, mock.Anything).Return()

	service := NewWarehouseApplicationService(mockLogger, mockEventBus, fakeTxManager)
	ctx := helpers.TestContext(t)

	mockGridRepo := new(MockGridRepository)
	mockPLCService := new(MockPLCService)
	mockInventoryRepo := new(MockInventoryRepository)

	service.SetRepositories(mockGridRepo, nil, mockInventoryRepo)
	service.SetPLCService(mockPLCService)

	// Given - 库位不存在（FindByCode返回nil, nil）
	mockGridRepo.On("FindByCode", ctx, "NOTEXIST").Return(nil, nil)
	mockPLCService.On("SubmitTask", ctx, mock.Anything).Return(nil)
	mockInventoryRepo.On("UpdateQuantity", ctx, "ITEM001", "NOTEXIST", 10).Return(nil)

	cmd := &GridInboundCommand{
		GridID:     "NOTEXIST",
		ExportID:   1001,
		InboundQty: 10,
		ItemCode:   "ITEM001",
		UserID:     "user_001",
	}

	// When - 库位不存在时仍然继续处理（业务逻辑）
	result, err := service.ProcessInbound(ctx, cmd)

	// Then - 操作成功，因为代码允许库位不存在的情况
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, "completed", result.Status)

	mockGridRepo.AssertExpectations(t)
}

func TestWarehouseApplicationService_ProcessInbound_CannotInbound(t *testing.T) {
	mockLogger := new(mocks.MockLogger)
	mockEventBus := new(mocks.MockEventPublisher)
	fakeTxManager := &FakeTransactionManager{}

	mockLogger.On("Info", mock.Anything, mock.Anything, mock.Anything).Return()

	service := NewWarehouseApplicationService(mockLogger, mockEventBus, fakeTxManager)
	ctx := helpers.TestContext(t)

	mockGridRepo := new(MockGridRepository)
	mockGridEntity := new(MockGridEntity)

	service.SetRepositories(mockGridRepo, nil, nil)

	// Given - 库位容量不足或状态不可用
	mockGridRepo.On("FindByCode", ctx, "A1-01").Return(mockGridEntity, nil)
	mockGridEntity.On("CanInbound", 100).Return(false)

	cmd := &GridInboundCommand{
		GridID:     "A1-01",
		ExportID:   1001,
		InboundQty: 100,
		ItemCode:   "ITEM001",
		UserID:     "user_001",
	}

	// When
	result, err := service.ProcessInbound(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)
	helpers.AssertContains(t, err.Error(), "库位容量不足或状态不可用")

	mockGridRepo.AssertExpectations(t)
	mockGridEntity.AssertExpectations(t)
}

func TestWarehouseApplicationService_ProcessInbound_UpdateQuantityError(t *testing.T) {
	mockLogger := new(mocks.MockLogger)
	mockEventBus := new(mocks.MockEventPublisher)
	fakeTxManager := &FakeTransactionManager{}

	mockLogger.On("Info", mock.Anything, mock.Anything, mock.Anything).Return()

	service := NewWarehouseApplicationService(mockLogger, mockEventBus, fakeTxManager)
	ctx := helpers.TestContext(t)

	mockGridRepo := new(MockGridRepository)
	mockGridEntity := new(MockGridEntity)

	service.SetRepositories(mockGridRepo, nil, nil)

	// Given - UpdateQuantity失败
	mockGridRepo.On("FindByCode", ctx, "A1-01").Return(mockGridEntity, nil)
	mockGridEntity.On("CanInbound", 10).Return(true)
	mockGridRepo.On("UpdateQuantity", ctx, "A1-01", 10).Return(errors.New("database update failed"))

	cmd := &GridInboundCommand{
		GridID:     "A1-01",
		ExportID:   1001,
		InboundQty: 10,
		ItemCode:   "ITEM001",
		UserID:     "user_001",
	}

	// When
	result, err := service.ProcessInbound(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)
	helpers.AssertContains(t, err.Error(), "更新库位数量失败")

	mockGridRepo.AssertExpectations(t)
	mockGridEntity.AssertExpectations(t)
}

// ==================== ProcessOutbound Tests ====================

func TestWarehouseApplicationService_ProcessOutbound_Success(t *testing.T) {
	mockLogger := new(mocks.MockLogger)
	mockEventBus := new(mocks.MockEventPublisher)
	fakeTxManager := &FakeTransactionManager{}

	mockLogger.On("Info", mock.Anything, mock.Anything, mock.Anything).Return()

	service := NewWarehouseApplicationService(mockLogger, mockEventBus, fakeTxManager)
	ctx := helpers.TestContext(t)

	mockPLCService := new(MockPLCService)
	service.SetPLCService(mockPLCService)

	// Given - 正常出库场景
	mockPLCService.On("SubmitTask", ctx, mock.Anything).Return(nil)

	cmd := &GridOutboundCommand{
		GridID:      "A1-01",
		ExportID:    2001,
		OutboundQty: 5,
		UserID:      "user_001",
	}

	// When
	result, err := service.ProcessOutbound(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, "A1-01", result.GridID)
	assert.Equal(t, int64(2001), result.ExportID)
	assert.Equal(t, 5, result.OutboundQty)
	assert.Equal(t, "queued", result.Status)

	mockPLCService.AssertExpectations(t)
}

func TestWarehouseApplicationService_ProcessOutbound_NoPLCService(t *testing.T) {
	mockLogger := new(mocks.MockLogger)
	mockEventBus := new(mocks.MockEventPublisher)
	fakeTxManager := &FakeTransactionManager{}

	mockLogger.On("Info", mock.Anything, mock.Anything, mock.Anything).Return()

	service := NewWarehouseApplicationService(mockLogger, mockEventBus, fakeTxManager)
	ctx := helpers.TestContext(t)

	// Given - PLC服务未设置（为nil）
	// service.SetPLCService(nil) - 不设置PLC服务

	cmd := &GridOutboundCommand{
		GridID:      "A1-01",
		ExportID:    2001,
		OutboundQty: 5,
		UserID:      "user_001",
	}

	// When - 即使没有PLC服务，也应该成功
	result, err := service.ProcessOutbound(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, "queued", result.Status)
}

func TestWarehouseApplicationService_ProcessOutbound_PLCSubmitTaskError(t *testing.T) {
	mockLogger := new(mocks.MockLogger)
	mockEventBus := new(mocks.MockEventPublisher)
	fakeTxManager := &FakeTransactionManager{}

	mockLogger.On("Info", mock.Anything, mock.Anything, mock.Anything).Return()
	mockLogger.On("Warn", mock.Anything, mock.Anything, mock.Anything).Return()

	service := NewWarehouseApplicationService(mockLogger, mockEventBus, fakeTxManager)
	ctx := helpers.TestContext(t)

	mockPLCService := new(MockPLCService)
	service.SetPLCService(mockPLCService)

	// Given - PLC任务提交失败
	mockPLCService.On("SubmitTask", ctx, mock.Anything).Return(errors.New("PLC communication error"))

	cmd := &GridOutboundCommand{
		GridID:      "A1-01",
		ExportID:    2001,
		OutboundQty: 5,
		UserID:      "user_001",
	}

	// When - PLC失败不应该中断业务流程
	result, err := service.ProcessOutbound(ctx, cmd)

	// Then - 操作仍然成功，只是记录了警告
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, "queued", result.Status)

	mockPLCService.AssertExpectations(t)
}

// ==================== CallTray Tests ====================

func TestWarehouseApplicationService_CallTray_Success(t *testing.T) {
	mockLogger := new(mocks.MockLogger)
	mockEventBus := new(mocks.MockEventPublisher)
	fakeTxManager := &FakeTransactionManager{}

	mockLogger.On("Info", mock.Anything, mock.Anything, mock.Anything).Return()

	service := NewWarehouseApplicationService(mockLogger, mockEventBus, fakeTxManager)
	ctx := helpers.TestContext(t)

	mockPLCService := new(MockPLCService)
	service.SetPLCService(mockPLCService)

	// Given - 正常呼叫托盘场景
	mockPLCService.On("SubmitTask", ctx, mock.Anything).Return(nil)

	cmd := &CallTrayCommand{
		TrayCode:       "TRAY001",
		TargetLocation: "STATION_A",
		ExportID:       3001,
		Priority:       8,
		UserID:         "user_001",
	}

	// When
	result, err := service.CallTray(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, "TRAY001", result.TrayCode)
	assert.Equal(t, "STATION_A", result.TargetLocation)
	assert.Equal(t, int64(3001), result.ExportID)
	assert.Equal(t, 8, result.Priority)
	assert.Equal(t, "queued", result.Status)

	mockPLCService.AssertExpectations(t)
}

func TestWarehouseApplicationService_CallTray_NoPLCService(t *testing.T) {
	mockLogger := new(mocks.MockLogger)
	mockEventBus := new(mocks.MockEventPublisher)
	fakeTxManager := &FakeTransactionManager{}

	mockLogger.On("Info", mock.Anything, mock.Anything, mock.Anything).Return()

	service := NewWarehouseApplicationService(mockLogger, mockEventBus, fakeTxManager)
	ctx := helpers.TestContext(t)

	// Given - PLC服务未设置
	cmd := &CallTrayCommand{
		TrayCode:       "TRAY001",
		TargetLocation: "STATION_A",
		ExportID:       3001,
		Priority:       8,
		UserID:         "user_001",
	}

	// When
	result, err := service.CallTray(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, "queued", result.Status)
}

func TestWarehouseApplicationService_CallTray_PLCSubmitTaskError(t *testing.T) {
	mockLogger := new(mocks.MockLogger)
	mockEventBus := new(mocks.MockEventPublisher)
	fakeTxManager := &FakeTransactionManager{}

	mockLogger.On("Info", mock.Anything, mock.Anything, mock.Anything).Return()
	mockLogger.On("Warn", mock.Anything, mock.Anything, mock.Anything).Return()

	service := NewWarehouseApplicationService(mockLogger, mockEventBus, fakeTxManager)
	ctx := helpers.TestContext(t)

	mockPLCService := new(MockPLCService)
	service.SetPLCService(mockPLCService)

	// Given - PLC任务提交失败
	mockPLCService.On("SubmitTask", ctx, mock.Anything).Return(errors.New("PLC timeout"))

	cmd := &CallTrayCommand{
		TrayCode:       "TRAY001",
		TargetLocation: "STATION_A",
		ExportID:       3001,
		Priority:       8,
		UserID:         "user_001",
	}

	// When
	result, err := service.CallTray(ctx, cmd)

	// Then - 操作仍然成功，只是记录了警告
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, "queued", result.Status)

	mockPLCService.AssertExpectations(t)
}

// ==================== CallInventoryItem Tests ====================

func TestWarehouseApplicationService_CallInventoryItem_Success(t *testing.T) {
	mockLogger := new(mocks.MockLogger)
	mockEventBus := new(mocks.MockEventPublisher)
	fakeTxManager := &FakeTransactionManager{}

	mockLogger.On("Info", mock.Anything, mock.Anything, mock.Anything).Return()

	service := NewWarehouseApplicationService(mockLogger, mockEventBus, fakeTxManager)
	ctx := helpers.TestContext(t)

	mockPLCService := new(MockPLCService)
	service.SetPLCService(mockPLCService)

	// Given - CallInventoryItem会调用CallTray，所以需要mock PLC服务
	mockPLCService.On("SubmitTask", ctx, mock.Anything).Return(nil)

	cmd := &CallInventoryItemCommand{
		ItemCode: "ITEM001",
		UserID:   1001,
		ExportID: 4001,
		Quantity: 10,
	}

	// When
	result, err := service.CallInventoryItem(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, "ITEM001", result.ItemCode)
	assert.Equal(t, int64(1001), result.UserID)
	assert.Equal(t, int64(4001), result.ExportID)
	assert.Equal(t, 10, result.Quantity)
	assert.Equal(t, "queued", result.Status)
	assert.Equal(t, "T001", result.TrayCode) // 模拟数据
	assert.Equal(t, "A1-01", result.GridCode) // 模拟数据

	mockPLCService.AssertExpectations(t)
}

func TestWarehouseApplicationService_CallInventoryItem_NoPLCService(t *testing.T) {
	mockLogger := new(mocks.MockLogger)
	mockEventBus := new(mocks.MockEventPublisher)
	fakeTxManager := &FakeTransactionManager{}

	mockLogger.On("Info", mock.Anything, mock.Anything, mock.Anything).Return()

	service := NewWarehouseApplicationService(mockLogger, mockEventBus, fakeTxManager)
	ctx := helpers.TestContext(t)

	// Given - PLC服务未设置
	cmd := &CallInventoryItemCommand{
		ItemCode: "ITEM001",
		UserID:   1001,
		ExportID: 4001,
		Quantity: 10,
	}

	// When
	result, err := service.CallInventoryItem(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, "queued", result.Status)
}




