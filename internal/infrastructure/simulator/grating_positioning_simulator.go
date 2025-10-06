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

// GratingAxis 光栅轴向
type GratingAxis string

const (
	GratingAxisHorizontal GratingAxis = "horizontal" // 水平轴
	GratingAxisVertical   GratingAxis = "vertical"   // 垂直轴
)

// GratingMode 光栅工作模式
type GratingMode string

const (
	GratingModePosition GratingMode = "position" // 位置测量模式
	GratingModeSpeed    GratingMode = "speed"    // 速度测量模式
	GratingModeCount    GratingMode = "count"    // 计数模式
)

// GratingPosition 光栅位置信息
type GratingPosition struct {
	AbsolutePosition float64   `json:"absolute_position"` // 绝对位置 (mm)
	RelativePosition float64   `json:"relative_position"` // 相对位置 (mm)
	Speed            float64   `json:"speed"`             // 速度 (mm/s)
	Direction        int       `json:"direction"`         // 方向 (1:正向, -1:反向, 0:静止)
	Timestamp        time.Time `json:"timestamp"`         // 时间戳
	Valid            bool      `json:"valid"`             // 数据有效性
}

// GratingEncoder 光栅编码器数据
type GratingEncoder struct {
	PulseCount    int64   `json:"pulse_count"`    // 脉冲计数
	Resolution    float64 `json:"resolution"`     // 分辨率 (mm/pulse)
	Frequency     float64 `json:"frequency"`      // 频率 (Hz)
	SignalQuality float64 `json:"signal_quality"` // 信号质量 (0-100%)
}

// GratingPositioningSimulator 光栅定位模拟器
type GratingPositioningSimulator struct {
	id        string
	name      string
	address   string
	port      int
	axis      GratingAxis
	isOnline  bool
	isRunning bool

	// 光栅系统参数
	resolution      float64     // 分辨率 (mm/pulse)
	measureRange    float64     // 测量范围 (mm)
	accuracy        float64     // 精度 (μm)
	maxSpeed        float64     // 最大速度 (mm/s)
	mode           GratingMode  // 工作模式

	// 当前状态
	currentPosition GratingPosition
	encoder         GratingEncoder
	positionHistory []GratingPosition
	maxHistory      int

	// 状态信息
	status       GratingPositioningStatus
	mutex        sync.RWMutex
	logger       types.Logger
	updateTicker *time.Ticker
	ctx          context.Context
	cancel       context.CancelFunc
}

// GratingPositioningStatus 光栅定位系统状态
type GratingPositioningStatus struct {
	ID              string            `json:"id"`
	Name            string            `json:"name"`
	Address         string            `json:"address"`
	Port            int               `json:"port"`
	Axis            GratingAxis       `json:"axis"`
	IsOnline        bool              `json:"is_online"`
	IsRunning       bool              `json:"is_running"`
	StartTime       time.Time         `json:"start_time"`
	LastUpdate      time.Time         `json:"last_update"`
	MeasurementCount int64            `json:"measurement_count"`
	ErrorCount      int64             `json:"error_count"`

	// 光栅系统特定状态
	Resolution      float64           `json:"resolution"`
	MeasureRange    float64           `json:"measure_range"`
	Accuracy        float64           `json:"accuracy"`
	MaxSpeed        float64           `json:"max_speed"`
	Mode            GratingMode       `json:"mode"`
	CurrentPosition GratingPosition   `json:"current_position"`
	Encoder         GratingEncoder    `json:"encoder"`
	Temperature     float64           `json:"temperature"`    // 温度 (°C)
	Vibration       float64           `json:"vibration"`      // 振动 (g)

	// 系统信息
	SystemInfo      map[string]interface{} `json:"system_info"`
}

