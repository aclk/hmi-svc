package repository

import (
	"context"

	"go-backend/internal/domain/warehouse/entity"
)

// PLCTaskRepository PLC任务仓储接口
type PLCTaskRepository interface {
	// FindByID 根据ID查找任务
	FindByID(ctx context.Context, id uint) (*entity.PLCTask, error)

	// FindByTaskID 根据任务ID查找
	FindByTaskID(ctx context.Context, taskID string) (*entity.PLCTask, error)

	// FindByStatus 根据状态查找任务列表
	FindByStatus(ctx context.Context, status entity.PLCTaskStatus) ([]*entity.PLCTask, error)

	// FindPending 查找待执行的任务（按优先级排序）
	FindPending(ctx context.Context, limit int) ([]*entity.PLCTask, error)

	// FindByTrayCode 根据托盘编码查找任务
	FindByTrayCode(ctx context.Context, trayCode string) ([]*entity.PLCTask, error)

	// List 分页查询任务列表
	List(ctx context.Context, offset, limit int) ([]*entity.PLCTask, int64, error)

	// Save 保存任务
	Save(ctx context.Context, task *entity.PLCTask) error

	// Update 更新任务
	Update(ctx context.Context, task *entity.PLCTask) error

	// Delete 删除任务
	Delete(ctx context.Context, id uint) error

	// UpdateStatus 更新任务状态
	UpdateStatus(ctx context.Context, taskID string, status entity.PLCTaskStatus) error

	// UpdateProgress 更新任务进度
	UpdateProgress(ctx context.Context, taskID string, progress int) error

	// CountByStatus 统计各状态的任务数量
	CountByStatus(ctx context.Context, status entity.PLCTaskStatus) (int64, error)

	// CleanupOldTasks 清理旧任务
	CleanupOldTasks(ctx context.Context, daysOld int) error
}
