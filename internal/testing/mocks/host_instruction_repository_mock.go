package mocks

import (
	"context"

	"github.com/stretchr/testify/mock"

	"go-backend/internal/domain/wms/entity"
)

// MockHostInstructionRepository 主机指令仓储Mock
type MockHostInstructionRepository struct {
	mock.Mock
}

func (m *MockHostInstructionRepository) FindByID(ctx context.Context, id uint) (*entity.HostInstruction, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.HostInstruction), args.Error(1)
}

func (m *MockHostInstructionRepository) FindByInstructionID(ctx context.Context, instructionID string) (*entity.HostInstruction, error) {
	args := m.Called(ctx, instructionID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.HostInstruction), args.Error(1)
}

func (m *MockHostInstructionRepository) FindByStatus(ctx context.Context, status entity.InstructionStatus) ([]*entity.HostInstruction, error) {
	args := m.Called(ctx, status)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.HostInstruction), args.Error(1)
}

func (m *MockHostInstructionRepository) FindPending(ctx context.Context, limit int) ([]*entity.HostInstruction, error) {
	args := m.Called(ctx, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.HostInstruction), args.Error(1)
}

func (m *MockHostInstructionRepository) FindByTrayCode(ctx context.Context, trayCode string) ([]*entity.HostInstruction, error) {
	args := m.Called(ctx, trayCode)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.HostInstruction), args.Error(1)
}

func (m *MockHostInstructionRepository) FindByExportID(ctx context.Context, exportID int) ([]*entity.HostInstruction, error) {
	args := m.Called(ctx, exportID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.HostInstruction), args.Error(1)
}

func (m *MockHostInstructionRepository) List(ctx context.Context, offset, limit int) ([]*entity.HostInstruction, int64, error) {
	args := m.Called(ctx, offset, limit)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*entity.HostInstruction), args.Get(1).(int64), args.Error(2)
}

func (m *MockHostInstructionRepository) ListByType(ctx context.Context, instructionType entity.InstructionType, offset, limit int) ([]*entity.HostInstruction, int64, error) {
	args := m.Called(ctx, instructionType, offset, limit)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*entity.HostInstruction), args.Get(1).(int64), args.Error(2)
}

func (m *MockHostInstructionRepository) Save(ctx context.Context, instruction *entity.HostInstruction) error {
	args := m.Called(ctx, instruction)
	return args.Error(0)
}

func (m *MockHostInstructionRepository) Update(ctx context.Context, instruction *entity.HostInstruction) error {
	args := m.Called(ctx, instruction)
	return args.Error(0)
}

func (m *MockHostInstructionRepository) Delete(ctx context.Context, id uint) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockHostInstructionRepository) UpdateStatus(ctx context.Context, instructionID string, status entity.InstructionStatus) error {
	args := m.Called(ctx, instructionID, status)
	return args.Error(0)
}

func (m *MockHostInstructionRepository) UpdateProgress(ctx context.Context, instructionID string, progress int) error {
	args := m.Called(ctx, instructionID, progress)
	return args.Error(0)
}

func (m *MockHostInstructionRepository) CountByStatus(ctx context.Context, status entity.InstructionStatus) (int64, error) {
	args := m.Called(ctx, status)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockHostInstructionRepository) CleanupOldInstructions(ctx context.Context, daysOld int) error {
	args := m.Called(ctx, daysOld)
	return args.Error(0)
}
