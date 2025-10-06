package gorm

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"go-backend/internal/domain/wms/entity"
	"go-backend/internal/domain/wms/repository"
)

// WMSItemRepositoryImpl GORM实现的WMS物料仓储
type WMSItemRepositoryImpl struct {
	db *gorm.DB
}

// NewWMSItemRepository 创建WMS物料仓储实现
func NewWMSItemRepository(db *gorm.DB) repository.WMSItemRepository {
	return &WMSItemRepositoryImpl{db: db}
}

// FindByID 根据ID查找物料
func (r *WMSItemRepositoryImpl) FindByID(ctx context.Context, id uint) (*entity.WMSItem, error) {
	var item entity.WMSItem
	err := r.db.WithContext(ctx).First(&item, id).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("查询物料失败: %w", err)
	}
	return &item, nil
}

// FindByItemCode 根据物料编码查找
func (r *WMSItemRepositoryImpl) FindByItemCode(ctx context.Context, itemCode string) (*entity.WMSItem, error) {
	var item entity.WMSItem
	err := r.db.WithContext(ctx).
		Where("item_code = ?", itemCode).
		First(&item).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("查询物料失败: %w", err)
	}
	return &item, nil
}

// FindByTrayCode 根据托盘编码查找物料
func (r *WMSItemRepositoryImpl) FindByTrayCode(ctx context.Context, trayCode string) ([]*entity.WMSItem, error) {
	var items []*entity.WMSItem
	err := r.db.WithContext(ctx).
		Where("tray_code = ?", trayCode).
		Order("created_at DESC").
		Find(&items).Error
	if err != nil {
		return nil, fmt.Errorf("查询托盘物料失败: %w", err)
	}
	return items, nil
}

// FindByBatchNo 根据批次号查找
func (r *WMSItemRepositoryImpl) FindByBatchNo(ctx context.Context, batchNo string) ([]*entity.WMSItem, error) {
	var items []*entity.WMSItem
	err := r.db.WithContext(ctx).
		Where("batch_no = ?", batchNo).
		Order("created_at DESC").
		Find(&items).Error
	if err != nil {
		return nil, fmt.Errorf("查询批次物料失败: %w", err)
	}
	return items, nil
}

// List 获取所有物料
func (r *WMSItemRepositoryImpl) List(ctx context.Context, offset, limit int) ([]*entity.WMSItem, int64, error) {
	var items []*entity.WMSItem
	var total int64

	// 计数
	if err := r.db.WithContext(ctx).Model(&entity.WMSItem{}).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("统计物料数量失败: %w", err)
	}

	// 查询
	err := r.db.WithContext(ctx).
		Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&items).Error
	if err != nil {
		return nil, 0, fmt.Errorf("查询物料列表失败: %w", err)
	}

	return items, total, nil
}

// Save 保存物料
func (r *WMSItemRepositoryImpl) Save(ctx context.Context, item *entity.WMSItem) error {
	err := r.db.WithContext(ctx).Create(item).Error
	if err != nil {
		return fmt.Errorf("保存物料失败: %w", err)
	}
	return nil
}

// Update 更新物料
func (r *WMSItemRepositoryImpl) Update(ctx context.Context, item *entity.WMSItem) error {
	err := r.db.WithContext(ctx).Save(item).Error
	if err != nil {
		return fmt.Errorf("更新物料失败: %w", err)
	}
	return nil
}

// Delete 删除物料
func (r *WMSItemRepositoryImpl) Delete(ctx context.Context, id uint) error {
	err := r.db.WithContext(ctx).Delete(&entity.WMSItem{}, id).Error
	if err != nil {
		return fmt.Errorf("删除物料失败: %w", err)
	}
	return nil
}

// DeleteByTrayCode 删除托盘的所有物料
func (r *WMSItemRepositoryImpl) DeleteByTrayCode(ctx context.Context, trayCode string) error {
	err := r.db.WithContext(ctx).
		Where("tray_code = ?", trayCode).
		Delete(&entity.WMSItem{}).Error
	if err != nil {
		return fmt.Errorf("删除托盘物料失败: %w", err)
	}
	return nil
}

// GetTotalQuantity 获取物料总数量
func (r *WMSItemRepositoryImpl) GetTotalQuantity(ctx context.Context, itemCode string) (float64, error) {
	var total float64
	err := r.db.WithContext(ctx).
		Model(&entity.WMSItem{}).
		Where("item_code = ?", itemCode).
		Select("COALESCE(SUM(quantity), 0)").
		Scan(&total).Error
	if err != nil {
		return 0, fmt.Errorf("统计物料数量失败: %w", err)
	}
	return total, nil
}
