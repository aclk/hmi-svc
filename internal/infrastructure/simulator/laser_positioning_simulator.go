package simulator

import (
	"context"
	"fmt"
	"math"
	"math/rand"
	"sync"
	"time"

	"go-backend/internal/shared/types"
)

// LaserPoint 激光点坐标
type LaserPoint struct {
	X float64 `json:"x"` // X坐标 (mm)
	Y float64 `json:"y"` // Y坐标 (mm)
	Z float64 `json:"z"` // Z坐标 (mm)
}

// LaserTarget 激光定位目标
type LaserTarget struct {
	ID       string     `json:"id"`
	Name     string     `json:"name"`
	Position LaserPoint `json:"position"`
	Size     LaserPoint `json:"size"` // 目标尺寸
	Detected bool       `json:"detected"`
	Distance float64    `json:"distance"` // 距离 (mm)
	Accuracy float64    `json:"accuracy"` // 精度 (mm)
	LastSeen time.Time  `json:"last_seen"`
}

// LaserMeasurement 激光测量数据
type LaserMeasurement struct {
	Timestamp time.Time  `json:"timestamp"`
	Point     LaserPoint `json:"point"`
	Distance  float64    `json:"distance"`
	Intensity float64    `json:"intensity"` // 信号强度 (0-100%)
	Quality   float64    `json:"quality"`   // 测量质量 (0-100%)
	Valid     bool       `json:"valid"`
}

// LaserPositioningSimulator 激光定位系统模拟器
type LaserPositioningSimulator struct {
	id        string
	name      string
	address   string
	port      int
	isOnline  bool
	isRunning bool

	// 激光系统参数
	workingRange LaserPoint // 工作范围 (mm)
	accuracy     float64    // 测量精度 (mm)
	frequency    int        // 测量频率 (Hz)
	laserPower   float64    // 激光功率 (mW)

	// 当前状态
	currentPosition LaserPoint
	targets         map[string]*LaserTarget
	measurements    []LaserMeasurement
	maxMeasurements int

	// 系统状态
	status        LaserPositioningStatus
	mutex         sync.RWMutex
	logger        types.Logger
	updateTicker  *time.Ticker
	ctx           context.Context
	cancel        context.CancelFunc
}

// LaserPositioningStatus 激光定位系统状态
type LaserPositioningStatus struct {
	ID              string            `json:"id"`
	Name            string            `json:"name"`
	Address         string            `json:"address"`
	Port            int               `json:"port"`
	IsOnline        bool              `json:"is_online"`
	IsRunning       bool              `json:"is_running"`
	StartTime       time.Time         `json:"start_time"`
	LastUpdate      time.Time         `json:"last_update"`
	MeasurementCount int64            `json:"measurement_count"`
	ErrorCount      int64             `json:"error_count"`

	// 激光系统特定状态
	WorkingRange    LaserPoint        `json:"working_range"`
	CurrentPosition LaserPoint        `json:"current_position"`
	Accuracy        float64           `json:"accuracy"`
	Frequency       int               `json:"frequency"`
	LaserPower      float64           `json:"laser_power"`
	Temperature     float64           `json:"temperature"` // 激光器温度 (°C)
	TargetCount     int               `json:"target_count"`

	// 系统信息
	SystemInfo      map[string]interface{} `json:"system_info"`
}

// NewLaserPositioningSimulator 创建激光定位系统模拟器
// 注意: 模拟器是长期运行的服务,使用Background context作为根context是合理的
// 未来重构建议: 添加接收父context参数的构造方法
func NewLaserPositioningSimulator(id, name, address string, port int, logger types.Logger) *LaserPositioningSimulator {
	ctx, cancel := context.WithCancel(context.Background())

	simulator := &LaserPositioningSimulator{
		id:       id,
		name:     name,
		address:  address,
		port:     port,
		isOnline: false,
		isRunning: false,

		// 激光系统参数
		workingRange: LaserPoint{X: 3000, Y: 2000, Z: 1500}, // 工作范围 3m x 2m x 1.5m
		accuracy:     0.1,  // 0.1mm精度
		frequency:    1000, // 1000Hz
		laserPower:   5.0,  // 5mW

		currentPosition: LaserPoint{X: 0, Y: 0, Z: 0},
		targets:         make(map[string]*LaserTarget),
		measurements:    make([]LaserMeasurement, 0),
		maxMeasurements: 1000, // 保留最近1000个测量数据

		logger: logger,
		ctx:    ctx,
		cancel: cancel,
		status: LaserPositioningStatus{
			ID:      id,
			Name:    name,
			Address: address,
			Port:    port,
			SystemInfo: make(map[string]interface{}),
		},
	}

	// 初始化目标和测量数据
	simulator.initializeTargets()

	return simulator
}

