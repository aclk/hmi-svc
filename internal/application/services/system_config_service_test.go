package services

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"go-backend/internal/domain/core/entity"
	"go-backend/internal/testing/helpers"
	"go-backend/internal/testing/mocks"
)

func setupSystemConfigService(t *testing.T) (*SystemConfigService, *mocks.MockSystemSettingRepository) {
	t.Helper()

	mockSettingRepo := new(mocks.MockSystemSettingRepository)
	mockLogRepo := new(mocks.MockOperationLogRepository)
	mockLogger := new(mocks.MockLogger)
	mockEventBus := new(mocks.MockEventPublisher)

	// Setup logger to accept any calls
	mockLogger.On("Info", mock.Anything, mock.Anything, mock.Anything).Return()
	mockLogger.On("Warn", mock.Anything, mock.Anything, mock.Anything).Return()
	mockLogger.On("Error", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return()
	mockLogger.On("Debug", mock.Anything, mock.Anything, mock.Anything).Return()

	service := NewSystemConfigService(
		mockLogger,
		mockEventBus,
		mockSettingRepo,
		mockLogRepo,
	)

	return service, mockSettingRepo
}

func TestSystemConfigService_GetSetting_Success(t *testing.T) {
	service, mockSettingRepo := setupSystemConfigService(t)
	ctx := helpers.TestContext(t)

	// Given
	testSetting := &entity.SystemSetting{
		SettingKey:   "test.key",
		SettingValue: "test value",
		Category:     "test",
		Description:  "Test setting",
	}

	mockSettingRepo.On("FindByKey", ctx, "test.key").Return(testSetting, nil)

	cmd := &GetSettingCommand{
		SettingKey: "test.key",
	}

	// When
	result, err := service.GetSetting(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, "test.key", result.SettingKey)
	assert.Equal(t, "test value", result.SettingValue)

	mockSettingRepo.AssertExpectations(t)
}

func TestSystemConfigService_GetSetting_NotFound(t *testing.T) {
	service, mockSettingRepo := setupSystemConfigService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockSettingRepo.On("FindByKey", ctx, "nonexistent").Return(nil, nil)

	cmd := &GetSettingCommand{
		SettingKey: "nonexistent",
	}

	// When
	result, err := service.GetSetting(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)
	helpers.AssertContains(t, err.Error(), "不存在", "Error should mention not found")
}

func TestSystemConfigService_GetSetting_DatabaseError(t *testing.T) {
	service, mockSettingRepo := setupSystemConfigService(t)
	ctx := helpers.TestContext(t)

	// Given - database error
	dbError := fmt.Errorf("database query failed")
	mockSettingRepo.On("FindByKey", ctx, "test.key").Return(nil, dbError)

	cmd := &GetSettingCommand{
		SettingKey: "test.key",
	}

	// When
	result, err := service.GetSetting(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)
	helpers.AssertContains(t, err.Error(), "查询配置失败", "Error should mention query failure")
}

func TestSystemConfigService_GetSettingValue_Success(t *testing.T) {
	service, mockSettingRepo := setupSystemConfigService(t)
	ctx := helpers.TestContext(t)

	// Given
	testSetting := &entity.SystemSetting{
		SettingKey:   "test.key",
		SettingValue: "test value",
	}

	mockSettingRepo.On("FindByKey", ctx, "test.key").Return(testSetting, nil)

	// When
	result, err := service.GetSettingValue(ctx, "test.key")

	// Then
	helpers.AssertNoError(t, err)
	assert.Equal(t, "test value", result)

	mockSettingRepo.AssertExpectations(t)
}

func TestSystemConfigService_GetSettingInt_Success(t *testing.T) {
	service, mockSettingRepo := setupSystemConfigService(t)
	ctx := helpers.TestContext(t)

	// Given
	testSetting := &entity.SystemSetting{
		SettingKey:   "test.number",
		SettingValue: "42",
	}

	mockSettingRepo.On("FindByKey", ctx, "test.number").Return(testSetting, nil)

	// When
	result, err := service.GetSettingInt(ctx, "test.number")

	// Then
	helpers.AssertNoError(t, err)
	assert.Equal(t, 42, result)

	mockSettingRepo.AssertExpectations(t)
}

func TestSystemConfigService_GetSettingInt_InvalidFormat(t *testing.T) {
	service, mockSettingRepo := setupSystemConfigService(t)
	ctx := helpers.TestContext(t)

	// Given
	testSetting := &entity.SystemSetting{
		SettingKey:   "test.number",
		SettingValue: "not a number",
	}

	mockSettingRepo.On("FindByKey", ctx, "test.number").Return(testSetting, nil)

	// When
	result, err := service.GetSettingInt(ctx, "test.number")

	// Then
	helpers.AssertError(t, err)
	assert.Equal(t, 0, result)
	helpers.AssertContains(t, err.Error(), "整数", "Error should mention invalid integer")
}

func TestSystemConfigService_GetSettingBool_Success(t *testing.T) {
	service, mockSettingRepo := setupSystemConfigService(t)
	ctx := helpers.TestContext(t)

	// Given
	testSetting := &entity.SystemSetting{
		SettingKey:   "test.bool",
		SettingValue: "true",
	}

	mockSettingRepo.On("FindByKey", ctx, "test.bool").Return(testSetting, nil)

	// When
	result, err := service.GetSettingBool(ctx, "test.bool")

	// Then
	helpers.AssertNoError(t, err)
	assert.True(t, result)

	mockSettingRepo.AssertExpectations(t)
}

func TestSystemConfigService_GetSettingBool_InvalidFormat(t *testing.T) {
	service, mockSettingRepo := setupSystemConfigService(t)
	ctx := helpers.TestContext(t)

	// Given
	testSetting := &entity.SystemSetting{
		SettingKey:   "test.bool",
		SettingValue: "not a bool",
	}

	mockSettingRepo.On("FindByKey", ctx, "test.bool").Return(testSetting, nil)

	// When
	result, err := service.GetSettingBool(ctx, "test.bool")

	// Then
	helpers.AssertError(t, err)
	assert.False(t, result)
	helpers.AssertContains(t, err.Error(), "布尔", "Error should mention invalid boolean")
}

func TestSystemConfigService_UpdateSetting_Success(t *testing.T) {
	service, mockSettingRepo := setupSystemConfigService(t)
	ctx := helpers.TestContext(t)

	// Given
	existingSetting := &entity.SystemSetting{
		SettingKey:   "test.key",
		SettingValue: "old value",
	}

	mockSettingRepo.On("FindByKey", ctx, "test.key").Return(existingSetting, nil)
	mockSettingRepo.On("Update", ctx, mock.AnythingOfType("*entity.SystemSetting")).Return(nil)

	cmd := &UpdateSettingCommand{
		SettingKey:   "test.key",
		SettingValue: "new value",
		UpdatedBy:    "admin",
	}

	// When
	result, err := service.UpdateSetting(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, "new value", result.SettingValue)

	mockSettingRepo.AssertExpectations(t)
}

func TestSystemConfigService_UpdateSetting_NotFound(t *testing.T) {
	service, mockSettingRepo := setupSystemConfigService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockSettingRepo.On("FindByKey", ctx, "nonexistent").Return(nil, nil)

	cmd := &UpdateSettingCommand{
		SettingKey:   "nonexistent",
		SettingValue: "new value",
		UpdatedBy:    "admin",
	}

	// When
	result, err := service.UpdateSetting(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)
	helpers.AssertContains(t, err.Error(), "不存在", "Error should mention not found")

	mockSettingRepo.AssertNotCalled(t, "Update")
}

func TestSystemConfigService_CreateSetting_FindByKeyError(t *testing.T) {
	service, mockSettingRepo := setupSystemConfigService(t)
	ctx := helpers.TestContext(t)

	// Given - FindByKey database error
	dbError := fmt.Errorf("database query failed")
	mockSettingRepo.On("FindByKey", ctx, "KEY001").Return(nil, dbError)

	cmd := &CreateSettingCommand{
		SettingKey:   "KEY001",
		SettingValue: "value1",
		Category:     "general",
		CreatedBy:    "admin",
	}

	// When
	result, err := service.CreateSetting(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)
	helpers.AssertContains(t, err.Error(), "查询配置失败", "Error should mention query failure")

	mockSettingRepo.AssertExpectations(t)
}

func TestSystemConfigService_CreateSetting_AlreadyExists(t *testing.T) {
	service, mockSettingRepo := setupSystemConfigService(t)
	ctx := helpers.TestContext(t)

	// Given - setting already exists
	existingSetting := &entity.SystemSetting{
		SettingKey:   "KEY001",
		SettingValue: "old_value",
	}
	mockSettingRepo.On("FindByKey", ctx, "KEY001").Return(existingSetting, nil)

	cmd := &CreateSettingCommand{
		SettingKey:   "KEY001",
		SettingValue: "value1",
		Category:     "general",
		CreatedBy:    "admin",
	}

	// When
	result, err := service.CreateSetting(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)
	helpers.AssertContains(t, err.Error(), "已存在", "Error should mention already exists")

	mockSettingRepo.AssertExpectations(t)
}

func TestSystemConfigService_CreateSetting_SaveError(t *testing.T) {
	service, mockSettingRepo := setupSystemConfigService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockSettingRepo.On("FindByKey", ctx, "KEY001").Return(nil, nil)
	mockSettingRepo.On("Save", ctx, mock.AnythingOfType("*entity.SystemSetting")).Return(errors.New("database error"))

	cmd := &CreateSettingCommand{
		SettingKey:   "KEY001",
		SettingValue: "value1",
		Category:     "general",
		CreatedBy:    "admin",
	}

	// When
	result, err := service.CreateSetting(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)
	helpers.AssertContains(t, err.Error(), "保存配置失败")

	mockSettingRepo.AssertExpectations(t)
}

func TestSystemConfigService_UpdateSetting_UpdateError(t *testing.T) {
	service, mockSettingRepo := setupSystemConfigService(t)
	ctx := helpers.TestContext(t)

	// Given
	existingSetting := &entity.SystemSetting{
		ID:           1,
		SettingKey:   "KEY001",
		SettingValue: "old value",
	}

	mockSettingRepo.On("FindByKey", ctx, "KEY001").Return(existingSetting, nil)
	mockSettingRepo.On("Update", ctx, mock.AnythingOfType("*entity.SystemSetting")).Return(errors.New("update failed"))

	cmd := &UpdateSettingCommand{
		SettingKey:   "KEY001",
		SettingValue: "new value",
		UpdatedBy:    "admin",
	}

	// When
	result, err := service.UpdateSetting(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)
	helpers.AssertContains(t, err.Error(), "更新配置失败")

	mockSettingRepo.AssertExpectations(t)
}

func TestSystemConfigService_CreateSetting_Success(t *testing.T) {
	service, mockSettingRepo := setupSystemConfigService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockSettingRepo.On("FindByKey", ctx, "new.key").Return(nil, nil) // Setting doesn't exist yet
	mockSettingRepo.On("Save", ctx, mock.AnythingOfType("*entity.SystemSetting")).Return(nil)

	cmd := &CreateSettingCommand{
		SettingKey:   "new.key",
		SettingValue: "new value",
		Category:     "test",
		Description:  "New setting",
		CreatedBy:    "admin",
	}

	// When
	result, err := service.CreateSetting(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, "new.key", result.SettingKey)
	assert.Equal(t, "new value", result.SettingValue)
	assert.Equal(t, "test", string(result.Category))

	mockSettingRepo.AssertExpectations(t)
}

func TestSystemConfigService_DeleteSetting_Success(t *testing.T) {
	service, mockSettingRepo := setupSystemConfigService(t)
	ctx := helpers.TestContext(t)

	// Given
	existingSetting := &entity.SystemSetting{
		SettingKey:   "test.key",
		SettingValue: "test value",
	}

	mockSettingRepo.On("FindByKey", ctx, "test.key").Return(existingSetting, nil)
	mockSettingRepo.On("Delete", ctx, "test.key").Return(nil)

	// When
	err := service.DeleteSetting(ctx, "test.key", "admin")

	// Then
	helpers.AssertNoError(t, err)

	mockSettingRepo.AssertExpectations(t)
}

func TestSystemConfigService_ListSettings_Success(t *testing.T) {
	service, mockSettingRepo := setupSystemConfigService(t)
	ctx := helpers.TestContext(t)

	// Given
	settings := []*entity.SystemSetting{
		{SettingKey: "key1", SettingValue: "value1", Category: "test"},
		{SettingKey: "key2", SettingValue: "value2", Category: "test"},
	}

	mockSettingRepo.On("FindByCategory", ctx, "test").Return(settings, nil)

	query := &ListSettingsQuery{
		Category: "test",
	}

	// When
	result, err := service.ListSettings(ctx, query)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.True(t, len(result) > 0)

	mockSettingRepo.AssertExpectations(t)
}

func TestSystemConfigService_GetSettingValue_DatabaseError(t *testing.T) {
	service, mockSettingRepo := setupSystemConfigService(t)
	ctx := helpers.TestContext(t)

	// Given - database error
	dbError := fmt.Errorf("database connection failed")
	mockSettingRepo.On("FindByKey", ctx, "test.key").Return(nil, dbError)

	// When
	result, err := service.GetSettingValue(ctx, "test.key")

	// Then
	helpers.AssertError(t, err)
	assert.Equal(t, "", result)
	helpers.AssertContains(t, err.Error(), "查询配置失败", "Error should mention query failure")
}

func TestSystemConfigService_GetSettingValue_NotFound(t *testing.T) {
	service, mockSettingRepo := setupSystemConfigService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockSettingRepo.On("FindByKey", ctx, "nonexistent").Return(nil, nil)

	// When
	result, err := service.GetSettingValue(ctx, "nonexistent")

	// Then
	helpers.AssertError(t, err)
	assert.Equal(t, "", result)

	mockSettingRepo.AssertExpectations(t)
}

func TestSystemConfigService_GetSettingInt_DatabaseError(t *testing.T) {
	service, mockSettingRepo := setupSystemConfigService(t)
	ctx := helpers.TestContext(t)

	// Given - database error
	dbError := fmt.Errorf("database query error")
	mockSettingRepo.On("FindByKey", ctx, "int.key").Return(nil, dbError)

	// When
	result, err := service.GetSettingInt(ctx, "int.key")

	// Then
	helpers.AssertError(t, err)
	assert.Equal(t, 0, result)
	helpers.AssertContains(t, err.Error(), "查询配置失败", "Error should propagate from GetSettingValue")
}

func TestSystemConfigService_GetSettingBool_DatabaseError(t *testing.T) {
	service, mockSettingRepo := setupSystemConfigService(t)
	ctx := helpers.TestContext(t)

	// Given - database error
	dbError := fmt.Errorf("database read error")
	mockSettingRepo.On("FindByKey", ctx, "bool.key").Return(nil, dbError)

	// When
	result, err := service.GetSettingBool(ctx, "bool.key")

	// Then
	helpers.AssertError(t, err)
	assert.False(t, result)
	helpers.AssertContains(t, err.Error(), "查询配置失败", "Error should propagate from GetSettingValue")
}

func TestSystemConfigService_DeleteSetting_NotFound(t *testing.T) {
	service, mockSettingRepo := setupSystemConfigService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockSettingRepo.On("FindByKey", ctx, "nonexistent").Return(nil, nil)

	// When
	err := service.DeleteSetting(ctx, "nonexistent", "admin")

	// Then
	helpers.AssertError(t, err)
	helpers.AssertContains(t, err.Error(), "不存在")

	mockSettingRepo.AssertNotCalled(t, "Delete")
}

func TestSystemConfigService_DeleteSetting_FindByKeyError(t *testing.T) {
	service, mockSettingRepo := setupSystemConfigService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockSettingRepo.On("FindByKey", ctx, "test.key").Return(nil, errors.New("database error"))

	// When
	err := service.DeleteSetting(ctx, "test.key", "admin")

	// Then
	helpers.AssertError(t, err)
	helpers.AssertContains(t, err.Error(), "查询配置失败")

	mockSettingRepo.AssertExpectations(t)
}

func TestSystemConfigService_DeleteSetting_DeleteError(t *testing.T) {
	service, mockSettingRepo := setupSystemConfigService(t)
	ctx := helpers.TestContext(t)

	// Given
	testSetting := &entity.SystemSetting{
		SettingKey:   "test.key",
		SettingValue: "test value",
	}
	mockSettingRepo.On("FindByKey", ctx, "test.key").Return(testSetting, nil)
	mockSettingRepo.On("Delete", ctx, "test.key").Return(errors.New("delete failed"))

	// When
	err := service.DeleteSetting(ctx, "test.key", "admin")

	// Then
	helpers.AssertError(t, err)
	helpers.AssertContains(t, err.Error(), "删除配置失败")

	mockSettingRepo.AssertExpectations(t)
}

func TestSystemConfigService_ListSettings_RepositoryError(t *testing.T) {
	service, mockSettingRepo := setupSystemConfigService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockSettingRepo.On("FindByCategory", ctx, "test").Return(nil, errors.New("database error"))

	query := &ListSettingsQuery{
		Category: "test",
	}

	// When
	result, err := service.ListSettings(ctx, query)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)

	mockSettingRepo.AssertExpectations(t)
}

