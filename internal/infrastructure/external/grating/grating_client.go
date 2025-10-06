package grating

import (
	"context"
	"encoding/binary"
	"fmt"
	"sync"
	"time"

	"github.com/goburrow/modbus"
)

// GratingClient MCM测量光栅客户端
type GratingClient struct {
	client      modbus.Client
	handler     *modbus.RTUClientHandler
	isConnected bool
	mutex       sync.RWMutex
	config      GratingConfig
}

// GratingConfig 光栅测量设备配置
type GratingConfig struct {
	Port       string `json:"port"`        // 串口端口，如 "/dev/ttyUSB0" 或 "COM1"
	BaudRate   int    `json:"baud_rate"`   // 波特率: 2400、4800、9600、19200、38400、57600、115200
	DataBits   int    `json:"data_bits"`   // 数据位，通常为8
	StopBits   int    `json:"stop_bits"`   // 停止位: 1位
	Parity     string `json:"parity"`      // 奇偶校验: "N"(无校验), "O"(奇校验), "E"(偶校验)
	SlaveID    byte   `json:"slave_id"`    // 测量光栅地址: 1-200
	Timeout    int    `json:"timeout"`     // 超时时间（秒）
	RetryCount int    `json:"retry_count"` // 重试次数
}

// GratingData 光栅测量数据结构
type GratingData struct {
	// 地址 0-8
	OccludedBeams     uint16 `json:"occluded_beams"`      // 地址0: 遮光路数
	TransmittedBeams  uint16 `json:"transmitted_beams"`   // 地址1: 通光路数
	StartOccluded     uint16 `json:"start_occluded"`      // 地址2: 起始遮光路数
	StartTransmitted  uint16 `json:"start_transmitted"`   // 地址3: 起始通光路数
	EndOccluded       uint16 `json:"end_occluded"`        // 地址4: 截止遮光路数
	EndTransmitted    uint16 `json:"end_transmitted"`     // 地址5: 截止通光路数
	MaxContOccluded   uint16 `json:"max_cont_occluded"`   // 地址6: 最大连续遮光路数
	MaxContTransmitted uint16 `json:"max_cont_transmitted"` // 地址7: 最大连续通光路数
	OccludedMiddle    uint16 `json:"occluded_middle"`     // 地址8: 遮光中间路数

	// 地址 9-13
	TransmittedMiddle uint16 `json:"transmitted_middle"`   // 地址9: 通光中间路数
	CurrentOccluded   uint16 `json:"current_occluded"`     // 地址10: 当前遮光路数
	CurrentEndOccluded uint16 `json:"current_end_occluded"` // 地址11: 当前截止遮光路数
	ExternalSize      uint16 `json:"external_size"`       // 地址12: 外部尺寸
	InternalSize      uint16 `json:"internal_size"`       // 地址13: 内部尺寸

	Timestamp         time.Time `json:"timestamp"`          // 数据采集时间
}

// NewGratingClient 创建新的光栅测量客户端
func NewGratingClient(config GratingConfig) *GratingClient {
	// 创建RTU处理器
	handler := modbus.NewRTUClientHandler(config.Port)
	handler.BaudRate = config.BaudRate
	handler.DataBits = config.DataBits
	handler.StopBits = config.StopBits
	handler.Parity = config.Parity
	handler.SlaveId = config.SlaveID
	handler.Timeout = time.Duration(config.Timeout) * time.Second

	client := modbus.NewClient(handler)

	return &GratingClient{
		client:  client,
		handler: handler,
		config:  config,
	}
}

// Connect 连接到光栅测量设备
func (gc *GratingClient) Connect() error {
	gc.mutex.Lock()
	defer gc.mutex.Unlock()

	if gc.isConnected {
		return nil
	}

	err := gc.handler.Connect()
	if err != nil {
		return fmt.Errorf("连接光栅测量设备失败: %w", err)
	}

	gc.isConnected = true
	return nil
}

// Disconnect 断开连接
func (gc *GratingClient) Disconnect() error {
	gc.mutex.Lock()
	defer gc.mutex.Unlock()

	if !gc.isConnected {
		return nil
	}

	err := gc.handler.Close()
	if err != nil {
		return fmt.Errorf("断开光栅测量设备连接失败: %w", err)
	}

	gc.isConnected = false
	return nil
}

// IsConnected 检查连接状态
func (gc *GratingClient) IsConnected() bool {
	gc.mutex.RLock()
	defer gc.mutex.RUnlock()
	return gc.isConnected
}

