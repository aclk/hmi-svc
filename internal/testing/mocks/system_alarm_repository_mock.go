package mocks

import (
	"context"

	"github.com/stretchr/testify/mock"

	"go-backend/internal/domain/core/entity"
)

// MockSystemAlarmRepository is a mock implementation of SystemAlarmRepository
type MockSystemAlarmRepository struct {
	mock.Mock
}

func (m *MockSystemAlarmRepository) FindByID(ctx context.Context, id uint) (*entity.SystemAlarm, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.SystemAlarm), args.Error(1)
}

func (m *MockSystemAlarmRepository) FindByCode(ctx context.Context, alarmCode string) ([]*entity.SystemAlarm, error) {
	args := m.Called(ctx, alarmCode)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.SystemAlarm), args.Error(1)
}

func (m *MockSystemAlarmRepository) FindByStatus(ctx context.Context, status entity.AlarmStatus) ([]*entity.SystemAlarm, error) {
	args := m.Called(ctx, status)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.SystemAlarm), args.Error(1)
}

func (m *MockSystemAlarmRepository) FindByLevel(ctx context.Context, level entity.AlarmLevel) ([]*entity.SystemAlarm, error) {
	args := m.Called(ctx, level)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.SystemAlarm), args.Error(1)
}

func (m *MockSystemAlarmRepository) FindUnacknowledged(ctx context.Context) ([]*entity.SystemAlarm, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.SystemAlarm), args.Error(1)
}

func (m *MockSystemAlarmRepository) List(ctx context.Context) ([]*entity.SystemAlarm, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.SystemAlarm), args.Error(1)
}

func (m *MockSystemAlarmRepository) Save(ctx context.Context, alarm *entity.SystemAlarm) error {
	args := m.Called(ctx, alarm)
	return args.Error(0)
}

func (m *MockSystemAlarmRepository) Update(ctx context.Context, alarm *entity.SystemAlarm) error {
	args := m.Called(ctx, alarm)
	return args.Error(0)
}

func (m *MockSystemAlarmRepository) Delete(ctx context.Context, id uint) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}
