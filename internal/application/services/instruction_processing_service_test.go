package services

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"go-backend/internal/domain/wms/entity"
	"go-backend/internal/testing/helpers"
	"go-backend/internal/testing/mocks"
)

func setupInstructionProcessingService(t *testing.T) (*InstructionProcessingService, *mocks.MockHostInstructionRepository) {
	t.Helper()

	mockLogger := new(mocks.MockLogger)
	mockEventBus := new(mocks.MockEventPublisher)
	mockInstructionRepo := new(mocks.MockHostInstructionRepository)

	// Setup logger to accept any calls
	mockLogger.On("Info", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return()
	mockLogger.On("Info", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return()
	mockLogger.On("Info", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return()
	mockLogger.On("Warn", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return()
	mockLogger.On("Error", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return()
	mockLogger.On("Debug", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return()

	service := NewInstructionProcessingService(
		mockLogger,
		mockEventBus,
		mockInstructionRepo,
		nil, // plcService not needed for basic tests
	)

	return service, mockInstructionRepo
}

func TestInstructionProcessingService_CreateInstruction_Success(t *testing.T) {
	service, mockInstructionRepo := setupInstructionProcessingService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockInstructionRepo.On("Save", ctx, mock.AnythingOfType("*entity.HostInstruction")).Return(nil)
	mockInstructionRepo.On("Update", ctx, mock.AnythingOfType("*entity.HostInstruction")).Return(nil)

	cmd := &CreateInstructionCommand{
		InstructionID:     "INST001",
		InstructionType:   entity.InstructionTypeOutbound,
		InstructionName:   "Test Outbound",
		Priority:          1,
		TrayCode:          "TRAY001",
		GridID:            101,
		ItemCode:          "ITEM001",
		ItemName:          "Test Item",
		SkuCode:           "SKU001",
		RequestedQuantity: 10.0,
		ExportID:          1,
		ExportCode:        "EXP01",
		SourceLocation:    "A-01-01",
		TargetLocation:    "B-01-01",
		IsSimulation:      false,
		IsUrgent:          false,
		CreatedBy:         "admin",
	}

	// When
	result, err := service.CreateInstruction(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, "INST001", result.InstructionID)
	assert.Equal(t, entity.InstructionTypeOutbound, result.InstructionType)
	assert.Equal(t, entity.InstructionStatusQueued, result.Status)
	assert.Equal(t, "admin", result.CreatedBy)

	mockInstructionRepo.AssertExpectations(t)
}

func TestInstructionProcessingService_CreateInstruction_SaveError(t *testing.T) {
	service, mockInstructionRepo := setupInstructionProcessingService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockInstructionRepo.On("Save", ctx, mock.AnythingOfType("*entity.HostInstruction")).Return(errors.New("database error"))

	cmd := &CreateInstructionCommand{
		InstructionID:   "INST001",
		InstructionType: entity.InstructionTypeOutbound,
		CreatedBy:       "admin",
	}

	// When
	result, err := service.CreateInstruction(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)
	helpers.AssertContains(t, err.Error(), "保存指令失败")

	mockInstructionRepo.AssertExpectations(t)
}

func TestInstructionProcessingService_ExecuteInstruction_Success(t *testing.T) {
	service, mockInstructionRepo := setupInstructionProcessingService(t)
	ctx := helpers.TestContext(t)

	// Given
	existingInstruction := &entity.HostInstruction{
		ID:            1,
		InstructionID: "INST001",
		Status:        entity.InstructionStatusPending,
	}

	mockInstructionRepo.On("FindByInstructionID", ctx, "INST001").Return(existingInstruction, nil)
	mockInstructionRepo.On("Update", ctx, mock.AnythingOfType("*entity.HostInstruction")).Return(nil)

	cmd := &ExecuteInstructionCommand{
		InstructionID: "INST001",
		Operator:      "operator1",
	}

	// When
	err := service.ExecuteInstruction(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)

	mockInstructionRepo.AssertExpectations(t)
}

func TestInstructionProcessingService_ExecuteInstruction_NotFound(t *testing.T) {
	service, mockInstructionRepo := setupInstructionProcessingService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockInstructionRepo.On("FindByInstructionID", ctx, "NOTFOUND").Return(nil, nil)

	cmd := &ExecuteInstructionCommand{
		InstructionID: "NOTFOUND",
		Operator:      "operator1",
	}

	// When
	err := service.ExecuteInstruction(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertContains(t, err.Error(), "指令不存在")

	mockInstructionRepo.AssertExpectations(t)
}

func TestInstructionProcessingService_ExecuteInstruction_InvalidStatus(t *testing.T) {
	service, mockInstructionRepo := setupInstructionProcessingService(t)
	ctx := helpers.TestContext(t)

	// Given - instruction already executing
	existingInstruction := &entity.HostInstruction{
		ID:            1,
		InstructionID: "INST001",
		Status:        entity.InstructionStatusExecuting,
	}

	mockInstructionRepo.On("FindByInstructionID", ctx, "INST001").Return(existingInstruction, nil)

	cmd := &ExecuteInstructionCommand{
		InstructionID: "INST001",
		Operator:      "operator1",
	}

	// When
	err := service.ExecuteInstruction(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertContains(t, err.Error(), "指令状态不允许执行")

	mockInstructionRepo.AssertExpectations(t)
}

func TestInstructionProcessingService_CompleteInstruction_Success(t *testing.T) {
	service, mockInstructionRepo := setupInstructionProcessingService(t)
	ctx := helpers.TestContext(t)

	// Given
	existingInstruction := &entity.HostInstruction{
		ID:            1,
		InstructionID: "INST001",
		Status:        entity.InstructionStatusExecuting,
	}

	mockInstructionRepo.On("FindByInstructionID", ctx, "INST001").Return(existingInstruction, nil)
	mockInstructionRepo.On("Update", ctx, mock.AnythingOfType("*entity.HostInstruction")).Return(nil)

	cmd := &CompleteInstructionCommand{
		InstructionID:  "INST001",
		ActualQuantity: 10.0,
		Operator:       "operator1",
	}

	// When
	err := service.CompleteInstruction(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)

	mockInstructionRepo.AssertExpectations(t)
}

func TestInstructionProcessingService_FailInstruction_Success(t *testing.T) {
	service, mockInstructionRepo := setupInstructionProcessingService(t)
	ctx := helpers.TestContext(t)

	// Given
	existingInstruction := &entity.HostInstruction{
		ID:            1,
		InstructionID: "INST001",
		Status:        entity.InstructionStatusExecuting,
	}

	mockInstructionRepo.On("FindByInstructionID", ctx, "INST001").Return(existingInstruction, nil)
	mockInstructionRepo.On("Update", ctx, mock.AnythingOfType("*entity.HostInstruction")).Return(nil)

	cmd := &FailInstructionCommand{
		InstructionID: "INST001",
		ErrorCode:     "ERR_TIMEOUT",
		ErrorMessage:  "Execution timeout",
	}

	// When
	err := service.FailInstruction(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)

	mockInstructionRepo.AssertExpectations(t)
}

func TestInstructionProcessingService_CancelInstruction_Success(t *testing.T) {
	service, mockInstructionRepo := setupInstructionProcessingService(t)
	ctx := helpers.TestContext(t)

	// Given
	existingInstruction := &entity.HostInstruction{
		ID:            1,
		InstructionID: "INST001",
		Status:        entity.InstructionStatusPending,
	}

	mockInstructionRepo.On("FindByInstructionID", ctx, "INST001").Return(existingInstruction, nil)
	mockInstructionRepo.On("Update", ctx, mock.AnythingOfType("*entity.HostInstruction")).Return(nil)

	// When
	err := service.CancelInstruction(ctx, "INST001", "admin")

	// Then
	helpers.AssertNoError(t, err)

	mockInstructionRepo.AssertExpectations(t)
}

func TestInstructionProcessingService_CancelInstruction_InvalidStatus(t *testing.T) {
	service, mockInstructionRepo := setupInstructionProcessingService(t)
	ctx := helpers.TestContext(t)

	// Given - instruction already executing
	existingInstruction := &entity.HostInstruction{
		ID:            1,
		InstructionID: "INST001",
		Status:        entity.InstructionStatusExecuting,
	}

	mockInstructionRepo.On("FindByInstructionID", ctx, "INST001").Return(existingInstruction, nil)

	// When
	err := service.CancelInstruction(ctx, "INST001", "admin")

	// Then
	helpers.AssertError(t, err)
	helpers.AssertContains(t, err.Error(), "指令状态不允许取消")

	mockInstructionRepo.AssertExpectations(t)
}

func TestInstructionProcessingService_GetInstruction_Success(t *testing.T) {
	service, mockInstructionRepo := setupInstructionProcessingService(t)
	ctx := helpers.TestContext(t)

	// Given
	expectedInstruction := &entity.HostInstruction{
		ID:            1,
		InstructionID: "INST001",
		Status:        entity.InstructionStatusPending,
	}

	mockInstructionRepo.On("FindByInstructionID", ctx, "INST001").Return(expectedInstruction, nil)

	// When
	result, err := service.GetInstruction(ctx, "INST001")

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, "INST001", result.InstructionID)

	mockInstructionRepo.AssertExpectations(t)
}

func TestInstructionProcessingService_ListInstructions_ByStatus(t *testing.T) {
	service, mockInstructionRepo := setupInstructionProcessingService(t)
	ctx := helpers.TestContext(t)

	// Given
	status := entity.InstructionStatusPending
	instructions := []*entity.HostInstruction{
		{ID: 1, InstructionID: "INST001", Status: entity.InstructionStatusPending},
		{ID: 2, InstructionID: "INST002", Status: entity.InstructionStatusPending},
	}

	mockInstructionRepo.On("FindByStatus", ctx, status).Return(instructions, nil)

	query := &ListInstructionsQuery{
		Status:   &status,
		Page:     1,
		PageSize: 10,
	}

	// When
	result, err := service.ListInstructions(ctx, query)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, 2, len(result.Instructions))
	assert.Equal(t, int64(2), result.Total)

	mockInstructionRepo.AssertExpectations(t)
}

func TestInstructionProcessingService_ListInstructions_All(t *testing.T) {
	service, mockInstructionRepo := setupInstructionProcessingService(t)
	ctx := helpers.TestContext(t)

	// Given
	instructions := []*entity.HostInstruction{
		{ID: 1, InstructionID: "INST001"},
		{ID: 2, InstructionID: "INST002"},
	}

	mockInstructionRepo.On("List", ctx, 0, 10).Return(instructions, int64(2), nil)

	query := &ListInstructionsQuery{
		Page:     1,
		PageSize: 10,
	}

	// When
	result, err := service.ListInstructions(ctx, query)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, 2, len(result.Instructions))

	mockInstructionRepo.AssertExpectations(t)
}

func TestInstructionProcessingService_GetPendingInstructions_Success(t *testing.T) {
	service, mockInstructionRepo := setupInstructionProcessingService(t)
	ctx := helpers.TestContext(t)

	// Given
	pendingInstructions := []*entity.HostInstruction{
		{ID: 1, InstructionID: "INST001", Status: entity.InstructionStatusPending},
	}

	mockInstructionRepo.On("FindPending", ctx, 10).Return(pendingInstructions, nil)

	// When
	result, err := service.GetPendingInstructions(ctx, 10)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, 1, len(result))

	mockInstructionRepo.AssertExpectations(t)
}

func TestInstructionProcessingService_GetInstructionStats_Success(t *testing.T) {
	service, mockInstructionRepo := setupInstructionProcessingService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockInstructionRepo.On("CountByStatus", ctx, entity.InstructionStatusPending).Return(int64(5), nil)
	mockInstructionRepo.On("CountByStatus", ctx, entity.InstructionStatusExecuting).Return(int64(2), nil)
	mockInstructionRepo.On("CountByStatus", ctx, entity.InstructionStatusCompleted).Return(int64(10), nil)
	mockInstructionRepo.On("CountByStatus", ctx, entity.InstructionStatusFailed).Return(int64(1), nil)

	// When
	result, err := service.GetInstructionStats(ctx)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, int64(5), result.PendingCount)
	assert.Equal(t, int64(2), result.ExecutingCount)
	assert.Equal(t, int64(10), result.CompletedCount)
	assert.Equal(t, int64(1), result.FailedCount)

	mockInstructionRepo.AssertExpectations(t)
}

func TestInstructionProcessingService_GetInstructionStats_PendingCountError(t *testing.T) {
	service, mockInstructionRepo := setupInstructionProcessingService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockInstructionRepo.On("CountByStatus", ctx, entity.InstructionStatusPending).Return(int64(0), errors.New("database error"))

	// When
	result, err := service.GetInstructionStats(ctx)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)

	mockInstructionRepo.AssertExpectations(t)
}

func TestInstructionProcessingService_GetInstructionStats_ExecutingCountError(t *testing.T) {
	service, mockInstructionRepo := setupInstructionProcessingService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockInstructionRepo.On("CountByStatus", ctx, entity.InstructionStatusPending).Return(int64(5), nil)
	mockInstructionRepo.On("CountByStatus", ctx, entity.InstructionStatusExecuting).Return(int64(0), errors.New("database error"))

	// When
	result, err := service.GetInstructionStats(ctx)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)

	mockInstructionRepo.AssertExpectations(t)
}

func TestInstructionProcessingService_GetInstructionStats_CompletedCountError(t *testing.T) {
	service, mockInstructionRepo := setupInstructionProcessingService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockInstructionRepo.On("CountByStatus", ctx, entity.InstructionStatusPending).Return(int64(5), nil)
	mockInstructionRepo.On("CountByStatus", ctx, entity.InstructionStatusExecuting).Return(int64(2), nil)
	mockInstructionRepo.On("CountByStatus", ctx, entity.InstructionStatusCompleted).Return(int64(0), errors.New("database error"))

	// When
	result, err := service.GetInstructionStats(ctx)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)

	mockInstructionRepo.AssertExpectations(t)
}

