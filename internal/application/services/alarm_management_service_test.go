package services

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"go-backend/internal/domain/core/entity"
	"go-backend/internal/testing/helpers"
	"go-backend/internal/testing/mocks"
)

func setupAlarmManagementService(t *testing.T) (*AlarmManagementService, *mocks.MockSystemAlarmRepository, *mocks.MockOperationLogRepository) {
	t.Helper()

	mockLogger := new(mocks.MockLogger)
	mockEventBus := new(mocks.MockEventPublisher)
	mockAlarmRepo := new(mocks.MockSystemAlarmRepository)
	mockOpLogRepo := new(mocks.MockOperationLogRepository)

	// Setup logger to accept any calls
	mockLogger.On("Info", mock.Anything, mock.Anything, mock.Anything).Return()
	mockLogger.On("Warn", mock.Anything, mock.Anything, mock.Anything).Return()
	mockLogger.On("Error", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return()
	mockLogger.On("Debug", mock.Anything, mock.Anything, mock.Anything).Return()

	service := NewAlarmManagementService(
		mockLogger,
		mockEventBus,
		mockAlarmRepo,
		mockOpLogRepo,
	)

	return service, mockAlarmRepo, mockOpLogRepo
}

func TestAlarmManagementService_CreateAlarm_Success(t *testing.T) {
	service, mockAlarmRepo, _ := setupAlarmManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockAlarmRepo.On("Save", ctx, mock.AnythingOfType("*entity.SystemAlarm")).Return(nil)

	cmd := &CreateAlarmCommand{
		AlarmCode:    "ALM001",
		AlarmLevel:   entity.AlarmLevelWarning,
		AlarmMessage: "Test alarm",
		AlarmSource:  "PLC",
		TrayCode:     "TRAY001",
		TagName:      "TAG001",
		TagValue:     "100",
		CreatedBy:    "system",
	}

	// When
	result, err := service.CreateAlarm(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, "ALM001", result.AlarmCode)
	assert.Equal(t, entity.AlarmLevelWarning, result.AlarmLevel)
	assert.Equal(t, "Test alarm", result.AlarmMessage)
	assert.Equal(t, entity.AlarmStatusActive, result.Status)

	mockAlarmRepo.AssertExpectations(t)
}

func TestAlarmManagementService_CreateAlarm_SaveError(t *testing.T) {
	service, mockAlarmRepo, _ := setupAlarmManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockAlarmRepo.On("Save", ctx, mock.AnythingOfType("*entity.SystemAlarm")).Return(errors.New("database error"))

	cmd := &CreateAlarmCommand{
		AlarmCode:    "ALM001",
		AlarmLevel:   entity.AlarmLevelCritical,
		AlarmMessage: "Critical alarm",
	}

	// When
	result, err := service.CreateAlarm(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)
	helpers.AssertContains(t, err.Error(), "保存告警失败")

	mockAlarmRepo.AssertExpectations(t)
}

func TestAlarmManagementService_AcknowledgeAlarm_Success(t *testing.T) {
	service, mockAlarmRepo, _ := setupAlarmManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	existingAlarm := &entity.SystemAlarm{
		ID:           1,
		AlarmCode:    "ALM001",
		AlarmLevel:   entity.AlarmLevelWarning,
		AlarmMessage: "Test alarm",
		Status:       entity.AlarmStatusActive,
	}

	mockAlarmRepo.On("FindByID", ctx, uint(1)).Return(existingAlarm, nil)
	mockAlarmRepo.On("Update", ctx, mock.AnythingOfType("*entity.SystemAlarm")).Return(nil)

	cmd := &AcknowledgeAlarmCommand{
		AlarmID:        1,
		AcknowledgedBy: "admin",
		AckNotes:       "Acknowledged",
	}

	// When
	result, err := service.AcknowledgeAlarm(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, entity.AlarmStatusAcknowledged, result.Status)
	assert.Equal(t, "admin", result.AcknowledgedBy)

	mockAlarmRepo.AssertExpectations(t)
}

func TestAlarmManagementService_AcknowledgeAlarm_NotFound(t *testing.T) {
	service, mockAlarmRepo, _ := setupAlarmManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockAlarmRepo.On("FindByID", ctx, uint(999)).Return(nil, errors.New("not found"))

	cmd := &AcknowledgeAlarmCommand{
		AlarmID:        999,
		AcknowledgedBy: "admin",
	}

	// When
	result, err := service.AcknowledgeAlarm(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)

	mockAlarmRepo.AssertExpectations(t)
}

func TestAlarmManagementService_ClearAlarm_Success(t *testing.T) {
	service, mockAlarmRepo, _ := setupAlarmManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	existingAlarm := &entity.SystemAlarm{
		ID:           1,
		AlarmCode:    "ALM001",
		AlarmLevel:   entity.AlarmLevelWarning,
		AlarmMessage: "Test alarm",
		Status:       entity.AlarmStatusAcknowledged,
	}

	mockAlarmRepo.On("FindByID", ctx, uint(1)).Return(existingAlarm, nil)
	mockAlarmRepo.On("Update", ctx, mock.AnythingOfType("*entity.SystemAlarm")).Return(nil)

	cmd := &ClearAlarmCommand{
		AlarmID:    1,
		ClearedBy:  "admin",
		ClearNotes: "Resolved",
	}

	// When
	result, err := service.ClearAlarm(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, entity.AlarmStatusCleared, result.Status)

	mockAlarmRepo.AssertExpectations(t)
}

func TestAlarmManagementService_GetAlarm_Success(t *testing.T) {
	service, mockAlarmRepo, _ := setupAlarmManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	expectedAlarm := &entity.SystemAlarm{
		ID:           1,
		AlarmCode:    "ALM001",
		AlarmLevel:   entity.AlarmLevelWarning,
		AlarmMessage: "Test alarm",
		Status:       entity.AlarmStatusActive,
	}

	mockAlarmRepo.On("FindByID", ctx, uint(1)).Return(expectedAlarm, nil)

	cmd := &GetAlarmCommand{
		AlarmID: 1,
	}

	// When
	result, err := service.GetAlarm(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, uint(1), result.ID)
	assert.Equal(t, "ALM001", result.AlarmCode)

	mockAlarmRepo.AssertExpectations(t)
}

func TestAlarmManagementService_ListAlarms_Success(t *testing.T) {
	service, mockAlarmRepo, _ := setupAlarmManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	alarms := []*entity.SystemAlarm{
		{ID: 1, AlarmCode: "ALM001", Status: entity.AlarmStatusActive},
		{ID: 2, AlarmCode: "ALM002", Status: entity.AlarmStatusAcknowledged},
	}

	mockAlarmRepo.On("List", ctx).Return(alarms, nil)

	query := &ListAlarmsQuery{
		Page:     1,
		PageSize: 10,
	}

	// When
	result, err := service.ListAlarms(ctx, query)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.True(t, len(result.Alarms) > 0)

	mockAlarmRepo.AssertExpectations(t)
}

func TestAlarmManagementService_GetActiveAlarms_Success(t *testing.T) {
	service, mockAlarmRepo, _ := setupAlarmManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	activeAlarms := []*entity.SystemAlarm{
		{ID: 1, AlarmCode: "ALM001", Status: entity.AlarmStatusActive},
	}

	mockAlarmRepo.On("FindByStatus", ctx, entity.AlarmStatusActive).Return(activeAlarms, nil)

	// When
	result, err := service.GetActiveAlarms(ctx)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.True(t, len(result) > 0)

	mockAlarmRepo.AssertExpectations(t)
}

func TestAlarmManagementService_GetUnacknowledgedAlarms_Success(t *testing.T) {
	service, mockAlarmRepo, _ := setupAlarmManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	unackAlarms := []*entity.SystemAlarm{
		{ID: 1, AlarmCode: "ALM001", Status: entity.AlarmStatusActive},
	}

	mockAlarmRepo.On("FindUnacknowledged", ctx).Return(unackAlarms, nil)

	// When
	result, err := service.GetUnacknowledgedAlarms(ctx)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.True(t, len(result) > 0)

	mockAlarmRepo.AssertExpectations(t)
}

func TestAlarmManagementService_GetAlarmsByLevel_Success(t *testing.T) {
	service, mockAlarmRepo, _ := setupAlarmManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	criticalAlarms := []*entity.SystemAlarm{
		{ID: 1, AlarmCode: "ALM001", AlarmLevel: entity.AlarmLevelCritical},
	}

	mockAlarmRepo.On("FindByLevel", ctx, entity.AlarmLevelCritical).Return(criticalAlarms, nil)

	// When
	result, err := service.GetAlarmsByLevel(ctx, entity.AlarmLevelCritical)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.True(t, len(result) > 0)

	mockAlarmRepo.AssertExpectations(t)
}

func TestAlarmManagementService_GetAlarmStatistics_Success(t *testing.T) {
	service, mockAlarmRepo, _ := setupAlarmManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	allAlarms := []*entity.SystemAlarm{
		{ID: 1, AlarmCode: "ALM001", Status: entity.AlarmStatusActive, AlarmLevel: entity.AlarmLevelCritical},
		{ID: 2, AlarmCode: "ALM002", Status: entity.AlarmStatusAcknowledged, AlarmLevel: entity.AlarmLevelWarning},
		{ID: 3, AlarmCode: "ALM003", Status: entity.AlarmStatusCleared, AlarmLevel: entity.AlarmLevelInfo},
	}

	mockAlarmRepo.On("List", ctx).Return(allAlarms, nil)

	// When
	result, err := service.GetAlarmStatistics(ctx)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.NotEmpty(t, result)
	assert.Contains(t, result, "total")
	assert.Contains(t, result, "active")

	mockAlarmRepo.AssertExpectations(t)
}

func TestAlarmManagementService_BatchAcknowledge_Success(t *testing.T) {
	service, mockAlarmRepo, _ := setupAlarmManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	alarm1 := &entity.SystemAlarm{ID: 1, AlarmCode: "ALM001", Status: entity.AlarmStatusActive}
	alarm2 := &entity.SystemAlarm{ID: 2, AlarmCode: "ALM002", Status: entity.AlarmStatusActive}

	mockAlarmRepo.On("FindByID", ctx, uint(1)).Return(alarm1, nil)
	mockAlarmRepo.On("FindByID", ctx, uint(2)).Return(alarm2, nil)
	mockAlarmRepo.On("Update", ctx, mock.AnythingOfType("*entity.SystemAlarm")).Return(nil).Times(2)

	cmd := &BatchAcknowledgeCommand{
		AlarmIDs:       []uint{1, 2},
		AcknowledgedBy: "admin",
		AckNotes:       "Batch acknowledged",
	}

	// When
	err := service.BatchAcknowledge(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)

	mockAlarmRepo.AssertExpectations(t)
}

func TestAlarmManagementService_BatchClear_Success(t *testing.T) {
	service, mockAlarmRepo, _ := setupAlarmManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	alarm1 := &entity.SystemAlarm{ID: 1, AlarmCode: "ALM001", Status: entity.AlarmStatusAcknowledged}
	alarm2 := &entity.SystemAlarm{ID: 2, AlarmCode: "ALM002", Status: entity.AlarmStatusAcknowledged}

	mockAlarmRepo.On("FindByID", ctx, uint(1)).Return(alarm1, nil)
	mockAlarmRepo.On("FindByID", ctx, uint(2)).Return(alarm2, nil)
	mockAlarmRepo.On("Update", ctx, mock.AnythingOfType("*entity.SystemAlarm")).Return(nil).Times(2)

	cmd := &BatchClearCommand{
		AlarmIDs:   []uint{1, 2},
		ClearedBy:  "admin",
		ClearNotes: "Batch cleared",
	}

	// When
	err := service.BatchClear(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)

	mockAlarmRepo.AssertExpectations(t)
}

func TestAlarmManagementService_CleanupOldAlarms_Success(t *testing.T) {
	service, mockAlarmRepo, _ := setupAlarmManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	clearedAlarms := []*entity.SystemAlarm{
		{ID: 1, AlarmCode: "ALM001", Status: entity.AlarmStatusCleared},
		{ID: 2, AlarmCode: "ALM002", Status: entity.AlarmStatusCleared},
	}

	mockAlarmRepo.On("FindByStatus", ctx, entity.AlarmStatusCleared).Return(clearedAlarms, nil)
	mockAlarmRepo.On("Delete", ctx, uint(1)).Return(nil)
	mockAlarmRepo.On("Delete", ctx, uint(2)).Return(nil)

	cmd := &CleanupOldAlarmsCommand{
		DaysToKeep: 30,
	}

	// When
	count, err := service.CleanupOldAlarms(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)
	assert.Equal(t, 2, count)

	mockAlarmRepo.AssertExpectations(t)
}

func TestAlarmManagementService_CleanupOldAlarms_FindByStatusError(t *testing.T) {
	service, mockAlarmRepo, _ := setupAlarmManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockAlarmRepo.On("FindByStatus", ctx, entity.AlarmStatusCleared).Return(nil, errors.New("database error"))

	cmd := &CleanupOldAlarmsCommand{
		DaysToKeep: 30,
	}

	// When
	count, err := service.CleanupOldAlarms(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	assert.Equal(t, 0, count)
	helpers.AssertContains(t, err.Error(), "查询已清除告警失败")

	mockAlarmRepo.AssertExpectations(t)
}

func TestAlarmManagementService_CleanupOldAlarms_DeleteError(t *testing.T) {
	service, mockAlarmRepo, _ := setupAlarmManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	now := time.Now()
	oldTime := now.AddDate(0, 0, -60) // 60 days old

	clearedAlarms := []*entity.SystemAlarm{
		{ID: 1, AlarmCode: "ALM001", Status: entity.AlarmStatusCleared, CreatedAt: oldTime},
	}

	mockAlarmRepo.On("FindByStatus", ctx, entity.AlarmStatusCleared).Return(clearedAlarms, nil)
	mockAlarmRepo.On("Delete", ctx, uint(1)).Return(errors.New("delete failed"))

	cmd := &CleanupOldAlarmsCommand{
		DaysToKeep: 30,
	}

	// When
	count, err := service.CleanupOldAlarms(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err) // Should continue despite individual delete errors
	assert.Equal(t, 0, count) // No alarms deleted successfully

	mockAlarmRepo.AssertExpectations(t)
}

func TestAlarmManagementService_AutoClearAlarmsByCode_Success(t *testing.T) {
	service, mockAlarmRepo, _ := setupAlarmManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	alarms := []*entity.SystemAlarm{
		{ID: 1, AlarmCode: "ALM001", Status: entity.AlarmStatusAcknowledged},
		{ID: 2, AlarmCode: "ALM001", Status: entity.AlarmStatusAcknowledged},
	}

	mockAlarmRepo.On("FindByCode", ctx, "ALM001").Return(alarms, nil)
	mockAlarmRepo.On("Update", ctx, mock.AnythingOfType("*entity.SystemAlarm")).Return(nil).Times(2)

	// When
	err := service.AutoClearAlarmsByCode(ctx, "ALM001")

	// Then
	helpers.AssertNoError(t, err)

	mockAlarmRepo.AssertExpectations(t)
}

func TestAlarmManagementService_AutoClearAlarmsByCode_FindByCodeError(t *testing.T) {
	service, mockAlarmRepo, _ := setupAlarmManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockAlarmRepo.On("FindByCode", ctx, "ALM001").Return(nil, errors.New("database error"))

	// When
	err := service.AutoClearAlarmsByCode(ctx, "ALM001")

	// Then
	helpers.AssertError(t, err)
	helpers.AssertContains(t, err.Error(), "查询告警失败")

	mockAlarmRepo.AssertExpectations(t)
}

func TestAlarmManagementService_GetAlarm_RepositoryError(t *testing.T) {
	service, mockAlarmRepo, _ := setupAlarmManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockAlarmRepo.On("FindByID", ctx, uint(1)).Return(nil, errors.New("database error"))

	cmd := &GetAlarmCommand{
		AlarmID: 1,
	}

	// When
	result, err := service.GetAlarm(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)
	helpers.AssertContains(t, err.Error(), "查询告警失败")

	mockAlarmRepo.AssertExpectations(t)
}

func TestAlarmManagementService_ListAlarms_RepositoryError(t *testing.T) {
	service, mockAlarmRepo, _ := setupAlarmManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockAlarmRepo.On("List", ctx).Return(nil, errors.New("database error"))

	query := &ListAlarmsQuery{
		Page:     1,
		PageSize: 10,
	}

	// When
	result, err := service.ListAlarms(ctx, query)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)

	mockAlarmRepo.AssertExpectations(t)
}

func TestAlarmManagementService_AcknowledgeAlarm_UpdateError(t *testing.T) {
	service, mockAlarmRepo, _ := setupAlarmManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	existingAlarm := &entity.SystemAlarm{
		ID:           1,
		AlarmCode:    "ALM001",
		AlarmLevel:   entity.AlarmLevelWarning,
		AlarmMessage: "Test alarm",
		Status:       entity.AlarmStatusActive,
	}

	mockAlarmRepo.On("FindByID", ctx, uint(1)).Return(existingAlarm, nil)
	mockAlarmRepo.On("Update", ctx, mock.AnythingOfType("*entity.SystemAlarm")).Return(errors.New("update failed"))

	cmd := &AcknowledgeAlarmCommand{
		AlarmID:        1,
		AcknowledgedBy: "admin",
	}

	// When
	result, err := service.AcknowledgeAlarm(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)
	helpers.AssertContains(t, err.Error(), "更新告警失败")

	mockAlarmRepo.AssertExpectations(t)
}

func TestAlarmManagementService_ClearAlarm_UpdateError(t *testing.T) {
	service, mockAlarmRepo, _ := setupAlarmManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	existingAlarm := &entity.SystemAlarm{
		ID:           1,
		AlarmCode:    "ALM001",
		AlarmLevel:   entity.AlarmLevelWarning,
		AlarmMessage: "Test alarm",
		Status:       entity.AlarmStatusAcknowledged,
	}

	mockAlarmRepo.On("FindByID", ctx, uint(1)).Return(existingAlarm, nil)
	mockAlarmRepo.On("Update", ctx, mock.AnythingOfType("*entity.SystemAlarm")).Return(errors.New("update failed"))

	cmd := &ClearAlarmCommand{
		AlarmID:   1,
		ClearedBy: "admin",
	}

	// When
	result, err := service.ClearAlarm(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)
	helpers.AssertContains(t, err.Error(), "更新告警失败")

	mockAlarmRepo.AssertExpectations(t)
}

func TestAlarmManagementService_ListAlarms_WithStatusFilter(t *testing.T) {
	service, mockAlarmRepo, _ := setupAlarmManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	activeStatus := entity.AlarmStatusActive
	activeAlarms := []*entity.SystemAlarm{
		{ID: 1, AlarmCode: "ALM001", Status: entity.AlarmStatusActive},
	}

	mockAlarmRepo.On("FindByStatus", ctx, entity.AlarmStatusActive).Return(activeAlarms, nil)

	query := &ListAlarmsQuery{
		Status:   &activeStatus,
		Page:     1,
		PageSize: 10,
	}

	// When
	result, err := service.ListAlarms(ctx, query)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, 1, len(result.Alarms))

	mockAlarmRepo.AssertExpectations(t)
}

