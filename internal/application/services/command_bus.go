package services

import (
	"context"
	"fmt"
	"reflect"
	"sync"

	"go-backend/internal/shared/types"
)

// CommandHandler 命令处理器接口
type CommandHandler interface {
	Handle(ctx context.Context, command interface{}) error
}

// CommandBus 命令总线
type CommandBus struct {
	handlers map[string]CommandHandler
	mutex    sync.RWMutex
	logger   types.Logger
}

// NewCommandBus 创建命令总线
func NewCommandBus(logger types.Logger) *CommandBus {
	return &CommandBus{
		handlers: make(map[string]CommandHandler),
		logger:   logger,
	}
}

// Register 注册命令处理器
func (bus *CommandBus) Register(command interface{}, handler CommandHandler) {
	bus.mutex.Lock()
	defer bus.mutex.Unlock()

	commandType := reflect.TypeOf(command).String()
	bus.handlers[commandType] = handler
	bus.logger.Info(fmt.Sprintf("注册命令处理器: %s", commandType))
}

// Execute 执行命令
func (bus *CommandBus) Execute(ctx context.Context, command interface{}) error {
	bus.mutex.RLock()
	commandType := reflect.TypeOf(command).String()
	handler, exists := bus.handlers[commandType]
	bus.mutex.RUnlock()

	if !exists {
		err := fmt.Errorf("未找到命令处理器: %s", commandType)
		bus.logger.Error(err.Error())
		return err
	}

	bus.logger.Info(fmt.Sprintf("执行命令: %s", commandType))
	return handler.Handle(ctx, command)
}

// GetRegisteredCommands 获取已注册的命令列表
func (bus *CommandBus) GetRegisteredCommands() []string {
	bus.mutex.RLock()
	defer bus.mutex.RUnlock()

	commands := make([]string, 0, len(bus.handlers))
	for commandType := range bus.handlers {
		commands = append(commands, commandType)
	}
	return commands
}