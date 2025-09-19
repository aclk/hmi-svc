package events

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	"go-backend/internal/shared/types"
)

// EventPublisher 事件发布器接口
type EventPublisher interface {
	PublishEvent(ctx context.Context, event types.DomainEvent) error
	PublishEvents(ctx context.Context, events []types.DomainEvent) error
	Subscribe(eventType string, handler EventHandler) error
	Unsubscribe(eventType string, handler EventHandler) error
	Close() error
}

// EventHandler 事件处理器函数类型
type EventHandler func(ctx context.Context, event types.DomainEvent) error

// InMemoryEventPublisher 内存事件发布器实现
type InMemoryEventPublisher struct {
	subscribers map[string][]EventHandler
	mu          sync.RWMutex
	logger      Logger
	metrics     *EventMetrics
	closed      bool
}

// Logger 日志接口
type Logger interface {
	Info(ctx context.Context, msg string, fields ...interface{})
	Error(ctx context.Context, msg string, err error, fields ...interface{})
	Debug(ctx context.Context, msg string, fields ...interface{})
}

// EventMetrics 事件指标
type EventMetrics struct {
	PublishedEvents   int64 `json:"published_events"`
	FailedEvents      int64 `json:"failed_events"`
	HandledEvents     int64 `json:"handled_events"`
	HandlerErrors     int64 `json:"handler_errors"`
	TotalSubscribers  int   `json:"total_subscribers"`
	LastEventTime     *time.Time `json:"last_event_time,omitempty"`
	LastErrorTime     *time.Time `json:"last_error_time,omitempty"`
	mu                sync.RWMutex
}

// NewInMemoryEventPublisher 创建内存事件发布器
func NewInMemoryEventPublisher(logger Logger) *InMemoryEventPublisher {
	return &InMemoryEventPublisher{
		subscribers: make(map[string][]EventHandler),
		logger:      logger,
		metrics:     &EventMetrics{},
		closed:      false,
	}
}

// PublishEvent 发布单个事件
func (p *InMemoryEventPublisher) PublishEvent(ctx context.Context, event types.DomainEvent) error {
	if p.closed {
		return fmt.Errorf("event publisher is closed")
	}

	p.mu.RLock()
	handlers, exists := p.subscribers[event.EventType()]
	p.mu.RUnlock()

	if !exists || len(handlers) == 0 {
		p.logger.Debug(ctx, "No handlers for event type", "eventType", event.EventType())
		return nil
	}

	p.logger.Debug(ctx, "Publishing event",
		"eventType", event.EventType(),
		"aggregateId", event.AggregateID(),
		"handlers", len(handlers),
	)

	// 更新指标
	p.updateMetrics(func(m *EventMetrics) {
		m.PublishedEvents++
		now := time.Now()
		m.LastEventTime = &now
	})

	// 异步处理事件以避免阻塞
	go p.handleEventAsync(ctx, event, handlers)

	return nil
}

// PublishEvents 发布多个事件
func (p *InMemoryEventPublisher) PublishEvents(ctx context.Context, events []types.DomainEvent) error {
	if p.closed {
		return fmt.Errorf("event publisher is closed")
	}

	for _, event := range events {
		if err := p.PublishEvent(ctx, event); err != nil {
			return err
		}
	}

	return nil
}