func TestInstructionProcessingService_GetInstructionStats_FailedCountError(t *testing.T) {
	service, mockInstructionRepo := setupInstructionProcessingService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockInstructionRepo.On("CountByStatus", ctx, entity.InstructionStatusPending).Return(int64(5), nil)
	mockInstructionRepo.On("CountByStatus", ctx, entity.InstructionStatusExecuting).Return(int64(2), nil)
	mockInstructionRepo.On("CountByStatus", ctx, entity.InstructionStatusCompleted).Return(int64(10), nil)
	mockInstructionRepo.On("CountByStatus", ctx, entity.InstructionStatusFailed).Return(int64(0), errors.New("database error"))

	// When
	result, err := service.GetInstructionStats(ctx)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)

	mockInstructionRepo.AssertExpectations(t)
}

func TestInstructionProcessingService_CleanupOldInstructions_Error(t *testing.T) {
	service, mockInstructionRepo := setupInstructionProcessingService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockInstructionRepo.On("CleanupOldInstructions", ctx, 30).Return(errors.New("cleanup error"))

	// When
	err := service.CleanupOldInstructions(ctx, 30)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertContains(t, err.Error(), "清理旧指令失败")

	mockInstructionRepo.AssertExpectations(t)
}

func TestInstructionProcessingService_CleanupOldInstructions_Success(t *testing.T) {
	service, mockInstructionRepo := setupInstructionProcessingService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockInstructionRepo.On("CleanupOldInstructions", ctx, 30).Return(nil)

	// When
	err := service.CleanupOldInstructions(ctx, 30)

	// Then
	helpers.AssertNoError(t, err)

	mockInstructionRepo.AssertExpectations(t)
}

