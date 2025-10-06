package repository

import (
	"context"

	"go-backend/internal/domain/core/entity"
)

// DictionaryRepository 数据字典仓储接口
type DictionaryRepository interface {
	// FindByCode 根据字典编码查找
	FindByCode(ctx context.Context, code string) (*entity.Dictionary, error)

	// FindByCodeWithItems 根据字典编码查找(包含字典项)
	FindByCodeWithItems(ctx context.Context, code string) (*entity.Dictionary, error)

	// List 获取所有字典
	List(ctx context.Context) ([]*entity.Dictionary, error)

	// ListByType 根据类型查询字典
	ListByType(ctx context.Context, dictType entity.DictType) ([]*entity.Dictionary, error)

	// Save 保存字典
	Save(ctx context.Context, dict *entity.Dictionary) error

	// Update 更新字典
	Update(ctx context.Context, dict *entity.Dictionary) error

	// Delete 删除字典
	Delete(ctx context.Context, code string) error
}

// DictionaryItemRepository 字典项仓储接口
type DictionaryItemRepository interface {
	// FindByDictCode 根据字典编码查找所有项
	FindByDictCode(ctx context.Context, dictCode string) ([]*entity.DictionaryItem, error)

	// FindByKey 根据字典编码和键查找项
	FindByKey(ctx context.Context, dictCode, itemKey string) (*entity.DictionaryItem, error)

	// FindActiveByDictCode 根据字典编码查找所有活跃项
	FindActiveByDictCode(ctx context.Context, dictCode string) ([]*entity.DictionaryItem, error)

	// Save 保存字典项
	Save(ctx context.Context, item *entity.DictionaryItem) error

	// Update 更新字典项
	Update(ctx context.Context, item *entity.DictionaryItem) error

	// Delete 删除字典项
	Delete(ctx context.Context, id uint) error

	// DeleteByDictCode 删除字典的所有项
	DeleteByDictCode(ctx context.Context, dictCode string) error
}
