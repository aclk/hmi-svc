package gorm

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"go-backend/internal/domain/wms/entity"
	"go-backend/internal/domain/wms/repository"
)

// HostInstructionRepositoryImpl GORM实现的主机指令仓储
type HostInstructionRepositoryImpl struct {
	db *gorm.DB
}

// NewHostInstructionRepository 创建主机指令仓储实现
func NewHostInstructionRepository(db *gorm.DB) repository.HostInstructionRepository {
	return &HostInstructionRepositoryImpl{db: db}
}

// FindByID 根据ID查找指令
func (r *HostInstructionRepositoryImpl) FindByID(ctx context.Context, id uint) (*entity.HostInstruction, error) {
	var instruction entity.HostInstruction
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&instruction).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("查询指令失败: %w", err)
	}
	return &instruction, nil
}

// FindByInstructionID 根据指令ID查找
func (r *HostInstructionRepositoryImpl) FindByInstructionID(ctx context.Context, instructionID string) (*entity.HostInstruction, error) {
	var instruction entity.HostInstruction
	err := r.db.WithContext(ctx).Where("instruction_id = ?", instructionID).First(&instruction).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("查询指令失败: %w", err)
	}
	return &instruction, nil
}

// FindByStatus 根据状态查找指令列表
func (r *HostInstructionRepositoryImpl) FindByStatus(ctx context.Context, status entity.InstructionStatus) ([]*entity.HostInstruction, error) {
	var instructions []*entity.HostInstruction
	err := r.db.WithContext(ctx).
		Where("status = ?", status).
		Order("priority DESC, created_at ASC").
		Find(&instructions).Error
	if err != nil {
		return nil, fmt.Errorf("查询指令列表失败: %w", err)
	}
	return instructions, nil
}

// FindPending 查找待执行的指令（按优先级排序）
func (r *HostInstructionRepositoryImpl) FindPending(ctx context.Context, limit int) ([]*entity.HostInstruction, error) {
	var instructions []*entity.HostInstruction
	err := r.db.WithContext(ctx).
		Where("status IN ?", []entity.InstructionStatus{
			entity.InstructionStatusPending,
			entity.InstructionStatusQueued,
		}).
		Where("is_paused = ?", false).
		Order("is_urgent DESC, priority DESC, created_at ASC").
		Limit(limit).
		Find(&instructions).Error
	if err != nil {
		return nil, fmt.Errorf("查询待执行指令失败: %w", err)
	}
	return instructions, nil
}

// FindByTrayCode 根据托盘编码查找指令
func (r *HostInstructionRepositoryImpl) FindByTrayCode(ctx context.Context, trayCode string) ([]*entity.HostInstruction, error) {
	var instructions []*entity.HostInstruction
	err := r.db.WithContext(ctx).
		Where("tray_code = ?", trayCode).
		Order("created_at DESC").
		Find(&instructions).Error
	if err != nil {
		return nil, fmt.Errorf("查询托盘指令失败: %w", err)
	}
	return instructions, nil
}

// FindByExportID 根据出口ID查找指令
func (r *HostInstructionRepositoryImpl) FindByExportID(ctx context.Context, exportID int) ([]*entity.HostInstruction, error) {
	var instructions []*entity.HostInstruction
	err := r.db.WithContext(ctx).
		Where("export_id = ?", exportID).
		Order("export_priority DESC, created_at ASC").
		Find(&instructions).Error
	if err != nil {
		return nil, fmt.Errorf("查询出口指令失败: %w", err)
	}
	return instructions, nil
}

// List 分页查询指令列表
func (r *HostInstructionRepositoryImpl) List(ctx context.Context, offset, limit int) ([]*entity.HostInstruction, int64, error) {
	var instructions []*entity.HostInstruction
	var total int64

	err := r.db.WithContext(ctx).Model(&entity.HostInstruction{}).Count(&total).Error
	if err != nil {
		return nil, 0, fmt.Errorf("统计指令总数失败: %w", err)
	}

	err = r.db.WithContext(ctx).
		Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&instructions).Error
	if err != nil {
		return nil, 0, fmt.Errorf("查询指令列表失败: %w", err)
	}

	return instructions, total, nil
}