func TestInstructionProcessingService_RetryInstruction_Success(t *testing.T) {
	service, mockInstructionRepo := setupInstructionProcessingService(t)
	ctx := helpers.TestContext(t)

	// Given
	existingInstruction := &entity.HostInstruction{
		ID:            1,
		InstructionID: "INST001",
		Status:        entity.InstructionStatusFailed,
		RetryCount:    0,
		MaxRetries:    3,
	}

	mockInstructionRepo.On("FindByInstructionID", ctx, "INST001").Return(existingInstruction, nil)
	mockInstructionRepo.On("Update", ctx, mock.AnythingOfType("*entity.HostInstruction")).Return(nil)

	// When
	err := service.RetryInstruction(ctx, "INST001", "admin")

	// Then
	helpers.AssertNoError(t, err)

	mockInstructionRepo.AssertExpectations(t)
}

func TestInstructionProcessingService_ListInstructions_ByTrayCode(t *testing.T) {
	service, mockInstructionRepo := setupInstructionProcessingService(t)
	ctx := helpers.TestContext(t)

	// Given
	instructions := []*entity.HostInstruction{
		{ID: 1, InstructionID: "INST001", TrayCode: "TRAY001"},
		{ID: 2, InstructionID: "INST002", TrayCode: "TRAY001"},
	}

	mockInstructionRepo.On("FindByTrayCode", ctx, "TRAY001").Return(instructions, nil)

	query := &ListInstructionsQuery{
		TrayCode: "TRAY001",
		Page:     1,
		PageSize: 10,
	}

	// When
	result, err := service.ListInstructions(ctx, query)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, 2, len(result.Instructions))

	mockInstructionRepo.AssertExpectations(t)
}

