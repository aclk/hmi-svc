package gorm

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"go-backend/internal/domain/core/entity"
	"go-backend/internal/domain/core/repository"
)

// SystemSettingsRepositoryImpl GORM实现的系统设置仓储
type SystemSettingsRepositoryImpl struct {
	db *gorm.DB
}

// NewSystemSettingsRepository 创建系统设置仓储实现
func NewSystemSettingsRepository(db *gorm.DB) repository.SystemSettingsRepository {
	return &SystemSettingsRepositoryImpl{db: db}
}

// FindByKey 根据key查找设置
func (r *SystemSettingsRepositoryImpl) FindByKey(ctx context.Context, key string) (*entity.SystemSetting, error) {
	var setting entity.SystemSetting
	err := r.db.WithContext(ctx).Where("setting_key = ?", key).First(&setting).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("查询系统设置失败: %w", err)
	}
	return &setting, nil
}

// FindByCategory 根据分类查找所有设置
func (r *SystemSettingsRepositoryImpl) FindByCategory(ctx context.Context, category entity.SettingCategory) ([]*entity.SystemSetting, error) {
	var settings []*entity.SystemSetting
	err := r.db.WithContext(ctx).
		Where("category = ?", category).
		Order("display_order ASC, setting_key ASC").
		Find(&settings).Error
	if err != nil {
		return nil, fmt.Errorf("查询分类设置失败: %w", err)
	}
	return settings, nil
}

// List 获取所有设置
func (r *SystemSettingsRepositoryImpl) List(ctx context.Context) ([]*entity.SystemSetting, error) {
	var settings []*entity.SystemSetting
	err := r.db.WithContext(ctx).
		Order("category ASC, display_order ASC, setting_key ASC").
		Find(&settings).Error
	if err != nil {
		return nil, fmt.Errorf("查询所有设置失败: %w", err)
	}
	return settings, nil
}

// Save 保存设置
func (r *SystemSettingsRepositoryImpl) Save(ctx context.Context, setting *entity.SystemSetting) error {
	err := r.db.WithContext(ctx).Create(setting).Error
	if err != nil {
		return fmt.Errorf("保存系统设置失败: %w", err)
	}
	return nil
}

// Update 更新设置
func (r *SystemSettingsRepositoryImpl) Update(ctx context.Context, setting *entity.SystemSetting) error {
	err := r.db.WithContext(ctx).Save(setting).Error
	if err != nil {
		return fmt.Errorf("更新系统设置失败: %w", err)
	}
	return nil
}

// Delete 删除设置
func (r *SystemSettingsRepositoryImpl) Delete(ctx context.Context, key string) error {
	err := r.db.WithContext(ctx).Where("setting_key = ?", key).Delete(&entity.SystemSetting{}).Error
	if err != nil {
		return fmt.Errorf("删除系统设置失败: %w", err)
	}
	return nil
}

// GetString 获取字符串配置值
func (r *SystemSettingsRepositoryImpl) GetString(ctx context.Context, key, defaultValue string) (string, error) {
	setting, err := r.FindByKey(ctx, key)
	if err != nil {
		return defaultValue, err
	}
	if setting == nil {
		return defaultValue, nil
	}
	return setting.GetString(), nil
}

// GetInt 获取整数配置值
func (r *SystemSettingsRepositoryImpl) GetInt(ctx context.Context, key string, defaultValue int) (int, error) {
	setting, err := r.FindByKey(ctx, key)
	if err != nil {
		return defaultValue, err
	}
	if setting == nil {
		return defaultValue, nil
	}

	value, err := setting.GetInt()
	if err != nil {
		return defaultValue, nil
	}
	return value, nil
}

// GetBool 获取布尔配置值
func (r *SystemSettingsRepositoryImpl) GetBool(ctx context.Context, key string, defaultValue bool) (bool, error) {
	setting, err := r.FindByKey(ctx, key)
	if err != nil {
		return defaultValue, err
	}
	if setting == nil {
		return defaultValue, nil
	}
	return setting.GetBool(), nil
}
