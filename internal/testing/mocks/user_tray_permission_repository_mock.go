package mocks

import (
	"context"

	"github.com/stretchr/testify/mock"

	"go-backend/internal/domain/core/entity"
)

// MockUserTrayPermissionRepository is a mock implementation of UserTrayPermissionRepository
type MockUserTrayPermissionRepository struct {
	mock.Mock
}

func (m *MockUserTrayPermissionRepository) FindByUserID(ctx context.Context, userID uint) ([]*entity.UserTrayPermission, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.UserTrayPermission), args.Error(1)
}

func (m *MockUserTrayPermissionRepository) FindByUserAndTray(ctx context.Context, userID uint, trayCode string) (*entity.UserTrayPermission, error) {
	args := m.Called(ctx, userID, trayCode)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.UserTrayPermission), args.Error(1)
}

func (m *MockUserTrayPermissionRepository) Save(ctx context.Context, permission *entity.UserTrayPermission) error {
	args := m.Called(ctx, permission)
	return args.Error(0)
}

func (m *MockUserTrayPermissionRepository) Delete(ctx context.Context, id uint) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockUserTrayPermissionRepository) DeleteByUserID(ctx context.Context, userID uint) error {
	args := m.Called(ctx, userID)
	return args.Error(0)
}
