package mocks

import (
	"context"
	"time"

	"github.com/stretchr/testify/mock"

	"go-backend/internal/domain/core/entity"
)

// MockOperationLogRepository is a mock implementation of OperationLogRepository
type MockOperationLogRepository struct {
	mock.Mock
}

func (m *MockOperationLogRepository) Create(ctx context.Context, log *entity.OperationLog) error {
	args := m.Called(ctx, log)
	return args.Error(0)
}

func (m *MockOperationLogRepository) Update(ctx context.Context, log *entity.OperationLog) error {
	args := m.Called(ctx, log)
	return args.Error(0)
}

func (m *MockOperationLogRepository) FindByID(ctx context.Context, id uint) (*entity.OperationLog, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.OperationLog), args.Error(1)
}

func (m *MockOperationLogRepository) List(ctx context.Context, offset, limit int) ([]*entity.OperationLog, int64, error) {
	args := m.Called(ctx, offset, limit)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*entity.OperationLog), args.Get(1).(int64), args.Error(2)
}

func (m *MockOperationLogRepository) FindByUsername(ctx context.Context, username string, offset, limit int) ([]*entity.OperationLog, int64, error) {
	args := m.Called(ctx, username, offset, limit)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*entity.OperationLog), args.Get(1).(int64), args.Error(2)
}

func (m *MockOperationLogRepository) FindByOperationType(ctx context.Context, operationType entity.OperationType, offset, limit int) ([]*entity.OperationLog, int64, error) {
	args := m.Called(ctx, operationType, offset, limit)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*entity.OperationLog), args.Get(1).(int64), args.Error(2)
}

func (m *MockOperationLogRepository) Save(ctx context.Context, log *entity.OperationLog) error {
	args := m.Called(ctx, log)
	return args.Error(0)
}

func (m *MockOperationLogRepository) ListByUser(ctx context.Context, username string, offset, limit int) ([]*entity.OperationLog, int64, error) {
	args := m.Called(ctx, username, offset, limit)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*entity.OperationLog), args.Get(1).(int64), args.Error(2)
}

func (m *MockOperationLogRepository) ListByType(ctx context.Context, operationType entity.OperationType, offset, limit int) ([]*entity.OperationLog, int64, error) {
	args := m.Called(ctx, operationType, offset, limit)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*entity.OperationLog), args.Get(1).(int64), args.Error(2)
}

func (m *MockOperationLogRepository) ListByDateRange(ctx context.Context, startDate, endDate time.Time, offset, limit int) ([]*entity.OperationLog, int64, error) {
	args := m.Called(ctx, startDate, endDate, offset, limit)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*entity.OperationLog), args.Get(1).(int64), args.Error(2)
}

func (m *MockOperationLogRepository) CleanupOldLogs(ctx context.Context, daysOld int) error {
	args := m.Called(ctx, daysOld)
	return args.Error(0)
}

func (m *MockOperationLogRepository) CountByStatus(ctx context.Context, status entity.OperationStatus) (int64, error) {
	args := m.Called(ctx, status)
	return args.Get(0).(int64), args.Error(1)
}
