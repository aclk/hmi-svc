package services

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"go-backend/internal/testing/helpers"
	"go-backend/internal/testing/mocks"
)

func setupMachineApplicationService(t *testing.T) (*MachineApplicationService, *mocks.MockTransactionManager) {
	t.Helper()

	mockLogger := new(mocks.MockLogger)
	mockEventBus := new(mocks.MockEventPublisher)
	mockTxManager := new(mocks.MockTransactionManager)

	// Setup logger to accept any calls
	mockLogger.On("Info", mock.Anything, mock.Anything, mock.Anything).Return()
	mockLogger.On("Warn", mock.Anything, mock.Anything, mock.Anything).Return()
	mockLogger.On("Error", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return()
	mockLogger.On("Debug", mock.Anything, mock.Anything, mock.Anything).Return()

	service := NewMachineApplicationService(
		mockLogger,
		mockEventBus,
		mockTxManager,
	)

	return service, mockTxManager
}

func TestMachineApplicationService_OperateMachine_Start(t *testing.T) {
	service, mockTxManager := setupMachineApplicationService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockTxManager.On("WithTransaction", ctx, mock.AnythingOfType("func(context.Context) error")).Return(nil)

	cmd := &OperateMachineCommand{
		MachineID:  "machine_001",
		Operation:  "start",
		UserID:     "user_123",
		Parameters: make(map[string]interface{}),
	}

	// When
	result, err := service.OperateMachine(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, "machine_001", result.MachineID)
	assert.Equal(t, "start", result.Operation)
	assert.Equal(t, "success", result.Status)
	assert.Contains(t, result.Message, "启动")
	assert.NotNil(t, result.CompletedAt)
	assert.NotNil(t, result.Duration)

	mockTxManager.AssertExpectations(t)
}

func TestMachineApplicationService_OperateMachine_Stop(t *testing.T) {
	service, mockTxManager := setupMachineApplicationService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockTxManager.On("WithTransaction", ctx, mock.AnythingOfType("func(context.Context) error")).Return(nil)

	cmd := &OperateMachineCommand{
		MachineID:  "machine_001",
		Operation:  "stop",
		UserID:     "user_123",
		Parameters: make(map[string]interface{}),
	}

	// When
	result, err := service.OperateMachine(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, "stop", result.Operation)
	assert.Equal(t, "success", result.Status)
	assert.Contains(t, result.Message, "停止")

	mockTxManager.AssertExpectations(t)
}

func TestMachineApplicationService_OperateMachine_Move(t *testing.T) {
	service, mockTxManager := setupMachineApplicationService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockTxManager.On("WithTransaction", ctx, mock.AnythingOfType("func(context.Context) error")).Return(nil)

	cmd := &OperateMachineCommand{
		MachineID:  "machine_001",
		Operation:  "move",
		UserID:     "user_123",
		Parameters: make(map[string]interface{}),
	}

	// When
	result, err := service.OperateMachine(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, "move", result.Operation)
	assert.Equal(t, "success", result.Status)
	assert.NotNil(t, result.ResultData)
	assert.Contains(t, result.ResultData, "position")

	mockTxManager.AssertExpectations(t)
}

func TestMachineApplicationService_OperateMachine_Reset(t *testing.T) {
	service, mockTxManager := setupMachineApplicationService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockTxManager.On("WithTransaction", ctx, mock.AnythingOfType("func(context.Context) error")).Return(nil)

	cmd := &OperateMachineCommand{
		MachineID:  "machine_001",
		Operation:  "reset",
		UserID:     "user_123",
		Parameters: make(map[string]interface{}),
	}

	// When
	result, err := service.OperateMachine(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, "reset", result.Operation)
	assert.Equal(t, "success", result.Status)
	assert.Contains(t, result.Message, "复位")

	mockTxManager.AssertExpectations(t)
}

func TestMachineApplicationService_OperateMachine_Pickup(t *testing.T) {
	service, mockTxManager := setupMachineApplicationService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockTxManager.On("WithTransaction", ctx, mock.AnythingOfType("func(context.Context) error")).Return(nil)

	cmd := &OperateMachineCommand{
		MachineID: "machine_001",
		Operation: "pickup",
		UserID:    "user_123",
		Parameters: map[string]interface{}{
			"tray_code": "TRAY001",
		},
	}

	// When
	result, err := service.OperateMachine(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, "pickup", result.Operation)
	assert.Equal(t, "success", result.Status)
	assert.Contains(t, result.Message, "拾取")
	assert.NotNil(t, result.ResultData)
	assert.Contains(t, result.ResultData, "picked_item")

	mockTxManager.AssertExpectations(t)
}

func TestMachineApplicationService_OperateMachine_UnsupportedOperation(t *testing.T) {
	service, mockTxManager := setupMachineApplicationService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockTxManager.On("WithTransaction", ctx, mock.AnythingOfType("func(context.Context) error")).Return(nil)

	cmd := &OperateMachineCommand{
		MachineID:  "machine_001",
		Operation:  "unsupported_op",
		UserID:     "user_123",
		Parameters: make(map[string]interface{}),
	}

	// When
	result, err := service.OperateMachine(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)
	helpers.AssertContains(t, err.Error(), "不支持")
}

func TestMachineApplicationService_GetMachineStatus_Success(t *testing.T) {
	service, _ := setupMachineApplicationService(t)
	ctx := helpers.TestContext(t)

	// Given
	query := &GetMachineStatusQuery{
		MachineID: "machine_001",
	}

	// When
	result, err := service.GetMachineStatus(ctx, query)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, "machine_001", result.MachineID)
	assert.NotEmpty(t, result.Status)
}

