package service

import (
	"context"
	"sync"
	"time"

	"go-backend/internal/domain/audit/entity"
	"go-backend/internal/domain/audit/event"
	"go-backend/internal/domain/audit/repository"
	"go-backend/internal/shared/types"
)

// AuditEventPublisher 审计事件发布器接口
type AuditEventPublisher interface {
	PublishDeviceOperation(event *event.DeviceOperationEvent) error
	PublishUserOperation(event *event.UserOperationEvent) error
	PublishSystemOperation(event *event.SystemOperationEvent) error
	PublishPLCOperation(event *event.PLCOperationEvent) error
}

// AuditEventSubscriber 审计事件订阅器接口
type AuditEventSubscriber interface {
	Subscribe(ctx context.Context) <-chan event.AuditEvent
	Close() error
}

// BufferedLogWriter SQLite优化的缓冲日志写入器
type BufferedLogWriter struct {
	repo       repository.OperationLogRepository
	logger     types.Logger
	buffer     []*entity.OperationLog
	bufferSize int
	flushTimer *time.Ticker
	mutex      sync.RWMutex
	ctx        context.Context
	cancel     context.CancelFunc
	wg         sync.WaitGroup
}

// NewBufferedLogWriter 创建缓冲日志写入器
func NewBufferedLogWriter(
	repo repository.OperationLogRepository,
	logger types.Logger,
	bufferSize int,
	flushInterval time.Duration,
) *BufferedLogWriter {
	ctx, cancel := context.WithCancel(context.Background())

	writer := &BufferedLogWriter{
		repo:       repo,
		logger:     logger,
		buffer:     make([]*entity.OperationLog, 0, bufferSize),
		bufferSize: bufferSize,
		flushTimer: time.NewTicker(flushInterval),
		ctx:        ctx,
		cancel:     cancel,
	}

	writer.wg.Add(1)
	go writer.flushLoop()

	return writer
}

// AddLog 添加日志到缓冲区
func (w *BufferedLogWriter) AddLog(log *entity.OperationLog) error {
	w.mutex.Lock()
	defer w.mutex.Unlock()

	w.buffer = append(w.buffer, log)

	// 如果缓冲区满了，立即刷新
	if len(w.buffer) >= w.bufferSize {
		return w.flushUnsafe()
	}

	return nil
}

// Flush 强制刷新缓冲区
func (w *BufferedLogWriter) Flush() error {
	w.mutex.Lock()
	defer w.mutex.Unlock()
	return w.flushUnsafe()
}

// flushUnsafe 不安全的刷新（需要已获取锁）
func (w *BufferedLogWriter) flushUnsafe() error {
	if len(w.buffer) == 0 {
		return nil
	}

	// 批量写入数据库
	err := w.repo.BatchSave(w.ctx, w.buffer)
	if err != nil {
		w.logger.Error("批量保存操作日志失败", "error", err, "count", len(w.buffer))
		return err
	}

	w.logger.Debug("批量保存操作日志成功", "count", len(w.buffer))
	w.buffer = w.buffer[:0] // 清空缓冲区但保留容量
	return nil
}

// flushLoop 定时刷新循环
func (w *BufferedLogWriter) flushLoop() {
	defer w.wg.Done()

	for {
		select {
		case <-w.flushTimer.C:
			if err := w.Flush(); err != nil {
				w.logger.Error("定时刷新操作日志失败", "error", err)
			}
		case <-w.ctx.Done():
			// 最后一次刷新
			if err := w.Flush(); err != nil {
				w.logger.Error("最终刷新操作日志失败", "error", err)
			}
			return
		}
	}
}

// Close 关闭写入器
func (w *BufferedLogWriter) Close() error {
	w.flushTimer.Stop()
	w.cancel()
	w.wg.Wait()
	return w.Flush()
}

// InMemoryEventBus 内存事件总线（适用于单实例应用）
type InMemoryEventBus struct {
	subscribers []chan event.AuditEvent
	mutex       sync.RWMutex
	logger      types.Logger
}

// NewInMemoryEventBus 创建内存事件总线
func NewInMemoryEventBus(logger types.Logger) *InMemoryEventBus {
	return &InMemoryEventBus{
		subscribers: make([]chan event.AuditEvent, 0),
		logger:      logger,
	}
}

// PublishDeviceOperation 发布设备操作事件
func (bus *InMemoryEventBus) PublishDeviceOperation(event *event.DeviceOperationEvent) error {
	return bus.publish(event)
}

