package gorm

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"go-backend/internal/domain/core/entity"
	"go-backend/internal/domain/core/repository"
)

// DictionaryRepositoryImpl GORM实现的数据字典仓储
type DictionaryRepositoryImpl struct {
	db *gorm.DB
}

// NewDictionaryRepository 创建数据字典仓储实现
func NewDictionaryRepository(db *gorm.DB) repository.DictionaryRepository {
	return &DictionaryRepositoryImpl{db: db}
}

// FindByCode 根据字典编码查找
func (r *DictionaryRepositoryImpl) FindByCode(ctx context.Context, code string) (*entity.Dictionary, error) {
	var dict entity.Dictionary
	err := r.db.WithContext(ctx).Where("dict_code = ?", code).First(&dict).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("查询字典失败: %w", err)
	}
	return &dict, nil
}

// FindByCodeWithItems 根据字典编码查找(包含字典项)
func (r *DictionaryRepositoryImpl) FindByCodeWithItems(ctx context.Context, code string) (*entity.Dictionary, error) {
	var dict entity.Dictionary
	err := r.db.WithContext(ctx).
		Preload("Items", func(db *gorm.DB) *gorm.DB {
			return db.Where("is_active = ?", true).Order("sort_order ASC")
		}).
		Where("dict_code = ?", code).
		First(&dict).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("查询字典失败: %w", err)
	}
	return &dict, nil
}

// List 获取所有字典
func (r *DictionaryRepositoryImpl) List(ctx context.Context) ([]*entity.Dictionary, error) {
	var dicts []*entity.Dictionary
	err := r.db.WithContext(ctx).
		Order("dict_code ASC").
		Find(&dicts).Error
	if err != nil {
		return nil, fmt.Errorf("查询字典列表失败: %w", err)
	}
	return dicts, nil
}

// ListByType 根据类型查询字典
func (r *DictionaryRepositoryImpl) ListByType(ctx context.Context, dictType entity.DictType) ([]*entity.Dictionary, error) {
	var dicts []*entity.Dictionary
	err := r.db.WithContext(ctx).
		Where("dict_type = ?", dictType).
		Order("dict_code ASC").
		Find(&dicts).Error
	if err != nil {
		return nil, fmt.Errorf("查询字典列表失败: %w", err)
	}
	return dicts, nil
}

// Save 保存字典
func (r *DictionaryRepositoryImpl) Save(ctx context.Context, dict *entity.Dictionary) error {
	err := r.db.WithContext(ctx).Create(dict).Error
	if err != nil {
		return fmt.Errorf("保存字典失败: %w", err)
	}
	return nil
}

// Update 更新字典
func (r *DictionaryRepositoryImpl) Update(ctx context.Context, dict *entity.Dictionary) error {
	err := r.db.WithContext(ctx).Save(dict).Error
	if err != nil {
		return fmt.Errorf("更新字典失败: %w", err)
	}
	return nil
}

// Delete 删除字典
func (r *DictionaryRepositoryImpl) Delete(ctx context.Context, code string) error {
	err := r.db.WithContext(ctx).Where("dict_code = ?", code).Delete(&entity.Dictionary{}).Error
	if err != nil {
		return fmt.Errorf("删除字典失败: %w", err)
	}
	return nil
}

// DictionaryItemRepositoryImpl GORM实现的字典项仓储
type DictionaryItemRepositoryImpl struct {
	db *gorm.DB
}

// NewDictionaryItemRepository 创建字典项仓储实现
func NewDictionaryItemRepository(db *gorm.DB) repository.DictionaryItemRepository {
	return &DictionaryItemRepositoryImpl{db: db}
}

// FindByDictCode 根据字典编码查找所有项
func (r *DictionaryItemRepositoryImpl) FindByDictCode(ctx context.Context, dictCode string) ([]*entity.DictionaryItem, error) {
	var items []*entity.DictionaryItem
	err := r.db.WithContext(ctx).
		Where("dict_code = ?", dictCode).
		Order("sort_order ASC").
		Find(&items).Error
	if err != nil {
		return nil, fmt.Errorf("查询字典项失败: %w", err)
	}
	return items, nil
}

// FindByKey 根据字典编码和键查找项
func (r *DictionaryItemRepositoryImpl) FindByKey(ctx context.Context, dictCode, itemKey string) (*entity.DictionaryItem, error) {
	var item entity.DictionaryItem
	err := r.db.WithContext(ctx).
		Where("dict_code = ? AND item_key = ?", dictCode, itemKey).
		First(&item).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("查询字典项失败: %w", err)
	}
	return &item, nil
}

// FindActiveByDictCode 根据字典编码查找所有活跃项
func (r *DictionaryItemRepositoryImpl) FindActiveByDictCode(ctx context.Context, dictCode string) ([]*entity.DictionaryItem, error) {
	var items []*entity.DictionaryItem
	err := r.db.WithContext(ctx).
		Where("dict_code = ? AND is_active = ?", dictCode, true).
		Order("sort_order ASC").
		Find(&items).Error
	if err != nil {
		return nil, fmt.Errorf("查询活跃字典项失败: %w", err)
	}
	return items, nil
}

// Save 保存字典项
func (r *DictionaryItemRepositoryImpl) Save(ctx context.Context, item *entity.DictionaryItem) error {
	err := r.db.WithContext(ctx).Create(item).Error
	if err != nil {
		return fmt.Errorf("保存字典项失败: %w", err)
	}
	return nil
}

// Update 更新字典项
func (r *DictionaryItemRepositoryImpl) Update(ctx context.Context, item *entity.DictionaryItem) error {
	err := r.db.WithContext(ctx).Save(item).Error
	if err != nil {
		return fmt.Errorf("更新字典项失败: %w", err)
	}
	return nil
}

// Delete 删除字典项
func (r *DictionaryItemRepositoryImpl) Delete(ctx context.Context, id uint) error {
	err := r.db.WithContext(ctx).Delete(&entity.DictionaryItem{}, id).Error
	if err != nil {
		return fmt.Errorf("删除字典项失败: %w", err)
	}
	return nil
}

// DeleteByDictCode 删除字典的所有项
func (r *DictionaryItemRepositoryImpl) DeleteByDictCode(ctx context.Context, dictCode string) error {
	err := r.db.WithContext(ctx).
		Where("dict_code = ?", dictCode).
		Delete(&entity.DictionaryItem{}).Error
	if err != nil {
		return fmt.Errorf("删除字典项失败: %w", err)
	}
	return nil
}
