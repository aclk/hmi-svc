package gorm

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"go-backend/internal/domain/warehouse/entity"
	"go-backend/internal/domain/warehouse/repository"
)

// GridRepositoryImpl GORM实现的库位仓储
type GridRepositoryImpl struct {
	db *gorm.DB
}

// NewGridRepository 创建库位仓储实现
func NewGridRepository(db *gorm.DB) repository.GridRepository {
	return &GridRepositoryImpl{db: db}
}

// FindByID 根据ID查找库位
func (r *GridRepositoryImpl) FindByID(ctx context.Context, id uint) (*entity.Grid, error) {
	var grid entity.Grid
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&grid).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("查询库位失败: %w", err)
	}
	return &grid, nil
}

// FindByCode 根据库位编码查找
func (r *GridRepositoryImpl) FindByCode(ctx context.Context, gridCode string) (*entity.Grid, error) {
	var grid entity.Grid
	err := r.db.WithContext(ctx).Where("grid_code = ?", gridCode).First(&grid).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("查询库位失败: %w", err)
	}
	return &grid, nil
}

// FindByTrayCode 根据托盘编码查找库位
func (r *GridRepositoryImpl) FindByTrayCode(ctx context.Context, trayCode string) (*entity.Grid, error) {
	var grid entity.Grid
	err := r.db.WithContext(ctx).Where("tray_code = ?", trayCode).First(&grid).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("查询库位失败: %w", err)
	}
	return &grid, nil
}

// FindByItemCode 根据物料编码查找库位列表
func (r *GridRepositoryImpl) FindByItemCode(ctx context.Context, itemCode string) ([]*entity.Grid, error) {
	var grids []*entity.Grid
	err := r.db.WithContext(ctx).Where("item_code = ?", itemCode).Find(&grids).Error
	if err != nil {
		return nil, fmt.Errorf("查询库位列表失败: %w", err)
	}
	return grids, nil
}

// FindByZone 根据区域查找库位列表
func (r *GridRepositoryImpl) FindByZone(ctx context.Context, zone string) ([]*entity.Grid, error) {
	var grids []*entity.Grid
	err := r.db.WithContext(ctx).Where("zone = ?", zone).Find(&grids).Error
	if err != nil {
		return nil, fmt.Errorf("查询库位列表失败: %w", err)
	}
	return grids, nil
}

// FindByStatus 根据状态查找库位列表
func (r *GridRepositoryImpl) FindByStatus(ctx context.Context, status string) ([]*entity.Grid, error) {
	var grids []*entity.Grid
	err := r.db.WithContext(ctx).Where("status = ?", status).Find(&grids).Error
	if err != nil {
		return nil, fmt.Errorf("查询库位列表失败: %w", err)
	}
	return grids, nil
}

// FindAvailable 查找可用库位
func (r *GridRepositoryImpl) FindAvailable(ctx context.Context, requiredCapacity int) ([]*entity.Grid, error) {
	var grids []*entity.Grid
	err := r.db.WithContext(ctx).
		Where("status = ? AND (capacity - current_quantity) >= ?", "empty", requiredCapacity).
		Order("current_quantity ASC").
		Find(&grids).Error
	if err != nil {
		return nil, fmt.Errorf("查询可用库位失败: %w", err)
	}
	return grids, nil
}

// List 分页查询库位列表
func (r *GridRepositoryImpl) List(ctx context.Context, offset, limit int) ([]*entity.Grid, int64, error) {
	var grids []*entity.Grid
	var total int64

	err := r.db.WithContext(ctx).Model(&entity.Grid{}).Count(&total).Error
	if err != nil {
		return nil, 0, fmt.Errorf("统计库位总数失败: %w", err)
	}

	err = r.db.WithContext(ctx).Offset(offset).Limit(limit).Find(&grids).Error
	if err != nil {
		return nil, 0, fmt.Errorf("查询库位列表失败: %w", err)
	}

	return grids, total, nil
}

// Save 保存库位
func (r *GridRepositoryImpl) Save(ctx context.Context, grid *entity.Grid) error {
	err := r.db.WithContext(ctx).Create(grid).Error
	if err != nil {
		return fmt.Errorf("保存库位失败: %w", err)
	}
	return nil
}

// Update 更新库位
func (r *GridRepositoryImpl) Update(ctx context.Context, grid *entity.Grid) error {
	err := r.db.WithContext(ctx).Save(grid).Error
	if err != nil {
		return fmt.Errorf("更新库位失败: %w", err)
	}
	return nil
}

// Delete 删除库位
func (r *GridRepositoryImpl) Delete(ctx context.Context, id uint) error {
	err := r.db.WithContext(ctx).Delete(&entity.Grid{}, id).Error
	if err != nil {
		return fmt.Errorf("删除库位失败: %w", err)
	}
	return nil
}

// UpdateQuantity 更新库位数量
func (r *GridRepositoryImpl) UpdateQuantity(ctx context.Context, gridCode string, deltaQuantity int) error {
	err := r.db.WithContext(ctx).Model(&entity.Grid{}).
		Where("grid_code = ?", gridCode).
		Updates(map[string]interface{}{
			"current_quantity": gorm.Expr("current_quantity + ?", deltaQuantity),
			"updated_at":       time.Now(),
		}).Error
	if err != nil {
		return fmt.Errorf("更新库位数量失败: %w", err)
	}
	return nil
}

// UpdateStatus 更新库位状态
func (r *GridRepositoryImpl) UpdateStatus(ctx context.Context, gridCode string, status string) error {
	err := r.db.WithContext(ctx).Model(&entity.Grid{}).
		Where("grid_code = ?", gridCode).
		Update("status", status).Error
	if err != nil {
		return fmt.Errorf("更新库位状态失败: %w", err)
	}
	return nil
}

// ClearGrid 清空库位
func (r *GridRepositoryImpl) ClearGrid(ctx context.Context, gridCode string) error {
	err := r.db.WithContext(ctx).Model(&entity.Grid{}).
		Where("grid_code = ?", gridCode).
		Updates(map[string]interface{}{
			"current_quantity": 0,
			"status":           "empty",
			"item_code":        "",
			"item_name":        "",
			"tray_code":        "",
			"batch_number":     "",
			"updated_at":       time.Now(),
		}).Error
	if err != nil {
		return fmt.Errorf("清空库位失败: %w", err)
	}
	return nil
}
