package simulator

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"

	"go-backend/internal/shared/types"
)

// PLCRegister PLC寄存器
type PLCRegister struct {
	Address uint16 `json:"address"`
	Value   uint16 `json:"value"`
	Type    string `json:"type"` // coil, discrete_input, holding_register, input_register
	Name    string `json:"name"`
	Description string `json:"description"`
}

// PLCSimulator PLC模拟器
type PLCSimulator struct {
	id          string
	name        string
	address     string
	port        int
	slaveID     int
	isOnline    bool
	isRunning   bool

	// 寄存器存储
	coils            map[uint16]bool   // 线圈 (可读写)
	discreteInputs   map[uint16]bool   // 离散输入 (只读)
	holdingRegisters map[uint16]uint16 // 保持寄存器 (可读写)
	inputRegisters   map[uint16]uint16 // 输入寄存器 (只读)

	// 状态信息
	status           PLCSimulatorStatus
	mutex            sync.RWMutex
	logger           types.Logger

	// 模拟数据生成
	dataUpdateTicker *time.Ticker
	ctx              context.Context
	cancel           context.CancelFunc
}

// PLCSimulatorStatus PLC模拟器状态
type PLCSimulatorStatus struct {
	ID              string            `json:"id"`
	Name            string            `json:"name"`
	Address         string            `json:"address"`
	Port            int               `json:"port"`
	SlaveID         int               `json:"slave_id"`
	IsOnline        bool              `json:"is_online"`
	IsRunning       bool              `json:"is_running"`
	StartTime       time.Time         `json:"start_time"`
	LastUpdate      time.Time         `json:"last_update"`
	RequestCount    int64             `json:"request_count"`
	ErrorCount      int64             `json:"error_count"`
	RegistersCount  map[string]int    `json:"registers_count"`
	SystemInfo      map[string]interface{} `json:"system_info"`
}

// NewPLCSimulator 创建PLC模拟器
// 注意: 模拟器是长期运行的服务,使用Background context作为根context是合理的
// 未来重构建议: 添加接收父context参数的NewPLCSimulatorWithContext方法
func NewPLCSimulator(id, name, address string, port, slaveID int, logger types.Logger) *PLCSimulator {
	ctx, cancel := context.WithCancel(context.Background())

	simulator := &PLCSimulator{
		id:               id,
		name:             name,
		address:          address,
		port:             port,
		slaveID:          slaveID,
		isOnline:         false,
		isRunning:        false,
		coils:            make(map[uint16]bool),
		discreteInputs:   make(map[uint16]bool),
		holdingRegisters: make(map[uint16]uint16),
		inputRegisters:   make(map[uint16]uint16),
		logger:           logger,
		ctx:              ctx,
		cancel:           cancel,
		status: PLCSimulatorStatus{
			ID:      id,
			Name:    name,
			Address: address,
			Port:    port,
			SlaveID: slaveID,
			RegistersCount: make(map[string]int),
			SystemInfo:     make(map[string]interface{}),
		},
	}

	// 初始化寄存器数据
	simulator.initializeRegisters()

	return simulator
}

// Start 启动模拟器
func (p *PLCSimulator) Start() error {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	if p.isRunning {
		return fmt.Errorf("PLC simulator %s is already running", p.id)
	}

	p.isOnline = true
	p.isRunning = true
	p.status.IsOnline = true
	p.status.IsRunning = true
	p.status.StartTime = time.Now()
	p.status.LastUpdate = time.Now()

	// 启动数据更新定时器
	p.dataUpdateTicker = time.NewTicker(1 * time.Second)
	go p.runDataUpdate()

	p.logger.Info("PLC模拟器启动成功",
		"id", p.id,
		"name", p.name,
		"address", fmt.Sprintf("%s:%d", p.address, p.port),
		"slave_id", p.slaveID,
	)

	return nil
}

// Stop 停止模拟器
func (p *PLCSimulator) Stop() error {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	if !p.isRunning {
		return fmt.Errorf("PLC simulator %s is not running", p.id)
	}

	p.isOnline = false
	p.isRunning = false
	p.status.IsOnline = false
	p.status.IsRunning = false

	// 停止数据更新定时器
	if p.dataUpdateTicker != nil {
		p.dataUpdateTicker.Stop()
	}

	p.cancel()

	p.logger.Info("PLC模拟器停止",
		"id", p.id,
		"name", p.name,
	)

	return nil
}