func TestAlarmManagementService_ListAlarms_WithLevelFilter(t *testing.T) {
	service, mockAlarmRepo, _ := setupAlarmManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	criticalLevel := entity.AlarmLevelCritical
	alarms := []*entity.SystemAlarm{
		{ID: 1, AlarmCode: "ALM001", AlarmLevel: entity.AlarmLevelCritical},
		{ID: 2, AlarmCode: "ALM002", AlarmLevel: entity.AlarmLevelWarning},
	}

	mockAlarmRepo.On("List", ctx).Return(alarms, nil)

	query := &ListAlarmsQuery{
		AlarmLevel: &criticalLevel,
		Page:       1,
		PageSize:   10,
	}

	// When
	result, err := service.ListAlarms(ctx, query)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, 1, len(result.Alarms))
	assert.Equal(t, entity.AlarmLevelCritical, result.Alarms[0].AlarmLevel)

	mockAlarmRepo.AssertExpectations(t)
}

func TestAlarmManagementService_GetActiveAlarms_RepositoryError(t *testing.T) {
	service, mockAlarmRepo, _ := setupAlarmManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockAlarmRepo.On("FindByStatus", ctx, entity.AlarmStatusActive).Return(nil, errors.New("database error"))

	// When
	result, err := service.GetActiveAlarms(ctx)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)

	mockAlarmRepo.AssertExpectations(t)
}

