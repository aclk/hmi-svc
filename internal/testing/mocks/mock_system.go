package mocks

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/stretchr/testify/mock"

	"go-backend/internal/domain/plc/entity"
	"go-backend/internal/domain/device/entity"
	"go-backend/internal/domain/inventory/entity"
	"go-backend/internal/shared/types"
)

// MockSystem 综合Mock系统管理器
type MockSystem struct {
	// Mock组件
	PLCService       *MockPLCService
	Database         *MockDatabase
	Cache            *MockCache
	ExternalAPIs     map[string]*MockExternalAPI
	WebSocket        *MockWebSocket
	EventBus         *MockEventBus

	// 配置
	Config           *MockSystemConfig

	// 状态管理
	mu               sync.RWMutex
	activeMocks      map[string]bool
	callHistory      []MockCall
	scenarios        map[string]*MockScenario
	currentScenario  string

	// 数据存储
	storedData       map[string]interface{}
	sequences        map[string]*MockSequence
}

// MockSystemConfig Mock系统配置
type MockSystemConfig struct {
	AutoRecordCalls    bool          // 自动记录所有调用
	DefaultDelay       time.Duration // 默认响应延迟
	EnableScenarios    bool          // 启用场景管理
	PersistData        bool          // 持久化数据
	StrictMatching     bool          // 严格参数匹配
}

// MockCall Mock调用记录
type MockCall struct {
	Timestamp    time.Time
	Component    string
	Method       string
	Arguments    []interface{}
	ReturnValues []interface{}
	Error        error
	Duration     time.Duration
}

// MockScenario Mock场景
type MockScenario struct {
	Name         string
	Description  string
	Setup        func(*MockSystem)
	Cleanup      func(*MockSystem)
	ExpectedCalls []ExpectedCall
}

// ExpectedCall 期望的调用
type ExpectedCall struct {
	Component    string
	Method       string
	Arguments    []interface{}
	ReturnValues []interface{}
	Error        error
	Delay        time.Duration
	Times        int // 调用次数，0表示不限次数
}

// MockSequence Mock序列
type MockSequence struct {
	Name      string
	Steps     []MockStep
	Current   int
	Completed bool
}

// MockStep Mock步骤
type MockStep struct {
	Condition   func() bool // 执行条件
	Action      func()      // 执行动作
	Expectation interface{} // 期望结果
}

// NewMockSystem 创建新的Mock系统
func NewMockSystem(config *MockSystemConfig) *MockSystem {
	if config == nil {
		config = &MockSystemConfig{
			AutoRecordCalls: true,
			DefaultDelay:    0,
			EnableScenarios: true,
			PersistData:     false,
			StrictMatching:  false,
		}
	}

	system := &MockSystem{
		Config:          config,
		activeMocks:     make(map[string]bool),
		callHistory:     make([]MockCall, 0),
		scenarios:       make(map[string]*MockScenario),
		storedData:      make(map[string]interface{}),
		sequences:       make(map[string]*MockSequence),
		ExternalAPIs:    make(map[string]*MockExternalAPI),
	}

	// 初始化Mock组件
	system.initializeMocks()

	return system
}

// initializeMocks 初始化Mock组件
func (ms *MockSystem) initializeMocks() {
	ms.PLCService = NewMockPLCService(ms)
	ms.Database = NewMockDatabase(ms)
	ms.Cache = NewMockCache(ms)
	ms.WebSocket = NewMockWebSocket(ms)
	ms.EventBus = NewMockEventBus(ms)

	// 默认激活所有Mock
	ms.activeMocks["plc"] = true
	ms.activeMocks["database"] = true
	ms.activeMocks["cache"] = true
	ms.activeMocks["websocket"] = true
	ms.activeMocks["eventbus"] = true
}

// RecordCall 记录Mock调用
func (ms *MockSystem) RecordCall(component, method string, args, returns []interface{}, err error, duration time.Duration) {
	if !ms.Config.AutoRecordCalls {
		return
	}

	ms.mu.Lock()
	defer ms.mu.Unlock()

	call := MockCall{
		Timestamp:    time.Now(),
		Component:    component,
		Method:       method,
		Arguments:    args,
		ReturnValues: returns,
		Error:        err,
		Duration:     duration,
	}

	ms.callHistory = append(ms.callHistory, call)

	// 限制历史记录数量
	if len(ms.callHistory) > 10000 {
		ms.callHistory = ms.callHistory[5000:]
	}
}

// GetCallHistory 获取调用历史
func (ms *MockSystem) GetCallHistory() []MockCall {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	// 返回副本
	history := make([]MockCall, len(ms.callHistory))
	copy(history, ms.callHistory)
	return history
}

// GetCallsByComponent 根据组件获取调用历史
func (ms *MockSystem) GetCallsByComponent(component string) []MockCall {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	var calls []MockCall
	for _, call := range ms.callHistory {
		if call.Component == component {
			calls = append(calls, call)
		}
	}
	return calls
}

// GetCallsByMethod 根据方法获取调用历史
func (ms *MockSystem) GetCallsByMethod(method string) []MockCall {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	var calls []MockCall
	for _, call := range ms.callHistory {
		if call.Method == method {
			calls = append(calls, call)
		}
	}
	return calls
}

