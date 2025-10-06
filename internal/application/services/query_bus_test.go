package services

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"go-backend/internal/testing/helpers"
)

// Mock query handler
type MockQueryHandler struct {
	mock.Mock
}

func (m *MockQueryHandler) Handle(ctx context.Context, query interface{}) (interface{}, error) {
	args := m.Called(ctx, query)
	return args.Get(0), args.Error(1)
}

// Test query
type TestQuery struct {
	ID string
}

func TestQueryBus_NewQueryBus(t *testing.T) {
	mockLogger := new(MockSimpleLogger)

	bus := NewQueryBus(mockLogger)

	assert.NotNil(t, bus)
	assert.NotNil(t, bus.handlers)
}

func TestQueryBus_Register(t *testing.T) {
	mockLogger := new(MockSimpleLogger)
	mockLogger.On("Info", mock.Anything).Return()

	bus := NewQueryBus(mockLogger)
	handler := new(MockQueryHandler)

	// When
	bus.Register(&TestQuery{}, handler)

	// Then
	queries := bus.GetRegisteredQueries()
	assert.Equal(t, 1, len(queries))
	assert.Contains(t, queries[0], "TestQuery")

	mockLogger.AssertExpectations(t)
}

func TestQueryBus_Execute_Success(t *testing.T) {
	mockLogger := new(MockSimpleLogger)
	mockLogger.On("Info", mock.Anything).Return()

	bus := NewQueryBus(mockLogger)
	handler := new(MockQueryHandler)
	ctx := helpers.TestContext(t)

	query := &TestQuery{ID: "123"}
	expectedResult := map[string]string{"id": "123", "name": "test"}

	// Register handler
	bus.Register(&TestQuery{}, handler)

	// Setup handler expectation
	handler.On("Handle", ctx, query).Return(expectedResult, nil)

	// When
	result, err := bus.Execute(ctx, query)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, expectedResult, result)
	handler.AssertExpectations(t)
	mockLogger.AssertExpectations(t)
}

func TestQueryBus_Execute_HandlerError(t *testing.T) {
	mockLogger := new(MockSimpleLogger)
	mockLogger.On("Info", mock.Anything).Return()

	bus := NewQueryBus(mockLogger)
	handler := new(MockQueryHandler)
	ctx := helpers.TestContext(t)

	query := &TestQuery{ID: "123"}

	// Register handler
	bus.Register(&TestQuery{}, handler)

	// Setup handler to return error
	expectedErr := errors.New("query failed")
	handler.On("Handle", ctx, query).Return(nil, expectedErr)

	// When
	result, err := bus.Execute(ctx, query)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)
	assert.Equal(t, expectedErr, err)
	handler.AssertExpectations(t)
	mockLogger.AssertExpectations(t)
}

func TestQueryBus_Execute_HandlerNotFound(t *testing.T) {
	mockLogger := new(MockSimpleLogger)
	mockLogger.On("Error", mock.Anything).Return()

	bus := NewQueryBus(mockLogger)
	ctx := helpers.TestContext(t)

	query := &TestQuery{ID: "123"}

	// When (没有注册handler)
	result, err := bus.Execute(ctx, query)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)
	helpers.AssertContains(t, err.Error(), "未找到查询处理器")
	mockLogger.AssertExpectations(t)
}

func TestQueryBus_GetRegisteredQueries_Empty(t *testing.T) {
	mockLogger := new(MockSimpleLogger)

	bus := NewQueryBus(mockLogger)

	// When
	queries := bus.GetRegisteredQueries()

	// Then
	assert.Equal(t, 0, len(queries))
}

func TestQueryBus_GetRegisteredQueries_Multiple(t *testing.T) {
	mockLogger := new(MockSimpleLogger)
	mockLogger.On("Info", mock.Anything).Return()

	bus := NewQueryBus(mockLogger)
	handler1 := new(MockQueryHandler)
	handler2 := new(MockQueryHandler)

	// Register multiple handlers
	bus.Register(&TestQuery{}, handler1)
	bus.Register(&ListTagsQuery{}, handler2)

	// When
	queries := bus.GetRegisteredQueries()

	// Then
	assert.Equal(t, 2, len(queries))
	mockLogger.AssertExpectations(t)
}

func TestQueryBus_Execute_ReturnsNilResult(t *testing.T) {
	mockLogger := new(MockSimpleLogger)
	mockLogger.On("Info", mock.Anything).Return()

	bus := NewQueryBus(mockLogger)
	handler := new(MockQueryHandler)
	ctx := helpers.TestContext(t)

	query := &TestQuery{ID: "999"}

	// Register handler
	bus.Register(&TestQuery{}, handler)

	// Setup handler to return nil result (not found scenario)
	handler.On("Handle", ctx, query).Return(nil, nil)

	// When
	result, err := bus.Execute(ctx, query)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNil(t, result)
	handler.AssertExpectations(t)
	mockLogger.AssertExpectations(t)
}

func TestQueryBus_Register_OverwriteHandler(t *testing.T) {
	mockLogger := new(MockSimpleLogger)
	mockLogger.On("Info", mock.Anything).Return()

	bus := NewQueryBus(mockLogger)
	handler1 := new(MockQueryHandler)
	handler2 := new(MockQueryHandler)
	ctx := helpers.TestContext(t)

	query := &TestQuery{ID: "test"}

	// Register first handler
	bus.Register(&TestQuery{}, handler1)

	// Register second handler (overwrites first)
	bus.Register(&TestQuery{}, handler2)

	// Setup expectation for second handler only
	handler2.On("Handle", ctx, query).Return("result2", nil)

	// When
	result, err := bus.Execute(ctx, query)

	// Then
	helpers.AssertNoError(t, err)
	assert.Equal(t, "result2", result)

	// Only second handler should be called
	handler2.AssertExpectations(t)
	handler1.AssertNotCalled(t, "Handle")
	mockLogger.AssertExpectations(t)
}

func TestQueryBus_Execute_ConcurrentAccess(t *testing.T) {
	mockLogger := new(MockSimpleLogger)
	mockLogger.On("Info", mock.Anything).Return()

	bus := NewQueryBus(mockLogger)
	handler := new(MockQueryHandler)
	ctx := helpers.TestContext(t)

	query := &TestQuery{ID: "concurrent"}

	// Register handler
	bus.Register(&TestQuery{}, handler)

	// Setup handler to return success
	handler.On("Handle", ctx, query).Return("success", nil)

	// Execute multiple queries concurrently
	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func() {
			result, err := bus.Execute(ctx, query)
			assert.NoError(t, err)
			assert.Equal(t, "success", result)
			done <- true
		}()
	}

	// Wait for all goroutines to complete
	for i := 0; i < 10; i++ {
		<-done
	}

	handler.AssertExpectations(t)
	mockLogger.AssertExpectations(t)
}