func TestInstructionProcessingService_RetryInstruction_UpdateError(t *testing.T) {
	service, mockInstructionRepo := setupInstructionProcessingService(t)
	ctx := helpers.TestContext(t)

	// Given
	existingInstruction := &entity.HostInstruction{
		ID:            1,
		InstructionID: "INST001",
		Status:        entity.InstructionStatusFailed,
		RetryCount:    0,
		MaxRetries:    3,
	}

	mockInstructionRepo.On("FindByInstructionID", ctx, "INST001").Return(existingInstruction, nil)
	mockInstructionRepo.On("Update", ctx, mock.AnythingOfType("*entity.HostInstruction")).Return(errors.New("update failed"))

	// When
	err := service.RetryInstruction(ctx, "INST001", "admin")

	// Then
	helpers.AssertError(t, err)
	helpers.AssertContains(t, err.Error(), "更新指令失败")

	mockInstructionRepo.AssertExpectations(t)
}

func TestInstructionProcessingService_FailInstruction_UpdateError(t *testing.T) {
	service, mockInstructionRepo := setupInstructionProcessingService(t)
	ctx := helpers.TestContext(t)

	// Given
	existingInstruction := &entity.HostInstruction{
		ID:            1,
		InstructionID: "INST001",
		Status:        entity.InstructionStatusExecuting,
	}

	mockInstructionRepo.On("FindByInstructionID", ctx, "INST001").Return(existingInstruction, nil)
	mockInstructionRepo.On("Update", ctx, mock.AnythingOfType("*entity.HostInstruction")).Return(errors.New("update failed"))

	cmd := &FailInstructionCommand{
		InstructionID: "INST001",
		ErrorCode:     "ERR001",
		ErrorMessage:  "Test error",
	}

	// When
	err := service.FailInstruction(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertContains(t, err.Error(), "更新指令状态失败")

	mockInstructionRepo.AssertExpectations(t)
}

func TestInstructionProcessingService_CompleteInstruction_UpdateError(t *testing.T) {
	service, mockInstructionRepo := setupInstructionProcessingService(t)
	ctx := helpers.TestContext(t)

	// Given
	existingInstruction := &entity.HostInstruction{
		ID:            1,
		InstructionID: "INST001",
		Status:        entity.InstructionStatusExecuting,
	}

	mockInstructionRepo.On("FindByInstructionID", ctx, "INST001").Return(existingInstruction, nil)
	mockInstructionRepo.On("Update", ctx, mock.AnythingOfType("*entity.HostInstruction")).Return(errors.New("update failed"))

	cmd := &CompleteInstructionCommand{
		InstructionID:  "INST001",
		ActualQuantity: 100.0,
		Operator:       "admin",
	}

	// When
	err := service.CompleteInstruction(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertContains(t, err.Error(), "更新指令状态失败")

	mockInstructionRepo.AssertExpectations(t)
}

func TestInstructionProcessingService_ExecuteInstruction_UpdateError(t *testing.T) {
	service, mockInstructionRepo := setupInstructionProcessingService(t)
	ctx := helpers.TestContext(t)

	// Given
	existingInstruction := &entity.HostInstruction{
		ID:            1,
		InstructionID: "INST001",
		Status:        entity.InstructionStatusPending,
	}

	mockInstructionRepo.On("FindByInstructionID", ctx, "INST001").Return(existingInstruction, nil)
	mockInstructionRepo.On("Update", ctx, mock.AnythingOfType("*entity.HostInstruction")).Return(errors.New("update failed"))

	cmd := &ExecuteInstructionCommand{
		InstructionID: "INST001",
		Operator:      "admin",
	}

	// When
	err := service.ExecuteInstruction(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertContains(t, err.Error(), "更新指令状态失败")

	mockInstructionRepo.AssertExpectations(t)
}

func TestInstructionProcessingService_GetInstruction_RepositoryError(t *testing.T) {
	service, mockInstructionRepo := setupInstructionProcessingService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockInstructionRepo.On("FindByInstructionID", ctx, "INST001").Return(nil, errors.New("database error"))

	// When
	result, err := service.GetInstruction(ctx, "INST001")

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)

	mockInstructionRepo.AssertExpectations(t)
}

func TestInstructionProcessingService_ListInstructions_RepositoryError(t *testing.T) {
	service, mockInstructionRepo := setupInstructionProcessingService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockInstructionRepo.On("List", ctx, 0, 10).Return(nil, int64(0), errors.New("database error"))

	query := &ListInstructionsQuery{
		Page:     1,
		PageSize: 10,
	}

	// When
	result, err := service.ListInstructions(ctx, query)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)

	mockInstructionRepo.AssertExpectations(t)
}

func TestInstructionProcessingService_CancelInstruction_NotExecuting(t *testing.T) {
	service, mockInstructionRepo := setupInstructionProcessingService(t)
	ctx := helpers.TestContext(t)

	// Given
	completedInstruction := &entity.HostInstruction{
		ID:            1,
		InstructionID: "INST001",
		Status:        entity.InstructionStatusCompleted,
	}

	mockInstructionRepo.On("FindByInstructionID", ctx, "INST001").Return(completedInstruction, nil)

	// When
	err := service.CancelInstruction(ctx, "INST001", "admin")

	// Then
	helpers.AssertError(t, err)
	helpers.AssertContains(t, err.Error(), "状态")

	mockInstructionRepo.AssertNotCalled(t, "Update")
}

func TestInstructionProcessingService_GetPendingInstructions_RepositoryError(t *testing.T) {
	service, mockInstructionRepo := setupInstructionProcessingService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockInstructionRepo.On("FindPending", ctx, 10).Return(nil, errors.New("database error"))

	// When
	result, err := service.GetPendingInstructions(ctx, 10)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)

	mockInstructionRepo.AssertExpectations(t)
}