func TestSystemConfigService_ListSettings_ListError(t *testing.T) {
	service, mockSettingRepo := setupSystemConfigService(t)
	ctx := helpers.TestContext(t)

	// Given - List() error when no category specified
	mockSettingRepo.On("List", ctx).Return(nil, fmt.Errorf("database connection failed"))

	query := &ListSettingsQuery{
		Category: "", // No category, will call List()
	}

	// When
	result, err := service.ListSettings(ctx, query)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)
	helpers.AssertContains(t, err.Error(), "查询配置列表失败", "Error should mention query failure")

	mockSettingRepo.AssertExpectations(t)
}

func TestSystemConfigService_GetAllCategories_Success(t *testing.T) {
	service, mockSettingRepo := setupSystemConfigService(t)
	ctx := helpers.TestContext(t)

	// Given
	settings := []*entity.SystemSetting{
		{ID: 1, SettingKey: "key1", Category: "system"},
		{ID: 2, SettingKey: "key2", Category: "database"},
		{ID: 3, SettingKey: "key3", Category: "system"},
	}

	mockSettingRepo.On("List", ctx).Return(settings, nil)

	// When
	result, err := service.GetAllCategories(ctx)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, 2, len(result))

	mockSettingRepo.AssertExpectations(t)
}

func TestSystemConfigService_GetAllCategories_RepositoryError(t *testing.T) {
	service, mockSettingRepo := setupSystemConfigService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockSettingRepo.On("List", ctx).Return(nil, errors.New("db error"))

	// When
	result, err := service.GetAllCategories(ctx)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)

	mockSettingRepo.AssertExpectations(t)
}