// ListByType 根据类型分页查询
func (r *HostInstructionRepositoryImpl) ListByType(ctx context.Context, instructionType entity.InstructionType, offset, limit int) ([]*entity.HostInstruction, int64, error) {
	var instructions []*entity.HostInstruction
	var total int64

	query := r.db.WithContext(ctx).Where("instruction_type = ?", instructionType)

	err := query.Model(&entity.HostInstruction{}).Count(&total).Error
	if err != nil {
		return nil, 0, fmt.Errorf("统计指令总数失败: %w", err)
	}

	err = query.
		Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&instructions).Error
	if err != nil {
		return nil, 0, fmt.Errorf("查询指令列表失败: %w", err)
	}

	return instructions, total, nil
}

// Save 保存指令
func (r *HostInstructionRepositoryImpl) Save(ctx context.Context, instruction *entity.HostInstruction) error {
	err := r.db.WithContext(ctx).Create(instruction).Error
	if err != nil {
		return fmt.Errorf("保存指令失败: %w", err)
	}
	return nil
}

// Update 更新指令
func (r *HostInstructionRepositoryImpl) Update(ctx context.Context, instruction *entity.HostInstruction) error {
	err := r.db.WithContext(ctx).Save(instruction).Error
	if err != nil {
		return fmt.Errorf("更新指令失败: %w", err)
	}
	return nil
}

// Delete 删除指令
func (r *HostInstructionRepositoryImpl) Delete(ctx context.Context, id uint) error {
	err := r.db.WithContext(ctx).Delete(&entity.HostInstruction{}, id).Error
	if err != nil {
		return fmt.Errorf("删除指令失败: %w", err)
	}
	return nil
}

// UpdateStatus 更新指令状态
func (r *HostInstructionRepositoryImpl) UpdateStatus(ctx context.Context, instructionID string, status entity.InstructionStatus) error {
	updates := map[string]interface{}{
		"status":     status,
		"updated_at": time.Now(),
	}

	// 根据状态设置时间戳
	now := time.Now()
	switch status {
	case entity.InstructionStatusQueued:
		updates["queued_at"] = now
	case entity.InstructionStatusExecuting:
		updates["started_at"] = now
		updates["execute_progress"] = 0
	case entity.InstructionStatusCompleted, entity.InstructionStatusFailed, entity.InstructionStatusCancelled:
		updates["completed_at"] = now
		if status == entity.InstructionStatusCompleted {
			updates["execute_progress"] = 100
		}
	}

	err := r.db.WithContext(ctx).Model(&entity.HostInstruction{}).
		Where("instruction_id = ?", instructionID).
		Updates(updates).Error
	if err != nil {
		return fmt.Errorf("更新指令状态失败: %w", err)
	}
	return nil
}

// UpdateProgress 更新指令进度
func (r *HostInstructionRepositoryImpl) UpdateProgress(ctx context.Context, instructionID string, progress int) error {
	err := r.db.WithContext(ctx).Model(&entity.HostInstruction{}).
		Where("instruction_id = ?", instructionID).
		Update("execute_progress", progress).Error
	if err != nil {
		return fmt.Errorf("更新指令进度失败: %w", err)
	}
	return nil
}

// CountByStatus 统计各状态的指令数量
func (r *HostInstructionRepositoryImpl) CountByStatus(ctx context.Context, status entity.InstructionStatus) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&entity.HostInstruction{}).
		Where("status = ?", status).
		Count(&count).Error
	if err != nil {
		return 0, fmt.Errorf("统计指令数量失败: %w", err)
	}
	return count, nil
}

// CleanupOldInstructions 清理旧指令
func (r *HostInstructionRepositoryImpl) CleanupOldInstructions(ctx context.Context, daysOld int) error {
	cutoffTime := time.Now().AddDate(0, 0, -daysOld)
	err := r.db.WithContext(ctx).
		Where("status IN ? AND completed_at < ?",
			[]entity.InstructionStatus{
				entity.InstructionStatusCompleted,
				entity.InstructionStatusFailed,
				entity.InstructionStatusCancelled,
			},
			cutoffTime,
		).
		Delete(&entity.HostInstruction{}).Error
	if err != nil {
		return fmt.Errorf("清理旧指令失败: %w", err)
	}
	return nil
}
