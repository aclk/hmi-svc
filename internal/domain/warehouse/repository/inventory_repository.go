package repository

import (
	"context"

	"go-backend/internal/domain/warehouse/entity"
)

// InventoryRepository 库存仓储接口
type InventoryRepository interface {
	// FindByID 根据ID查找库存
	FindByID(ctx context.Context, id uint) (*entity.Inventory, error)

	// FindByItemCode 根据物料编码查找库存
	FindByItemCode(ctx context.Context, itemCode string) (*entity.Inventory, error)

	// FindByGridCode 根据库位编码查找库存列表
	FindByGridCode(ctx context.Context, gridCode string) ([]*entity.Inventory, error)

	// FindByTrayCode 根据托盘编码查找库存列表
	FindByTrayCode(ctx context.Context, trayCode string) ([]*entity.Inventory, error)

	// FindByBatchNumber 根据批次号查找库存列表
	FindByBatchNumber(ctx context.Context, batchNumber string) ([]*entity.Inventory, error)

	// FindByZone 根据区域查找库存列表
	FindByZone(ctx context.Context, zone string) ([]*entity.Inventory, error)

	// FindLowStock 查找低库存列表
	FindLowStock(ctx context.Context) ([]*entity.Inventory, error)

	// FindExpired 查找过期库存列表
	FindExpired(ctx context.Context) ([]*entity.Inventory, error)

	// List 分页查询库存列表
	List(ctx context.Context, offset, limit int) ([]*entity.Inventory, int64, error)

	// Save 保存库存
	Save(ctx context.Context, inventory *entity.Inventory) error

	// Update 更新库存
	Update(ctx context.Context, inventory *entity.Inventory) error

	// Delete 删除库存
	Delete(ctx context.Context, id uint) error

	// UpdateQuantity 更新库存数量
	UpdateQuantity(ctx context.Context, itemCode string, gridCode string, deltaQuantity int) error

	// Reserve 预留库存
	Reserve(ctx context.Context, itemCode string, quantity int) error

	// Release 释放预留库存
	Release(ctx context.Context, itemCode string, quantity int) error
}