func TestAlarmManagementService_GetUnacknowledgedAlarms_RepositoryError(t *testing.T) {
	service, mockAlarmRepo, _ := setupAlarmManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockAlarmRepo.On("FindUnacknowledged", ctx).Return(nil, errors.New("database error"))

	// When
	result, err := service.GetUnacknowledgedAlarms(ctx)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)

	mockAlarmRepo.AssertExpectations(t)
}

func TestAlarmManagementService_GetAlarmsByLevel_RepositoryError(t *testing.T) {
	service, mockAlarmRepo, _ := setupAlarmManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockAlarmRepo.On("FindByLevel", ctx, entity.AlarmLevelCritical).Return(nil, errors.New("database error"))

	// When
	result, err := service.GetAlarmsByLevel(ctx, entity.AlarmLevelCritical)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)

	mockAlarmRepo.AssertExpectations(t)
}

func TestAlarmManagementService_ListAlarms_WithMultipleFilters(t *testing.T) {
	service, mockAlarmRepo, _ := setupAlarmManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	activeStatus := entity.AlarmStatusActive
	criticalLevel := entity.AlarmLevelCritical
	alarms := []*entity.SystemAlarm{
		{ID: 1, AlarmCode: "ALM001", Status: entity.AlarmStatusActive, AlarmLevel: entity.AlarmLevelCritical},
	}

	mockAlarmRepo.On("FindByStatus", ctx, entity.AlarmStatusActive).Return(alarms, nil)

	query := &ListAlarmsQuery{
		Status:     &activeStatus,
		AlarmLevel: &criticalLevel,
		Page:       1,
		PageSize:   10,
	}

	// When
	result, err := service.ListAlarms(ctx, query)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, 1, len(result.Alarms))

	mockAlarmRepo.AssertExpectations(t)
}



