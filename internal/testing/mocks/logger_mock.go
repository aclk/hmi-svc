package mocks

import (
	"context"

	"github.com/stretchr/testify/mock"

	"go-backend/internal/infrastructure/logging"
)

// MockLogger is a mock implementation of logging.Logger
type MockLogger struct {
	mock.Mock
}

func (m *MockLogger) Debug(ctx context.Context, msg string, fields ...interface{}) {
	m.Called(ctx, msg, fields)
}

func (m *MockLogger) Info(ctx context.Context, msg string, fields ...interface{}) {
	m.Called(ctx, msg, fields)
}

func (m *MockLogger) Warn(ctx context.Context, msg string, fields ...interface{}) {
	m.Called(ctx, msg, fields)
}

func (m *MockLogger) Error(ctx context.Context, msg string, err error, fields ...interface{}) {
	m.Called(ctx, msg, err, fields)
}

func (m *MockLogger) Fatal(ctx context.Context, msg string, err error, fields ...interface{}) {
	m.Called(ctx, msg, err, fields)
}

func (m *MockLogger) WithFields(fields map[string]interface{}) logging.Logger {
	m.Called(fields)
	return m
}

func (m *MockLogger) WithContext(ctx context.Context) logging.Logger {
	m.Called(ctx)
	return m
}