func TestSystemConfigService_ResetToDefault_Success(t *testing.T) {
	service, mockSettingRepo := setupSystemConfigService(t)
	ctx := helpers.TestContext(t)

	// Given
	testSetting := &entity.SystemSetting{
		ID:           1,
		SettingKey:   "test_key",
		SettingValue: "custom_value",
		DefaultValue: "default_value",
	}

	mockSettingRepo.On("FindByKey", ctx, "test_key").Return(testSetting, nil)
	mockSettingRepo.On("Update", ctx, mock.AnythingOfType("*entity.SystemSetting")).Return(nil)

	// When
	err := service.ResetToDefault(ctx, "test_key", "admin")

	// Then
	helpers.AssertNoError(t, err)

	mockSettingRepo.AssertExpectations(t)
}

func TestSystemConfigService_ResetToDefault_FindByKeyError(t *testing.T) {
	service, mockSettingRepo := setupSystemConfigService(t)
	ctx := helpers.TestContext(t)

	// Given - FindByKey database error
	dbError := fmt.Errorf("database query failed")
	mockSettingRepo.On("FindByKey", ctx, "test_key").Return(nil, dbError)

	// When
	err := service.ResetToDefault(ctx, "test_key", "admin")

	// Then
	helpers.AssertError(t, err)
	helpers.AssertContains(t, err.Error(), "查询配置失败", "Error should mention query failure")

	mockSettingRepo.AssertExpectations(t)
}

