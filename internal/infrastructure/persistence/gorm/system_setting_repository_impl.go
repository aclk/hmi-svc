package gorm

import (
	"context"

	"gorm.io/gorm"

	"go-backend/internal/domain/core/entity"
	"go-backend/internal/domain/core/repository"
)

// SystemSettingRepositoryImpl GORM实现的系统配置仓储
type SystemSettingRepositoryImpl struct {
	db *gorm.DB
}

// NewSystemSettingRepository 创建系统配置仓储实现
func NewSystemSettingRepository(db *gorm.DB) repository.SystemSettingRepository {
	return &SystemSettingRepositoryImpl{db: db}
}

// FindByKey 根据配置键查找
func (r *SystemSettingRepositoryImpl) FindByKey(ctx context.Context, settingKey string) (*entity.SystemSetting, error) {
	var setting entity.SystemSetting
	err := r.db.WithContext(ctx).
		Where("setting_key = ?", settingKey).
		First(&setting).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &setting, nil
}

// FindByCategory 根据类别查找配置
func (r *SystemSettingRepositoryImpl) FindByCategory(ctx context.Context, category string) ([]*entity.SystemSetting, error) {
	var settings []*entity.SystemSetting
	err := r.db.WithContext(ctx).
		Where("category = ?", category).
		Order("setting_key ASC").
		Find(&settings).Error
	if err != nil {
		return nil, err
	}
	return settings, nil
}

// List 获取所有配置
func (r *SystemSettingRepositoryImpl) List(ctx context.Context) ([]*entity.SystemSetting, error) {
	var settings []*entity.SystemSetting
	err := r.db.WithContext(ctx).
		Order("category ASC, setting_key ASC").
		Find(&settings).Error
	if err != nil {
		return nil, err
	}
	return settings, nil
}

// Save 保存配置
func (r *SystemSettingRepositoryImpl) Save(ctx context.Context, setting *entity.SystemSetting) error {
	return r.db.WithContext(ctx).Create(setting).Error
}

// Update 更新配置
func (r *SystemSettingRepositoryImpl) Update(ctx context.Context, setting *entity.SystemSetting) error {
	return r.db.WithContext(ctx).Save(setting).Error
}

// Delete 删除配置
func (r *SystemSettingRepositoryImpl) Delete(ctx context.Context, settingKey string) error {
	return r.db.WithContext(ctx).
		Where("setting_key = ?", settingKey).
		Delete(&entity.SystemSetting{}).Error
}
