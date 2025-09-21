package services

import (
	"context"
	"fmt"
	"reflect"
	"sync"

	"go-backend/internal/shared/types"
)

// EventHandler 事件处理器接口
type EventHandler interface {
	Handle(ctx context.Context, event interface{}) error
}

// EventBus 事件总线
type EventBus struct {
	handlers map[string][]EventHandler
	mutex    sync.RWMutex
	logger   types.Logger
}

// NewEventBus 创建事件总线
func NewEventBus(logger types.Logger) *EventBus {
	return &EventBus{
		handlers: make(map[string][]EventHandler),
		logger:   logger,
	}
}

// Subscribe 订阅事件
func (bus *EventBus) Subscribe(event interface{}, handler EventHandler) {
	bus.mutex.Lock()
	defer bus.mutex.Unlock()

	eventType := reflect.TypeOf(event).String()
	if _, exists := bus.handlers[eventType]; !exists {
		bus.handlers[eventType] = make([]EventHandler, 0)
	}

	bus.handlers[eventType] = append(bus.handlers[eventType], handler)
	bus.logger.Info(fmt.Sprintf("订阅事件处理器: %s", eventType))
}

// Publish 发布事件
func (bus *EventBus) Publish(ctx context.Context, event interface{}) error {
	bus.mutex.RLock()
	eventType := reflect.TypeOf(event).String()
	handlers, exists := bus.handlers[eventType]
	bus.mutex.RUnlock()

	if !exists {
		bus.logger.Info(fmt.Sprintf("没有订阅者的事件: %s", eventType))
		return nil
	}

	bus.logger.Info(fmt.Sprintf("发布事件: %s, 处理器数量: %d", eventType, len(handlers)))

	var errors []error
	for _, handler := range handlers {
		if err := handler.Handle(ctx, event); err != nil {
			bus.logger.Error(fmt.Sprintf("事件处理器错误: %s - %v", eventType, err))
			errors = append(errors, err)
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("事件处理失败，错误数量: %d", len(errors))
	}

	return nil
}

// GetSubscriptions 获取事件订阅信息
func (bus *EventBus) GetSubscriptions() map[string]int {
	bus.mutex.RLock()
	defer bus.mutex.RUnlock()

	subscriptions := make(map[string]int)
	for eventType, handlers := range bus.handlers {
		subscriptions[eventType] = len(handlers)
	}
	return subscriptions
}