// GetID 获取模拟器ID
func (l *LaserPositioningSimulator) GetID() string {
	return l.id
}

// GetName 获取模拟器名称
func (l *LaserPositioningSimulator) GetName() string {
	return l.name
}

// GetType 获取设备类型
func (l *LaserPositioningSimulator) GetType() DeviceType {
	return DeviceTypeLaser
}

// IsRunning 检查是否运行中
func (l *LaserPositioningSimulator) IsRunning() bool {
	l.mutex.RLock()
	defer l.mutex.RUnlock()
	return l.isRunning
}

// Start 启动模拟器
func (l *LaserPositioningSimulator) Start() error {
	l.mutex.Lock()
	defer l.mutex.Unlock()

	if l.isRunning {
		return fmt.Errorf("laser positioning simulator %s is already running", l.id)
	}

	l.isOnline = true
	l.isRunning = true
	l.status.IsOnline = true
	l.status.IsRunning = true
	l.status.StartTime = time.Now()
	l.status.LastUpdate = time.Now()

	// 启动测量更新定时器 (1000Hz = 1ms间隔)
	l.updateTicker = time.NewTicker(time.Millisecond)
	go l.runMeasurementUpdate()

	l.logger.Info("激光定位系统模拟器启动成功",
		"id", l.id,
		"name", l.name,
		"address", fmt.Sprintf("%s:%d", l.address, l.port),
		"working_range", l.workingRange,
		"accuracy", l.accuracy,
		"frequency", l.frequency,
	)

	return nil
}

// Stop 停止模拟器
func (l *LaserPositioningSimulator) Stop() error {
	l.mutex.Lock()
	defer l.mutex.Unlock()

	if !l.isRunning {
		return fmt.Errorf("laser positioning simulator %s is not running", l.id)
	}

	l.isOnline = false
	l.isRunning = false
	l.status.IsOnline = false
	l.status.IsRunning = false

	// 停止更新定时器
	if l.updateTicker != nil {
		l.updateTicker.Stop()
	}

	l.cancel()

	l.logger.Info("激光定位系统模拟器停止", "id", l.id, "name", l.name)
	return nil
}

// initializeTargets 初始化定位目标
func (l *LaserPositioningSimulator) initializeTargets() {
	// 托盘定位目标
	l.targets["tray_01"] = &LaserTarget{
		ID:   "tray_01",
		Name: "托盘01定位点",
		Position: LaserPoint{X: 500, Y: 300, Z: 100},
		Size:     LaserPoint{X: 80, Y: 80, Z: 20},
		Detected: false,
		Distance: 0,
		Accuracy: l.accuracy,
	}

	l.targets["tray_02"] = &LaserTarget{
		ID:   "tray_02",
		Name: "托盘02定位点",
		Position: LaserPoint{X: 1200, Y: 300, Z: 100},
		Size:     LaserPoint{X: 80, Y: 80, Z: 20},
		Detected: false,
		Distance: 0,
		Accuracy: l.accuracy,
	}

	// 货物定位目标
	l.targets["cargo_ref_1"] = &LaserTarget{
		ID:   "cargo_ref_1",
		Name: "货物参考点1",
		Position: LaserPoint{X: 800, Y: 600, Z: 200},
		Size:     LaserPoint{X: 120, Y: 100, Z: 50},
		Detected: false,
		Distance: 0,
		Accuracy: l.accuracy,
	}

	l.targets["cargo_ref_2"] = &LaserTarget{
		ID:   "cargo_ref_2",
		Name: "货物参考点2",
		Position: LaserPoint{X: 1500, Y: 800, Z: 300},
		Size:     LaserPoint{X: 150, Y: 120, Z: 60},
		Detected: false,
		Distance: 0,
		Accuracy: l.accuracy,
	}

	// 安全区域边界点
	l.targets["safety_corner_1"] = &LaserTarget{
		ID:   "safety_corner_1",
		Name: "安全区域角点1",
		Position: LaserPoint{X: 0, Y: 0, Z: 0},
		Size:     LaserPoint{X: 10, Y: 10, Z: 10},
		Detected: true, // 固定点，总是检测到
		Distance: 0,
		Accuracy: l.accuracy,
	}

	l.targets["safety_corner_2"] = &LaserTarget{
		ID:   "safety_corner_2",
		Name: "安全区域角点2",
		Position: LaserPoint{X: l.workingRange.X, Y: l.workingRange.Y, Z: 0},
		Size:     LaserPoint{X: 10, Y: 10, Z: 10},
		Detected: true, // 固定点，总是检测到
		Distance: 0,
		Accuracy: l.accuracy,
	}
}