func TestInstructionProcessingService_ListInstructions_WithStatusFilter(t *testing.T) {
	service, mockInstructionRepo := setupInstructionProcessingService(t)
	ctx := helpers.TestContext(t)

	// Given
	pendingStatus := entity.InstructionStatusPending
	instructions := []*entity.HostInstruction{
		{ID: 1, InstructionID: "INST001", Status: entity.InstructionStatusPending},
		{ID: 2, InstructionID: "INST002", Status: entity.InstructionStatusPending},
	}

	mockInstructionRepo.On("FindByStatus", ctx, entity.InstructionStatusPending).Return(instructions, nil)

	query := &ListInstructionsQuery{
		Status:   &pendingStatus,
		Page:     1,
		PageSize: 10,
	}

	// When
	result, err := service.ListInstructions(ctx, query)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, 2, len(result.Instructions))

	mockInstructionRepo.AssertExpectations(t)
}




func TestInstructionProcessingService_GetInstruction_NotFound(t *testing.T) {
	service, mockInstructionRepo := setupInstructionProcessingService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockInstructionRepo.On("FindByInstructionID", ctx, "NONEXISTENT").Return(nil, nil)

	// When
	result, err := service.GetInstruction(ctx, "NONEXISTENT")

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)
	helpers.AssertContains(t, err.Error(), "不存在")

	mockInstructionRepo.AssertExpectations(t)
}

