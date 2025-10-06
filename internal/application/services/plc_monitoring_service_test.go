package services

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"go-backend/internal/domain/plc/entity"
	"go-backend/internal/testing/helpers"
	"go-backend/internal/testing/mocks"
)

func setupPLCMonitoringService(t *testing.T) (*PLCMonitoringService, *mocks.MockPLCTagRepository) {
	t.Helper()

	mockLogger := new(mocks.MockLogger)
	mockEventBus := new(mocks.MockEventPublisher)
	mockTagRepo := new(mocks.MockPLCTagRepository)
	mockOpLogRepo := new(mocks.MockOperationLogRepository)

	// Setup logger to accept any calls
	mockLogger.On("Info", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return()
	mockLogger.On("Info", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return()
	mockLogger.On("Warn", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return()
	mockLogger.On("Debug", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return()
	mockLogger.On("Error", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return()

	service := NewPLCMonitoringService(
		mockLogger,
		mockEventBus,
		mockTagRepo,
		mockOpLogRepo,
	)

	return service, mockTagRepo
}

func TestPLCMonitoringService_CreateTag_Success(t *testing.T) {
	service, mockTagRepo := setupPLCMonitoringService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockTagRepo.On("FindByTagName", ctx, "TAG001").Return(nil, nil)
	mockTagRepo.On("Save", ctx, mock.AnythingOfType("*entity.PLCTag")).Return(nil)

	minValue := "0.0"
	maxValue := "100.0"
	cmd := &CreateTagCommand{
		TagName:     "TAG001",
		TagAddress:  "M100",
		DataType:    "REAL",
		Description: "Test Tag",
		Category:    "temperature",
		Unit:        "°C",
		MinValue:    &minValue,
		MaxValue:    &maxValue,
		CreatedBy:   "admin",
	}

	// When
	result, err := service.CreateTag(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, "TAG001", result.TagName)
	assert.Equal(t, "M100", result.TagAddress)
	assert.Equal(t, "REAL", result.DataType)
	assert.True(t, result.IsActive)
	assert.Equal(t, "UNKNOWN", result.Quality)

	mockTagRepo.AssertExpectations(t)
}

func TestPLCMonitoringService_CreateTag_AlreadyExists(t *testing.T) {
	service, mockTagRepo := setupPLCMonitoringService(t)
	ctx := helpers.TestContext(t)

	// Given
	existingTag := &entity.PLCTag{
		ID:      1,
		TagName: "TAG001",
	}

	mockTagRepo.On("FindByTagName", ctx, "TAG001").Return(existingTag, nil)

	cmd := &CreateTagCommand{
		TagName:    "TAG001",
		TagAddress: "M100",
		DataType:   "REAL",
	}

	// When
	result, err := service.CreateTag(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)
	helpers.AssertContains(t, err.Error(), "标签已存在")

	mockTagRepo.AssertExpectations(t)
}

func TestPLCMonitoringService_UpdateTagValue_Success(t *testing.T) {
	service, mockTagRepo := setupPLCMonitoringService(t)
	ctx := helpers.TestContext(t)

	// Given
	existingTag := &entity.PLCTag{
		ID:       1,
		TagName:  "TAG001",
		Quality:  "GOOD",
		IsActive: true,
	}

	mockTagRepo.On("FindByTagName", ctx, "TAG001").Return(existingTag, nil)
	mockTagRepo.On("Update", ctx, mock.AnythingOfType("*entity.PLCTag")).Return(nil)

	cmd := &UpdateTagValueCommand{
		TagName:  "TAG001",
		Value:    25.5,
		Quality:  "GOOD",
		UpdateBy: "system",
	}

	// When
	result, err := service.UpdateTagValue(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, "TAG001", result.TagName)

	mockTagRepo.AssertExpectations(t)
}

func TestPLCMonitoringService_UpdateTagValue_NotFound(t *testing.T) {
	service, mockTagRepo := setupPLCMonitoringService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockTagRepo.On("FindByTagName", ctx, "NOTFOUND").Return(nil, nil)

	cmd := &UpdateTagValueCommand{
		TagName: "NOTFOUND",
		Value:   25.5,
	}

	// When
	result, err := service.UpdateTagValue(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)
	helpers.AssertContains(t, err.Error(), "标签不存在")

	mockTagRepo.AssertExpectations(t)
}

func TestPLCMonitoringService_BatchUpdateTags_Success(t *testing.T) {
	service, mockTagRepo := setupPLCMonitoringService(t)
	ctx := helpers.TestContext(t)

	// Given
	tag1 := &entity.PLCTag{ID: 1, TagName: "TAG001", IsActive: true}
	tag2 := &entity.PLCTag{ID: 2, TagName: "TAG002", IsActive: true}

	mockTagRepo.On("FindByTagName", ctx, "TAG001").Return(tag1, nil)
	mockTagRepo.On("FindByTagName", ctx, "TAG002").Return(tag2, nil)
	mockTagRepo.On("Update", ctx, mock.AnythingOfType("*entity.PLCTag")).Return(nil).Times(2)

	cmd := &BatchUpdateTagsCommand{
		Tags: map[string]interface{}{
			"TAG001": 10.5,
			"TAG002": 20.3,
		},
		UpdateBy: "system",
	}

	// When
	err := service.BatchUpdateTags(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)

	mockTagRepo.AssertExpectations(t)
}

func TestPLCMonitoringService_GetTag_Success(t *testing.T) {
	service, mockTagRepo := setupPLCMonitoringService(t)
	ctx := helpers.TestContext(t)

	// Given
	expectedTag := &entity.PLCTag{
		ID:       1,
		TagName:  "TAG001",
		DataType: "REAL",
	}

	mockTagRepo.On("FindByTagName", ctx, "TAG001").Return(expectedTag, nil)

	cmd := &GetTagCommand{
		TagName: "TAG001",
	}

	// When
	result, err := service.GetTag(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, "TAG001", result.TagName)

	mockTagRepo.AssertExpectations(t)
}

func TestPLCMonitoringService_ListTags_All(t *testing.T) {
	service, mockTagRepo := setupPLCMonitoringService(t)
	ctx := helpers.TestContext(t)

	// Given
	tags := []*entity.PLCTag{
		{ID: 1, TagName: "TAG001", Category: "temperature", IsActive: true},
		{ID: 2, TagName: "TAG002", Category: "pressure", IsActive: true},
	}

	mockTagRepo.On("List", ctx, 0, 10000).Return(tags, int64(2), nil)

	query := &ListTagsQuery{}

	// When
	result, err := service.ListTags(ctx, query)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, 2, len(result))

	mockTagRepo.AssertExpectations(t)
}

func TestPLCMonitoringService_ListTags_ByCategory(t *testing.T) {
	service, mockTagRepo := setupPLCMonitoringService(t)
	ctx := helpers.TestContext(t)

	// Given
	tags := []*entity.PLCTag{
		{ID: 1, TagName: "TAG001", Category: "temperature", IsActive: true},
		{ID: 2, TagName: "TAG002", Category: "pressure", IsActive: true},
		{ID: 3, TagName: "TAG003", Category: "temperature", IsActive: true},
	}

	mockTagRepo.On("List", ctx, 0, 10000).Return(tags, int64(3), nil)

	query := &ListTagsQuery{
		Category: "temperature",
	}

	// When
	result, err := service.ListTags(ctx, query)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, 2, len(result))
	assert.Equal(t, "TAG001", result[0].TagName)
	assert.Equal(t, "TAG003", result[1].TagName)

	mockTagRepo.AssertExpectations(t)
}

func TestPLCMonitoringService_UpdateTag_Success(t *testing.T) {
	service, mockTagRepo := setupPLCMonitoringService(t)
	ctx := helpers.TestContext(t)

	// Given
	existingTag := &entity.PLCTag{
		ID:          1,
		TagName:     "TAG001",
		Description: "Old Description",
		Category:    "old_category",
	}

	mockTagRepo.On("FindByTagName", ctx, "TAG001").Return(existingTag, nil)
	mockTagRepo.On("Update", ctx, mock.AnythingOfType("*entity.PLCTag")).Return(nil)

	newDesc := "New Description"
	newCategory := "new_category"
	cmd := &UpdateTagCommand{
		TagName:     "TAG001",
		Description: &newDesc,
		Category:    &newCategory,
		UpdatedBy:   "admin",
	}

	// When
	result, err := service.UpdateTag(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, "New Description", result.Description)
	assert.Equal(t, "new_category", result.Category)

	mockTagRepo.AssertExpectations(t)
}

func TestPLCMonitoringService_DeleteTag_Success(t *testing.T) {
	service, mockTagRepo := setupPLCMonitoringService(t)
	ctx := helpers.TestContext(t)

	// Given
	existingTag := &entity.PLCTag{
		ID:      1,
		TagName: "TAG001",
	}

	mockTagRepo.On("FindByTagName", ctx, "TAG001").Return(existingTag, nil)
	mockTagRepo.On("Delete", ctx, uint(1)).Return(nil)

	// When
	err := service.DeleteTag(ctx, "TAG001", "admin")

	// Then
	helpers.AssertNoError(t, err)

	mockTagRepo.AssertExpectations(t)
}

func TestPLCMonitoringService_DeleteTag_NotFound(t *testing.T) {
	service, mockTagRepo := setupPLCMonitoringService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockTagRepo.On("FindByTagName", ctx, "NOTFOUND").Return(nil, nil)

	// When
	err := service.DeleteTag(ctx, "NOTFOUND", "admin")

	// Then
	helpers.AssertError(t, err)
	helpers.AssertContains(t, err.Error(), "标签不存在")

	mockTagRepo.AssertExpectations(t)
}

func TestPLCMonitoringService_GetTagsByCategory_Success(t *testing.T) {
	service, mockTagRepo := setupPLCMonitoringService(t)
	ctx := helpers.TestContext(t)

	// Given
	tags := []*entity.PLCTag{
		{ID: 1, TagName: "TAG001", Category: "temperature"},
		{ID: 2, TagName: "TAG002", Category: "pressure"},
		{ID: 3, TagName: "TAG003", Category: "temperature"},
	}

	mockTagRepo.On("List", ctx, 0, 10000).Return(tags, int64(3), nil)

	// When
	result, err := service.GetTagsByCategory(ctx, "temperature")

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, 2, len(result))

	mockTagRepo.AssertExpectations(t)
}

func TestPLCMonitoringService_GetActiveTagsCount_Success(t *testing.T) {
	service, mockTagRepo := setupPLCMonitoringService(t)
	ctx := helpers.TestContext(t)

	// Given
	tags := []*entity.PLCTag{
		{ID: 1, TagName: "TAG001", IsActive: true},
		{ID: 2, TagName: "TAG002", IsActive: false},
		{ID: 3, TagName: "TAG003", IsActive: true},
	}

	mockTagRepo.On("List", ctx, 0, 10000).Return(tags, int64(3), nil)

	// When
	count, err := service.GetActiveTagsCount(ctx)

	// Then
	helpers.AssertNoError(t, err)
	assert.Equal(t, int64(2), count)

	mockTagRepo.AssertExpectations(t)
}

func TestPLCMonitoringService_ValidateTagValue_Success(t *testing.T) {
	service, mockTagRepo := setupPLCMonitoringService(t)
	ctx := helpers.TestContext(t)

	// Given
	tag := &entity.PLCTag{
		ID:      1,
		TagName: "TAG001",
	}

	mockTagRepo.On("FindByTagName", ctx, "TAG001").Return(tag, nil)

	// When
	valid, err := service.ValidateTagValue(ctx, "TAG001", 50.0)

	// Then
	helpers.AssertNoError(t, err)
	assert.True(t, valid) // TODO implementation returns true by default

	mockTagRepo.AssertExpectations(t)
}

func TestPLCMonitoringService_GetTagStatistics_Success(t *testing.T) {
	service, mockTagRepo := setupPLCMonitoringService(t)
	ctx := helpers.TestContext(t)

	// Given
	tags := []*entity.PLCTag{
		{ID: 1, TagName: "TAG001", Category: "temperature", DataType: "REAL", IsActive: true},
		{ID: 2, TagName: "TAG002", Category: "pressure", DataType: "REAL", IsActive: true},
		{ID: 3, TagName: "TAG003", Category: "temperature", DataType: "INT", IsActive: false},
	}

	mockTagRepo.On("List", ctx, 0, 10000).Return(tags, int64(3), nil)

	// When
	result, err := service.GetTagStatistics(ctx)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, 3, result["total_tags"])
	assert.Equal(t, 2, result["active_tags"])

	categories := result["categories"].(map[string]int)
	assert.Equal(t, 2, categories["temperature"])
	assert.Equal(t, 1, categories["pressure"])

	dataTypes := result["data_types"].(map[string]int)
	assert.Equal(t, 2, dataTypes["REAL"])
	assert.Equal(t, 1, dataTypes["INT"])

	mockTagRepo.AssertExpectations(t)
}

func TestPLCMonitoringService_GetTagHistory_NotImplemented(t *testing.T) {
	service, _ := setupPLCMonitoringService(t)
	ctx := helpers.TestContext(t)

	// Given
	now := time.Now()
	startTime := now.Add(-24 * time.Hour)
	endTime := now

	// When
	result, err := service.GetTagHistory(ctx, "TAG001", startTime, endTime)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)
	helpers.AssertContains(t, err.Error(), "尚未实现")
}

