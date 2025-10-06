package mocks

import (
	"context"

	"github.com/stretchr/testify/mock"

	"go-backend/internal/domain/plc/entity"
)

// MockPLCTagRepository PLC标签仓储Mock
type MockPLCTagRepository struct {
	mock.Mock
}

func (m *MockPLCTagRepository) FindByID(ctx context.Context, id uint) (*entity.PLCTag, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.PLCTag), args.Error(1)
}

func (m *MockPLCTagRepository) FindByTagName(ctx context.Context, tagName string) (*entity.PLCTag, error) {
	args := m.Called(ctx, tagName)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.PLCTag), args.Error(1)
}

func (m *MockPLCTagRepository) FindByCategory(ctx context.Context, category string) ([]*entity.PLCTag, error) {
	args := m.Called(ctx, category)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.PLCTag), args.Error(1)
}

func (m *MockPLCTagRepository) List(ctx context.Context, offset, limit int) ([]*entity.PLCTag, int64, error) {
	args := m.Called(ctx, offset, limit)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*entity.PLCTag), args.Get(1).(int64), args.Error(2)
}

func (m *MockPLCTagRepository) Save(ctx context.Context, tag *entity.PLCTag) error {
	args := m.Called(ctx, tag)
	return args.Error(0)
}

func (m *MockPLCTagRepository) Update(ctx context.Context, tag *entity.PLCTag) error {
	args := m.Called(ctx, tag)
	return args.Error(0)
}

func (m *MockPLCTagRepository) Delete(ctx context.Context, id uint) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockPLCTagRepository) FindByPLCIP(ctx context.Context, plcIP string) ([]*entity.PLCTag, error) {
	args := m.Called(ctx, plcIP)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.PLCTag), args.Error(1)
}

func (m *MockPLCTagRepository) FindActiveByPLCIP(ctx context.Context, plcIP string) ([]*entity.PLCTag, error) {
	args := m.Called(ctx, plcIP)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.PLCTag), args.Error(1)
}

func (m *MockPLCTagRepository) FindByGroup(ctx context.Context, group string) ([]*entity.PLCTag, error) {
	args := m.Called(ctx, group)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.PLCTag), args.Error(1)
}

func (m *MockPLCTagRepository) FindEnabled(ctx context.Context) ([]*entity.PLCTag, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.PLCTag), args.Error(1)
}

func (m *MockPLCTagRepository) Enable(ctx context.Context, id uint) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockPLCTagRepository) Disable(ctx context.Context, id uint) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}
