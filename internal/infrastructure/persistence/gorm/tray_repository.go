package gorm

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"go-backend/internal/domain/warehouse/entity"
	"go-backend/internal/domain/warehouse/repository"
)

// TrayRepositoryImpl GORM实现的托盘仓储
type TrayRepositoryImpl struct {
	db *gorm.DB
}

// NewTrayRepository 创建托盘仓储实现
func NewTrayRepository(db *gorm.DB) repository.TrayRepository {
	return &TrayRepositoryImpl{db: db}
}

// FindByID 根据ID查找托盘
func (r *TrayRepositoryImpl) FindByID(ctx context.Context, id uint) (*entity.Tray, error) {
	var tray entity.Tray
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&tray).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("查询托盘失败: %w", err)
	}
	return &tray, nil
}

// FindByCode 根据托盘编码查找
func (r *TrayRepositoryImpl) FindByCode(ctx context.Context, trayCode string) (*entity.Tray, error) {
	var tray entity.Tray
	err := r.db.WithContext(ctx).Where("tray_code = ?", trayCode).First(&tray).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("查询托盘失败: %w", err)
	}
	return &tray, nil
}

// FindByGridCode 根据库位编码查找托盘
func (r *TrayRepositoryImpl) FindByGridCode(ctx context.Context, gridCode string) (*entity.Tray, error) {
	var tray entity.Tray
	err := r.db.WithContext(ctx).Where("current_grid_code = ?", gridCode).First(&tray).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("查询托盘失败: %w", err)
	}
	return &tray, nil
}

// FindByStatus 根据状态查找托盘列表
func (r *TrayRepositoryImpl) FindByStatus(ctx context.Context, status string) ([]*entity.Tray, error) {
	var trays []*entity.Tray
	err := r.db.WithContext(ctx).Where("status = ?", status).Find(&trays).Error
	if err != nil {
		return nil, fmt.Errorf("查询托盘列表失败: %w", err)
	}
	return trays, nil
}

// FindByZone 根据区域查找托盘列表
func (r *TrayRepositoryImpl) FindByZone(ctx context.Context, zone string) ([]*entity.Tray, error) {
	var trays []*entity.Tray
	err := r.db.WithContext(ctx).Where("zone = ?", zone).Find(&trays).Error
	if err != nil {
		return nil, fmt.Errorf("查询托盘列表失败: %w", err)
	}
	return trays, nil
}

// FindIdle 查找空闲托盘
func (r *TrayRepositoryImpl) FindIdle(ctx context.Context) ([]*entity.Tray, error) {
	var trays []*entity.Tray
	err := r.db.WithContext(ctx).Where("status = ?", "idle").Find(&trays).Error
	if err != nil {
		return nil, fmt.Errorf("查询空闲托盘失败: %w", err)
	}
	return trays, nil
}

// List 分页查询托盘列表
func (r *TrayRepositoryImpl) List(ctx context.Context, offset, limit int) ([]*entity.Tray, int64, error) {
	var trays []*entity.Tray
	var total int64

	err := r.db.WithContext(ctx).Model(&entity.Tray{}).Count(&total).Error
	if err != nil {
		return nil, 0, fmt.Errorf("统计托盘总数失败: %w", err)
	}

	err = r.db.WithContext(ctx).Offset(offset).Limit(limit).Find(&trays).Error
	if err != nil {
		return nil, 0, fmt.Errorf("查询托盘列表失败: %w", err)
	}

	return trays, total, nil
}

// Save 保存托盘
func (r *TrayRepositoryImpl) Save(ctx context.Context, tray *entity.Tray) error {
	err := r.db.WithContext(ctx).Create(tray).Error
	if err != nil {
		return fmt.Errorf("保存托盘失败: %w", err)
	}
	return nil
}

// Update 更新托盘
func (r *TrayRepositoryImpl) Update(ctx context.Context, tray *entity.Tray) error {
	err := r.db.WithContext(ctx).Save(tray).Error
	if err != nil {
		return fmt.Errorf("更新托盘失败: %w", err)
	}
	return nil
}

// Delete 删除托盘
func (r *TrayRepositoryImpl) Delete(ctx context.Context, id uint) error {
	err := r.db.WithContext(ctx).Delete(&entity.Tray{}, id).Error
	if err != nil {
		return fmt.Errorf("删除托盘失败: %w", err)
	}
	return nil
}

// UpdateStatus 更新托盘状态
func (r *TrayRepositoryImpl) UpdateStatus(ctx context.Context, trayCode string, status string) error {
	err := r.db.WithContext(ctx).Model(&entity.Tray{}).
		Where("tray_code = ?", trayCode).
		Updates(map[string]interface{}{
			"status":     status,
			"updated_at": time.Now(),
		}).Error
	if err != nil {
		return fmt.Errorf("更新托盘状态失败: %w", err)
	}
	return nil
}

// UpdateLocation 更新托盘位置
func (r *TrayRepositoryImpl) UpdateLocation(ctx context.Context, trayCode string, gridCode string, targetLocation string) error {
	err := r.db.WithContext(ctx).Model(&entity.Tray{}).
		Where("tray_code = ?", trayCode).
		Updates(map[string]interface{}{
			"current_grid_code": gridCode,
			"target_location":   targetLocation,
			"last_move_at":      time.Now(),
			"updated_at":        time.Now(),
		}).Error
	if err != nil {
		return fmt.Errorf("更新托盘位置失败: %w", err)
	}
	return nil
}
