package gorm

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"go-backend/internal/domain/core/entity"
	"go-backend/internal/domain/core/repository"
)

// OperationLogRepositoryImpl GORM实现的操作日志仓储
type OperationLogRepositoryImpl struct {
	db *gorm.DB
}

// NewOperationLogRepository 创建操作日志仓储实现
func NewOperationLogRepository(db *gorm.DB) repository.OperationLogRepository {
	return &OperationLogRepositoryImpl{db: db}
}

// Save 保存操作日志
func (r *OperationLogRepositoryImpl) Save(ctx context.Context, log *entity.OperationLog) error {
	err := r.db.WithContext(ctx).Create(log).Error
	if err != nil {
		return fmt.Errorf("保存操作日志失败: %w", err)
	}
	return nil
}

// FindByID 根据ID查找日志
func (r *OperationLogRepositoryImpl) FindByID(ctx context.Context, id uint) (*entity.OperationLog, error) {
	var log entity.OperationLog
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&log).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("查询操作日志失败: %w", err)
	}
	return &log, nil
}

// List 分页查询日志列表
func (r *OperationLogRepositoryImpl) List(ctx context.Context, offset, limit int) ([]*entity.OperationLog, int64, error) {
	var logs []*entity.OperationLog
	var total int64

	err := r.db.WithContext(ctx).Model(&entity.OperationLog{}).Count(&total).Error
	if err != nil {
		return nil, 0, fmt.Errorf("统计日志总数失败: %w", err)
	}

	err = r.db.WithContext(ctx).
		Order("started_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&logs).Error
	if err != nil {
		return nil, 0, fmt.Errorf("查询日志列表失败: %w", err)
	}

	return logs, total, nil
}

// ListByUser 根据用户查询日志
func (r *OperationLogRepositoryImpl) ListByUser(ctx context.Context, username string, offset, limit int) ([]*entity.OperationLog, int64, error) {
	var logs []*entity.OperationLog
	var total int64

	query := r.db.WithContext(ctx).Where("username = ?", username)

	err := query.Model(&entity.OperationLog{}).Count(&total).Error
	if err != nil {
		return nil, 0, fmt.Errorf("统计用户日志总数失败: %w", err)
	}

	err = query.
		Order("started_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&logs).Error
	if err != nil {
		return nil, 0, fmt.Errorf("查询用户日志失败: %w", err)
	}

	return logs, total, nil
}

// ListByType 根据操作类型查询日志
func (r *OperationLogRepositoryImpl) ListByType(ctx context.Context, operationType entity.OperationType, offset, limit int) ([]*entity.OperationLog, int64, error) {
	var logs []*entity.OperationLog
	var total int64

	query := r.db.WithContext(ctx).Where("operation_type = ?", operationType)

	err := query.Model(&entity.OperationLog{}).Count(&total).Error
	if err != nil {
		return nil, 0, fmt.Errorf("统计类型日志总数失败: %w", err)
	}

	err = query.
		Order("started_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&logs).Error
	if err != nil {
		return nil, 0, fmt.Errorf("查询类型日志失败: %w", err)
	}

	return logs, total, nil
}

// ListByDateRange 根据日期范围查询日志
func (r *OperationLogRepositoryImpl) ListByDateRange(ctx context.Context, startDate, endDate time.Time, offset, limit int) ([]*entity.OperationLog, int64, error) {
	var logs []*entity.OperationLog
	var total int64

	query := r.db.WithContext(ctx).
		Where("started_at >= ? AND started_at <= ?", startDate, endDate)

	err := query.Model(&entity.OperationLog{}).Count(&total).Error
	if err != nil {
		return nil, 0, fmt.Errorf("统计日期范围日志总数失败: %w", err)
	}

	err = query.
		Order("started_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&logs).Error
	if err != nil {
		return nil, 0, fmt.Errorf("查询日期范围日志失败: %w", err)
	}

	return logs, total, nil
}

// CleanupOldLogs 清理旧日志
func (r *OperationLogRepositoryImpl) CleanupOldLogs(ctx context.Context, daysOld int) error {
	cutoffTime := time.Now().AddDate(0, 0, -daysOld)
	err := r.db.WithContext(ctx).
		Where("started_at < ?", cutoffTime).
		Delete(&entity.OperationLog{}).Error
	if err != nil {
		return fmt.Errorf("清理旧日志失败: %w", err)
	}
	return nil
}

// CountByStatus 统计操作状态
func (r *OperationLogRepositoryImpl) CountByStatus(ctx context.Context, status entity.OperationStatus) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&entity.OperationLog{}).
		Where("status = ?", status).
		Count(&count).Error
	if err != nil {
		return 0, fmt.Errorf("统计操作状态失败: %w", err)
	}
	return count, nil
}