func TestInstructionProcessingService_ListInstructions_ByExportID(t *testing.T) {
	service, mockInstructionRepo := setupInstructionProcessingService(t)
	ctx := helpers.TestContext(t)

	// Given
	exportID := 1
	instructions := []*entity.HostInstruction{
		{ID: 1, InstructionID: "INST001", ExportID: 1, Status: entity.InstructionStatusPending},
		{ID: 2, InstructionID: "INST002", ExportID: 1, Status: entity.InstructionStatusExecuting},
	}

	mockInstructionRepo.On("FindByExportID", ctx, exportID).Return(instructions, nil)

	query := &ListInstructionsQuery{
		ExportID: &exportID,
		Page:     1,
		PageSize: 10,
	}

	// When
	result, err := service.ListInstructions(ctx, query)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, 2, len(result.Instructions))
	assert.Equal(t, int64(2), result.Total)

	mockInstructionRepo.AssertExpectations(t)
}

func TestInstructionProcessingService_ListInstructions_ByType(t *testing.T) {
	service, mockInstructionRepo := setupInstructionProcessingService(t)
	ctx := helpers.TestContext(t)

	// Given
	instructionType := entity.InstructionTypeInbound
	instructions := []*entity.HostInstruction{
		{ID: 1, InstructionID: "INST001", InstructionType: entity.InstructionTypeInbound},
		{ID: 2, InstructionID: "INST002", InstructionType: entity.InstructionTypeInbound},
	}

	mockInstructionRepo.On("ListByType", ctx, instructionType, 0, 10).Return(instructions, int64(2), nil)

	query := &ListInstructionsQuery{
		Type:     &instructionType,
		Page:     1,
		PageSize: 10,
	}

	// When
	result, err := service.ListInstructions(ctx, query)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, 2, len(result.Instructions))
	assert.Equal(t, int64(2), result.Total)

	mockInstructionRepo.AssertExpectations(t)
}

