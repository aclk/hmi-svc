package database

import (
	"context"

	"go-backend/internal/shared/types"

	"gorm.io/gorm"
)

// GormAdapter GORM数据库适配器，实现types.Database接口
type GormAdapter struct {
	db *gorm.DB
}

// NewGormAdapter 创建GORM适配器
func NewGormAdapter(db *gorm.DB) types.Database {
	return &GormAdapter{db: db}
}

// Health 健康检查
func (g *GormAdapter) Health(ctx context.Context) error {
	sqlDB, err := g.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.PingContext(ctx)
}

// Begin 开始事务
func (g *GormAdapter) Begin(ctx context.Context) (types.Transaction, error) {
	tx := g.db.WithContext(ctx).Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}
	return &GormTransaction{tx: tx}, nil
}

// Close 关闭连接
func (g *GormAdapter) Close() error {
	sqlDB, err := g.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

// GetGormDB 获取底层GORM数据库实例
func (g *GormAdapter) GetGormDB() *gorm.DB {
	return g.db
}

// GormTransaction GORM事务实现
type GormTransaction struct {
	tx *gorm.DB
}

// Commit 提交事务
func (t *GormTransaction) Commit() error {
	return t.tx.Commit().Error
}

// Rollback 回滚事务
func (t *GormTransaction) Rollback() error {
	return t.tx.Rollback().Error
}