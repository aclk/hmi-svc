package gorm

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"go-backend/internal/domain/plc/entity"
	"go-backend/internal/domain/plc/repository"
)

// PLCTagRepositoryImpl GORM实现的PLC点位仓储
type PLCTagRepositoryImpl struct {
	db *gorm.DB
}

// NewPLCTagRepository 创建PLC点位仓储实现
func NewPLCTagRepository(db *gorm.DB) repository.PLCTagRepository {
	return &PLCTagRepositoryImpl{db: db}
}

// FindByID 根据ID查找点位
func (r *PLCTagRepositoryImpl) FindByID(ctx context.Context, id uint) (*entity.PLCTag, error) {
	var tag entity.PLCTag
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&tag).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("查询PLC点位失败: %w", err)
	}
	return &tag, nil
}

// FindByTagName 根据点位名称查找
func (r *PLCTagRepositoryImpl) FindByTagName(ctx context.Context, tagName string) (*entity.PLCTag, error) {
	var tag entity.PLCTag
	err := r.db.WithContext(ctx).Where("tag_name = ?", tagName).First(&tag).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("查询PLC点位失败: %w", err)
	}
	return &tag, nil
}

// FindByGroup 根据分组查找点位列表
func (r *PLCTagRepositoryImpl) FindByGroup(ctx context.Context, group string) ([]*entity.PLCTag, error) {
	var tags []*entity.PLCTag
	err := r.db.WithContext(ctx).
		Where("tag_group = ?", group).
		Order("display_order ASC, tag_name ASC").
		Find(&tags).Error
	if err != nil {
		return nil, fmt.Errorf("查询分组点位失败: %w", err)
	}
	return tags, nil
}

// FindByPLCIP 根据PLC IP查找点位列表
func (r *PLCTagRepositoryImpl) FindByPLCIP(ctx context.Context, plcIP string) ([]*entity.PLCTag, error) {
	var tags []*entity.PLCTag
	err := r.db.WithContext(ctx).
		Where("plc_ip = ?", plcIP).
		Order("tag_group ASC, display_order ASC").
		Find(&tags).Error
	if err != nil {
		return nil, fmt.Errorf("查询PLC点位失败: %w", err)
	}
	return tags, nil
}

// FindEnabled 查找所有启用的点位
func (r *PLCTagRepositoryImpl) FindEnabled(ctx context.Context) ([]*entity.PLCTag, error) {
	var tags []*entity.PLCTag
	err := r.db.WithContext(ctx).
		Where("is_enabled = ?", true).
		Order("tag_group ASC, display_order ASC").
		Find(&tags).Error
	if err != nil {
		return nil, fmt.Errorf("查询启用点位失败: %w", err)
	}
	return tags, nil
}

// List 分页查询点位列表
func (r *PLCTagRepositoryImpl) List(ctx context.Context, offset, limit int) ([]*entity.PLCTag, int64, error) {
	var tags []*entity.PLCTag
	var total int64

	err := r.db.WithContext(ctx).Model(&entity.PLCTag{}).Count(&total).Error
	if err != nil {
		return nil, 0, fmt.Errorf("统计点位总数失败: %w", err)
	}

	err = r.db.WithContext(ctx).
		Order("tag_group ASC, display_order ASC").
		Offset(offset).
		Limit(limit).
		Find(&tags).Error
	if err != nil {
		return nil, 0, fmt.Errorf("查询点位列表失败: %w", err)
	}

	return tags, total, nil
}

// Save 保存点位
func (r *PLCTagRepositoryImpl) Save(ctx context.Context, tag *entity.PLCTag) error {
	err := r.db.WithContext(ctx).Create(tag).Error
	if err != nil {
		return fmt.Errorf("保存PLC点位失败: %w", err)
	}
	return nil
}

// Update 更新点位
func (r *PLCTagRepositoryImpl) Update(ctx context.Context, tag *entity.PLCTag) error {
	err := r.db.WithContext(ctx).Save(tag).Error
	if err != nil {
		return fmt.Errorf("更新PLC点位失败: %w", err)
	}
	return nil
}