func TestAlarmManagementService_GetAlarm_NotFound(t *testing.T) {
	service, mockAlarmRepo, _ := setupAlarmManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockAlarmRepo.On("FindByID", ctx, uint(999)).Return(nil, nil)

	cmd := &GetAlarmCommand{
		AlarmID: 999,
	}

	// When
	result, err := service.GetAlarm(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)
	helpers.AssertContains(t, err.Error(), "不存在")

	mockAlarmRepo.AssertExpectations(t)
}

func TestAlarmManagementService_ListAlarms_WithTimeRange(t *testing.T) {
	service, mockAlarmRepo, _ := setupAlarmManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	startTime := time.Now().Add(-2 * time.Hour)
	endTime := time.Now()

	allAlarms := []*entity.SystemAlarm{
		{ID: 1, AlarmCode: "A001", CreatedAt: time.Now().Add(-3 * time.Hour)}, // Before range
		{ID: 2, AlarmCode: "A002", CreatedAt: time.Now().Add(-1 * time.Hour)}, // Within range
		{ID: 3, AlarmCode: "A003", CreatedAt: time.Now().Add(-30 * time.Minute)}, // Within range
		{ID: 4, AlarmCode: "A004", CreatedAt: time.Now().Add(1 * time.Hour)}, // After range
	}

	mockAlarmRepo.On("List", ctx).Return(allAlarms, nil)

	query := &ListAlarmsQuery{
		StartTime: &startTime,
		EndTime:   &endTime,
		Page:      1,
		PageSize:  10,
	}

	// When
	result, err := service.ListAlarms(ctx, query)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, 2, len(result.Alarms))
	assert.Equal(t, int64(2), result.Total)

	mockAlarmRepo.AssertExpectations(t)
}

