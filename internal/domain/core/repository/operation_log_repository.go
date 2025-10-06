package repository

import (
	"context"
	"time"

	"go-backend/internal/domain/core/entity"
)

// OperationLogRepository 操作日志仓储接口
type OperationLogRepository interface {
	// Save 保存操作日志
	Save(ctx context.Context, log *entity.OperationLog) error

	// FindByID 根据ID查找日志
	FindByID(ctx context.Context, id uint) (*entity.OperationLog, error)

	// List 分页查询日志列表
	List(ctx context.Context, offset, limit int) ([]*entity.OperationLog, int64, error)

	// ListByUser 根据用户查询日志
	ListByUser(ctx context.Context, username string, offset, limit int) ([]*entity.OperationLog, int64, error)

	// ListByType 根据操作类型查询日志
	ListByType(ctx context.Context, operationType entity.OperationType, offset, limit int) ([]*entity.OperationLog, int64, error)

	// ListByDateRange 根据日期范围查询日志
	ListByDateRange(ctx context.Context, startDate, endDate time.Time, offset, limit int) ([]*entity.OperationLog, int64, error)

	// CleanupOldLogs 清理旧日志
	CleanupOldLogs(ctx context.Context, daysOld int) error

	// CountByStatus 统计操作状态
	CountByStatus(ctx context.Context, status entity.OperationStatus) (int64, error)
}
