package main

import (
	"context"

	"gorm.io/gorm"

	"go-backend/internal/infrastructure/config"
	"go-backend/internal/infrastructure/database"
	"go-backend/internal/shared/types"
	"go-backend/pkg/logger"
	"go-backend/pkg/validator"
)

// ProvideConfig 提供配置适配器
func ProvideConfig(config *config.AppConfig) types.Config {
	return config
}

// ProvideRawConfig 提供原始配置
func ProvideRawConfig(appConfig *config.AppConfig) *config.Config {
	return appConfig.GetRawConfig()
}

// ProvideDatabase 提供数据库适配器
func ProvideDatabase(db *database.Database) types.Database {
	return &DatabaseAdapter{db: db}
}

// ProvideLogger 提供日志适配器
func ProvideLogger(logger *logger.Logger) types.Logger {
	return logger
}

// ProvideValidator 提供验证器适配器
func ProvideValidator(validator *validator.Service) types.ValidatorService {
	return validator
}

// DatabaseAdapter 数据库适配器
type DatabaseAdapter struct {
	db *database.Database
}

func (d *DatabaseAdapter) Health(ctx context.Context) error {
	return d.db.Health(ctx)
}

func (d *DatabaseAdapter) Begin(ctx context.Context) (types.Transaction, error) {
	return nil, nil // 简化实现
}

func (d *DatabaseAdapter) Close() error {
	return d.db.Close()
}

// ProvideGormDB 提供GORM数据库实例
func ProvideGormDB(db *database.Database) *gorm.DB {
	return db.GetDB()
}

// ProvideEventBus 提供事件总线
func ProvideEventBus() types.EventBus {
	return &SimpleEventBus{}
}

// SimpleEventBus 简单事件总线实现
type SimpleEventBus struct{}

func (e *SimpleEventBus) Publish(ctx context.Context, event string, data interface{}) error {
	// 简化实现，实际应该有真正的事件处理
	return nil
}

func (e *SimpleEventBus) Subscribe(event string, handler types.EventHandler) error {
	// 简化实现
	return nil
}

func (e *SimpleEventBus) Unsubscribe(event string, handler types.EventHandler) error {
	// 简化实现
	return nil
}