package framework

import (
	"fmt"
	"sync"
	"time"

	"go-backend/internal/shared/types"
)

// MockSystem 统一Mock系统管理器
type MockSystem struct {
	logger      types.Logger
	mocks       map[string]interface{}
	callHistory []MockCall
	mutex       sync.RWMutex
}

// MockCall Mock调用记录
type MockCall struct {
	Method   string                 `json:"method"`
	Args     []interface{}          `json:"args"`
	Result   []interface{}          `json:"result"`
	Error    error                  `json:"error"`
	Duration int64                  `json:"duration"`
	Time     int64                  `json:"timestamp"`
	Context  map[string]interface{} `json:"context,omitempty"`
}

// MockScenario Mock场景配置
type MockScenario struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Config      map[string]interface{} `json:"config"`
	Enabled     bool                   `json:"enabled"`
}

// NewMockSystem 创建Mock系统
func NewMockSystem(logger types.Logger) *MockSystem {
	return &MockSystem{
		logger:      logger,
		mocks:       make(map[string]interface{}),
		callHistory: make([]MockCall, 0),
	}
}

// RegisterMock 注册Mock对象
func (ms *MockSystem) RegisterMock(name string, mock interface{}) {
	ms.mutex.Lock()
	defer ms.mutex.Unlock()
	ms.mocks[name] = mock
}

// GetMock 获取Mock对象
func (ms *MockSystem) GetMock(name string) interface{} {
	ms.mutex.RLock()
	defer ms.mutex.RUnlock()
	return ms.mocks[name]
}

// RecordCall 记录Mock调用
func (ms *MockSystem) RecordCall(method string, args []interface{}, result []interface{}, err error, duration int64) {
	ms.mutex.Lock()
	defer ms.mutex.Unlock()

	call := MockCall{
		Method:   method,
		Args:     args,
		Result:   result,
		Error:    err,
		Duration: duration,
		Time:     getCurrentTimeMillis(),
	}

	ms.callHistory = append(ms.callHistory, call)
}

// GetCallHistory 获取调用历史
func (ms *MockSystem) GetCallHistory() []MockCall {
	ms.mutex.RLock()
	defer ms.mutex.RUnlock()

	// 返回副本避免并发修改
	history := make([]MockCall, len(ms.callHistory))
	copy(history, ms.callHistory)
	return history
}

// GetCallCount 获取调用次数
func (ms *MockSystem) GetCallCount() int {
	ms.mutex.RLock()
	defer ms.mutex.RUnlock()
	return len(ms.callHistory)
}

// GetCallsByMethod 根据方法获取调用记录
func (ms *MockSystem) GetCallsByMethod(method string) []MockCall {
	ms.mutex.RLock()
	defer ms.mutex.RUnlock()

	var calls []MockCall
	for _, call := range ms.callHistory {
		if call.Method == method {
			calls = append(calls, call)
		}
	}
	return calls
}

// Reset 重置Mock系统
func (ms *MockSystem) Reset() {
	ms.mutex.Lock()
	defer ms.mutex.Unlock()

	ms.callHistory = make([]MockCall, 0)

	// 重置所有Mock对象（如果它们有Reset方法）
	for name, mock := range ms.mocks {
		if reseter, ok := mock.(interface{ Reset() }); ok {
			reseter.Reset()
		}
	}
}

// ClearMocks 清空所有Mock对象
func (ms *MockSystem) ClearMocks() {
	ms.mutex.Lock()
	defer ms.mutex.Unlock()
	ms.mocks = make(map[string]interface{})
	ms.callHistory = make([]MockCall, 0)
}

// AssertMethodCalled 断言方法被调用
func (ms *MockSystem) AssertMethodCalled(method string, times ...int) bool {
	calls := ms.GetCallsByMethod(method)
	if len(times) == 0 {
		return len(calls) > 0
	}
	return len(calls) == times[0]
}

// AssertMethodNotCalled 断言方法未被调用
func (ms *MockSystem) AssertMethodNotCalled(method string) bool {
	return !ms.AssertMethodCalled(method)
}

// GetLastCall 获取最后一次调用
func (ms *MockSystem) GetLastCall(method string) *MockCall {
	calls := ms.GetCallsByMethod(method)
	if len(calls) == 0 {
		return nil
	}
	return &calls[len(calls)-1]
}

// PrintCallSummary 打印调用摘要
func (ms *MockSystem) PrintCallSummary() {
	ms.mutex.RLock()
	defer ms.mutex.RUnlock()

	methodCounts := make(map[string]int)
	for _, call := range ms.callHistory {
		methodCounts[call.Method]++
	}

	fmt.Printf("=== Mock Call Summary ===\n")
	for method, count := range methodCounts {
		fmt.Printf("%s: %d calls\n", method, count)
	}
	fmt.Printf("Total calls: %d\n", len(ms.callHistory))
}

