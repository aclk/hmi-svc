package simulator

import (
	"context"
	"fmt"
	"sync"
	"time"

	"go-backend/internal/shared/types"
)

// DeviceType 设备类型
type DeviceType string

const (
	DeviceTypePLC           DeviceType = "plc"
	DeviceTypeLaser         DeviceType = "laser"
	DeviceTypeLED           DeviceType = "led"
	DeviceTypeGrating       DeviceType = "grating"
	DeviceTypeHorizontal    DeviceType = "horizontal_grating"
	DeviceTypeVertical      DeviceType = "vertical_grating"
)

// DeviceSimulator 设备模拟器接口
type DeviceSimulator interface {
	Start() error
	Stop() error
	GetStatus() interface{}
	GetID() string
	GetName() string
	GetType() DeviceType
	IsRunning() bool
	SetOnlineStatus(online bool)
}

// DeviceSimulatorManager 设备模拟器管理器
type DeviceSimulatorManager struct {
	simulators map[string]DeviceSimulator
	mutex      sync.RWMutex
	logger     types.Logger
	ctx        context.Context
	cancel     context.CancelFunc
}

// NewDeviceSimulatorManager 创建设备模拟器管理器
// 注意: 管理器是长期运行的服务,使用Background context作为根context是合理的
// 未来重构建议: 添加接收父context参数的构造方法
func NewDeviceSimulatorManager(logger types.Logger) *DeviceSimulatorManager {
	ctx, cancel := context.WithCancel(context.Background())

	return &DeviceSimulatorManager{
		simulators: make(map[string]DeviceSimulator),
		logger:     logger,
		ctx:        ctx,
		cancel:     cancel,
	}
}

// RegisterSimulator 注册设备模拟器
func (dsm *DeviceSimulatorManager) RegisterSimulator(simulator DeviceSimulator) error {
	dsm.mutex.Lock()
	defer dsm.mutex.Unlock()

	id := simulator.GetID()
	if _, exists := dsm.simulators[id]; exists {
		return fmt.Errorf("simulator with ID %s already exists", id)
	}

	dsm.simulators[id] = simulator
	dsm.logger.Info("设备模拟器注册成功",
		"id", id,
		"name", simulator.GetName(),
		"type", simulator.GetType(),
	)

	return nil
}

// UnregisterSimulator 注销设备模拟器
func (dsm *DeviceSimulatorManager) UnregisterSimulator(id string) error {
	dsm.mutex.Lock()
	defer dsm.mutex.Unlock()

	simulator, exists := dsm.simulators[id]
	if !exists {
		return fmt.Errorf("simulator with ID %s not found", id)
	}

	// 停止模拟器
	if simulator.IsRunning() {
		if err := simulator.Stop(); err != nil {
			dsm.logger.Warn("停止模拟器时出错",
				"id", id,
				"error", err.Error(),
			)
		}
	}

	delete(dsm.simulators, id)
	dsm.logger.Info("设备模拟器注销成功", "id", id)

	return nil
}

// GetSimulator 获取设备模拟器
func (dsm *DeviceSimulatorManager) GetSimulator(id string) (DeviceSimulator, error) {
	dsm.mutex.RLock()
	defer dsm.mutex.RUnlock()

	simulator, exists := dsm.simulators[id]
	if !exists {
		return nil, fmt.Errorf("simulator with ID %s not found", id)
	}

	return simulator, nil
}

// ListSimulators 列出所有模拟器
func (dsm *DeviceSimulatorManager) ListSimulators() []DeviceSimulator {
	dsm.mutex.RLock()
	defer dsm.mutex.RUnlock()

	simulators := make([]DeviceSimulator, 0, len(dsm.simulators))
	for _, simulator := range dsm.simulators {
		simulators = append(simulators, simulator)
	}

	return simulators
}