// initializeRegisters 初始化寄存器数据
func (p *PLCSimulator) initializeRegisters() {
	// VLM设备专用寄存器定义

	// === 线圈寄存器 (可读写) ===
	// 设备控制
	p.coils[0] = false    // 设备启动
	p.coils[1] = false    // 设备停止
	p.coils[2] = false    // 设备复位
	p.coils[3] = false    // 急停按钮
	p.coils[4] = false    // 手动模式
	p.coils[5] = true     // 自动模式

	// 托盘控制
	p.coils[10] = false   // 托盘上升
	p.coils[11] = false   // 托盘下降
	p.coils[12] = false   // 托盘停止
	p.coils[13] = false   // 托盘定位
	p.coils[14] = false   // 托盘旋转

	// 安全控制
	p.coils[20] = true    // 安全门关闭
	p.coils[21] = false   // 安全门开启
	p.coils[22] = true    // 光栅安全
	p.coils[23] = false   // 区域入侵检测

	// === 离散输入 (只读) ===
	// 设备状态
	p.discreteInputs[0] = false   // 设备运行中
	p.discreteInputs[1] = false   // 设备故障
	p.discreteInputs[2] = true    // 设备准备就绪
	p.discreteInputs[3] = false   // 设备维护模式

	// 传感器状态
	p.discreteInputs[10] = false  // 托盘到位检测
	p.discreteInputs[11] = false  // 物料检测
	p.discreteInputs[12] = true   // 位置传感器1
	p.discreteInputs[13] = true   // 位置传感器2
	p.discreteInputs[14] = false  // 托盘满载检测

	// 安全状态
	p.discreteInputs[20] = true   // 安全门状态
	p.discreteInputs[21] = true   // 光栅状态
	p.discreteInputs[22] = false  // 紧急停止状态

	// === 保持寄存器 (可读写) ===
	// 设备参数
	p.holdingRegisters[0] = 1     // 设备ID
	p.holdingRegisters[1] = 100   // 运行速度 (%)
	p.holdingRegisters[2] = 50    // 目标位置
	p.holdingRegisters[3] = 0     // 当前命令
	p.holdingRegisters[4] = 30    // 超时时间 (秒)

	// 托盘参数
	p.holdingRegisters[10] = 1    // 当前托盘ID
	p.holdingRegisters[11] = 0    // 目标托盘位置
	p.holdingRegisters[12] = 0    // 托盘状态 (0:空闲, 1:运行, 2:故障)
	p.holdingRegisters[13] = 100  // 托盘容量
	p.holdingRegisters[14] = 0    // 当前载重

	// 系统配置
	p.holdingRegisters[20] = 500  // 心跳间隔 (ms)
	p.holdingRegisters[21] = 10   // 重试次数
	p.holdingRegisters[22] = 3000 // 通信超时 (ms)

	// === 输入寄存器 (只读) ===
	// 设备状态数据
	p.inputRegisters[0] = 0       // 当前位置
	p.inputRegisters[1] = 0       // 运行状态 (0:停止, 1:运行, 2:故障)
	p.inputRegisters[2] = 0       // 错误代码
	p.inputRegisters[3] = 100     // 设备健康度 (%)
	p.inputRegisters[4] = 25      // 温度 (°C)

	// 托盘状态数据
	p.inputRegisters[10] = 0      // 当前托盘位置
	p.inputRegisters[11] = 0      // 托盘数量
	p.inputRegisters[12] = 0      // 载重 (kg)
	p.inputRegisters[13] = 360    // 当前角度 (度)
	p.inputRegisters[14] = 0      // 移动距离 (mm)

	// 系统统计
	p.inputRegisters[20] = 0      // 运行时间 (小时)
	p.inputRegisters[21] = 0      // 总操作次数
	p.inputRegisters[22] = 0      // 故障次数
	p.inputRegisters[23] = 100    // 效率 (%)

	// 传感器数据
	p.inputRegisters[30] = 0      // 振动传感器
	p.inputRegisters[31] = 50     // 湿度 (%)
	p.inputRegisters[32] = 1013   // 气压 (hPa)
	p.inputRegisters[33] = 0      // 噪音等级 (dB)

	// 更新寄存器计数
	p.updateRegisterCounts()
}

// updateRegisterCounts 更新寄存器计数
func (p *PLCSimulator) updateRegisterCounts() {
	p.status.RegistersCount = map[string]int{
		"coils":             len(p.coils),
		"discrete_inputs":   len(p.discreteInputs),
		"holding_registers": len(p.holdingRegisters),
		"input_registers":   len(p.inputRegisters),
	}
}

// runDataUpdate 运行数据更新循环
func (p *PLCSimulator) runDataUpdate() {
	for {
		select {
		case <-p.dataUpdateTicker.C:
			p.updateSimulationData()
		case <-p.ctx.Done():
			return
		}
	}
}