func TestAlarmManagementService_ListAlarms_WithStartTimeOnly(t *testing.T) {
	service, mockAlarmRepo, _ := setupAlarmManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	startTime := time.Now().Add(-1 * time.Hour)

	allAlarms := []*entity.SystemAlarm{
		{ID: 1, AlarmCode: "A001", CreatedAt: time.Now().Add(-2 * time.Hour)}, // Before start
		{ID: 2, AlarmCode: "A002", CreatedAt: time.Now().Add(-30 * time.Minute)}, // After start
		{ID: 3, AlarmCode: "A003", CreatedAt: time.Now()}, // After start
	}

	mockAlarmRepo.On("List", ctx).Return(allAlarms, nil)

	query := &ListAlarmsQuery{
		StartTime: &startTime,
		Page:      1,
		PageSize:  10,
	}

	// When
	result, err := service.ListAlarms(ctx, query)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, 2, len(result.Alarms))
	assert.Equal(t, int64(2), result.Total)

	mockAlarmRepo.AssertExpectations(t)
}

func TestAlarmManagementService_ListAlarms_WithPaginationBeyondTotal(t *testing.T) {
	service, mockAlarmRepo, _ := setupAlarmManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	allAlarms := []*entity.SystemAlarm{
		{ID: 1, AlarmCode: "A001"},
		{ID: 2, AlarmCode: "A002"},
	}

	mockAlarmRepo.On("List", ctx).Return(allAlarms, nil)

	query := &ListAlarmsQuery{
		Page:     3, // Beyond total pages
		PageSize: 10,
	}

	// When
	result, err := service.ListAlarms(ctx, query)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, 0, len(result.Alarms)) // Empty result for page beyond total
	assert.Equal(t, int64(2), result.Total)

	mockAlarmRepo.AssertExpectations(t)
}