// NewGratingPositioningSimulator 创建光栅定位模拟器
// 注意: 模拟器是长期运行的服务,使用Background context作为根context是合理的
// 未来重构建议: 添加接收父context参数的构造方法
func NewGratingPositioningSimulator(id, name, address string, port int, axis string, logger types.Logger) *GratingPositioningSimulator {
	ctx, cancel := context.WithCancel(context.Background())

	gratingAxis := GratingAxisHorizontal
	if axis == "vertical" {
		gratingAxis = GratingAxisVertical
	}

	simulator := &GratingPositioningSimulator{
		id:       id,
		name:     name,
		address:  address,
		port:     port,
		axis:     gratingAxis,
		isOnline: false,
		isRunning: false,

		// 光栅系统参数
		resolution:   0.001,  // 1μm分辨率
		measureRange: 2000,   // 2m测量范围
		accuracy:     0.5,    // 0.5μm精度
		maxSpeed:     1000,   // 1m/s最大速度
		mode:         GratingModePosition,

		currentPosition: GratingPosition{
			AbsolutePosition: 0,
			RelativePosition: 0,
			Speed:            0,
			Direction:        0,
			Valid:            true,
		},

		encoder: GratingEncoder{
			PulseCount:    0,
			Resolution:    0.001,
			Frequency:     0,
			SignalQuality: 100,
		},

		positionHistory: make([]GratingPosition, 0),
		maxHistory:      1000, // 保留最近1000个位置记录

		logger: logger,
		ctx:    ctx,
		cancel: cancel,
		status: GratingPositioningStatus{
			ID:      id,
			Name:    name,
			Address: address,
			Port:    port,
			Axis:    gratingAxis,
			SystemInfo: make(map[string]interface{}),
		},
	}

	return simulator
}

// GetID 获取模拟器ID
func (g *GratingPositioningSimulator) GetID() string {
	return g.id
}

// GetName 获取模拟器名称
func (g *GratingPositioningSimulator) GetName() string {
	return g.name
}

// GetType 获取设备类型
func (g *GratingPositioningSimulator) GetType() DeviceType {
	if g.axis == GratingAxisHorizontal {
		return DeviceTypeHorizontal
	}
	return DeviceTypeVertical
}

// IsRunning 检查是否运行中
func (g *GratingPositioningSimulator) IsRunning() bool {
	g.mutex.RLock()
	defer g.mutex.RUnlock()
	return g.isRunning
}

// Start 启动模拟器
func (g *GratingPositioningSimulator) Start() error {
	g.mutex.Lock()
	defer g.mutex.Unlock()

	if g.isRunning {
		return fmt.Errorf("grating positioning simulator %s is already running", g.id)
	}

	g.isOnline = true
	g.isRunning = true
	g.status.IsOnline = true
	g.status.IsRunning = true
	g.status.StartTime = time.Now()
	g.status.LastUpdate = time.Now()

	// 启动位置更新定时器 (10ms更新，100Hz)
	g.updateTicker = time.NewTicker(10 * time.Millisecond)
	go g.runPositionUpdate()

	g.logger.Info("光栅定位模拟器启动成功",
		"id", g.id,
		"name", g.name,
		"axis", g.axis,
		"address", fmt.Sprintf("%s:%d", g.address, g.port),
		"resolution", fmt.Sprintf("%.3f mm", g.resolution),
		"range", fmt.Sprintf("%.1f mm", g.measureRange),
	)

	return nil
}

// Stop 停止模拟器
func (g *GratingPositioningSimulator) Stop() error {
	g.mutex.Lock()
	defer g.mutex.Unlock()

	if !g.isRunning {
		return fmt.Errorf("grating positioning simulator %s is not running", g.id)
	}

	g.isOnline = false
	g.isRunning = false
	g.status.IsOnline = false
	g.status.IsRunning = false

	// 停止更新定时器
	if g.updateTicker != nil {
		g.updateTicker.Stop()
	}

	g.cancel()

	g.logger.Info("光栅定位模拟器停止", "id", g.id, "name", g.name, "axis", g.axis)
	return nil
}

// runPositionUpdate 运行位置更新循环
func (g *GratingPositioningSimulator) runPositionUpdate() {
	for {
		select {
		case <-g.updateTicker.C:
			g.updatePosition()
			g.updateStatus()

		case <-g.ctx.Done():
			return
		}
	}
}