func TestPLCMonitoringService_CreateTag_SaveError(t *testing.T) {
	service, mockTagRepo := setupPLCMonitoringService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockTagRepo.On("FindByTagName", ctx, "TAG001").Return(nil, nil)
	mockTagRepo.On("Save", ctx, mock.AnythingOfType("*entity.PLCTag")).Return(errors.New("database error"))

	cmd := &CreateTagCommand{
		TagName:    "TAG001",
		TagAddress: "M100",
		DataType:   "REAL",
	}

	// When
	result, err := service.CreateTag(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)
	helpers.AssertContains(t, err.Error(), "保存标签失败")

	mockTagRepo.AssertExpectations(t)
}

func TestPLCMonitoringService_GetTag_RepositoryError(t *testing.T) {
	service, mockTagRepo := setupPLCMonitoringService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockTagRepo.On("FindByTagName", ctx, "TAG001").Return(nil, errors.New("database error"))

	cmd := &GetTagCommand{
		TagName: "TAG001",
	}

	// When
	result, err := service.GetTag(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)
	helpers.AssertContains(t, err.Error(), "查询标签失败")

	mockTagRepo.AssertExpectations(t)
}

func TestPLCMonitoringService_ListTags_RepositoryError(t *testing.T) {
	service, mockTagRepo := setupPLCMonitoringService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockTagRepo.On("List", ctx, 0, 10000).Return(nil, int64(0), errors.New("database error"))

	query := &ListTagsQuery{}

	// When
	result, err := service.ListTags(ctx, query)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)

	mockTagRepo.AssertExpectations(t)
}