func TestAlarmManagementService_ClearAlarm_FindByIDError(t *testing.T) {
	service, mockAlarmRepo, _ := setupAlarmManagementService(t)
	ctx := helpers.TestContext(t)

	// Given - FindByID返回错误
	mockAlarmRepo.On("FindByID", ctx, uint(999)).Return(nil, errors.New("database error"))

	cmd := &ClearAlarmCommand{
		AlarmID:   999,
		ClearedBy: "admin",
	}

	// When
	result, err := service.ClearAlarm(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)
	helpers.AssertContains(t, err.Error(), "查询告警失败")

	mockAlarmRepo.AssertExpectations(t)
}

func TestAlarmManagementService_ClearAlarm_AlarmNotFound(t *testing.T) {
	service, mockAlarmRepo, _ := setupAlarmManagementService(t)
	ctx := helpers.TestContext(t)

	// Given - 告警不存在
	mockAlarmRepo.On("FindByID", ctx, uint(999)).Return(nil, nil)

	cmd := &ClearAlarmCommand{
		AlarmID:   999,
		ClearedBy: "admin",
	}

	// When
	result, err := service.ClearAlarm(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)
	helpers.AssertContains(t, err.Error(), "告警不存在")

	mockAlarmRepo.AssertExpectations(t)
}