func TestSystemConfigService_ResetToDefault_NotFound(t *testing.T) {
	service, mockSettingRepo := setupSystemConfigService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockSettingRepo.On("FindByKey", ctx, "nonexistent").Return(nil, nil)

	// When
	err := service.ResetToDefault(ctx, "nonexistent", "admin")

	// Then
	helpers.AssertError(t, err)
	helpers.AssertContains(t, err.Error(), "不存在")

	mockSettingRepo.AssertNotCalled(t, "Update")
}

func TestSystemConfigService_ResetToDefault_UpdateError(t *testing.T) {
	service, mockSettingRepo := setupSystemConfigService(t)
	ctx := helpers.TestContext(t)

	// Given
	testSetting := &entity.SystemSetting{
		ID:           1,
		SettingKey:   "test_key",
		SettingValue: "custom_value",
		DefaultValue: "default_value",
	}

	mockSettingRepo.On("FindByKey", ctx, "test_key").Return(testSetting, nil)
	mockSettingRepo.On("Update", ctx, mock.AnythingOfType("*entity.SystemSetting")).Return(fmt.Errorf("database update failed"))

	// When
	err := service.ResetToDefault(ctx, "test_key", "admin")

	// Then
	helpers.AssertError(t, err)
	helpers.AssertContains(t, err.Error(), "重置配置失败", "Error should mention reset failure")

	mockSettingRepo.AssertExpectations(t)
}