// updateSimulationData 更新模拟数据
func (p *PLCSimulator) updateSimulationData() {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	now := time.Now()

	// 模拟设备运行状态变化
	if p.isRunning {
		// 更新运行时间
		runningHours := uint16(time.Since(p.status.StartTime).Hours())
		p.inputRegisters[20] = runningHours

		// 模拟当前位置变化 (0-100之间循环)
		currentPos := p.inputRegisters[0]
		if currentPos >= 100 {
			p.inputRegisters[0] = 0
		} else {
			p.inputRegisters[0] = currentPos + 1
		}

		// 模拟温度变化 (20-30°C)
		p.inputRegisters[4] = uint16(20 + rand.Intn(11))

		// 模拟湿度变化 (40-70%)
		p.inputRegisters[31] = uint16(40 + rand.Intn(31))

		// 模拟振动传感器 (0-10)
		p.inputRegisters[30] = uint16(rand.Intn(11))

		// 模拟载重变化 (随机0-50kg)
		p.inputRegisters[12] = uint16(rand.Intn(51))

		// 模拟托盘角度变化 (0-360度)
		currentAngle := p.inputRegisters[13]
		if currentAngle >= 360 {
			p.inputRegisters[13] = 0
		} else {
			p.inputRegisters[13] = currentAngle + 5
		}

		// 模拟操作计数增加
		p.inputRegisters[21]++

		// 随机模拟设备状态
		if rand.Float32() < 0.95 { // 95% 正常运行
			p.inputRegisters[1] = 1 // 运行状态
			p.discreteInputs[0] = true  // 设备运行中
			p.discreteInputs[1] = false // 无故障
			p.inputRegisters[2] = 0     // 无错误
		} else { // 5% 概率故障
			p.inputRegisters[1] = 2 // 故障状态
			p.discreteInputs[0] = false // 设备停止
			p.discreteInputs[1] = true  // 故障
			p.inputRegisters[2] = uint16(1 + rand.Intn(10)) // 随机错误代码
			p.inputRegisters[22]++ // 故障次数增加
		}

		// 模拟托盘检测
		if rand.Float32() < 0.3 { // 30% 概率检测到托盘
			p.discreteInputs[10] = true  // 托盘到位
			p.discreteInputs[11] = true  // 物料检测
		} else {
			p.discreteInputs[10] = false
			p.discreteInputs[11] = false
		}

		// 更新效率计算 (基于运行时间和故障次数)
		totalOps := p.inputRegisters[21]
		faultCount := p.inputRegisters[22]
		if totalOps > 0 {
			efficiency := (totalOps - faultCount) * 100 / totalOps
			if efficiency < 0 {
				efficiency = 0
			}
			p.inputRegisters[23] = efficiency
		}
	}

	// 更新状态
	p.status.LastUpdate = now
	p.status.RequestCount++

	// 更新系统信息
	p.status.SystemInfo = map[string]interface{}{
		"uptime_hours":    time.Since(p.status.StartTime).Hours(),
		"memory_usage":    rand.Intn(100),
		"cpu_usage":       rand.Intn(100),
		"network_status":  "connected",
		"last_backup":     now.Add(-24 * time.Hour).Format("2006-01-02 15:04:05"),
		"firmware_version": "v2.1.3",
		"protocol_version": "Modbus TCP v1.1b3",
	}
}

// ReadCoils 读取线圈
func (p *PLCSimulator) ReadCoils(address, quantity uint16) ([]bool, error) {
	p.mutex.RLock()
	defer p.mutex.RUnlock()

	if !p.isOnline {
		return nil, fmt.Errorf("PLC simulator %s is offline", p.id)
	}

	values := make([]bool, quantity)
	for i := uint16(0); i < quantity; i++ {
		addr := address + i
		if val, exists := p.coils[addr]; exists {
			values[i] = val
		} else {
			values[i] = false
		}
	}

	p.status.RequestCount++
	return values, nil
}

// WriteCoil 写入线圈
func (p *PLCSimulator) WriteCoil(address uint16, value bool) error {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	if !p.isOnline {
		return fmt.Errorf("PLC simulator %s is offline", p.id)
	}

	p.coils[address] = value
	p.status.RequestCount++

	// 处理特殊控制逻辑
	p.handleControlLogic(address, value)

	return nil
}

// ReadDiscreteInputs 读取离散输入
func (p *PLCSimulator) ReadDiscreteInputs(address, quantity uint16) ([]bool, error) {
	p.mutex.RLock()
	defer p.mutex.RUnlock()

	if !p.isOnline {
		return nil, fmt.Errorf("PLC simulator %s is offline", p.id)
	}

	values := make([]bool, quantity)
	for i := uint16(0); i < quantity; i++ {
		addr := address + i
		if val, exists := p.discreteInputs[addr]; exists {
			values[i] = val
		} else {
			values[i] = false
		}
	}

	p.status.RequestCount++
	return values, nil
}