// getCurrentTimeMillis 获取当前时间毫秒
func getCurrentTimeMillis() int64 {
	return getCurrentTime().UnixNano() / int64(time.Millisecond)
}

// getCurrentTime 获取当前时间（可被MockClock替换）
var getCurrentTime = func() time.Time {
	return time.Now()
}

// SetCurrentTime 设置当前时间（用于测试）
func SetCurrentTime(timeFunc func() time.Time) {
	getCurrentTime = timeFunc
}

// MockBuilder Mock构建器
type MockBuilder struct {
	mockSystem *MockSystem
	mockName   string
	scenarios  []MockScenario
}

// NewMockBuilder 创建Mock构建器
func NewMockBuilder(mockSystem *MockSystem, mockName string) *MockBuilder {
	return &MockBuilder{
		mockSystem: mockSystem,
		mockName:   mockName,
		scenarios:  make([]MockScenario, 0),
	}
}

// WithSuccessScenario 添加成功场景
func (mb *MockBuilder) WithSuccessScenario(description string) *MockBuilder {
	scenario := MockScenario{
		Name:        "success",
		Description: description,
		Config:      map[string]interface{}{"result": "success", "error": nil},
		Enabled:     true,
	}
	mb.scenarios = append(mb.scenarios, scenario)
	return mb
}

// WithErrorScenario 添加错误场景
func (mb *MockBuilder) WithErrorScenario(description string, err error) *MockBuilder {
	scenario := MockScenario{
		Name:        "error",
		Description: description,
		Config:      map[string]interface{}{"result": nil, "error": err},
		Enabled:     true,
	}
	mb.scenarios = append(mb.scenarios, scenario)
	return mb
}

// WithTimeoutScenario 添加超时场景
func (mb *MockBuilder) WithTimeoutScenario(description string, timeout time.Duration) *MockBuilder {
	scenario := MockScenario{
		Name:        "timeout",
		Description: description,
		Config:      map[string]interface{}{"timeout": timeout},
		Enabled:     true,
	}
	mb.scenarios = append(mb.scenarios, scenario)
	return mb
}

// WithIntermittentFailure 添加间歇性失败场景
func (mb *MockBuilder) WithIntermittentFailure(description string, failureRate float64) *MockBuilder {
	scenario := MockScenario{
		Name:        "intermittent_failure",
		Description: description,
		Config:      map[string]interface{}{"failure_rate": failureRate},
		Enabled:     true,
	}
	mb.scenarios = append(mb.scenarios, scenario)
	return mb
}

// Build 构建Mock对象
func (mb *MockBuilder) Build() interface{} {
	// 创建基础Mock对象
	mock := &BaseMock{
		name:        mb.mockName,
		scenarios:   mb.scenarios,
		callCount:   0,
		mockSystem:  mb.mockSystem,
	}

	// 注册到Mock系统
	mb.mockSystem.RegisterMock(mb.mockName, mock)

	return mock
}

// BaseMock 基础Mock实现
type BaseMock struct {
	name       string
	scenarios  []MockScenario
	callCount  int
	mockSystem *MockSystem
}

// Reset 重置Mock状态
func (bm *BaseMock) Reset() {
	bm.callCount = 0
}

// GetCallCount 获取调用次数
func (bm *BaseMock) GetCallCount() int {
	return bm.callCount
}

// GetName 获取Mock名称
func (bm *BaseMock) GetName() string {
	return bm.name
}

// GetScenarios 获取所有场景
func (bm *BaseMock) GetScenarios() []MockScenario {
	return bm.scenarios
}

// EnableScenario 启用场景
func (bm *BaseMock) EnableScenario(scenarioName string) {
	for i, scenario := range bm.scenarios {
		if scenario.Name == scenarioName {
			bm.scenarios[i].Enabled = true
			break
		}
	}
}

// DisableScenario 禁用场景
func (bm *BaseMock) DisableScenario(scenarioName string) {
	for i, scenario := range bm.scenarios {
		if scenario.Name == scenarioName {
			bm.scenarios[i].Enabled = false
			break
		}
	}
}

// SelectActiveScenario 选择活跃场景
func (bm *BaseMock) SelectActiveScenario() *MockScenario {
	// 优先返回启用的场景
	for _, scenario := range bm.scenarios {
		if scenario.Enabled {
			return &scenario
		}
	}

	// 如果没有启用场景，返回成功场景
	for _, scenario := range bm.scenarios {
		if scenario.Name == "success" {
			return &scenario
		}
	}

	// 默认场景
	return &MockScenario{
		Name:        "default",
		Description: "Default success scenario",
		Config:      map[string]interface{}{"result": "success", "error": nil},
		Enabled:     true,
	}
}

// RecordCall 记录调用
func (bm *BaseMock) RecordCall(method string, args []interface{}, result []interface{}, err error, duration int64) {
	bm.callCount++
	if bm.mockSystem != nil {
		bm.mockSystem.RecordCall(method, args, result, err, duration)
	}
}