func TestInstructionProcessingService_ListInstructions_ByExportID_WithPagination(t *testing.T) {
	service, mockInstructionRepo := setupInstructionProcessingService(t)
	ctx := helpers.TestContext(t)

	// Given
	exportID := 1
	instructions := []*entity.HostInstruction{
		{ID: 1, InstructionID: "INST001"},
		{ID: 2, InstructionID: "INST002"},
		{ID: 3, InstructionID: "INST003"},
		{ID: 4, InstructionID: "INST004"},
		{ID: 5, InstructionID: "INST005"},
	}

	mockInstructionRepo.On("FindByExportID", ctx, exportID).Return(instructions, nil)

	query := &ListInstructionsQuery{
		ExportID: &exportID,
		Page:     2,
		PageSize: 2,
	}

	// When
	result, err := service.ListInstructions(ctx, query)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, 2, len(result.Instructions))
	assert.Equal(t, int64(5), result.Total)
	assert.Equal(t, "INST003", result.Instructions[0].InstructionID)

	mockInstructionRepo.AssertExpectations(t)
}

func TestInstructionProcessingService_CancelInstruction_FindByInstructionIDError(t *testing.T) {
	service, mockInstructionRepo := setupInstructionProcessingService(t)
	ctx := helpers.TestContext(t)

	// Given - FindByInstructionID返回错误
	mockInstructionRepo.On("FindByInstructionID", ctx, "INST999").Return(nil, errors.New("database error"))

	// When
	err := service.CancelInstruction(ctx, "INST999", "admin")

	// Then
	helpers.AssertError(t, err)
	helpers.AssertContains(t, err.Error(), "查询指令失败")

	mockInstructionRepo.AssertExpectations(t)
}

func TestInstructionProcessingService_CancelInstruction_InstructionNotFound(t *testing.T) {
	service, mockInstructionRepo := setupInstructionProcessingService(t)
	ctx := helpers.TestContext(t)

	// Given - 指令不存在
	mockInstructionRepo.On("FindByInstructionID", ctx, "INST999").Return(nil, nil)

	// When
	err := service.CancelInstruction(ctx, "INST999", "admin")

	// Then
	helpers.AssertError(t, err)
	helpers.AssertContains(t, err.Error(), "指令不存在")

	mockInstructionRepo.AssertExpectations(t)
}

func TestInstructionProcessingService_CancelInstruction_UpdateError(t *testing.T) {
	service, mockInstructionRepo := setupInstructionProcessingService(t)
	ctx := helpers.TestContext(t)

	// Given - Update返回错误
	existingInstruction := &entity.HostInstruction{
		ID:            1,
		InstructionID: "INST001",
		Status:        entity.InstructionStatusPending,
	}

	mockInstructionRepo.On("FindByInstructionID", ctx, "INST001").Return(existingInstruction, nil)
	mockInstructionRepo.On("Update", ctx, mock.AnythingOfType("*entity.HostInstruction")).Return(errors.New("update failed"))

	// When
	err := service.CancelInstruction(ctx, "INST001", "admin")

	// Then
	helpers.AssertError(t, err)
	helpers.AssertContains(t, err.Error(), "更新指令状态失败")

	mockInstructionRepo.AssertExpectations(t)
}

func TestInstructionProcessingService_RetryInstruction_FindByInstructionIDError(t *testing.T) {
	service, mockInstructionRepo := setupInstructionProcessingService(t)
	ctx := helpers.TestContext(t)

	// Given - FindByInstructionID返回错误
	mockInstructionRepo.On("FindByInstructionID", ctx, "INST999").Return(nil, errors.New("database error"))

	// When
	err := service.RetryInstruction(ctx, "INST999", "admin")

	// Then
	helpers.AssertError(t, err)
	helpers.AssertContains(t, err.Error(), "查询指令失败")

	mockInstructionRepo.AssertExpectations(t)
}

