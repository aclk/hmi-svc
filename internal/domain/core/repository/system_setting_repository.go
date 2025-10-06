package repository

import (
	"context"

	"go-backend/internal/domain/core/entity"
)

// SystemSettingRepository 系统配置仓储接口
type SystemSettingRepository interface {
	// FindByKey 根据配置键查找
	FindByKey(ctx context.Context, settingKey string) (*entity.SystemSetting, error)

	// FindByCategory 根据类别查找配置
	FindByCategory(ctx context.Context, category string) ([]*entity.SystemSetting, error)

	// List 获取所有配置
	List(ctx context.Context) ([]*entity.SystemSetting, error)

	// Save 保存配置
	Save(ctx context.Context, setting *entity.SystemSetting) error

	// Update 更新配置
	Update(ctx context.Context, setting *entity.SystemSetting) error

	// Delete 删除配置
	Delete(ctx context.Context, settingKey string) error
}
