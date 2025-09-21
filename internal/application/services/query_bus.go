package services

import (
	"context"
	"fmt"
	"reflect"
	"sync"

	"go-backend/internal/shared/types"
)

// QueryHandler 查询处理器接口
type QueryHandler interface {
	Handle(ctx context.Context, query interface{}) (interface{}, error)
}

// QueryBus 查询总线
type QueryBus struct {
	handlers map[string]QueryHandler
	mutex    sync.RWMutex
	logger   types.Logger
}

// NewQueryBus 创建查询总线
func NewQueryBus(logger types.Logger) *QueryBus {
	return &QueryBus{
		handlers: make(map[string]QueryHandler),
		logger:   logger,
	}
}

// Register 注册查询处理器
func (bus *QueryBus) Register(query interface{}, handler QueryHandler) {
	bus.mutex.Lock()
	defer bus.mutex.Unlock()

	queryType := reflect.TypeOf(query).String()
	bus.handlers[queryType] = handler
	bus.logger.Info(fmt.Sprintf("注册查询处理器: %s", queryType))
}

// Execute 执行查询
func (bus *QueryBus) Execute(ctx context.Context, query interface{}) (interface{}, error) {
	bus.mutex.RLock()
	queryType := reflect.TypeOf(query).String()
	handler, exists := bus.handlers[queryType]
	bus.mutex.RUnlock()

	if !exists {
		err := fmt.Errorf("未找到查询处理器: %s", queryType)
		bus.logger.Error(err.Error())
		return nil, err
	}

	bus.logger.Info(fmt.Sprintf("执行查询: %s", queryType))
	return handler.Handle(ctx, query)
}

// GetRegisteredQueries 获取已注册的查询列表
func (bus *QueryBus) GetRegisteredQueries() []string {
	bus.mutex.RLock()
	defer bus.mutex.RUnlock()

	queries := make([]string, 0, len(bus.handlers))
	for queryType := range bus.handlers {
		queries = append(queries, queryType)
	}
	return queries
}