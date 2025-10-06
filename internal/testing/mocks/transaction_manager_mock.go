package mocks

import (
	"context"

	"github.com/stretchr/testify/mock"
)

// MockTransactionManager is a mock implementation of TransactionManager
type MockTransactionManager struct {
	mock.Mock
}

func (m *MockTransactionManager) WithTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	args := m.Called(ctx, fn)
	if args.Get(0) != nil {
		// If a function is provided as return value, execute it
		if callback, ok := args.Get(0).(func(context.Context) error); ok {
			return callback(ctx)
		}
	}
	// Otherwise execute the provided function directly
	if fn != nil {
		return fn(ctx)
	}
	return args.Error(0)
}