// Delete 删除点位
func (r *PLCTagRepositoryImpl) Delete(ctx context.Context, id uint) error {
	err := r.db.WithContext(ctx).Delete(&entity.PLCTag{}, id).Error
	if err != nil {
		return fmt.Errorf("删除PLC点位失败: %w", err)
	}
	return nil
}

// Enable 启用点位
func (r *PLCTagRepositoryImpl) Enable(ctx context.Context, id uint) error {
	err := r.db.WithContext(ctx).Model(&entity.PLCTag{}).
		Where("id = ?", id).
		Update("is_enabled", true).Error
	if err != nil {
		return fmt.Errorf("启用PLC点位失败: %w", err)
	}
	return nil
}

// Disable 禁用点位
func (r *PLCTagRepositoryImpl) Disable(ctx context.Context, id uint) error {
	err := r.db.WithContext(ctx).Model(&entity.PLCTag{}).
		Where("id = ?", id).
		Update("is_enabled", false).Error
	if err != nil {
		return fmt.Errorf("禁用PLC点位失败: %w", err)
	}
	return nil
}

// PLCTagValueRepositoryImpl GORM实现的PLC点位值仓储
type PLCTagValueRepositoryImpl struct {
	db *gorm.DB
}

// NewPLCTagValueRepository 创建PLC点位值仓储实现
func NewPLCTagValueRepository(db *gorm.DB) repository.PLCTagValueRepository {
	return &PLCTagValueRepositoryImpl{db: db}
}

// FindLatestByTagID 根据点位ID查找最新值
func (r *PLCTagValueRepositoryImpl) FindLatestByTagID(ctx context.Context, tagID uint) (*entity.PLCTagValue, error) {
	var value entity.PLCTagValue
	err := r.db.WithContext(ctx).
		Where("tag_id = ?", tagID).
		Order("timestamp DESC").
		First(&value).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("查询点位值失败: %w", err)
	}
	return &value, nil
}

// FindLatestByTagName 根据点位名称查找最新值
func (r *PLCTagValueRepositoryImpl) FindLatestByTagName(ctx context.Context, tagName string) (*entity.PLCTagValue, error) {
	var value entity.PLCTagValue
	err := r.db.WithContext(ctx).
		Where("tag_name = ?", tagName).
		Order("timestamp DESC").
		First(&value).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("查询点位值失败: %w", err)
	}
	return &value, nil
}

// FindHistoryByTagID 查找点位历史值
func (r *PLCTagValueRepositoryImpl) FindHistoryByTagID(ctx context.Context, tagID uint, limit int) ([]*entity.PLCTagValue, error) {
	var values []*entity.PLCTagValue
	err := r.db.WithContext(ctx).
		Where("tag_id = ?", tagID).
		Order("timestamp DESC").
		Limit(limit).
		Find(&values).Error
	if err != nil {
		return nil, fmt.Errorf("查询点位历史值失败: %w", err)
	}
	return values, nil
}

// Save 保存点位值
func (r *PLCTagValueRepositoryImpl) Save(ctx context.Context, value *entity.PLCTagValue) error {
	err := r.db.WithContext(ctx).Create(value).Error
	if err != nil {
		return fmt.Errorf("保存点位值失败: %w", err)
	}
	return nil
}

// BatchSave 批量保存点位值
func (r *PLCTagValueRepositoryImpl) BatchSave(ctx context.Context, values []*entity.PLCTagValue) error {
	if len(values) == 0 {
		return nil
	}

	err := r.db.WithContext(ctx).CreateInBatches(values, 100).Error
	if err != nil {
		return fmt.Errorf("批量保存点位值失败: %w", err)
	}
	return nil
}

// CleanupOldValues 清理旧数据
func (r *PLCTagValueRepositoryImpl) CleanupOldValues(ctx context.Context, daysOld int) error {
	cutoffTime := time.Now().AddDate(0, 0, -daysOld)
	err := r.db.WithContext(ctx).
		Where("timestamp < ?", cutoffTime).
		Delete(&entity.PLCTagValue{}).Error
	if err != nil {
		return fmt.Errorf("清理旧点位值失败: %w", err)
	}
	return nil
}