// GetSimulatorsByType 按类型获取模拟器
func (dsm *DeviceSimulatorManager) GetSimulatorsByType(deviceType DeviceType) []DeviceSimulator {
	dsm.mutex.RLock()
	defer dsm.mutex.RUnlock()

	var simulators []DeviceSimulator
	for _, simulator := range dsm.simulators {
		if simulator.GetType() == deviceType {
			simulators = append(simulators, simulator)
		}
	}

	return simulators
}

// StartSimulator 启动指定模拟器
func (dsm *DeviceSimulatorManager) StartSimulator(id string) error {
	simulator, err := dsm.GetSimulator(id)
	if err != nil {
		return err
	}

	if simulator.IsRunning() {
		return fmt.Errorf("simulator %s is already running", id)
	}

	if err := simulator.Start(); err != nil {
		return fmt.Errorf("failed to start simulator %s: %w", id, err)
	}

	dsm.logger.Info("设备模拟器启动成功", "id", id)
	return nil
}

// StopSimulator 停止指定模拟器
func (dsm *DeviceSimulatorManager) StopSimulator(id string) error {
	simulator, err := dsm.GetSimulator(id)
	if err != nil {
		return err
	}

	if !simulator.IsRunning() {
		return fmt.Errorf("simulator %s is not running", id)
	}

	if err := simulator.Stop(); err != nil {
		return fmt.Errorf("failed to stop simulator %s: %w", id, err)
	}

	dsm.logger.Info("设备模拟器停止成功", "id", id)
	return nil
}