func TestPLCMonitoringService_UpdateTagValue_UpdateError(t *testing.T) {
	service, mockTagRepo := setupPLCMonitoringService(t)
	ctx := helpers.TestContext(t)

	// Given
	existingTag := &entity.PLCTag{
		ID:       1,
		TagName:  "TAG001",
		Quality:  "GOOD",
		IsActive: true,
	}

	mockTagRepo.On("FindByTagName", ctx, "TAG001").Return(existingTag, nil)
	mockTagRepo.On("Update", ctx, mock.AnythingOfType("*entity.PLCTag")).Return(errors.New("update failed"))

	cmd := &UpdateTagValueCommand{
		TagName: "TAG001",
		Value:   25.5,
	}

	// When
	result, err := service.UpdateTagValue(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)
	helpers.AssertContains(t, err.Error(), "更新标签失败")

	mockTagRepo.AssertExpectations(t)
}

func TestPLCMonitoringService_ValidateTagValue_DatabaseError(t *testing.T) {
	service, mockTagRepo := setupPLCMonitoringService(t)
	ctx := helpers.TestContext(t)

	// Given - database error
	dbError := fmt.Errorf("database connection failed")
	mockTagRepo.On("FindByTagName", ctx, "TAG001").Return(nil, dbError)

	// When
	valid, err := service.ValidateTagValue(ctx, "TAG001", 50.0)

	// Then
	helpers.AssertError(t, err)
	assert.False(t, valid)
	helpers.AssertContains(t, err.Error(), "查询标签失败", "Error should mention query failure")

	mockTagRepo.AssertExpectations(t)
}