// Subscribe 订阅事件
func (p *InMemoryEventPublisher) Subscribe(eventType string, handler EventHandler) error {
	if p.closed {
		return fmt.Errorf("event publisher is closed")
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	p.subscribers[eventType] = append(p.subscribers[eventType], handler)

	p.logger.Info(context.Background(), "Subscribed to event type",
		"eventType", eventType,
		"totalHandlers", len(p.subscribers[eventType]),
	)

	// 更新指标
	p.updateMetrics(func(m *EventMetrics) {
		m.TotalSubscribers = p.countSubscribers()
	})

	return nil
}

// Unsubscribe 取消订阅事件
func (p *InMemoryEventPublisher) Unsubscribe(eventType string, handler EventHandler) error {
	if p.closed {
		return fmt.Errorf("event publisher is closed")
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	handlers, exists := p.subscribers[eventType]
	if !exists {
		return fmt.Errorf("no subscribers for event type: %s", eventType)
	}

	// 移除指定的处理器（通过函数地址比较）
	for i, h := range handlers {
		if &h == &handler {
			p.subscribers[eventType] = append(handlers[:i], handlers[i+1:]...)
			break
		}
	}

	// 如果没有处理器了，删除事件类型
	if len(p.subscribers[eventType]) == 0 {
		delete(p.subscribers, eventType)
	}

	p.logger.Info(context.Background(), "Unsubscribed from event type",
		"eventType", eventType,
		"remainingHandlers", len(p.subscribers[eventType]),
	)

	// 更新指标
	p.updateMetrics(func(m *EventMetrics) {
		m.TotalSubscribers = p.countSubscribers()
	})

	return nil
}

// Close 关闭事件发布器
func (p *InMemoryEventPublisher) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.closed {
		return nil
	}

	p.closed = true
	p.subscribers = make(map[string][]EventHandler)

	p.logger.Info(context.Background(), "Event publisher closed")

	return nil
}

// GetMetrics 获取事件指标
func (p *InMemoryEventPublisher) GetMetrics() EventMetrics {
	p.metrics.mu.RLock()
	defer p.metrics.mu.RUnlock()

	return *p.metrics
}

// GetSubscribers 获取订阅者信息
func (p *InMemoryEventPublisher) GetSubscribers() map[string]int {
	p.mu.RLock()
	defer p.mu.RUnlock()

	result := make(map[string]int)
	for eventType, handlers := range p.subscribers {
		result[eventType] = len(handlers)
	}

	return result
}

// handleEventAsync 异步处理事件
func (p *InMemoryEventPublisher) handleEventAsync(ctx context.Context, event types.DomainEvent, handlers []EventHandler) {
	for _, handler := range handlers {
		go func(h EventHandler) {
			defer func() {
				if r := recover(); r != nil {
					p.logger.Error(ctx, "Event handler panicked",
						fmt.Errorf("panic: %v", r),
						"eventType", event.EventType(),
						"aggregateId", event.AggregateID(),
					)

					p.updateMetrics(func(m *EventMetrics) {
						m.HandlerErrors++
						now := time.Now()
						m.LastErrorTime = &now
					})
				}
			}()

			if err := h(ctx, event); err != nil {
				p.logger.Error(ctx, "Event handler failed", err,
					"eventType", event.EventType(),
					"aggregateId", event.AggregateID(),
				)

				p.updateMetrics(func(m *EventMetrics) {
					m.HandlerErrors++
					now := time.Now()
					m.LastErrorTime = &now
				})
			} else {
				p.updateMetrics(func(m *EventMetrics) {
					m.HandledEvents++
				})
			}
		}(handler)
	}
}

// updateMetrics 更新指标
func (p *InMemoryEventPublisher) updateMetrics(fn func(*EventMetrics)) {
	p.metrics.mu.Lock()
	defer p.metrics.mu.Unlock()
	fn(p.metrics)
}

// countSubscribers 统计订阅者数量
func (p *InMemoryEventPublisher) countSubscribers() int {
	total := 0
	for _, handlers := range p.subscribers {
		total += len(handlers)
	}
	return total
}

// AsyncEventPublisher 异步事件发布器（使用队列）
type AsyncEventPublisher struct {
	*InMemoryEventPublisher
	eventQueue  chan types.DomainEvent
	workerCount int
	workers     sync.WaitGroup
	ctx         context.Context
	cancel      context.CancelFunc
}

// NewAsyncEventPublisher 创建异步事件发布器
func NewAsyncEventPublisher(logger Logger, queueSize, workerCount int) *AsyncEventPublisher {
	ctx, cancel := context.WithCancel(context.Background())

	publisher := &AsyncEventPublisher{
		InMemoryEventPublisher: NewInMemoryEventPublisher(logger),
		eventQueue:            make(chan types.DomainEvent, queueSize),
		workerCount:           workerCount,
		ctx:                   ctx,
		cancel:                cancel,
	}

	// 启动工作协程
	for i := 0; i < workerCount; i++ {
		publisher.workers.Add(1)
		go publisher.worker(i)
	}

	return publisher
}

// PublishEvent 发布事件到队列
func (p *AsyncEventPublisher) PublishEvent(ctx context.Context, event types.DomainEvent) error {
	if p.closed {
		return fmt.Errorf("event publisher is closed")
	}

	select {
	case p.eventQueue <- event:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-p.ctx.Done():
		return fmt.Errorf("event publisher is shutting down")
	}
}

// Close 关闭异步事件发布器
func (p *AsyncEventPublisher) Close() error {
	// 关闭队列
	p.cancel()
	close(p.eventQueue)

	// 等待所有工作协程完成
	p.workers.Wait()

	// 关闭底层发布器
	return p.InMemoryEventPublisher.Close()
}

// worker 工作协程
func (p *AsyncEventPublisher) worker(id int) {
	defer p.workers.Done()

	p.logger.Info(p.ctx, "Event worker started", "workerId", id)

	for {
		select {
		case event, ok := <-p.eventQueue:
			if !ok {
				p.logger.Info(p.ctx, "Event worker stopped", "workerId", id)
				return
			}

			// 使用底层发布器处理事件
			if err := p.InMemoryEventPublisher.PublishEvent(p.ctx, event); err != nil {
				p.logger.Error(p.ctx, "Failed to publish event", err,
					"workerId", id,
					"eventType", event.EventType(),
				)
			}

		case <-p.ctx.Done():
			p.logger.Info(p.ctx, "Event worker stopped", "workerId", id)
			return
		}
	}
}

// GetQueueStats 获取队列统计信息
func (p *AsyncEventPublisher) GetQueueStats() QueueStats {
	return QueueStats{
		QueueSize:    len(p.eventQueue),
		QueueCapacity: cap(p.eventQueue),
		WorkerCount:  p.workerCount,
		IsRunning:    p.ctx.Err() == nil,
	}
}

// QueueStats 队列统计信息
type QueueStats struct {
	QueueSize     int  `json:"queue_size"`
	QueueCapacity int  `json:"queue_capacity"`
	WorkerCount   int  `json:"worker_count"`
	IsRunning     bool `json:"is_running"`
}

// EventStore 事件存储接口
type EventStore interface {
	SaveEvent(ctx context.Context, event types.DomainEvent) error
	SaveEvents(ctx context.Context, events []types.DomainEvent) error
	LoadEvents(ctx context.Context, aggregateID interface{}, fromVersion int) ([]types.DomainEvent, error)
	LoadAllEvents(ctx context.Context, fromTimestamp time.Time) ([]types.DomainEvent, error)
}

// StoredEvent 存储的事件
type StoredEvent struct {
	ID          string    `json:"id" gorm:"primaryKey"`
	AggregateID string    `json:"aggregate_id" gorm:"index"`
	EventType   string    `json:"event_type" gorm:"index"`
	EventData   string    `json:"event_data"`
	Version     int       `json:"version"`
	OccurredAt  time.Time `json:"occurred_at" gorm:"index"`
	CreatedAt   time.Time `json:"created_at"`
}

// InMemoryEventStore 内存事件存储实现
type InMemoryEventStore struct {
	events []StoredEvent
	mu     sync.RWMutex
}

// NewInMemoryEventStore 创建内存事件存储
func NewInMemoryEventStore() *InMemoryEventStore {
	return &InMemoryEventStore{
		events: make([]StoredEvent, 0),
	}
}

// SaveEvent 保存单个事件
func (s *InMemoryEventStore) SaveEvent(ctx context.Context, event types.DomainEvent) error {
	return s.SaveEvents(ctx, []types.DomainEvent{event})
}

// SaveEvents 保存多个事件
func (s *InMemoryEventStore) SaveEvents(ctx context.Context, events []types.DomainEvent) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, event := range events {
		eventData, err := json.Marshal(event.EventData())
		if err != nil {
			return fmt.Errorf("failed to marshal event data: %w", err)
		}

		storedEvent := StoredEvent{
			ID:          fmt.Sprintf("%s-%d", event.AggregateID(), time.Now().UnixNano()),
			AggregateID: fmt.Sprintf("%v", event.AggregateID()),
			EventType:   event.EventType(),
			EventData:   string(eventData),
			OccurredAt:  event.OccurredAt(),
			CreatedAt:   time.Now(),
		}

		s.events = append(s.events, storedEvent)
	}

	return nil
}