// runMeasurementUpdate 运行测量更新循环
func (l *LaserPositioningSimulator) runMeasurementUpdate() {
	measurementCounter := 0

	for {
		select {
		case <-l.updateTicker.C:
			measurementCounter++

			// 每10次测量更新一次 (100Hz有效测量频率)
			if measurementCounter%10 == 0 {
				l.updateMeasurements()
				l.updateStatus()
			}

		case <-l.ctx.Done():
			return
		}
	}
}

// updateMeasurements 更新测量数据
func (l *LaserPositioningSimulator) updateMeasurements() {
	l.mutex.Lock()
	defer l.mutex.Unlock()

	now := time.Now()

	// 模拟激光扫描运动 (在工作范围内移动)
	l.updateCurrentPosition()

	// 检测目标
	l.detectTargets()

	// 生成测量数据
	measurement := LaserMeasurement{
		Timestamp: now,
		Point:     l.currentPosition,
		Distance:  l.calculateDistance(l.currentPosition),
		Intensity: 80 + rand.Float64()*20,  // 80-100% 信号强度
		Quality:   90 + rand.Float64()*10,  // 90-100% 测量质量
		Valid:     true,
	}

	// 添加噪声
	if rand.Float32() < 0.05 { // 5% 概率测量无效
		measurement.Valid = false
		measurement.Quality = rand.Float64() * 50 // 低质量
		l.status.ErrorCount++
	}

	// 保存测量数据
	l.measurements = append(l.measurements, measurement)
	if len(l.measurements) > l.maxMeasurements {
		l.measurements = l.measurements[1:] // 移除最旧的数据
	}

	l.status.MeasurementCount++
}

// updateCurrentPosition 更新当前位置 (模拟激光头运动)
func (l *LaserPositioningSimulator) updateCurrentPosition() {
	// 模拟椭圆扫描模式
	t := float64(time.Since(l.status.StartTime).Milliseconds()) / 1000.0 // 秒

	// 椭圆扫描参数
	a := l.workingRange.X / 2 // 长轴
	b := l.workingRange.Y / 2 // 短轴
	omega := 0.1 // 角速度 (rad/s)

	l.currentPosition.X = a + a*math.Cos(omega*t)
	l.currentPosition.Y = b + b*math.Sin(omega*t)
	l.currentPosition.Z = 100 + 50*math.Sin(omega*t*2) // Z轴上下摆动

	// 添加小量随机噪声
	l.currentPosition.X += (rand.Float64() - 0.5) * l.accuracy * 2
	l.currentPosition.Y += (rand.Float64() - 0.5) * l.accuracy * 2
	l.currentPosition.Z += (rand.Float64() - 0.5) * l.accuracy * 2
}

// detectTargets 检测目标
func (l *LaserPositioningSimulator) detectTargets() {
	for _, target := range l.targets {
		// 计算当前位置到目标的距离
		distance := math.Sqrt(
			math.Pow(l.currentPosition.X-target.Position.X, 2) +
			math.Pow(l.currentPosition.Y-target.Position.Y, 2) +
			math.Pow(l.currentPosition.Z-target.Position.Z, 2),
		)

		// 检测范围 (目标尺寸 + 精度容差)
		detectionRange := math.Max(target.Size.X, math.Max(target.Size.Y, target.Size.Z)) + l.accuracy*10

		wasDetected := target.Detected
		target.Distance = distance

		if distance <= detectionRange {
			target.Detected = true
			target.LastSeen = time.Now()

			// 如果是新检测到的目标，记录日志
			if !wasDetected {
				l.logger.Info("激光检测到目标",
					"simulator", l.id,
					"target_id", target.ID,
					"target_name", target.Name,
					"distance", fmt.Sprintf("%.2f mm", distance),
					"position", target.Position,
				)
			}
		} else {
			// 如果超过5秒未检测到，标记为未检测
			if time.Since(target.LastSeen) > 5*time.Second {
				if wasDetected {
					l.logger.Info("激光目标丢失",
						"simulator", l.id,
						"target_id", target.ID,
						"target_name", target.Name,
					)
				}
				target.Detected = false
			}
		}
	}
}