// StartAll 启动所有模拟器
func (dsm *DeviceSimulatorManager) StartAll() error {
	dsm.mutex.RLock()
	simulators := make([]DeviceSimulator, 0, len(dsm.simulators))
	for _, simulator := range dsm.simulators {
		simulators = append(simulators, simulator)
	}
	dsm.mutex.RUnlock()

	var errors []error
	for _, simulator := range simulators {
		if !simulator.IsRunning() {
			if err := simulator.Start(); err != nil {
				errors = append(errors, fmt.Errorf("failed to start %s: %w", simulator.GetID(), err))
			}
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("failed to start some simulators: %v", errors)
	}

	dsm.logger.Info("所有设备模拟器启动成功", "count", len(simulators))
	return nil
}

// StopAll 停止所有模拟器
func (dsm *DeviceSimulatorManager) StopAll() error {
	dsm.mutex.RLock()
	simulators := make([]DeviceSimulator, 0, len(dsm.simulators))
	for _, simulator := range dsm.simulators {
		simulators = append(simulators, simulator)
	}
	dsm.mutex.RUnlock()

	var errors []error
	for _, simulator := range simulators {
		if simulator.IsRunning() {
			if err := simulator.Stop(); err != nil {
				errors = append(errors, fmt.Errorf("failed to stop %s: %w", simulator.GetID(), err))
			}
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("failed to stop some simulators: %v", errors)
	}

	dsm.logger.Info("所有设备模拟器停止成功", "count", len(simulators))
	return nil
}

// GetAllStatus 获取所有模拟器状态
func (dsm *DeviceSimulatorManager) GetAllStatus() map[string]interface{} {
	dsm.mutex.RLock()
	defer dsm.mutex.RUnlock()

	status := make(map[string]interface{})
	for id, simulator := range dsm.simulators {
		status[id] = map[string]interface{}{
			"id":       simulator.GetID(),
			"name":     simulator.GetName(),
			"type":     simulator.GetType(),
			"running":  simulator.IsRunning(),
			"status":   simulator.GetStatus(),
		}
	}

	return status
}

// GetStatusByType 按设备类型获取状态
func (dsm *DeviceSimulatorManager) GetStatusByType(deviceType DeviceType) map[string]interface{} {
	dsm.mutex.RLock()
	defer dsm.mutex.RUnlock()

	status := make(map[string]interface{})
	for id, simulator := range dsm.simulators {
		if simulator.GetType() == deviceType {
			status[id] = map[string]interface{}{
				"id":       simulator.GetID(),
				"name":     simulator.GetName(),
				"type":     simulator.GetType(),
				"running":  simulator.IsRunning(),
				"status":   simulator.GetStatus(),
			}
		}
	}

	return status
}

// GetSummary 获取模拟器摘要信息
func (dsm *DeviceSimulatorManager) GetSummary() map[string]interface{} {
	dsm.mutex.RLock()
	defer dsm.mutex.RUnlock()

	totalCount := len(dsm.simulators)
	runningCount := 0
	typeCounts := make(map[DeviceType]int)

	for _, simulator := range dsm.simulators {
		if simulator.IsRunning() {
			runningCount++
		}
		typeCounts[simulator.GetType()]++
	}

	return map[string]interface{}{
		"total_count":   totalCount,
		"running_count": runningCount,
		"stopped_count": totalCount - runningCount,
		"type_counts":   typeCounts,
		"last_updated":  time.Now(),
	}
}

// SetAllOnlineStatus 设置所有模拟器在线状态
func (dsm *DeviceSimulatorManager) SetAllOnlineStatus(online bool) {
	dsm.mutex.RLock()
	defer dsm.mutex.RUnlock()

	for _, simulator := range dsm.simulators {
		simulator.SetOnlineStatus(online)
	}

	status := "离线"
	if online {
		status = "在线"
	}
	dsm.logger.Info("所有设备模拟器状态更新",
		"status", status,
		"count", len(dsm.simulators),
	)
}

// Shutdown 关闭管理器
func (dsm *DeviceSimulatorManager) Shutdown() error {
	dsm.logger.Info("正在关闭设备模拟器管理器...")

	// 停止所有模拟器
	if err := dsm.StopAll(); err != nil {
		dsm.logger.Warn("停止模拟器时出错", "error", err.Error())
	}

	// 取消上下文
	dsm.cancel()

	dsm.logger.Info("设备模拟器管理器关闭完成")
	return nil
}

// InitializeDefaultSimulators 初始化默认模拟器
func (dsm *DeviceSimulatorManager) InitializeDefaultSimulators() error {
	// 创建PLC模拟器
	plcSimulator := NewPLCSimulator(
		"plc_main",
		"主控PLC",
		"192.168.1.100",
		502,
		1,
		dsm.logger,
	)
	if err := dsm.RegisterSimulator(plcSimulator); err != nil {
		return fmt.Errorf("failed to register PLC simulator: %w", err)
	}

	// 创建激光定位模拟器
	laserSimulator := NewLaserPositioningSimulator(
		"laser_main",
		"激光定位系统",
		"192.168.1.101",
		8080,
		dsm.logger,
	)
	if err := dsm.RegisterSimulator(laserSimulator); err != nil {
		return fmt.Errorf("failed to register laser simulator: %w", err)
	}

	// 创建LED显示屏模拟器
	ledSimulator := NewLEDDisplaySimulator(
		"led_main",
		"LED显示屏",
		"192.168.1.102",
		9090,
		dsm.logger,
	)
	if err := dsm.RegisterSimulator(ledSimulator); err != nil {
		return fmt.Errorf("failed to register LED simulator: %w", err)
	}

	// 创建水平光栅模拟器
	horizontalGratingSimulator := NewGratingPositioningSimulator(
		"grating_horizontal",
		"水平光栅定位",
		"192.168.1.103",
		7070,
		"horizontal",
		dsm.logger,
	)
	if err := dsm.RegisterSimulator(horizontalGratingSimulator); err != nil {
		return fmt.Errorf("failed to register horizontal grating simulator: %w", err)
	}

	// 创建垂直光栅模拟器
	verticalGratingSimulator := NewGratingPositioningSimulator(
		"grating_vertical",
		"垂直光栅定位",
		"192.168.1.104",
		7071,
		"vertical",
		dsm.logger,
	)
	if err := dsm.RegisterSimulator(verticalGratingSimulator); err != nil {
		return fmt.Errorf("failed to register vertical grating simulator: %w", err)
	}

	dsm.logger.Info("默认设备模拟器初始化完成", "count", 5)
	return nil
}