// ==================== BatchAcknowledge Edge Cases ====================

func TestAlarmManagementService_BatchAcknowledge_PartialFailure(t *testing.T) {
	service, mockAlarmRepo, _ := setupAlarmManagementService(t)
	ctx := helpers.TestContext(t)

	// Given - 第一个告警确认成功，第二个FindByID失败，第三个告警不存在
	alarm1 := &entity.SystemAlarm{ID: 1, AlarmCode: "ALM001", Status: entity.AlarmStatusActive}

	mockAlarmRepo.On("FindByID", ctx, uint(1)).Return(alarm1, nil)
	mockAlarmRepo.On("Update", ctx, mock.MatchedBy(func(a *entity.SystemAlarm) bool {
		return a.ID == 1
	})).Return(nil)

	mockAlarmRepo.On("FindByID", ctx, uint(2)).Return(nil, errors.New("database connection error"))

	mockAlarmRepo.On("FindByID", ctx, uint(3)).Return(nil, nil)

	cmd := &BatchAcknowledgeCommand{
		AlarmIDs:       []uint{1, 2, 3},
		AcknowledgedBy: "admin",
		AckNotes:       "Batch processing with failures",
	}

	// When - 批量操作应该继续处理，即使部分失败
	err := service.BatchAcknowledge(ctx, cmd)

	// Then - 批量操作总是返回nil，但会记录警告
	helpers.AssertNoError(t, err)

	mockAlarmRepo.AssertExpectations(t)
}