// ReadHoldingRegisters 读取保持寄存器
func (p *PLCSimulator) ReadHoldingRegisters(address, quantity uint16) ([]uint16, error) {
	p.mutex.RLock()
	defer p.mutex.RUnlock()

	if !p.isOnline {
		return nil, fmt.Errorf("PLC simulator %s is offline", p.id)
	}

	values := make([]uint16, quantity)
	for i := uint16(0); i < quantity; i++ {
		addr := address + i
		if val, exists := p.holdingRegisters[addr]; exists {
			values[i] = val
		} else {
			values[i] = 0
		}
	}

	p.status.RequestCount++
	return values, nil
}

// WriteRegister 写入保持寄存器
func (p *PLCSimulator) WriteRegister(address, value uint16) error {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	if !p.isOnline {
		return fmt.Errorf("PLC simulator %s is offline", p.id)
	}

	p.holdingRegisters[address] = value
	p.status.RequestCount++

	return nil
}

// ReadInputRegisters 读取输入寄存器
func (p *PLCSimulator) ReadInputRegisters(address, quantity uint16) ([]uint16, error) {
	p.mutex.RLock()
	defer p.mutex.RUnlock()

	if !p.isOnline {
		return nil, fmt.Errorf("PLC simulator %s is offline", p.id)
	}

	values := make([]uint16, quantity)
	for i := uint16(0); i < quantity; i++ {
		addr := address + i
		if val, exists := p.inputRegisters[addr]; exists {
			values[i] = val
		} else {
			values[i] = 0
		}
	}

	p.status.RequestCount++
	return values, nil
}

// handleControlLogic 处理控制逻辑
func (p *PLCSimulator) handleControlLogic(address uint16, value bool) {
	switch address {
	case 0: // 设备启动
		if value {
			p.discreteInputs[0] = true  // 设备运行中
			p.discreteInputs[2] = true  // 设备准备就绪
			p.inputRegisters[1] = 1     // 运行状态
		}
	case 1: // 设备停止
		if value {
			p.discreteInputs[0] = false // 设备停止
			p.inputRegisters[1] = 0     // 停止状态
		}
	case 2: // 设备复位
		if value {
			p.inputRegisters[2] = 0 // 清除错误代码
			p.discreteInputs[1] = false // 清除故障状态
		}
	case 3: // 急停按钮
		if value {
			p.discreteInputs[0] = false  // 设备停止
			p.discreteInputs[22] = true  // 紧急停止状态
			p.inputRegisters[1] = 0      // 停止状态
		} else {
			p.discreteInputs[22] = false // 清除紧急停止
		}
	case 10: // 托盘上升
		if value {
			p.discreteInputs[10] = true // 托盘到位检测
			p.holdingRegisters[12] = 1  // 托盘运行状态
		}
	case 11: // 托盘下降
		if value {
			p.holdingRegisters[12] = 1 // 托盘运行状态
		}
	case 12: // 托盘停止
		if value {
			p.holdingRegisters[12] = 0 // 托盘空闲状态
		}
	}
}

// GetID 获取模拟器ID
func (p *PLCSimulator) GetID() string {
	return p.id
}

// GetName 获取模拟器名称
func (p *PLCSimulator) GetName() string {
	return p.name
}

// GetType 获取设备类型
func (p *PLCSimulator) GetType() DeviceType {
	return DeviceTypePLC
}

// IsRunning 检查是否运行中
func (p *PLCSimulator) IsRunning() bool {
	p.mutex.RLock()
	defer p.mutex.RUnlock()
	return p.isRunning
}

// GetStatus 获取模拟器状态
func (p *PLCSimulator) GetStatus() interface{} {
	p.mutex.RLock()
	defer p.mutex.RUnlock()

	return p.status
}

// GetAllRegisters 获取所有寄存器数据
func (p *PLCSimulator) GetAllRegisters() map[string]interface{} {
	p.mutex.RLock()
	defer p.mutex.RUnlock()

	return map[string]interface{}{
		"coils":             p.coils,
		"discrete_inputs":   p.discreteInputs,
		"holding_registers": p.holdingRegisters,
		"input_registers":   p.inputRegisters,
	}
}

// SetOnlineStatus 设置在线状态
func (p *PLCSimulator) SetOnlineStatus(online bool) {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	p.isOnline = online
	p.status.IsOnline = online

	if online {
		p.logger.Info("PLC模拟器上线", "id", p.id, "name", p.name)
	} else {
		p.logger.Info("PLC模拟器离线", "id", p.id, "name", p.name)
	}
}