func TestPLCMonitoringService_ValidateTagValue_TagNotFound(t *testing.T) {
	service, mockTagRepo := setupPLCMonitoringService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockTagRepo.On("FindByTagName", ctx, "TAG001").Return(nil, nil)

	// When
	valid, err := service.ValidateTagValue(ctx, "TAG001", 50.0)

	// Then
	helpers.AssertError(t, err)
	assert.False(t, valid)
	helpers.AssertContains(t, err.Error(), "标签不存在")

	mockTagRepo.AssertExpectations(t)
}

func TestPLCMonitoringService_UpdateTag_UpdateError(t *testing.T) {
	service, mockTagRepo := setupPLCMonitoringService(t)
	ctx := helpers.TestContext(t)

	// Given
	existingTag := &entity.PLCTag{
		ID:          1,
		TagName:     "TAG001",
		Description: "Old Description",
	}

	newDesc := "New Description"
	mockTagRepo.On("FindByTagName", ctx, "TAG001").Return(existingTag, nil)
	mockTagRepo.On("Update", ctx, mock.AnythingOfType("*entity.PLCTag")).Return(errors.New("update failed"))

	cmd := &UpdateTagCommand{
		TagName:     "TAG001",
		Description: &newDesc,
		UpdatedBy:   "admin",
	}

	// When
	result, err := service.UpdateTag(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)
	helpers.AssertContains(t, err.Error(), "更新标签失败")

	mockTagRepo.AssertExpectations(t)
}