// ActivateMock 激活Mock组件
func (ms *MockSystem) ActivateMock(component string) {
	ms.mu.Lock()
	defer ms.mu.Unlock()
	ms.activeMocks[component] = true
}

// DeactivateMock 停用Mock组件
func (ms *MockSystem) DeactivateMock(component string) {
	ms.mu.Lock()
	defer ms.mu.Unlock()
	ms.activeMocks[component] = false
}

// IsMockActive 检查Mock是否激活
func (ms *MockSystem) IsMockActive(component string) bool {
	ms.mu.RLock()
	defer ms.mu.RUnlock()
	return ms.activeMocks[component]
}

// StoreData 存储数据
func (ms *MockSystem) StoreData(key string, value interface{}) {
	ms.mu.Lock()
	defer ms.mu.Unlock()
	ms.storedData[key] = value
}

// RetrieveData 检索数据
func (ms *MockSystem) RetrieveData(key string) (interface{}, bool) {
	ms.mu.RLock()
	defer ms.mu.RUnlock()
	value, exists := ms.storedData[key]
	return value, exists
}

// ClearData 清除数据
func (ms *MockSystem) ClearData() {
	ms.mu.Lock()
	defer ms.mu.Unlock()
	ms.storedData = make(map[string]interface{})
}

// RegisterScenario 注册Mock场景
func (ms *MockSystem) RegisterScenario(scenario *MockScenario) error {
	if !ms.Config.EnableScenarios {
		return fmt.Errorf("scenarios are disabled")
	}

	ms.mu.Lock()
	defer ms.mu.Unlock()

	ms.scenarios[scenario.Name] = scenario
	return nil
}

// LoadScenario 加载Mock场景
func (ms *MockSystem) LoadScenario(name string) error {
	if !ms.Config.EnableScenarios {
		return fmt.Errorf("scenarios are disabled")
	}

	ms.mu.Lock()
	defer ms.mu.Unlock()

	scenario, exists := ms.scenarios[name]
	if !exists {
		return fmt.Errorf("scenario not found: %s", name)
	}

	// 清理当前场景
	if ms.currentScenario != "" {
		if currentScenario, exists := ms.scenarios[ms.currentScenario]; exists && currentScenario.Cleanup != nil {
			currentScenario.Cleanup(ms)
		}
	}

	// 设置新场景
	ms.currentScenario = name
	if scenario.Setup != nil {
		scenario.Setup(ms)
	}

	return nil
}

// GetCurrentScenario 获取当前场景
func (ms *MockSystem) GetCurrentScenario() string {
	ms.mu.RLock()
	defer ms.mu.RUnlock()
	return ms.currentScenario
}

// CreateSequence 创建Mock序列
func (ms *MockSystem) CreateSequence(name string, steps []MockStep) *MockSequence {
	sequence := &MockSequence{
		Name:    name,
		Steps:   steps,
		Current: 0,
	}

	ms.mu.Lock()
	ms.sequences[name] = sequence
	ms.mu.Unlock()

	return sequence
}

// ExecuteSequence 执行Mock序列
func (ms *MockSystem) ExecuteSequence(name string) error {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	sequence, exists := ms.sequences[name]
	if !exists {
		return fmt.Errorf("sequence not found: %s", name)
	}

	for sequence.Current < len(sequence.Steps) {
		step := sequence.Steps[sequence.Current]

		// 检查执行条件
		if step.Condition != nil && !step.Condition() {
			break // 条件不满足，暂停执行
		}

		// 执行动作
		if step.Action != nil {
			step.Action()
		}

		sequence.Current++
	}

	// 检查是否完成
	if sequence.Current >= len(sequence.Steps) {
		sequence.Completed = true
	}

	return nil
}

// Reset 重置Mock系统
func (ms *MockSystem) Reset() {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	// 清理调用历史
	ms.callHistory = make([]MockCall, 0)

	// 清理数据
	if !ms.Config.PersistData {
		ms.storedData = make(map[string]interface{})
	}

	// 重置序列
	for _, sequence := range ms.sequences {
		sequence.Current = 0
		sequence.Completed = false
	}

	// 重置当前场景
	if ms.currentScenario != "" {
		if scenario, exists := ms.scenarios[ms.currentScenario]; exists && scenario.Cleanup != nil {
			scenario.Cleanup(ms)
		}
		ms.currentScenario = ""
	}

	// 重置各个Mock组件
	ms.PLCService.Reset()
	ms.Database.Reset()
	ms.Cache.Reset()
	ms.WebSocket.Reset()
	ms.EventBus.Reset()

	// 重置外部API Mocks
	for _, api := range ms.ExternalAPIs {
		api.Reset()
	}
}

