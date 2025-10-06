package device

import (
	"sync"
	"time"

	"go-backend/internal/shared/types"
)

// InMemoryEventBus 内存事件总线实现
type InMemoryEventBus struct {
	subscribers []chan DeviceEvent
	mutex       sync.RWMutex
	logger      types.Logger
	bufferSize  int
}

// NewInMemoryEventBus 创建内存事件总线
func NewInMemoryEventBus(logger types.Logger) *InMemoryEventBus {
	return &InMemoryEventBus{
		subscribers: make([]chan DeviceEvent, 0),
		logger:      logger,
		bufferSize:  100, // 缓冲区大小
	}
}

// PublishDeviceEvent 发布设备事件
func (bus *InMemoryEventBus) PublishDeviceEvent(event DeviceEvent) {
	bus.mutex.RLock()
	defer bus.mutex.RUnlock()

	// 设置时间戳
	if event.Timestamp.IsZero() {
		event.Timestamp = time.Now()
	}

	// 发送给所有订阅者
	for i, subscriber := range bus.subscribers {
		select {
		case subscriber <- event:
			// 事件发送成功
		default:
			// 订阅者通道已满，跳过
			bus.logger.Warn("事件订阅者通道已满，跳过事件", "subscriber_index", i, "event_type", event.Type)
		}
	}

	bus.logger.Debug("设备事件已发布", "device_id", event.DeviceID, "event_type", event.Type)
}

// SubscribeDeviceEvents 订阅设备事件
func (bus *InMemoryEventBus) SubscribeDeviceEvents() <-chan DeviceEvent {
	bus.mutex.Lock()
	defer bus.mutex.Unlock()

	// 创建带缓冲的通道
	subscriber := make(chan DeviceEvent, bus.bufferSize)
	bus.subscribers = append(bus.subscribers, subscriber)

	bus.logger.Info("新增设备事件订阅者", "total_subscribers", len(bus.subscribers))

	return subscriber
}

// UnsubscribeDeviceEvents 取消订阅设备事件
func (bus *InMemoryEventBus) UnsubscribeDeviceEvents(subscriber <-chan DeviceEvent) {
	bus.mutex.Lock()
	defer bus.mutex.Unlock()

	// 查找并移除订阅者
	for i, sub := range bus.subscribers {
		if sub == subscriber {
			// 关闭通道
			close(sub)
			// 从切片中移除
			bus.subscribers = append(bus.subscribers[:i], bus.subscribers[i+1:]...)
			bus.logger.Info("移除设备事件订阅者", "total_subscribers", len(bus.subscribers))
			return
		}
	}
}

// GetSubscriberCount 获取订阅者数量
func (bus *InMemoryEventBus) GetSubscriberCount() int {
	bus.mutex.RLock()
	defer bus.mutex.RUnlock()
	return len(bus.subscribers)
}

// Close 关闭事件总线
func (bus *InMemoryEventBus) Close() {
	bus.mutex.Lock()
	defer bus.mutex.Unlock()

	// 关闭所有订阅者通道
	for _, subscriber := range bus.subscribers {
		close(subscriber)
	}

	// 清空订阅者列表
	bus.subscribers = make([]chan DeviceEvent, 0)
	bus.logger.Info("设备事件总线已关闭")
}