func TestPLCMonitoringService_DeleteTag_DeleteError(t *testing.T) {
	service, mockTagRepo := setupPLCMonitoringService(t)
	ctx := helpers.TestContext(t)

	// Given
	existingTag := &entity.PLCTag{
		ID:      1,
		TagName: "TAG001",
	}

	mockTagRepo.On("FindByTagName", ctx, "TAG001").Return(existingTag, nil)
	mockTagRepo.On("Delete", ctx, uint(1)).Return(errors.New("delete failed"))

	// When
	err := service.DeleteTag(ctx, "TAG001", "admin")

	// Then
	helpers.AssertError(t, err)
	helpers.AssertContains(t, err.Error(), "删除标签失败")

	mockTagRepo.AssertExpectations(t)
}

func TestPLCMonitoringService_UpdateTag_TagNotFound(t *testing.T) {
	service, mockTagRepo := setupPLCMonitoringService(t)
	ctx := helpers.TestContext(t)

	// Given
	newDesc := "New Description"
	mockTagRepo.On("FindByTagName", ctx, "NONEXISTENT").Return(nil, nil)

	cmd := &UpdateTagCommand{
		TagName:     "NONEXISTENT",
		Description: &newDesc,
		UpdatedBy:   "admin",
	}

	// When
	result, err := service.UpdateTag(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)
	helpers.AssertContains(t, err.Error(), "不存在")

	mockTagRepo.AssertNotCalled(t, "Update")
}

func TestPLCMonitoringService_UpdateTag_FindByTagNameError(t *testing.T) {
	service, mockTagRepo := setupPLCMonitoringService(t)
	ctx := helpers.TestContext(t)

	// Given
	newDesc := "New Description"
	mockTagRepo.On("FindByTagName", ctx, "TAG001").Return(nil, errors.New("database error"))

	cmd := &UpdateTagCommand{
		TagName:     "TAG001",
		Description: &newDesc,
		UpdatedBy:   "admin",
	}

	// When
	result, err := service.UpdateTag(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)
	helpers.AssertContains(t, err.Error(), "查询标签失败")

	mockTagRepo.AssertExpectations(t)
	mockTagRepo.AssertNotCalled(t, "Update")
}



