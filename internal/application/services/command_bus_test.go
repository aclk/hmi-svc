package services

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"go-backend/internal/shared/types"
	"go-backend/internal/testing/helpers"
)

// Mock simple logger for types.Logger interface
type MockSimpleLogger struct {
	mock.Mock
}

func (m *MockSimpleLogger) Debug(args ...interface{}) {
	m.Called(args)
}

func (m *MockSimpleLogger) Info(args ...interface{}) {
	m.Called(args)
}

func (m *MockSimpleLogger) Warn(args ...interface{}) {
	m.Called(args)
}

func (m *MockSimpleLogger) Error(args ...interface{}) {
	m.Called(args)
}

func (m *MockSimpleLogger) Fatal(args ...interface{}) {
	m.Called(args)
}

func (m *MockSimpleLogger) WithField(key string, value interface{}) types.Logger {
	return m
}

func (m *MockSimpleLogger) WithFields(fields map[string]interface{}) types.Logger {
	return m
}

// Mock command handler
type MockCommandHandler struct {
	mock.Mock
}

func (m *MockCommandHandler) Handle(ctx context.Context, command interface{}) error {
	args := m.Called(ctx, command)
	return args.Error(0)
}

// Test command
type TestCommand struct {
	Value string
}

func TestCommandBus_NewCommandBus(t *testing.T) {
	mockLogger := new(MockSimpleLogger)

	bus := NewCommandBus(mockLogger)

	assert.NotNil(t, bus)
	assert.NotNil(t, bus.handlers)
}

func TestCommandBus_Register(t *testing.T) {
	mockLogger := new(MockSimpleLogger)
	mockLogger.On("Info", mock.Anything).Return()

	bus := NewCommandBus(mockLogger)
	handler := new(MockCommandHandler)

	// When
	bus.Register(&TestCommand{}, handler)

	// Then
	commands := bus.GetRegisteredCommands()
	assert.Equal(t, 1, len(commands))
	assert.Contains(t, commands[0], "TestCommand")

	mockLogger.AssertExpectations(t)
}

func TestCommandBus_Execute_Success(t *testing.T) {
	mockLogger := new(MockSimpleLogger)
	mockLogger.On("Info", mock.Anything).Return()

	bus := NewCommandBus(mockLogger)
	handler := new(MockCommandHandler)
	ctx := helpers.TestContext(t)

	cmd := &TestCommand{Value: "test"}

	// Register handler
	bus.Register(&TestCommand{}, handler)

	// Setup handler expectation
	handler.On("Handle", ctx, cmd).Return(nil)

	// When
	err := bus.Execute(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)
	handler.AssertExpectations(t)
	mockLogger.AssertExpectations(t)
}

func TestCommandBus_Execute_HandlerError(t *testing.T) {
	mockLogger := new(MockSimpleLogger)
	mockLogger.On("Info", mock.Anything).Return()

	bus := NewCommandBus(mockLogger)
	handler := new(MockCommandHandler)
	ctx := helpers.TestContext(t)

	cmd := &TestCommand{Value: "test"}

	// Register handler
	bus.Register(&TestCommand{}, handler)

	// Setup handler to return error
	expectedErr := errors.New("handler error")
	handler.On("Handle", ctx, cmd).Return(expectedErr)

	// When
	err := bus.Execute(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	assert.Equal(t, expectedErr, err)
	handler.AssertExpectations(t)
	mockLogger.AssertExpectations(t)
}

func TestCommandBus_Execute_HandlerNotFound(t *testing.T) {
	mockLogger := new(MockSimpleLogger)
	mockLogger.On("Error", mock.Anything).Return()

	bus := NewCommandBus(mockLogger)
	ctx := helpers.TestContext(t)

	cmd := &TestCommand{Value: "test"}

	// When (没有注册handler)
	err := bus.Execute(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertContains(t, err.Error(), "未找到命令处理器")
	mockLogger.AssertExpectations(t)
}

func TestCommandBus_GetRegisteredCommands_Empty(t *testing.T) {
	mockLogger := new(MockSimpleLogger)

	bus := NewCommandBus(mockLogger)

	// When
	commands := bus.GetRegisteredCommands()

	// Then
	assert.Equal(t, 0, len(commands))
}

func TestCommandBus_GetRegisteredCommands_Multiple(t *testing.T) {
	mockLogger := new(MockSimpleLogger)
	mockLogger.On("Info", mock.Anything).Return()

	bus := NewCommandBus(mockLogger)
	handler1 := new(MockCommandHandler)
	handler2 := new(MockCommandHandler)

	// Register multiple handlers
	bus.Register(&TestCommand{}, handler1)
	bus.Register(&AuthenticateUserCommand{}, handler2)

	// When
	commands := bus.GetRegisteredCommands()

	// Then
	assert.Equal(t, 2, len(commands))
	mockLogger.AssertExpectations(t)
}
