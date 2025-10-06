package mocks

import (
	"context"

	"github.com/stretchr/testify/mock"

	"go-backend/internal/domain/core/entity"
)

// MockSystemSettingRepository is a mock implementation of SystemSettingRepository
type MockSystemSettingRepository struct {
	mock.Mock
}

func (m *MockSystemSettingRepository) FindByKey(ctx context.Context, settingKey string) (*entity.SystemSetting, error) {
	args := m.Called(ctx, settingKey)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.SystemSetting), args.Error(1)
}

func (m *MockSystemSettingRepository) FindByCategory(ctx context.Context, category string) ([]*entity.SystemSetting, error) {
	args := m.Called(ctx, category)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.SystemSetting), args.Error(1)
}

func (m *MockSystemSettingRepository) List(ctx context.Context) ([]*entity.SystemSetting, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.SystemSetting), args.Error(1)
}

func (m *MockSystemSettingRepository) Save(ctx context.Context, setting *entity.SystemSetting) error {
	args := m.Called(ctx, setting)
	return args.Error(0)
}

func (m *MockSystemSettingRepository) Update(ctx context.Context, setting *entity.SystemSetting) error {
	args := m.Called(ctx, setting)
	return args.Error(0)
}

func (m *MockSystemSettingRepository) Delete(ctx context.Context, settingKey string) error {
	args := m.Called(ctx, settingKey)
	return args.Error(0)
}
