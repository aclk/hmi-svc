package gorm

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"go-backend/internal/domain/warehouse/entity"
	"go-backend/internal/domain/warehouse/repository"
)

// PLCTaskRepositoryImpl GORM实现的PLC任务仓储
type PLCTaskRepositoryImpl struct {
	db *gorm.DB
}

// NewPLCTaskRepository 创建PLC任务仓储实现
func NewPLCTaskRepository(db *gorm.DB) repository.PLCTaskRepository {
	return &PLCTaskRepositoryImpl{db: db}
}

// FindByID 根据ID查找任务
func (r *PLCTaskRepositoryImpl) FindByID(ctx context.Context, id uint) (*entity.PLCTask, error) {
	var task entity.PLCTask
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&task).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("查询PLC任务失败: %w", err)
	}
	return &task, nil
}

// FindByTaskID 根据任务ID查找
func (r *PLCTaskRepositoryImpl) FindByTaskID(ctx context.Context, taskID string) (*entity.PLCTask, error) {
	var task entity.PLCTask
	err := r.db.WithContext(ctx).Where("task_id = ?", taskID).First(&task).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("查询PLC任务失败: %w", err)
	}
	return &task, nil
}

// FindByStatus 根据状态查找任务列表
func (r *PLCTaskRepositoryImpl) FindByStatus(ctx context.Context, status entity.PLCTaskStatus) ([]*entity.PLCTask, error) {
	var tasks []*entity.PLCTask
	err := r.db.WithContext(ctx).
		Where("status = ?", status).
		Order("priority DESC, created_at ASC").
		Find(&tasks).Error
	if err != nil {
		return nil, fmt.Errorf("查询PLC任务列表失败: %w", err)
	}
	return tasks, nil
}

// FindPending 查找待执行的任务（按优先级排序）
func (r *PLCTaskRepositoryImpl) FindPending(ctx context.Context, limit int) ([]*entity.PLCTask, error) {
	var tasks []*entity.PLCTask
	err := r.db.WithContext(ctx).
		Where("status IN ?", []entity.PLCTaskStatus{
			entity.PLCTaskStatusPending,
			entity.PLCTaskStatusQueued,
		}).
		Order("priority DESC, created_at ASC").
		Limit(limit).
		Find(&tasks).Error
	if err != nil {
		return nil, fmt.Errorf("查询待执行PLC任务失败: %w", err)
	}
	return tasks, nil
}

// FindByTrayCode 根据托盘编码查找任务
func (r *PLCTaskRepositoryImpl) FindByTrayCode(ctx context.Context, trayCode string) ([]*entity.PLCTask, error) {
	var tasks []*entity.PLCTask
	err := r.db.WithContext(ctx).
		Where("tray_code = ?", trayCode).
		Order("created_at DESC").
		Find(&tasks).Error
	if err != nil {
		return nil, fmt.Errorf("查询托盘PLC任务失败: %w", err)
	}
	return tasks, nil
}

// List 分页查询任务列表
func (r *PLCTaskRepositoryImpl) List(ctx context.Context, offset, limit int) ([]*entity.PLCTask, int64, error) {
	var tasks []*entity.PLCTask
	var total int64

	err := r.db.WithContext(ctx).Model(&entity.PLCTask{}).Count(&total).Error
	if err != nil {
		return nil, 0, fmt.Errorf("统计PLC任务总数失败: %w", err)
	}

	err = r.db.WithContext(ctx).
		Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&tasks).Error
	if err != nil {
		return nil, 0, fmt.Errorf("查询PLC任务列表失败: %w", err)
	}

	return tasks, total, nil
}

// Save 保存任务
func (r *PLCTaskRepositoryImpl) Save(ctx context.Context, task *entity.PLCTask) error {
	err := r.db.WithContext(ctx).Create(task).Error
	if err != nil {
		return fmt.Errorf("保存PLC任务失败: %w", err)
	}
	return nil
}

// Update 更新任务
func (r *PLCTaskRepositoryImpl) Update(ctx context.Context, task *entity.PLCTask) error {
	err := r.db.WithContext(ctx).Save(task).Error
	if err != nil {
		return fmt.Errorf("更新PLC任务失败: %w", err)
	}
	return nil
}

// Delete 删除任务
func (r *PLCTaskRepositoryImpl) Delete(ctx context.Context, id uint) error {
	err := r.db.WithContext(ctx).Delete(&entity.PLCTask{}, id).Error
	if err != nil {
		return fmt.Errorf("删除PLC任务失败: %w", err)
	}
	return nil
}

// UpdateStatus 更新任务状态
func (r *PLCTaskRepositoryImpl) UpdateStatus(ctx context.Context, taskID string, status entity.PLCTaskStatus) error {
	err := r.db.WithContext(ctx).Model(&entity.PLCTask{}).
		Where("task_id = ?", taskID).
		Update("status", status).Error
	if err != nil {
		return fmt.Errorf("更新PLC任务状态失败: %w", err)
	}
	return nil
}

// UpdateProgress 更新任务进度
func (r *PLCTaskRepositoryImpl) UpdateProgress(ctx context.Context, taskID string, progress int) error {
	err := r.db.WithContext(ctx).Model(&entity.PLCTask{}).
		Where("task_id = ?", taskID).
		Update("progress", progress).Error
	if err != nil {
		return fmt.Errorf("更新PLC任务进度失败: %w", err)
	}
	return nil
}

// CountByStatus 统计各状态的任务数量
func (r *PLCTaskRepositoryImpl) CountByStatus(ctx context.Context, status entity.PLCTaskStatus) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&entity.PLCTask{}).
		Where("status = ?", status).
		Count(&count).Error
	if err != nil {
		return 0, fmt.Errorf("统计PLC任务数量失败: %w", err)
	}
	return count, nil
}

// CleanupOldTasks 清理旧任务
func (r *PLCTaskRepositoryImpl) CleanupOldTasks(ctx context.Context, daysOld int) error {
	cutoffTime := time.Now().AddDate(0, 0, -daysOld)
	err := r.db.WithContext(ctx).
		Where("status IN ? AND completed_at < ?",
			[]entity.PLCTaskStatus{
				entity.PLCTaskStatusCompleted,
				entity.PLCTaskStatusFailed,
				entity.PLCTaskStatusCancelled,
			},
			cutoffTime,
		).
		Delete(&entity.PLCTask{}).Error
	if err != nil {
		return fmt.Errorf("清理旧PLC任务失败: %w", err)
	}
	return nil
}
