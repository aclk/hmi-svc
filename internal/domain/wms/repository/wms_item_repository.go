package repository

import (
	"context"

	"go-backend/internal/domain/wms/entity"
)

// WMSItemRepository WMS物料仓储接口
type WMSItemRepository interface {
	// FindByID 根据ID查找物料
	FindByID(ctx context.Context, id uint) (*entity.WMSItem, error)

	// FindByItemCode 根据物料编码查找
	FindByItemCode(ctx context.Context, itemCode string) (*entity.WMSItem, error)

	// FindByTrayCode 根据托盘编码查找物料
	FindByTrayCode(ctx context.Context, trayCode string) ([]*entity.WMSItem, error)

	// FindByBatchNo 根据批次号查找
	FindByBatchNo(ctx context.Context, batchNo string) ([]*entity.WMSItem, error)

	// List 获取所有物料
	List(ctx context.Context, offset, limit int) ([]*entity.WMSItem, int64, error)

	// Save 保存物料
	Save(ctx context.Context, item *entity.WMSItem) error

	// Update 更新物料
	Update(ctx context.Context, item *entity.WMSItem) error

	// Delete 删除物料
	Delete(ctx context.Context, id uint) error

	// DeleteByTrayCode 删除托盘的所有物料
	DeleteByTrayCode(ctx context.Context, trayCode string) error

	// GetTotalQuantity 获取物料总数量
	GetTotalQuantity(ctx context.Context, itemCode string) (float64, error)
}