// updatePosition 更新位置数据
func (g *GratingPositioningSimulator) updatePosition() {
	g.mutex.Lock()
	defer g.mutex.Unlock()

	now := time.Now()
	lastPosition := g.currentPosition

	// 模拟不同的运动模式
	g.simulateMovement()

	// 计算速度
	if !lastPosition.Timestamp.IsZero() {
		deltaTime := now.Sub(lastPosition.Timestamp).Seconds()
		if deltaTime > 0 {
			deltaPosition := g.currentPosition.AbsolutePosition - lastPosition.AbsolutePosition
			g.currentPosition.Speed = deltaPosition / deltaTime

			// 确定方向
			if math.Abs(deltaPosition) > g.resolution/2 {
				if deltaPosition > 0 {
					g.currentPosition.Direction = 1
				} else {
					g.currentPosition.Direction = -1
				}
			} else {
				g.currentPosition.Direction = 0
			}
		}
	}

	// 更新编码器数据
	g.encoder.PulseCount = int64(g.currentPosition.AbsolutePosition / g.resolution)
	g.encoder.Frequency = math.Abs(g.currentPosition.Speed) / g.resolution
	g.encoder.SignalQuality = 95 + rand.Float64()*5 // 95-100%

	// 添加噪声
	if rand.Float32() < 0.02 { // 2% 概率测量异常
		g.currentPosition.Valid = false
		g.encoder.SignalQuality = rand.Float64() * 50 // 低质量信号
		g.status.ErrorCount++
	} else {
		g.currentPosition.Valid = true
	}

	g.currentPosition.Timestamp = now

	// 保存历史位置
	g.positionHistory = append(g.positionHistory, g.currentPosition)
	if len(g.positionHistory) > g.maxHistory {
		g.positionHistory = g.positionHistory[1:]
	}

	g.status.MeasurementCount++
}

// simulateMovement 模拟运动
func (g *GratingPositioningSimulator) simulateMovement() {
	t := float64(time.Since(g.status.StartTime).Milliseconds()) / 1000.0 // 秒

	switch g.axis {
	case GratingAxisHorizontal:
		// 水平轴：模拟往复运动
		amplitude := g.measureRange / 2 // 运动幅度
		frequency := 0.05 // 0.05 Hz，20秒一个周期

		// 正弦波运动
		basePosition := amplitude + amplitude*math.Sin(2*math.Pi*frequency*t)

		// 添加小幅随机波动
		noise := (rand.Float64() - 0.5) * g.accuracy * 2 / 1000 // 转换μm到mm

		g.currentPosition.AbsolutePosition = basePosition + noise

	case GratingAxisVertical:
		// 垂直轴：模拟托盘升降运动
		// 模拟阶跃运动：升到不同高度停留
		cycle := int(t/5) % 4 // 每5秒一个位置，4个位置循环

		var targetPosition float64
		switch cycle {
		case 0:
			targetPosition = 0 // 底部
		case 1:
			targetPosition = g.measureRange * 0.3 // 30%高度
		case 2:
			targetPosition = g.measureRange * 0.7 // 70%高度
		case 3:
			targetPosition = g.measureRange * 0.9 // 90%高度
		}

		// 平滑过渡到目标位置
		currentPos := g.currentPosition.AbsolutePosition
		diff := targetPosition - currentPos

		// 限制移动速度
		maxMove := g.maxSpeed * 0.01 // 10ms时间间隔
		if math.Abs(diff) > maxMove {
			if diff > 0 {
				g.currentPosition.AbsolutePosition = currentPos + maxMove
			} else {
				g.currentPosition.AbsolutePosition = currentPos - maxMove
			}
		} else {
			g.currentPosition.AbsolutePosition = targetPosition
		}

		// 添加小幅噪声
		noise := (rand.Float64() - 0.5) * g.accuracy * 2 / 1000
		g.currentPosition.AbsolutePosition += noise
	}

	// 限制在测量范围内
	if g.currentPosition.AbsolutePosition < 0 {
		g.currentPosition.AbsolutePosition = 0
	} else if g.currentPosition.AbsolutePosition > g.measureRange {
		g.currentPosition.AbsolutePosition = g.measureRange
	}

	// 更新相对位置（相对于启动时的位置）
	g.currentPosition.RelativePosition = g.currentPosition.AbsolutePosition
}

