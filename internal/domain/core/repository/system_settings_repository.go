package repository

import (
	"context"

	"go-backend/internal/domain/core/entity"
)

// SystemSettingsRepository 系统设置仓储接口
type SystemSettingsRepository interface {
	// FindByKey 根据key查找设置
	FindByKey(ctx context.Context, key string) (*entity.SystemSetting, error)

	// FindByCategory 根据分类查找所有设置
	FindByCategory(ctx context.Context, category entity.SettingCategory) ([]*entity.SystemSetting, error)

	// List 获取所有设置
	List(ctx context.Context) ([]*entity.SystemSetting, error)

	// Save 保存设置
	Save(ctx context.Context, setting *entity.SystemSetting) error

	// Update 更新设置
	Update(ctx context.Context, setting *entity.SystemSetting) error

	// Delete 删除设置
	Delete(ctx context.Context, key string) error

	// GetString 获取字符串配置值
	GetString(ctx context.Context, key, defaultValue string) (string, error)

	// GetInt 获取整数配置值
	GetInt(ctx context.Context, key string, defaultValue int) (int, error)

	// GetBool 获取布尔配置值
	GetBool(ctx context.Context, key string, defaultValue bool) (bool, error)
}