func TestInstructionProcessingService_RetryInstruction_InstructionNotFound(t *testing.T) {
	service, mockInstructionRepo := setupInstructionProcessingService(t)
	ctx := helpers.TestContext(t)

	// Given - 指令不存在
	mockInstructionRepo.On("FindByInstructionID", ctx, "INST999").Return(nil, nil)

	// When
	err := service.RetryInstruction(ctx, "INST999", "admin")

	// Then
	helpers.AssertError(t, err)
	helpers.AssertContains(t, err.Error(), "指令不存在")

	mockInstructionRepo.AssertExpectations(t)
}

func TestInstructionProcessingService_RetryInstruction_CannotRetry(t *testing.T) {
	service, mockInstructionRepo := setupInstructionProcessingService(t)
	ctx := helpers.TestContext(t)

	// Given - 指令已达到最大重试次数
	existingInstruction := &entity.HostInstruction{
		ID:            1,
		InstructionID: "INST001",
		Status:        entity.InstructionStatusFailed,
		RetryCount:    3,
		MaxRetries:    3,
	}

	mockInstructionRepo.On("FindByInstructionID", ctx, "INST001").Return(existingInstruction, nil)

	// When
	err := service.RetryInstruction(ctx, "INST001", "admin")

	// Then
	helpers.AssertError(t, err)
	helpers.AssertContains(t, err.Error(), "指令不可重试")

	mockInstructionRepo.AssertExpectations(t)
}

// ==================== CompleteInstruction Edge Cases ====================

func TestInstructionProcessingService_CompleteInstruction_FindByInstructionIDError(t *testing.T) {
	service, mockInstructionRepo := setupInstructionProcessingService(t)
	ctx := helpers.TestContext(t)

	// Given - FindByInstructionID返回错误
	mockInstructionRepo.On("FindByInstructionID", ctx, "INST999").Return(nil, errors.New("database connection error"))

	cmd := &CompleteInstructionCommand{
		InstructionID:  "INST999",
		ActualQuantity: 100,
		Operator:       "admin",
	}

	// When
	err := service.CompleteInstruction(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertContains(t, err.Error(), "查询指令失败")

	mockInstructionRepo.AssertExpectations(t)
}

func TestInstructionProcessingService_CompleteInstruction_InstructionNotFound(t *testing.T) {
	service, mockInstructionRepo := setupInstructionProcessingService(t)
	ctx := helpers.TestContext(t)

	// Given - 指令不存在（FindByInstructionID返回nil）
	mockInstructionRepo.On("FindByInstructionID", ctx, "INST999").Return(nil, nil)

	cmd := &CompleteInstructionCommand{
		InstructionID:  "INST999",
		ActualQuantity: 100,
		Operator:       "admin",
	}

	// When
	err := service.CompleteInstruction(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertContains(t, err.Error(), "指令不存在")

	mockInstructionRepo.AssertExpectations(t)
}

// ==================== FailInstruction Edge Cases ====================

func TestInstructionProcessingService_FailInstruction_FindByInstructionIDError(t *testing.T) {
	service, mockInstructionRepo := setupInstructionProcessingService(t)
	ctx := helpers.TestContext(t)

	// Given - FindByInstructionID返回错误
	mockInstructionRepo.On("FindByInstructionID", ctx, "INST999").Return(nil, errors.New("database query timeout"))

	cmd := &FailInstructionCommand{
		InstructionID: "INST999",
		ErrorCode:     "DEVICE_ERROR",
		ErrorMessage:  "设备故障",
	}

	// When
	err := service.FailInstruction(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertContains(t, err.Error(), "查询指令失败")

	mockInstructionRepo.AssertExpectations(t)
}

func TestInstructionProcessingService_FailInstruction_InstructionNotFound(t *testing.T) {
	service, mockInstructionRepo := setupInstructionProcessingService(t)
	ctx := helpers.TestContext(t)

	// Given - 指令不存在（FindByInstructionID返回nil）
	mockInstructionRepo.On("FindByInstructionID", ctx, "INST999").Return(nil, nil)

	cmd := &FailInstructionCommand{
		InstructionID: "INST999",
		ErrorCode:     "DEVICE_ERROR",
		ErrorMessage:  "设备故障",
	}

	// When
	err := service.FailInstruction(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertContains(t, err.Error(), "指令不存在")

	mockInstructionRepo.AssertExpectations(t)
}
