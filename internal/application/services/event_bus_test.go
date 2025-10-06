package services

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"go-backend/internal/testing/helpers"
)

// Mock event handler
type MockEventHandler struct {
	mock.Mock
}

func (m *MockEventHandler) Handle(ctx context.Context, event interface{}) error {
	args := m.Called(ctx, event)
	return args.Error(0)
}

// Test event
type TestEvent struct {
	Message string
}

func TestEventBus_NewEventBus(t *testing.T) {
	mockLogger := new(MockSimpleLogger)

	bus := NewEventBus(mockLogger)

	assert.NotNil(t, bus)
	assert.NotNil(t, bus.handlers)
}

func TestEventBus_Subscribe(t *testing.T) {
	mockLogger := new(MockSimpleLogger)
	mockLogger.On("Info", mock.Anything).Return()

	bus := NewEventBus(mockLogger)
	handler := new(MockEventHandler)

	// When
	bus.Subscribe(&TestEvent{}, handler)

	// Then
	subscriptions := bus.GetSubscriptions()
	assert.Equal(t, 1, len(subscriptions))

	mockLogger.AssertExpectations(t)
}

func TestEventBus_Subscribe_MultipleHandlers(t *testing.T) {
	mockLogger := new(MockSimpleLogger)
	mockLogger.On("Info", mock.Anything).Return()

	bus := NewEventBus(mockLogger)
	handler1 := new(MockEventHandler)
	handler2 := new(MockEventHandler)

	// When
	bus.Subscribe(&TestEvent{}, handler1)
	bus.Subscribe(&TestEvent{}, handler2)

	// Then
	subscriptions := bus.GetSubscriptions()
	assert.Equal(t, 1, len(subscriptions))

	for _, count := range subscriptions {
		assert.Equal(t, 2, count)
	}

	mockLogger.AssertExpectations(t)
}

func TestEventBus_Publish_Success(t *testing.T) {
	mockLogger := new(MockSimpleLogger)
	mockLogger.On("Info", mock.Anything).Return()

	bus := NewEventBus(mockLogger)
	handler := new(MockEventHandler)
	ctx := helpers.TestContext(t)

	event := &TestEvent{Message: "test"}

	// Subscribe handler
	bus.Subscribe(&TestEvent{}, handler)

	// Setup handler expectation
	handler.On("Handle", ctx, event).Return(nil)

	// When
	err := bus.Publish(ctx, event)

	// Then
	helpers.AssertNoError(t, err)
	handler.AssertExpectations(t)
	mockLogger.AssertExpectations(t)
}

func TestEventBus_Publish_NoSubscribers(t *testing.T) {
	mockLogger := new(MockSimpleLogger)
	mockLogger.On("Info", mock.Anything).Return()

	bus := NewEventBus(mockLogger)
	ctx := helpers.TestContext(t)

	event := &TestEvent{Message: "test"}

	// When (没有订阅者)
	err := bus.Publish(ctx, event)

	// Then
	helpers.AssertNoError(t, err)
	mockLogger.AssertExpectations(t)
}

func TestEventBus_Publish_HandlerError(t *testing.T) {
	mockLogger := new(MockSimpleLogger)
	mockLogger.On("Info", mock.Anything).Return()
	mockLogger.On("Error", mock.Anything).Return()

	bus := NewEventBus(mockLogger)
	handler := new(MockEventHandler)
	ctx := helpers.TestContext(t)

	event := &TestEvent{Message: "test"}

	// Subscribe handler
	bus.Subscribe(&TestEvent{}, handler)

	// Setup handler to return error
	expectedErr := errors.New("handler error")
	handler.On("Handle", ctx, event).Return(expectedErr)

	// When
	err := bus.Publish(ctx, event)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertContains(t, err.Error(), "事件处理失败")
	handler.AssertExpectations(t)
	mockLogger.AssertExpectations(t)
}

func TestEventBus_Publish_MultipleHandlers_PartialError(t *testing.T) {
	mockLogger := new(MockSimpleLogger)
	mockLogger.On("Info", mock.Anything).Return()
	mockLogger.On("Error", mock.Anything).Return()

	bus := NewEventBus(mockLogger)
	handler1 := new(MockEventHandler)
	handler2 := new(MockEventHandler)
	ctx := helpers.TestContext(t)

	event := &TestEvent{Message: "test"}

	// Subscribe handlers
	bus.Subscribe(&TestEvent{}, handler1)
	bus.Subscribe(&TestEvent{}, handler2)

	// handler1 succeeds, handler2 fails
	handler1.On("Handle", ctx, event).Return(nil)
	handler2.On("Handle", ctx, event).Return(errors.New("handler2 error"))

	// When
	err := bus.Publish(ctx, event)

	// Then
	helpers.AssertError(t, err)
	handler1.AssertExpectations(t)
	handler2.AssertExpectations(t)
	mockLogger.AssertExpectations(t)
}

func TestEventBus_GetSubscriptions_Empty(t *testing.T) {
	mockLogger := new(MockSimpleLogger)

	bus := NewEventBus(mockLogger)

	// When
	subscriptions := bus.GetSubscriptions()

	// Then
	assert.Equal(t, 0, len(subscriptions))
}

func TestEventBus_GetSubscriptions_Multiple(t *testing.T) {
	mockLogger := new(MockSimpleLogger)
	mockLogger.On("Info", mock.Anything).Return()

	bus := NewEventBus(mockLogger)
	handler1 := new(MockEventHandler)
	handler2 := new(MockEventHandler)

	// Subscribe to different events
	bus.Subscribe(&TestEvent{}, handler1)
	bus.Subscribe(&AuthenticateUserCommand{}, handler2)

	// When
	subscriptions := bus.GetSubscriptions()

	// Then
	assert.Equal(t, 2, len(subscriptions))
	mockLogger.AssertExpectations(t)
}
