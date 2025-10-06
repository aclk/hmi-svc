package repository

import (
	"context"

	"go-backend/internal/domain/wms/entity"
)

// HostInstructionRepository 主机指令仓储接口
type HostInstructionRepository interface {
	// FindByID 根据ID查找指令
	FindByID(ctx context.Context, id uint) (*entity.HostInstruction, error)

	// FindByInstructionID 根据指令ID查找
	FindByInstructionID(ctx context.Context, instructionID string) (*entity.HostInstruction, error)

	// FindByStatus 根据状态查找指令列表
	FindByStatus(ctx context.Context, status entity.InstructionStatus) ([]*entity.HostInstruction, error)

	// FindPending 查找待执行的指令（按优先级排序）
	FindPending(ctx context.Context, limit int) ([]*entity.HostInstruction, error)

	// FindByTrayCode 根据托盘编码查找指令
	FindByTrayCode(ctx context.Context, trayCode string) ([]*entity.HostInstruction, error)

	// FindByExportID 根据出口ID查找指令
	FindByExportID(ctx context.Context, exportID int) ([]*entity.HostInstruction, error)

	// List 分页查询指令列表
	List(ctx context.Context, offset, limit int) ([]*entity.HostInstruction, int64, error)

	// ListByType 根据类型分页查询
	ListByType(ctx context.Context, instructionType entity.InstructionType, offset, limit int) ([]*entity.HostInstruction, int64, error)

	// Save 保存指令
	Save(ctx context.Context, instruction *entity.HostInstruction) error

	// Update 更新指令
	Update(ctx context.Context, instruction *entity.HostInstruction) error

	// Delete 删除指令
	Delete(ctx context.Context, id uint) error

	// UpdateStatus 更新指令状态
	UpdateStatus(ctx context.Context, instructionID string, status entity.InstructionStatus) error

	// UpdateProgress 更新指令进度
	UpdateProgress(ctx context.Context, instructionID string, progress int) error

	// CountByStatus 统计各状态的指令数量
	CountByStatus(ctx context.Context, status entity.InstructionStatus) (int64, error)

	// CleanupOldInstructions 清理旧指令
	CleanupOldInstructions(ctx context.Context, daysOld int) error
}