func TestPLCMonitoringService_GetTag_NotFound(t *testing.T) {
	service, mockTagRepo := setupPLCMonitoringService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockTagRepo.On("FindByTagName", ctx, "NONEXISTENT").Return(nil, nil)

	cmd := &GetTagCommand{
		TagName: "NONEXISTENT",
	}

	// When
	result, err := service.GetTag(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)
	helpers.AssertContains(t, err.Error(), "不存在")

	mockTagRepo.AssertExpectations(t)
}

func TestPLCMonitoringService_GetTagsByCategory_RepositoryError(t *testing.T) {
	service, mockTagRepo := setupPLCMonitoringService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockTagRepo.On("List", ctx, 0, 10000).Return(nil, int64(0), errors.New("db error"))

	// When
	result, err := service.GetTagsByCategory(ctx, "test_category")

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)

	mockTagRepo.AssertExpectations(t)
}

func TestPLCMonitoringService_GetActiveTagsCount_RepositoryError(t *testing.T) {
	service, mockTagRepo := setupPLCMonitoringService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockTagRepo.On("List", ctx, 0, 10000).Return(nil, int64(0), errors.New("db error"))

	// When
	count, err := service.GetActiveTagsCount(ctx)

	// Then
	helpers.AssertError(t, err)
	assert.Equal(t, int64(0), count)

	mockTagRepo.AssertExpectations(t)
}

func TestPLCMonitoringService_ListTags_WithIsActiveFilter(t *testing.T) {
	service, mockTagRepo := setupPLCMonitoringService(t)
	ctx := helpers.TestContext(t)

	// Given
	allTags := []*entity.PLCTag{
		{ID: 1, TagName: "TAG001", IsActive: true, Category: "input"},
		{ID: 2, TagName: "TAG002", IsActive: false, Category: "output"},
		{ID: 3, TagName: "TAG003", IsActive: true, Category: "input"},
	}

	mockTagRepo.On("List", ctx, 0, 10000).Return(allTags, int64(3), nil)

	isActive := true
	query := &ListTagsQuery{
		IsActive: &isActive,
	}

	// When
	result, err := service.ListTags(ctx, query)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, 2, len(result))
	assert.True(t, result[0].IsActive)
	assert.True(t, result[1].IsActive)

	mockTagRepo.AssertExpectations(t)
}

func TestPLCMonitoringService_ListTags_WithCategoryAndIsActiveFilter(t *testing.T) {
	service, mockTagRepo := setupPLCMonitoringService(t)
	ctx := helpers.TestContext(t)

	// Given
	allTags := []*entity.PLCTag{
		{ID: 1, TagName: "TAG001", IsActive: true, Category: "input"},
		{ID: 2, TagName: "TAG002", IsActive: false, Category: "input"},
		{ID: 3, TagName: "TAG003", IsActive: true, Category: "output"},
		{ID: 4, TagName: "TAG004", IsActive: true, Category: "input"},
	}

	mockTagRepo.On("List", ctx, 0, 10000).Return(allTags, int64(4), nil)

	isActive := true
	query := &ListTagsQuery{
		Category: "input",
		IsActive: &isActive,
	}

	// When
	result, err := service.ListTags(ctx, query)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, 2, len(result)) // TAG001 and TAG004
	assert.Equal(t, "input", result[0].Category)
	assert.True(t, result[0].IsActive)

	mockTagRepo.AssertExpectations(t)
}

func TestPLCMonitoringService_ListTags_WithIsActiveFalseFilter(t *testing.T) {
	service, mockTagRepo := setupPLCMonitoringService(t)
	ctx := helpers.TestContext(t)

	// Given
	allTags := []*entity.PLCTag{
		{ID: 1, TagName: "TAG001", IsActive: true},
		{ID: 2, TagName: "TAG002", IsActive: false},
		{ID: 3, TagName: "TAG003", IsActive: false},
	}

	mockTagRepo.On("List", ctx, 0, 10000).Return(allTags, int64(3), nil)

	isActive := false
	query := &ListTagsQuery{
		IsActive: &isActive,
	}

	// When
	result, err := service.ListTags(ctx, query)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, 2, len(result))
	assert.False(t, result[0].IsActive)
	assert.False(t, result[1].IsActive)

	mockTagRepo.AssertExpectations(t)
}