func TestSystemConfigService_BatchUpdate_Success(t *testing.T) {
	service, mockSettingRepo := setupSystemConfigService(t)
	ctx := helpers.TestContext(t)

	// Given
	setting1 := &entity.SystemSetting{ID: 1, SettingKey: "key1", SettingValue: "value1"}
	setting2 := &entity.SystemSetting{ID: 2, SettingKey: "key2", SettingValue: "value2"}

	mockSettingRepo.On("FindByKey", ctx, "key1").Return(setting1, nil)
	mockSettingRepo.On("FindByKey", ctx, "key2").Return(setting2, nil)
	mockSettingRepo.On("Update", ctx, mock.AnythingOfType("*entity.SystemSetting")).Return(nil).Times(2)

	cmd := &BatchUpdateCommand{
		Settings: map[string]string{
			"key1": "new_value1",
			"key2": "new_value2",
		},
		UpdatedBy: "admin",
	}

	// When
	err := service.BatchUpdate(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)

	mockSettingRepo.AssertExpectations(t)
}

func TestSystemConfigService_BatchUpdate_PartialFailure(t *testing.T) {
	service, mockSettingRepo := setupSystemConfigService(t)
	ctx := helpers.TestContext(t)

	// Given - 批量更新中部分失败（第一个成功，第二个失败）
	setting1 := &entity.SystemSetting{ID: 1, SettingKey: "key1", SettingValue: "value1"}
	setting2 := &entity.SystemSetting{ID: 2, SettingKey: "key2", SettingValue: "value2"}

	mockSettingRepo.On("FindByKey", ctx, "key1").Return(setting1, nil).Once()
	mockSettingRepo.On("Update", ctx, mock.MatchedBy(func(s *entity.SystemSetting) bool {
		return s.SettingKey == "key1"
	})).Return(nil).Once()

	mockSettingRepo.On("FindByKey", ctx, "key2").Return(setting2, nil).Once()
	mockSettingRepo.On("Update", ctx, mock.MatchedBy(func(s *entity.SystemSetting) bool {
		return s.SettingKey == "key2"
	})).Return(errors.New("update failed")).Once()

	cmd := &BatchUpdateCommand{
		Settings: map[string]string{
			"key1": "new_value1",
			"key2": "new_value2",
		},
		UpdatedBy: "admin",
	}

	// When
	err := service.BatchUpdate(ctx, cmd)

	// Then
	helpers.AssertError(t, err)

	mockSettingRepo.AssertExpectations(t)
}

func TestSystemConfigService_ExportSettings_Success(t *testing.T) {
	service, mockSettingRepo := setupSystemConfigService(t)
	ctx := helpers.TestContext(t)

	// Given
	settings := []*entity.SystemSetting{
		{ID: 1, SettingKey: "key1", SettingValue: "value1"},
		{ID: 2, SettingKey: "key2", SettingValue: "value2"},
	}

	mockSettingRepo.On("List", ctx).Return(settings, nil)

	// When
	result, err := service.ExportSettings(ctx)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, 2, len(result))
	assert.Equal(t, "value1", result["key1"])
	assert.Equal(t, "value2", result["key2"])

	mockSettingRepo.AssertExpectations(t)
}

func TestSystemConfigService_ExportSettings_RepositoryError(t *testing.T) {
	service, mockSettingRepo := setupSystemConfigService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockSettingRepo.On("List", ctx).Return(nil, errors.New("db error"))

	// When
	result, err := service.ExportSettings(ctx)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)

	mockSettingRepo.AssertExpectations(t)
}
