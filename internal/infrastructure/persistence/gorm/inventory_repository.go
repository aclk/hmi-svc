package gorm

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"go-backend/internal/domain/warehouse/entity"
	"go-backend/internal/domain/warehouse/repository"
)

// InventoryRepositoryImpl GORM实现的库存仓储
type InventoryRepositoryImpl struct {
	db *gorm.DB
}

// NewInventoryRepository 创建库存仓储实现
func NewInventoryRepository(db *gorm.DB) repository.InventoryRepository {
	return &InventoryRepositoryImpl{db: db}
}

// FindByID 根据ID查找库存
func (r *InventoryRepositoryImpl) FindByID(ctx context.Context, id uint) (*entity.Inventory, error) {
	var inventory entity.Inventory
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&inventory).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("查询库存失败: %w", err)
	}
	return &inventory, nil
}

// FindByItemCode 根据物料编码查找库存
func (r *InventoryRepositoryImpl) FindByItemCode(ctx context.Context, itemCode string) (*entity.Inventory, error) {
	var inventory entity.Inventory
	err := r.db.WithContext(ctx).Where("item_code = ?", itemCode).First(&inventory).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("查询库存失败: %w", err)
	}
	return &inventory, nil
}

// FindByGridCode 根据库位编码查找库存列表
func (r *InventoryRepositoryImpl) FindByGridCode(ctx context.Context, gridCode string) ([]*entity.Inventory, error) {
	var inventories []*entity.Inventory
	err := r.db.WithContext(ctx).Where("grid_code = ?", gridCode).Find(&inventories).Error
	if err != nil {
		return nil, fmt.Errorf("查询库存列表失败: %w", err)
	}
	return inventories, nil
}

// FindByTrayCode 根据托盘编码查找库存列表
func (r *InventoryRepositoryImpl) FindByTrayCode(ctx context.Context, trayCode string) ([]*entity.Inventory, error) {
	var inventories []*entity.Inventory
	err := r.db.WithContext(ctx).Where("tray_code = ?", trayCode).Find(&inventories).Error
	if err != nil {
		return nil, fmt.Errorf("查询库存列表失败: %w", err)
	}
	return inventories, nil
}

// FindByBatchNumber 根据批次号查找库存列表
func (r *InventoryRepositoryImpl) FindByBatchNumber(ctx context.Context, batchNumber string) ([]*entity.Inventory, error) {
	var inventories []*entity.Inventory
	err := r.db.WithContext(ctx).Where("batch_number = ?", batchNumber).Find(&inventories).Error
	if err != nil {
		return nil, fmt.Errorf("查询库存列表失败: %w", err)
	}
	return inventories, nil
}

// FindByZone 根据区域查找库存列表
func (r *InventoryRepositoryImpl) FindByZone(ctx context.Context, zone string) ([]*entity.Inventory, error) {
	var inventories []*entity.Inventory
	err := r.db.WithContext(ctx).Where("zone = ?", zone).Find(&inventories).Error
	if err != nil {
		return nil, fmt.Errorf("查询库存列表失败: %w", err)
	}
	return inventories, nil
}

// FindLowStock 查找低库存列表
func (r *InventoryRepositoryImpl) FindLowStock(ctx context.Context) ([]*entity.Inventory, error) {
	var inventories []*entity.Inventory
	err := r.db.WithContext(ctx).
		Where("min_stock_level > 0 AND quantity <= min_stock_level").
		Find(&inventories).Error
	if err != nil {
		return nil, fmt.Errorf("查询低库存列表失败: %w", err)
	}
	return inventories, nil
}

// FindExpired 查找过期库存列表
func (r *InventoryRepositoryImpl) FindExpired(ctx context.Context) ([]*entity.Inventory, error) {
	var inventories []*entity.Inventory
	today := time.Now().Format("2006-01-02")
	err := r.db.WithContext(ctx).
		Where("expiry_date IS NOT NULL AND expiry_date < ?", today).
		Find(&inventories).Error
	if err != nil {
		return nil, fmt.Errorf("查询过期库存列表失败: %w", err)
	}
	return inventories, nil
}

// List 分页查询库存列表
func (r *InventoryRepositoryImpl) List(ctx context.Context, offset, limit int) ([]*entity.Inventory, int64, error) {
	var inventories []*entity.Inventory
	var total int64

	err := r.db.WithContext(ctx).Model(&entity.Inventory{}).Count(&total).Error
	if err != nil {
		return nil, 0, fmt.Errorf("统计库存总数失败: %w", err)
	}

	err = r.db.WithContext(ctx).Offset(offset).Limit(limit).Find(&inventories).Error
	if err != nil {
		return nil, 0, fmt.Errorf("查询库存列表失败: %w", err)
	}

	return inventories, total, nil
}

// Save 保存库存
func (r *InventoryRepositoryImpl) Save(ctx context.Context, inventory *entity.Inventory) error {
	err := r.db.WithContext(ctx).Create(inventory).Error
	if err != nil {
		return fmt.Errorf("保存库存失败: %w", err)
	}
	return nil
}

// Update 更新库存
func (r *InventoryRepositoryImpl) Update(ctx context.Context, inventory *entity.Inventory) error {
	err := r.db.WithContext(ctx).Save(inventory).Error
	if err != nil {
		return fmt.Errorf("更新库存失败: %w", err)
	}
	return nil
}

// Delete 删除库存
func (r *InventoryRepositoryImpl) Delete(ctx context.Context, id uint) error {
	err := r.db.WithContext(ctx).Delete(&entity.Inventory{}, id).Error
	if err != nil {
		return fmt.Errorf("删除库存失败: %w", err)
	}
	return nil
}

// UpdateQuantity 更新库存数量
func (r *InventoryRepositoryImpl) UpdateQuantity(ctx context.Context, itemCode string, gridCode string, deltaQuantity int) error {
	err := r.db.WithContext(ctx).Model(&entity.Inventory{}).
		Where("item_code = ? AND grid_code = ?", itemCode, gridCode).
		Updates(map[string]interface{}{
			"quantity":      gorm.Expr("quantity + ?", deltaQuantity),
			"available_qty": gorm.Expr("available_qty + ?", deltaQuantity),
			"updated_at":    time.Now(),
		}).Error
	if err != nil {
		return fmt.Errorf("更新库存数量失败: %w", err)
	}
	return nil
}

// Reserve 预留库存
func (r *InventoryRepositoryImpl) Reserve(ctx context.Context, itemCode string, quantity int) error {
	err := r.db.WithContext(ctx).Model(&entity.Inventory{}).
		Where("item_code = ? AND available_qty >= ?", itemCode, quantity).
		Updates(map[string]interface{}{
			"available_qty": gorm.Expr("available_qty - ?", quantity),
			"reserved_qty":  gorm.Expr("reserved_qty + ?", quantity),
			"updated_at":    time.Now(),
		}).Error
	if err != nil {
		return fmt.Errorf("预留库存失败: %w", err)
	}
	return nil
}

// Release 释放预留库存
func (r *InventoryRepositoryImpl) Release(ctx context.Context, itemCode string, quantity int) error {
	err := r.db.WithContext(ctx).Model(&entity.Inventory{}).
		Where("item_code = ? AND reserved_qty >= ?", itemCode, quantity).
		Updates(map[string]interface{}{
			"reserved_qty":  gorm.Expr("reserved_qty - ?", quantity),
			"available_qty": gorm.Expr("available_qty + ?", quantity),
			"updated_at":    time.Now(),
		}).Error
	if err != nil {
		return fmt.Errorf("释放预留库存失败: %w", err)
	}
	return nil
}