// calculateDistance 计算距离
func (l *LaserPositioningSimulator) calculateDistance(point LaserPoint) float64 {
	// 计算到激光器原点的距离
	return math.Sqrt(point.X*point.X + point.Y*point.Y + point.Z*point.Z)
}

// updateStatus 更新状态信息
func (l *LaserPositioningSimulator) updateStatus() {
	l.status.LastUpdate = time.Now()
	l.status.WorkingRange = l.workingRange
	l.status.CurrentPosition = l.currentPosition
	l.status.Accuracy = l.accuracy
	l.status.Frequency = l.frequency
	l.status.LaserPower = l.laserPower
	l.status.Temperature = 20 + rand.Float64()*10 // 20-30°C
	l.status.TargetCount = len(l.targets)

	// 更新系统信息
	detectedTargets := 0
	for _, target := range l.targets {
		if target.Detected {
			detectedTargets++
		}
	}

	l.status.SystemInfo = map[string]interface{}{
		"uptime_hours":       time.Since(l.status.StartTime).Hours(),
		"detected_targets":   detectedTargets,
		"total_targets":      len(l.targets),
		"measurement_rate":   fmt.Sprintf("%d Hz", l.frequency),
		"laser_status":       "active",
		"calibration_status": "calibrated",
		"last_calibration":   time.Now().Add(-24 * time.Hour).Format("2006-01-02 15:04:05"),
		"firmware_version":   "v3.2.1",
		"protocol":           "TCP/IP",
	}
}

// GetStatus 获取模拟器状态
func (l *LaserPositioningSimulator) GetStatus() interface{} {
	l.mutex.RLock()
	defer l.mutex.RUnlock()
	return l.status
}

// GetTargets 获取所有目标
func (l *LaserPositioningSimulator) GetTargets() map[string]*LaserTarget {
	l.mutex.RLock()
	defer l.mutex.RUnlock()

	targets := make(map[string]*LaserTarget)
	for id, target := range l.targets {
		// 创建副本避免并发问题
		targetCopy := *target
		targets[id] = &targetCopy
	}

	return targets
}

// GetRecentMeasurements 获取最近的测量数据
func (l *LaserPositioningSimulator) GetRecentMeasurements(count int) []LaserMeasurement {
	l.mutex.RLock()
	defer l.mutex.RUnlock()

	if count <= 0 || count > len(l.measurements) {
		count = len(l.measurements)
	}

	start := len(l.measurements) - count
	measurements := make([]LaserMeasurement, count)
	copy(measurements, l.measurements[start:])

	return measurements
}

// AddTarget 添加新目标
func (l *LaserPositioningSimulator) AddTarget(target *LaserTarget) error {
	l.mutex.Lock()
	defer l.mutex.Unlock()

	if _, exists := l.targets[target.ID]; exists {
		return fmt.Errorf("target with ID %s already exists", target.ID)
	}

	target.Accuracy = l.accuracy
	l.targets[target.ID] = target

	l.logger.Info("激光定位目标添加成功",
		"simulator", l.id,
		"target_id", target.ID,
		"target_name", target.Name,
		"position", target.Position,
	)

	return nil
}

// RemoveTarget 移除目标
func (l *LaserPositioningSimulator) RemoveTarget(targetID string) error {
	l.mutex.Lock()
	defer l.mutex.Unlock()

	if _, exists := l.targets[targetID]; !exists {
		return fmt.Errorf("target with ID %s not found", targetID)
	}

	delete(l.targets, targetID)

	l.logger.Info("激光定位目标移除成功",
		"simulator", l.id,
		"target_id", targetID,
	)

	return nil
}

// SetOnlineStatus 设置在线状态
func (l *LaserPositioningSimulator) SetOnlineStatus(online bool) {
	l.mutex.Lock()
	defer l.mutex.Unlock()

	l.isOnline = online
	l.status.IsOnline = online

	status := "离线"
	if online {
		status = "在线"
	}
	l.logger.Info("激光定位系统状态更新",
		"simulator", l.id,
		"name", l.name,
		"status", status,
	)
}