// ReadGratingData 读取光栅测量数据
// 使用MODBUS功能码0x03读取所有寄存器 (地址0-13，共14个寄存器)
func (gc *GratingClient) ReadGratingData(ctx context.Context) (*GratingData, error) {
	gc.mutex.RLock()
	defer gc.mutex.RUnlock()

	if !gc.isConnected {
		return nil, fmt.Errorf("光栅测量设备未连接")
	}

	// 读取地址0-13的所有寄存器，共14个
	results, err := gc.client.ReadHoldingRegisters(0, 14)
	if err != nil {
		return nil, fmt.Errorf("读取光栅数据失败: %w", err)
	}

	// 解析数据
	data := &GratingData{
		Timestamp: time.Now(),
	}

	// 每个寄存器2字节，按大端序解析
	if len(results) >= 28 { // 14个寄存器 * 2字节
		data.OccludedBeams = binary.BigEndian.Uint16(results[0:2])      // 地址0
		data.TransmittedBeams = binary.BigEndian.Uint16(results[2:4])   // 地址1
		data.StartOccluded = binary.BigEndian.Uint16(results[4:6])      // 地址2
		data.StartTransmitted = binary.BigEndian.Uint16(results[6:8])   // 地址3
		data.EndOccluded = binary.BigEndian.Uint16(results[8:10])       // 地址4
		data.EndTransmitted = binary.BigEndian.Uint16(results[10:12])   // 地址5
		data.MaxContOccluded = binary.BigEndian.Uint16(results[12:14])  // 地址6
		data.MaxContTransmitted = binary.BigEndian.Uint16(results[14:16]) // 地址7
		data.OccludedMiddle = binary.BigEndian.Uint16(results[16:18])   // 地址8
		data.TransmittedMiddle = binary.BigEndian.Uint16(results[18:20]) // 地址9
		data.CurrentOccluded = binary.BigEndian.Uint16(results[20:22])  // 地址10
		data.CurrentEndOccluded = binary.BigEndian.Uint16(results[22:24]) // 地址11
		data.ExternalSize = binary.BigEndian.Uint16(results[24:26])     // 地址12
		data.InternalSize = binary.BigEndian.Uint16(results[26:28])     // 地址13
	}

	return data, nil
}

// ReadSingleRegister 读取单个寄存器
func (gc *GratingClient) ReadSingleRegister(ctx context.Context, address uint16) (uint16, error) {
	gc.mutex.RLock()
	defer gc.mutex.RUnlock()

	if !gc.isConnected {
		return 0, fmt.Errorf("光栅测量设备未连接")
	}

	if address > 13 {
		return 0, fmt.Errorf("无效的寄存器地址: %d (有效范围: 0-13)", address)
	}

	results, err := gc.client.ReadHoldingRegisters(address, 1)
	if err != nil {
		return 0, fmt.Errorf("读取寄存器地址%d失败: %w", address, err)
	}

	if len(results) < 2 {
		return 0, fmt.Errorf("读取的数据长度不足")
	}

	return binary.BigEndian.Uint16(results[0:2]), nil
}

// ReadMultipleRegisters 读取多个连续寄存器
func (gc *GratingClient) ReadMultipleRegisters(ctx context.Context, startAddress, quantity uint16) ([]uint16, error) {
	gc.mutex.RLock()
	defer gc.mutex.RUnlock()

	if !gc.isConnected {
		return nil, fmt.Errorf("光栅测量设备未连接")
	}

	if startAddress > 13 || startAddress+quantity > 14 {
		return nil, fmt.Errorf("无效的寄存器范围: 起始地址%d，数量%d (有效范围: 0-13)", startAddress, quantity)
	}

	results, err := gc.client.ReadHoldingRegisters(startAddress, quantity)
	if err != nil {
		return nil, fmt.Errorf("读取寄存器失败: %w", err)
	}

	// 转换为uint16数组
	values := make([]uint16, quantity)
	for i := uint16(0); i < quantity; i++ {
		if int(i*2+1) < len(results) {
			values[i] = binary.BigEndian.Uint16(results[i*2 : i*2+2])
		}
	}

	return values, nil
}

// GetConfig 获取配置信息
func (gc *GratingClient) GetConfig() GratingConfig {
	return gc.config
}

// UpdateConfig 更新配置（需要重新连接才能生效）
func (gc *GratingClient) UpdateConfig(config GratingConfig) {
	gc.mutex.Lock()
	defer gc.mutex.Unlock()
	gc.config = config
}

// Ping 测试连接
func (gc *GratingClient) Ping(ctx context.Context) error {
	_, err := gc.ReadSingleRegister(ctx, 0)
	return err
}