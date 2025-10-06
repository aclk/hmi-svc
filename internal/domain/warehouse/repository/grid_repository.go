package repository

import (
	"context"

	"go-backend/internal/domain/warehouse/entity"
)

// GridRepository 库位仓储接口
type GridRepository interface {
	// FindByID 根据ID查找库位
	FindByID(ctx context.Context, id uint) (*entity.Grid, error)

	// FindByCode 根据库位编码查找
	FindByCode(ctx context.Context, gridCode string) (*entity.Grid, error)

	// FindByTrayCode 根据托盘编码查找库位
	FindByTrayCode(ctx context.Context, trayCode string) (*entity.Grid, error)

	// FindByItemCode 根据物料编码查找库位列表
	FindByItemCode(ctx context.Context, itemCode string) ([]*entity.Grid, error)

	// FindByZone 根据区域查找库位列表
	FindByZone(ctx context.Context, zone string) ([]*entity.Grid, error)

	// FindByStatus 根据状态查找库位列表
	FindByStatus(ctx context.Context, status string) ([]*entity.Grid, error)

	// FindAvailable 查找可用库位
	FindAvailable(ctx context.Context, requiredCapacity int) ([]*entity.Grid, error)

	// List 分页查询库位列表
	List(ctx context.Context, offset, limit int) ([]*entity.Grid, int64, error)

	// Save 保存库位
	Save(ctx context.Context, grid *entity.Grid) error

	// Update 更新库位
	Update(ctx context.Context, grid *entity.Grid) error

	// Delete 删除库位
	Delete(ctx context.Context, id uint) error

	// UpdateQuantity 更新库位数量
	UpdateQuantity(ctx context.Context, gridCode string, deltaQuantity int) error

	// UpdateStatus 更新库位状态
	UpdateStatus(ctx context.Context, gridCode string, status string) error

	// ClearGrid 清空库位
	ClearGrid(ctx context.Context, gridCode string) error
}