// PublishUserOperation 发布用户操作事件
func (bus *InMemoryEventBus) PublishUserOperation(event *event.UserOperationEvent) error {
	return bus.publish(event)
}

// PublishSystemOperation 发布系统操作事件
func (bus *InMemoryEventBus) PublishSystemOperation(event *event.SystemOperationEvent) error {
	return bus.publish(event)
}

// PublishPLCOperation 发布PLC操作事件
func (bus *InMemoryEventBus) PublishPLCOperation(event *event.PLCOperationEvent) error {
	return bus.publish(event)
}

// publish 发布事件到所有订阅者
func (bus *InMemoryEventBus) publish(evt event.AuditEvent) error {
	bus.mutex.RLock()
	defer bus.mutex.RUnlock()

	for _, ch := range bus.subscribers {
		select {
		case ch <- evt:
		default:
			bus.logger.Warn("事件订阅者缓冲区满，跳过事件", "eventType", evt.EventType(), "eventID", evt.EventID())
		}
	}

	return nil
}

// Subscribe 订阅事件
func (bus *InMemoryEventBus) Subscribe(ctx context.Context) <-chan event.AuditEvent {
	ch := make(chan event.AuditEvent, 100) // 缓冲通道

	bus.mutex.Lock()
	bus.subscribers = append(bus.subscribers, ch)
	bus.mutex.Unlock()

	// 监听上下文取消，自动清理订阅
	go func() {
		<-ctx.Done()
		bus.unsubscribe(ch)
	}()

	return ch
}

// unsubscribe 取消订阅
func (bus *InMemoryEventBus) unsubscribe(ch chan event.AuditEvent) {
	bus.mutex.Lock()
	defer bus.mutex.Unlock()

	for i, subscriber := range bus.subscribers {
		if subscriber == ch {
			bus.subscribers = append(bus.subscribers[:i], bus.subscribers[i+1:]...)
			close(ch)
			break
		}
	}
}

// Close 关闭事件总线
func (bus *InMemoryEventBus) Close() error {
	bus.mutex.Lock()
	defer bus.mutex.Unlock()

	for _, ch := range bus.subscribers {
		close(ch)
	}
	bus.subscribers = nil
	return nil
}

// AuditService 审计服务
type AuditService struct {
	eventBus     AuditEventPublisher
	logWriter    *BufferedLogWriter
	repo         repository.OperationLogRepository
	logger       types.Logger
}

// NewAuditService 创建审计服务
func NewAuditService(
	eventBus AuditEventPublisher,
	logWriter *BufferedLogWriter,
	repo repository.OperationLogRepository,
	logger types.Logger,
) *AuditService {
	return &AuditService{
		eventBus:  eventBus,
		logWriter: logWriter,
		repo:      repo,
		logger:    logger,
	}
}

// LogDeviceOperation 记录设备操作
func (s *AuditService) LogDeviceOperation(
	userID, username, displayName, clientIP, userAgent string,
	deviceID, deviceName string,
	operation entity.OperationType,
	targetObject string,
) error {
	evt := event.NewDeviceOperationEvent(
		userID, username, displayName, clientIP, userAgent,
		deviceID, deviceName, operation, targetObject,
	)

	return s.eventBus.PublishDeviceOperation(evt)
}

// LogDeviceOperationWithError 记录设备操作失败
func (s *AuditService) LogDeviceOperationWithError(
	userID, username, displayName, clientIP, userAgent string,
	deviceID, deviceName string,
	operation entity.OperationType,
	targetObject, errorMessage string,
) error {
	evt := event.NewDeviceOperationEvent(
		userID, username, displayName, clientIP, userAgent,
		deviceID, deviceName, operation, targetObject,
	)
	evt.MarkFailure(errorMessage)

	return s.eventBus.PublishDeviceOperation(evt)
}

// StartLogConsumer 启动日志消费者
func (s *AuditService) StartLogConsumer(ctx context.Context, subscriber AuditEventSubscriber) {
	eventCh := subscriber.Subscribe(ctx)

	go func() {
		for {
			select {
			case evt, ok := <-eventCh:
				if !ok {
					s.logger.Info("审计事件订阅通道已关闭")
					return
				}

				// 转换事件为操作日志并写入缓冲区
				log := evt.ToOperationLog()
				if err := s.logWriter.AddLog(log); err != nil {
					s.logger.Error("添加操作日志到缓冲区失败", "error", err, "eventID", evt.EventID())
				}

			case <-ctx.Done():
				s.logger.Info("审计日志消费者停止")
				return
			}
		}
	}()
}