// GetStatistics 获取Mock统计信息
func (ms *MockSystem) GetStatistics() map[string]interface{} {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	stats := map[string]interface{}{
		"total_calls":     len(ms.callHistory),
		"active_mocks":    ms.getActiveMockCount(),
		"stored_data":     len(ms.storedData),
		"scenarios":       len(ms.scenarios),
		"sequences":       len(ms.sequences),
		"current_scenario": ms.currentScenario,
	}

	// 按组件统计调用次数
	componentStats := make(map[string]int)
	for _, call := range ms.callHistory {
		componentStats[call.Component]++
	}
	stats["calls_by_component"] = componentStats

	// 按方法统计调用次数
	methodStats := make(map[string]int)
	for _, call := range ms.callHistory {
		key := fmt.Sprintf("%s.%s", call.Component, call.Method)
		methodStats[key]++
	}
	stats["calls_by_method"] = methodStats

	// 性能统计
	if len(ms.callHistory) > 0 {
		var totalDuration time.Duration
		var maxDuration time.Duration
		var minDuration time.Duration = time.Hour // 初始化为很大的值

		for _, call := range ms.callHistory {
			totalDuration += call.Duration
			if call.Duration > maxDuration {
				maxDuration = call.Duration
			}
			if call.Duration < minDuration {
				minDuration = call.Duration
			}
		}

		stats["performance"] = map[string]interface{}{
			"avg_duration_ms": totalDuration.Milliseconds() / int64(len(ms.callHistory)),
			"max_duration_ms": maxDuration.Milliseconds(),
			"min_duration_ms": minDuration.Milliseconds(),
		}
	}

	return stats
}

// getActiveMockCount 获取激活的Mock数量
func (ms *MockSystem) getActiveMockCount() int {
	count := 0
	for _, active := range ms.activeMocks {
		if active {
			count++
		}
	}
	return count
}

// 预定义场景

// SuccessScenario 成功场景
func SuccessScenario() *MockScenario {
	return &MockScenario{
		Name:        "success",
		Description: "All operations succeed",
		Setup: func(ms *MockSystem) {
			// 设置所有Mock返回成功
			ms.PLCService.SetDefaultSuccess()
			ms.Database.SetDefaultSuccess()
			ms.Cache.SetDefaultSuccess()
		},
		Cleanup: func(ms *MockSystem) {
			// 清理操作
		},
	}
}

// FailureScenario 失败场景
func FailureScenario() *MockScenario {
	return &MockScenario{
		Name:        "failure",
		Description: "All operations fail",
		Setup: func(ms *MockSystem) {
			// 设置所有Mock返回失败
			ms.PLCService.SetDefaultFailure()
			ms.Database.SetDefaultFailure()
			ms.Cache.SetDefaultFailure()
		},
		Cleanup: func(ms *MockSystem) {
			// 清理操作
		},
	}
}

// IntermittentFailureScenario 间歇性失败场景
func IntermittentFailureScenario() *MockScenario {
	return &MockScenario{
		Name:        "intermittent_failure",
		Description: "Operations fail intermittently",
		Setup: func(ms *MockSystem) {
			// 设置间歇性失败
			ms.PLCService.SetIntermittentFailure(0.3) // 30%失败率
			ms.Database.SetIntermittentFailure(0.2)  // 20%失败率
		},
		Cleanup: func(ms *MockSystem) {
			// 清理操作
		},
	}
}

// SlowResponseScenario 慢响应场景
func SlowResponseScenario() *MockScenario {
	return &MockScenario{
		Name:        "slow_response",
		Description: "Operations respond slowly",
		Setup: func(ms *MockSystem) {
			// 设置慢响应
			ms.PLCService.SetDelay(2 * time.Second)
			ms.Database.SetDelay(1 * time.Second)
			ms.Cache.SetDelay(500 * time.Millisecond)
		},
		Cleanup: func(ms *MockSystem) {
			// 清理操作
		},
	}
}

// LoadTestScenario 负载测试场景
func LoadTestScenario() *MockScenario {
	return &MockScenario{
		Name:        "load_test",
		Description: "High load scenario",
		Setup: func(ms *MockSystem) {
			// 设置负载测试配置
			ms.PLCService.SetConcurrencyLimit(100)
			ms.Database.SetConcurrencyLimit(50)
			ms.Cache.SetConcurrencyLimit(200)
		},
		Cleanup: func(ms *MockSystem) {
			// 清理操作
		},
	}
}

// 便捷函数

// NewDefaultMockSystem 创建默认配置的Mock系统
func NewDefaultMockSystem() *MockSystem {
	return NewMockSystem(&MockSystemConfig{
		AutoRecordCalls: true,
		DefaultDelay:    10 * time.Millisecond,
		EnableScenarios: true,
		PersistData:     false,
		StrictMatching:  false,
	})
}

// NewFastMockSystem 创建快速响应的Mock系统
func NewFastMockSystem() *MockSystem {
	return NewMockSystem(&MockSystemConfig{
		AutoRecordCalls: false, // 关闭调用记录以提高性能
		DefaultDelay:    0,
		EnableScenarios: false,
		PersistData:     false,
		StrictMatching:  false,
	})
}

// NewStrictMockSystem 创建严格模式的Mock系统
func NewStrictMockSystem() *MockSystem {
	return NewMockSystem(&MockSystemConfig{
		AutoRecordCalls: true,
		DefaultDelay:    0,
		EnableScenarios: true,
		PersistData:     true,
		StrictMatching:  true,
	})
}