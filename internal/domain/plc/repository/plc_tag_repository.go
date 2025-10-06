package repository

import (
	"context"

	"go-backend/internal/domain/plc/entity"
)

// PLCTagRepository PLC点位仓储接口
type PLCTagRepository interface {
	// FindByID 根据ID查找点位
	FindByID(ctx context.Context, id uint) (*entity.PLCTag, error)

	// FindByTagName 根据点位名称查找
	FindByTagName(ctx context.Context, tagName string) (*entity.PLCTag, error)

	// FindByGroup 根据分组查找点位列表
	FindByGroup(ctx context.Context, group string) ([]*entity.PLCTag, error)

	// FindByPLCIP 根据PLC IP查找点位列表
	FindByPLCIP(ctx context.Context, plcIP string) ([]*entity.PLCTag, error)

	// FindEnabled 查找所有启用的点位
	FindEnabled(ctx context.Context) ([]*entity.PLCTag, error)

	// List 分页查询点位列表
	List(ctx context.Context, offset, limit int) ([]*entity.PLCTag, int64, error)

	// Save 保存点位
	Save(ctx context.Context, tag *entity.PLCTag) error

	// Update 更新点位
	Update(ctx context.Context, tag *entity.PLCTag) error

	// Delete 删除点位
	Delete(ctx context.Context, id uint) error

	// Enable 启用点位
	Enable(ctx context.Context, id uint) error

	// Disable 禁用点位
	Disable(ctx context.Context, id uint) error
}

// PLCTagValueRepository PLC点位值仓储接口
type PLCTagValueRepository interface {
	// FindLatestByTagID 根据点位ID查找最新值
	FindLatestByTagID(ctx context.Context, tagID uint) (*entity.PLCTagValue, error)

	// FindLatestByTagName 根据点位名称查找最新值
	FindLatestByTagName(ctx context.Context, tagName string) (*entity.PLCTagValue, error)

	// FindHistoryByTagID 查找点位历史值
	FindHistoryByTagID(ctx context.Context, tagID uint, limit int) ([]*entity.PLCTagValue, error)

	// Save 保存点位值
	Save(ctx context.Context, value *entity.PLCTagValue) error

	// BatchSave 批量保存点位值
	BatchSave(ctx context.Context, values []*entity.PLCTagValue) error

	// CleanupOldValues 清理旧数据
	CleanupOldValues(ctx context.Context, daysOld int) error
}