// LoadEvents 加载聚合的事件
func (s *InMemoryEventStore) LoadEvents(ctx context.Context, aggregateID interface{}, fromVersion int) ([]types.DomainEvent, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	aggregateIDStr := fmt.Sprintf("%v", aggregateID)
	var result []types.DomainEvent

	for _, stored := range s.events {
		if stored.AggregateID == aggregateIDStr && stored.Version >= fromVersion {
			// 这里需要根据事件类型反序列化为具体的事件类型
			// 为简化示例，这里只返回基本信息
			result = append(result, &GenericEvent{
				Type:        stored.EventType,
				AggregateId: stored.AggregateID,
				Data:        stored.EventData,
				Timestamp:   stored.OccurredAt,
			})
		}
	}

	return result, nil
}

// LoadAllEvents 加载所有事件
func (s *InMemoryEventStore) LoadAllEvents(ctx context.Context, fromTimestamp time.Time) ([]types.DomainEvent, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []types.DomainEvent

	for _, stored := range s.events {
		if stored.OccurredAt.After(fromTimestamp) {
			result = append(result, &GenericEvent{
				Type:        stored.EventType,
				AggregateId: stored.AggregateID,
				Data:        stored.EventData,
				Timestamp:   stored.OccurredAt,
			})
		}
	}

	return result, nil
}

// GenericEvent 通用事件实现
type GenericEvent struct {
	Type        string    `json:"type"`
	AggregateId string    `json:"aggregate_id"`
	Data        string    `json:"data"`
	Timestamp   time.Time `json:"timestamp"`
}

// EventType 事件类型
func (e *GenericEvent) EventType() string {
	return e.Type
}

// AggregateID 聚合ID
func (e *GenericEvent) AggregateID() interface{} {
	return e.AggregateId
}

// OccurredAt 发生时间
func (e *GenericEvent) OccurredAt() time.Time {
	return e.Timestamp
}

// EventData 事件数据
func (e *GenericEvent) EventData() interface{} {
	return e.Data
}