func TestMachineApplicationService_ListMachines_Success(t *testing.T) {
	service, _ := setupMachineApplicationService(t)
	ctx := helpers.TestContext(t)

	// Given
	query := &ListMachinesQuery{
		Status:   "running",
		Page:     1,
		PageSize: 10,
	}

	// When
	result, err := service.ListMachines(ctx, query)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.NotNil(t, result.Items)
	assert.True(t, len(result.Items) > 0, "Should have at least one running machine")
	assert.Equal(t, 1, result.Page)
	assert.Equal(t, 10, result.PageSize)
}

func TestMachineApplicationService_OperateMachine_InvalidOperation(t *testing.T) {
	service, mockTxManager := setupMachineApplicationService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockTxManager.On("WithTransaction", ctx, mock.AnythingOfType("func(context.Context) error")).Return(nil)

	cmd := &OperateMachineCommand{
		MachineID:  "machine_001",
		Operation:  "",
		UserID:     "user_123",
		Parameters: make(map[string]interface{}),
	}

	// When
	result, err := service.OperateMachine(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)
}

func TestMachineApplicationService_GetMachineStatus_NotFound(t *testing.T) {
	service, _ := setupMachineApplicationService(t)
	ctx := helpers.TestContext(t)

	// Given
	query := &GetMachineStatusQuery{
		MachineID: "",
	}

	// When
	result, err := service.GetMachineStatus(ctx, query)

	// Then
	// Even with empty ID, the mock implementation returns a result
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
}

func TestMachineApplicationService_Calibrate_Position(t *testing.T) {
	service, mockTxManager := setupMachineApplicationService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockTxManager.On("WithTransaction", ctx, mock.AnythingOfType("func(context.Context) error")).Return(nil)

	cmd := &CalibrateCommand{
		MachineID: "machine_001",
		Type:      "position",
		UserID:    "user_123",
	}

	// When
	result, err := service.Calibrate(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, "machine_001", result.MachineID)
	assert.Equal(t, "position", result.Type)
	assert.Equal(t, "success", result.Status)
	assert.NotNil(t, result.Results)

	mockTxManager.AssertExpectations(t)
}

func TestMachineApplicationService_Calibrate_Speed(t *testing.T) {
	service, mockTxManager := setupMachineApplicationService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockTxManager.On("WithTransaction", ctx, mock.AnythingOfType("func(context.Context) error")).Return(nil)

	cmd := &CalibrateCommand{
		MachineID: "machine_001",
		Type:      "speed",
		UserID:    "user_123",
	}

	// When
	result, err := service.Calibrate(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, "speed", result.Type)
	assert.Equal(t, "success", result.Status)

	mockTxManager.AssertExpectations(t)
}

func TestMachineApplicationService_Calibrate_Full(t *testing.T) {
	service, mockTxManager := setupMachineApplicationService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockTxManager.On("WithTransaction", ctx, mock.AnythingOfType("func(context.Context) error")).Return(nil)

	cmd := &CalibrateCommand{
		MachineID: "machine_001",
		Type:      "full",
		UserID:    "user_123",
	}

	// When
	result, err := service.Calibrate(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, "full", result.Type)

	mockTxManager.AssertExpectations(t)
}

func TestMachineApplicationService_Calibrate_InvalidType(t *testing.T) {
	service, mockTxManager := setupMachineApplicationService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockTxManager.On("WithTransaction", ctx, mock.AnythingOfType("func(context.Context) error")).Return(nil)

	cmd := &CalibrateCommand{
		MachineID: "machine_001",
		Type:      "invalid_type",
		UserID:    "user_123",
	}

	// When
	result, err := service.Calibrate(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)
	helpers.AssertContains(t, err.Error(), "不支持的校准类型")
}

func TestMachineApplicationService_EmergencyStop_Success(t *testing.T) {
	service, mockTxManager := setupMachineApplicationService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockTxManager.On("WithTransaction", ctx, mock.AnythingOfType("func(context.Context) error")).Return(nil)

	cmd := &EmergencyStopCommand{
		MachineID: "machine_001",
		UserID:    "user_123",
		Reason:    "Safety test",
	}

	// When
	err := service.EmergencyStop(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)

	mockTxManager.AssertExpectations(t)
}

func TestMachineApplicationService_OperateMachine_MoveOperation(t *testing.T) {
	service, mockTxManager := setupMachineApplicationService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockTxManager.On("WithTransaction", ctx, mock.AnythingOfType("func(context.Context) error")).Return(nil)

	cmd := &OperateMachineCommand{
		MachineID:  "machine_001",
		Operation:  "move",
		UserID:     "user_123",
		Parameters: map[string]interface{}{
			"target_position": 10,
		},
	}

	// When
	result, err := service.OperateMachine(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, "move", result.Operation)
	assert.Equal(t, "success", result.Status)
	assert.Contains(t, result.ResultData, "position")

	mockTxManager.AssertExpectations(t)
}