func TestAlarmManagementService_BatchAcknowledge_AllFailures(t *testing.T) {
	service, mockAlarmRepo, _ := setupAlarmManagementService(t)
	ctx := helpers.TestContext(t)

	// Given - 所有告警都查询失败
	mockAlarmRepo.On("FindByID", ctx, uint(1)).Return(nil, errors.New("database error"))
	mockAlarmRepo.On("FindByID", ctx, uint(2)).Return(nil, errors.New("database error"))

	cmd := &BatchAcknowledgeCommand{
		AlarmIDs:       []uint{1, 2},
		AcknowledgedBy: "admin",
		AckNotes:       "All failed",
	}

	// When - 即使所有操作都失败，批量操作也返回nil
	err := service.BatchAcknowledge(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)

	mockAlarmRepo.AssertExpectations(t)
}

// ==================== BatchClear Edge Cases ====================

func TestAlarmManagementService_BatchClear_PartialFailure(t *testing.T) {
	service, mockAlarmRepo, _ := setupAlarmManagementService(t)
	ctx := helpers.TestContext(t)

	// Given - 第一个告警清除成功，第二个FindByID失败，第三个Update失败
	alarm1 := &entity.SystemAlarm{ID: 1, AlarmCode: "ALM001", Status: entity.AlarmStatusAcknowledged}
	alarm3 := &entity.SystemAlarm{ID: 3, AlarmCode: "ALM003", Status: entity.AlarmStatusAcknowledged}

	mockAlarmRepo.On("FindByID", ctx, uint(1)).Return(alarm1, nil)
	mockAlarmRepo.On("Update", ctx, mock.MatchedBy(func(a *entity.SystemAlarm) bool {
		return a.ID == 1
	})).Return(nil)

	mockAlarmRepo.On("FindByID", ctx, uint(2)).Return(nil, errors.New("database query timeout"))

	mockAlarmRepo.On("FindByID", ctx, uint(3)).Return(alarm3, nil)
	mockAlarmRepo.On("Update", ctx, mock.MatchedBy(func(a *entity.SystemAlarm) bool {
		return a.ID == 3
	})).Return(errors.New("update failed"))

	cmd := &BatchClearCommand{
		AlarmIDs:   []uint{1, 2, 3},
		ClearedBy:  "admin",
		ClearNotes: "Batch clearing with mixed results",
	}

	// When - 批量操作应该继续处理，即使部分失败
	err := service.BatchClear(ctx, cmd)

	// Then - 批量操作总是返回nil，但会记录警告
	helpers.AssertNoError(t, err)

	mockAlarmRepo.AssertExpectations(t)
}

func TestAlarmManagementService_BatchClear_AllFailures(t *testing.T) {
	service, mockAlarmRepo, _ := setupAlarmManagementService(t)
	ctx := helpers.TestContext(t)

	// Given - 所有告警都不存在
	mockAlarmRepo.On("FindByID", ctx, uint(1)).Return(nil, nil)
	mockAlarmRepo.On("FindByID", ctx, uint(2)).Return(nil, nil)
	mockAlarmRepo.On("FindByID", ctx, uint(3)).Return(nil, nil)

	cmd := &BatchClearCommand{
		AlarmIDs:   []uint{1, 2, 3},
		ClearedBy:  "admin",
		ClearNotes: "All alarms not found",
	}

	// When - 即使所有操作都失败，批量操作也返回nil
	err := service.BatchClear(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)

	mockAlarmRepo.AssertExpectations(t)
}
