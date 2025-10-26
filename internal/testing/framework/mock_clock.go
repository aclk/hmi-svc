package framework

import (
	"sync"
	"time"
)

// MockClock 可控制的模拟时钟，用于测试
type MockClock struct {
	mu       sync.RWMutex
	now      time.Time
	timers   []*MockTimer
	tickers  []*MockTicker
	stopped  bool
}

// MockTimer 模拟定时器
type MockTimer struct {
	clock     *MockClock
	when      time.Time
	c         chan time.Time
	d         time.Duration
	f         func(time.Time)
	index     int
	stopped   bool
}

// MockTicker 模拟周期定时器
type MockTicker struct {
	clock   *MockClock
	when    time.Time
	period  time.Duration
	c       chan time.Time
	stopped bool
}

// NewMockClock 创建新的模拟时钟
func NewMockClock() *MockClock {
	return &MockClock{
		now:     time.Now().UTC(),
		timers:  make([]*MockTimer, 0),
		tickers: make([]*MockTicker, 0),
	}
}

// Now 返回当前时间
func (mc *MockClock) Now() time.Time {
	mc.mu.RLock()
	defer mc.mu.RUnlock()
	return mc.now
}

// Since 返回从指定时间到现在的时间间隔
func (mc *MockClock) Since(t time.Time) time.Duration {
	return mc.Now().Sub(t)
}

// Until 返回从现在到指定时间的时间间隔
func (mc *MockClock) Until(t time.Time) time.Duration {
	return t.Sub(mc.Now())
}

// Set 设置当前时间
func (mc *MockClock) Set(t time.Time) {
	mc.mu.Lock()
	defer mc.mu.Unlock()
	mc.now = t.UTC()
	mc.processTimersAndTickers()
}

// Add 增加时间
func (mc *MockClock) Add(d time.Duration) {
	mc.Set(mc.Now().Add(d))
}

// Sleep 模拟睡眠
func (mc *MockClock) Sleep(d time.Duration) {
	start := mc.Now()
	mc.Add(d)
	// 确保至少过去了指定的时间
	for mc.Now().Before(start.Add(d)) {
		mc.Add(time.Nanosecond)
	}
}

// Timer 创建一个新的定时器
func (mc *MockClock) Timer(d time.Duration) *MockTimer {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	timer := &MockTimer{
		clock: mc,
		when:  mc.now.Add(d),
		c:     make(chan time.Time, 1),
		d:     d,
	}

	mc.timers = append(mc.timers, timer)
	return timer
}

// After 返回一个通道，在指定时间后发送当前时间
func (mc *MockClock) After(d time.Duration) <-chan time.Time {
	return mc.Timer(d).C()
}

// AfterFunc 在指定时间后执行函数
func (mc *MockClock) AfterFunc(d time.Duration, f func(time.Time)) *MockTimer {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	timer := &MockTimer{
		clock: mc,
		when:  mc.now.Add(d),
		c:     make(chan time.Time, 1),
		d:     d,
		f:     f,
	}

	mc.timers = append(mc.timers, timer)
	return timer
}

// Ticker 创建一个新的周期定时器
func (mc *MockClock) Ticker(d time.Duration) *MockTicker {
	if d <= 0 {
		panic("non-positive interval for Ticker")
	}

	mc.mu.Lock()
	defer mc.mu.Unlock()

	ticker := &MockTicker{
		clock:  mc,
		when:   mc.now.Add(d),
		period: d,
		c:      make(chan time.Time, 1),
	}

	mc.tickers = append(mc.tickers, ticker)
	return ticker
}

// Tick 返回一个通道，定期发送时间
func (mc *MockClock) Tick(d time.Duration) <-chan time.Time {
	if d <= 0 {
		return nil
	}
	return mc.Ticker(d).C()
}

// processTimersAndTickers 处理所有定时器和周期定时器
func (mc *MockClock) processTimersAndTickers() {
	// 处理一次性定时器
	for _, timer := range mc.timers {
		if !timer.stopped && !mc.now.Before(timer.when) {
			if timer.f != nil {
				go timer.f(mc.now)
			} else {
				select {
				case timer.c <- mc.now:
				default:
				}
			}
			timer.stopped = true
		}
	}

	// 处理周期定时器
	for _, ticker := range mc.tickers {
		if !ticker.stopped {
			for !mc.now.Before(ticker.when) {
				select {
				case ticker.c <- ticker.when:
				default:
				}
				ticker.when = ticker.when.Add(ticker.period)
			}
		}
	}
}

// Stop 停止时钟
func (mc *MockClock) Stop() {
	mc.mu.Lock()
	defer mc.mu.Unlock()
	mc.stopped = true

	// 停止所有定时器
	for _, timer := range mc.timers {
		timer.Stop()
	}

	// 停止所有周期定时器
	for _, ticker := range mc.tickers {
		ticker.Stop()
	}
}

// Reset 重置时钟
func (mc *MockClock) Reset(t time.Time) {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	mc.now = t.UTC()
	mc.timers = mc.timers[:0]
	mc.tickers = mc.tickers[:0]
	mc.stopped = false
}

// MockTimer 方法

// C 返回定时器的通道
func (mt *MockTimer) C() <-chan time.Time {
	return mt.c
}

// Stop 停止定时器
func (mt *MockTimer) Stop() bool {
	mt.clock.mu.Lock()
	defer mt.clock.mu.Unlock()

	if mt.stopped {
		return false
	}

	mt.stopped = true
	return true
}

// Reset 重置定时器
func (mt *MockTimer) Reset(d time.Duration) bool {
	mt.clock.mu.Lock()
	defer mt.clock.mu.Unlock()

	wasActive := !mt.stopped

	mt.when = mt.clock.now.Add(d)
	mt.d = d
	mt.stopped = false

	return wasActive
}

// MockTicker 方法

// C 返回周期定时器的通道
func (mt *MockTicker) C() <-chan time.Time {
	return mt.c
}

// Stop 停止周期定时器
func (mt *MockTicker) Stop() {
	mt.clock.mu.Lock()
	defer mt.clock.mu.Unlock()

	mt.stopped = true
}

// Reset 重置周期定时器
func (mt *MockTicker) Reset(d time.Duration) {
	mt.clock.mu.Lock()
	defer mt.clock.mu.Unlock()

	mt.period = d
	mt.when = mt.clock.now.Add(d)
	mt.stopped = false
}

// Clock 接口定义
type Clock interface {
	Now() time.Time
	Since(t time.Time) time.Duration
	Until(t time.Time) time.Duration
	Sleep(d time.Duration)
	Timer(d time.Duration) *MockTimer
	After(d time.Duration) <-chan time.Time
	AfterFunc(d time.Duration, f func(time.Time)) *MockTimer
	Ticker(d time.Duration) *MockTicker
	Tick(d time.Duration) <-chan time.Time
}

// 确保MockClock实现了Clock接口
var _ Clock = (*MockClock)(nil)