// updateStatus 更新状态信息
func (g *GratingPositioningSimulator) updateStatus() {
	g.status.LastUpdate = time.Now()
	g.status.Resolution = g.resolution
	g.status.MeasureRange = g.measureRange
	g.status.Accuracy = g.accuracy
	g.status.MaxSpeed = g.maxSpeed
	g.status.Mode = g.mode
	g.status.CurrentPosition = g.currentPosition
	g.status.Encoder = g.encoder
	g.status.Temperature = 20 + rand.Float64()*15 // 20-35°C
	g.status.Vibration = rand.Float64() * 0.1     // 0-0.1g

	// 更新系统信息
	axisName := "水平"
	if g.axis == GratingAxisVertical {
		axisName = "垂直"
	}

	g.status.SystemInfo = map[string]interface{}{
		"uptime_hours":        time.Since(g.status.StartTime).Hours(),
		"axis_name":          axisName,
		"grating_type":       "Linear Encoder",
		"grating_pitch":      "20μm",
		"signal_type":        "Differential",
		"interpolation":      "x1000",
		"max_frequency":      "1MHz",
		"protection_class":   "IP65",
		"cable_length":       "5m",
		"power_consumption":  "150mA @ 5V",
		"firmware_version":   "v4.1.2",
		"calibration_date":   time.Now().Add(-30 * 24 * time.Hour).Format("2006-01-02"),
		"next_calibration":   time.Now().Add(335 * 24 * time.Hour).Format("2006-01-02"),
	}
}

// GetStatus 获取模拟器状态
func (g *GratingPositioningSimulator) GetStatus() interface{} {
	g.mutex.RLock()
	defer g.mutex.RUnlock()
	return g.status
}

// GetCurrentPosition 获取当前位置
func (g *GratingPositioningSimulator) GetCurrentPosition() GratingPosition {
	g.mutex.RLock()
	defer g.mutex.RUnlock()
	return g.currentPosition
}

// GetPositionHistory 获取位置历史
func (g *GratingPositioningSimulator) GetPositionHistory(count int) []GratingPosition {
	g.mutex.RLock()
	defer g.mutex.RUnlock()

	if count <= 0 || count > len(g.positionHistory) {
		count = len(g.positionHistory)
	}

	start := len(g.positionHistory) - count
	history := make([]GratingPosition, count)
	copy(history, g.positionHistory[start:])

	return history
}

// ResetPosition 重置位置（设置零点）
func (g *GratingPositioningSimulator) ResetPosition() error {
	g.mutex.Lock()
	defer g.mutex.Unlock()

	if !g.isOnline {
		return fmt.Errorf("grating positioning simulator %s is offline", g.id)
	}

	// 将当前位置设为零点
	g.currentPosition.RelativePosition = 0
	g.encoder.PulseCount = 0

	g.logger.Info("光栅定位系统重置零点",
		"simulator", g.id,
		"axis", g.axis,
		"absolute_position", g.currentPosition.AbsolutePosition,
	)

	return nil
}

// SetMode 设置工作模式
func (g *GratingPositioningSimulator) SetMode(mode GratingMode) error {
	g.mutex.Lock()
	defer g.mutex.Unlock()

	if !g.isOnline {
		return fmt.Errorf("grating positioning simulator %s is offline", g.id)
	}

	g.mode = mode

	g.logger.Info("光栅定位系统模式切换",
		"simulator", g.id,
		"axis", g.axis,
		"new_mode", mode,
	)

	return nil
}

// GetEncoder 获取编码器数据
func (g *GratingPositioningSimulator) GetEncoder() GratingEncoder {
	g.mutex.RLock()
	defer g.mutex.RUnlock()
	return g.encoder
}

// SetOnlineStatus 设置在线状态
func (g *GratingPositioningSimulator) SetOnlineStatus(online bool) {
	g.mutex.Lock()
	defer g.mutex.Unlock()

	g.isOnline = online
	g.status.IsOnline = online

	status := "离线"
	if online {
		status = "在线"
	}
	g.logger.Info("光栅定位系统状态更新",
		"simulator", g.id,
		"name", g.name,
		"axis", g.axis,
		"status", status,
	)
}