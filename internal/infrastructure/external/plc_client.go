package external

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/goburrow/modbus"

	"go-backend/internal/infrastructure/config"
	"go-backend/internal/infrastructure/logging"
)

// PLCClient PLC客户端接口
type PLCClient interface {
	Connect(ctx context.Context) error
	Disconnect() error
	ReadCoils(address, quantity uint16) ([]bool, error)
	WriteCoil(address uint16, value bool) error
	ReadDiscreteInputs(address, quantity uint16) ([]bool, error)
	ReadHoldingRegisters(address, quantity uint16) ([]uint16, error)
	WriteRegister(address, value uint16) error
	WriteMultipleRegisters(address uint16, values []uint16) error
	ReadInputRegisters(address, quantity uint16) ([]uint16, error)
	IsConnected() bool
	GetStatus() PLCStatus
	Ping(ctx context.Context) error
}

// PLCStatus PLC状态
type PLCStatus struct {
	Connected     bool      `json:"connected"`
	LastError     string    `json:"last_error,omitempty"`
	LastHeartbeat time.Time `json:"last_heartbeat"`
	Address       string    `json:"address"`
	SlaveID       int       `json:"slave_id"`
	Uptime        time.Duration `json:"uptime"`
	RequestCount  int64     `json:"request_count"`
	ErrorCount    int64     `json:"error_count"`
}

// ModbusPLCClient Modbus PLC客户端实现
type ModbusPLCClient struct {
	config    *config.PLCConfig
	handler   *modbus.TCPClientHandler
	client    modbus.Client
	logger    logging.Logger
	mu        sync.RWMutex
	connected bool
	status    PLCStatus
	startTime time.Time
}

// NewModbusPLCClient 创建Modbus PLC客户端
func NewModbusPLCClient(cfg *config.PLCConfig, logger logging.Logger) *ModbusPLCClient {
	return &ModbusPLCClient{
		config: cfg,
		logger: logger,
		status: PLCStatus{
			Address: fmt.Sprintf("%s:%d", cfg.IP, cfg.Port),
			SlaveID: cfg.SlaveID,
		},
		startTime: time.Now(),
	}
}

// Connect 连接到PLC
func (c *ModbusPLCClient) Connect(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.connected {
		return nil
	}

	// 创建Modbus TCP处理器
	c.handler = modbus.NewTCPClientHandler(fmt.Sprintf("%s:%d", c.config.IP, c.config.Port))
	c.handler.Timeout = c.config.Timeout
	c.handler.SlaveId = byte(c.config.SlaveID)

	// 连接
	if err := c.handler.Connect(); err != nil {
		c.status.LastError = err.Error()
		c.logger.Error(ctx, "Failed to connect to PLC", err,
			"address", c.status.Address,
			"slave_id", c.config.SlaveID,
		)
		return fmt.Errorf("failed to connect to PLC: %w", err)
	}

	// 创建客户端
	c.client = modbus.NewClient(c.handler)
	c.connected = true
	c.status.Connected = true
	c.status.LastError = ""
	c.status.LastHeartbeat = time.Now()

	c.logger.Info(ctx, "Connected to PLC successfully",
		"address", c.status.Address,
		"slave_id", c.config.SlaveID,
	)

	// 启动心跳检测
	go c.startHeartbeat(ctx)

	return nil
}

// Disconnect 断开PLC连接
func (c *ModbusPLCClient) Disconnect() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.connected {
		return nil
	}

	if c.handler != nil {
		if err := c.handler.Close(); err != nil {
			c.logger.Error(context.Background(), "Failed to close PLC handler", err,
				"address", c.status.Address,
			)
			return fmt.Errorf("failed to close PLC handler: %w", err)
		}
	}

	c.connected = false
	c.status.Connected = false
	c.client = nil
	c.handler = nil

	c.logger.Info(context.Background(), "Disconnected from PLC",
		"address", c.status.Address,
	)

	return nil
}

// ReadCoils 读取线圈
func (c *ModbusPLCClient) ReadCoils(address, quantity uint16) ([]bool, error) {
	if err := c.ensureConnection(); err != nil {
		return nil, err
	}

	c.mu.RLock()
	defer c.mu.RUnlock()

	results, err := c.client.ReadCoils(address, quantity)
	if err != nil {
		c.status.ErrorCount++
		c.status.LastError = err.Error()
		return nil, fmt.Errorf("failed to read coils: %w", err)
	}

	c.status.RequestCount++
	c.status.LastHeartbeat = time.Now()

	// 转换byte数组为bool数组
	bools := make([]bool, quantity)
	for i := uint16(0); i < quantity; i++ {
		byteIndex := i / 8
		bitIndex := i % 8
		if byteIndex < uint16(len(results)) {
			bools[i] = (results[byteIndex] & (1 << bitIndex)) != 0
		}
	}

	return bools, nil
}

// WriteCoil 写入线圈
func (c *ModbusPLCClient) WriteCoil(address uint16, value bool) error {
	if err := c.ensureConnection(); err != nil {
		return err
	}

	c.mu.RLock()
	defer c.mu.RUnlock()

	var writeValue uint16
	if value {
		writeValue = 0xFF00
	} else {
		writeValue = 0x0000
	}

	_, err := c.client.WriteSingleCoil(address, writeValue)
	if err != nil {
		c.status.ErrorCount++
		c.status.LastError = err.Error()
		return fmt.Errorf("failed to write coil: %w", err)
	}

	c.status.RequestCount++
	c.status.LastHeartbeat = time.Now()

	return nil
}

// ReadDiscreteInputs 读取离散输入
func (c *ModbusPLCClient) ReadDiscreteInputs(address, quantity uint16) ([]bool, error) {
	if err := c.ensureConnection(); err != nil {
		return nil, err
	}

	c.mu.RLock()
	defer c.mu.RUnlock()

	results, err := c.client.ReadDiscreteInputs(address, quantity)
	if err != nil {
		c.status.ErrorCount++
		c.status.LastError = err.Error()
		return nil, fmt.Errorf("failed to read discrete inputs: %w", err)
	}

	c.status.RequestCount++
	c.status.LastHeartbeat = time.Now()

	// 转换byte数组为bool数组
	bools := make([]bool, quantity)
	for i := uint16(0); i < quantity; i++ {
		byteIndex := i / 8
		bitIndex := i % 8
		if byteIndex < uint16(len(results)) {
			bools[i] = (results[byteIndex] & (1 << bitIndex)) != 0
		}
	}

	return bools, nil
}

// ReadHoldingRegisters 读取保持寄存器
func (c *ModbusPLCClient) ReadHoldingRegisters(address, quantity uint16) ([]uint16, error) {
	if err := c.ensureConnection(); err != nil {
		return nil, err
	}

	c.mu.RLock()
	defer c.mu.RUnlock()

	results, err := c.client.ReadHoldingRegisters(address, quantity)
	if err != nil {
		c.status.ErrorCount++
		c.status.LastError = err.Error()
		return nil, fmt.Errorf("failed to read holding registers: %w", err)
	}

	c.status.RequestCount++
	c.status.LastHeartbeat = time.Now()

	// 转换byte数组为uint16数组
	values := make([]uint16, len(results)/2)
	for i := 0; i < len(values); i++ {
		values[i] = uint16(results[i*2])<<8 | uint16(results[i*2+1])
	}

	return values, nil
}

// WriteRegister 写入寄存器
func (c *ModbusPLCClient) WriteRegister(address, value uint16) error {
	if err := c.ensureConnection(); err != nil {
		return err
	}

	c.mu.RLock()
	defer c.mu.RUnlock()

	_, err := c.client.WriteSingleRegister(address, value)
	if err != nil {
		c.status.ErrorCount++
		c.status.LastError = err.Error()
		return fmt.Errorf("failed to write register: %w", err)
	}

	c.status.RequestCount++
	c.status.LastHeartbeat = time.Now()

	return nil
}

// WriteMultipleRegisters 写入多个寄存器
func (c *ModbusPLCClient) WriteMultipleRegisters(address uint16, values []uint16) error {
	if err := c.ensureConnection(); err != nil {
		return err
	}

	c.mu.RLock()
	defer c.mu.RUnlock()

	// 转换uint16数组为byte数组
	bytes := make([]byte, len(values)*2)
	for i, value := range values {
		bytes[i*2] = byte(value >> 8)
		bytes[i*2+1] = byte(value & 0xFF)
	}

	_, err := c.client.WriteMultipleRegisters(address, uint16(len(values)), bytes)
	if err != nil {
		c.status.ErrorCount++
		c.status.LastError = err.Error()
		return fmt.Errorf("failed to write multiple registers: %w", err)
	}

	c.status.RequestCount++
	c.status.LastHeartbeat = time.Now()

	return nil
}

// ReadInputRegisters 读取输入寄存器
func (c *ModbusPLCClient) ReadInputRegisters(address, quantity uint16) ([]uint16, error) {
	if err := c.ensureConnection(); err != nil {
		return nil, err
	}

	c.mu.RLock()
	defer c.mu.RUnlock()

	results, err := c.client.ReadInputRegisters(address, quantity)
	if err != nil {
		c.status.ErrorCount++
		c.status.LastError = err.Error()
		return nil, fmt.Errorf("failed to read input registers: %w", err)
	}

	c.status.RequestCount++
	c.status.LastHeartbeat = time.Now()

	// 转换byte数组为uint16数组
	values := make([]uint16, len(results)/2)
	for i := 0; i < len(values); i++ {
		values[i] = uint16(results[i*2])<<8 | uint16(results[i*2+1])
	}

	return values, nil
}

// IsConnected 检查是否连接
func (c *ModbusPLCClient) IsConnected() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.connected
}

// GetStatus 获取PLC状态
func (c *ModbusPLCClient) GetStatus() PLCStatus {
	c.mu.RLock()
	defer c.mu.RUnlock()

	status := c.status
	status.Uptime = time.Since(c.startTime)
	return status
}

// Ping 检查PLC连接
func (c *ModbusPLCClient) Ping(ctx context.Context) error {
	if !c.IsConnected() {
		return fmt.Errorf("PLC not connected")
	}

	// 尝试读取一个寄存器来测试连接
	_, err := c.ReadHoldingRegisters(0, 1)
	if err != nil {
		return fmt.Errorf("PLC ping failed: %w", err)
	}

	return nil
}

// ensureConnection 确保连接
func (c *ModbusPLCClient) ensureConnection() error {
	if !c.connected {
		return fmt.Errorf("PLC not connected")
	}
	return nil
}

// startHeartbeat 启动心跳检测
func (c *ModbusPLCClient) startHeartbeat(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if err := c.Ping(ctx); err != nil {
				c.logger.Warn(ctx, "PLC heartbeat failed", "error", err.Error())
				c.mu.Lock()
				c.status.LastError = err.Error()
				c.mu.Unlock()
			} else {
				c.mu.Lock()
				c.status.LastHeartbeat = time.Now()
				c.status.LastError = ""
				c.mu.Unlock()
			}
		case <-ctx.Done():
			return
		}
	}
}

// PLCManager PLC管理器
type PLCManager struct {
	clients map[string]PLCClient
	mu      sync.RWMutex
	logger  logging.Logger
}

// NewPLCManager 创建PLC管理器
func NewPLCManager(logger logging.Logger) *PLCManager {
	return &PLCManager{
		clients: make(map[string]PLCClient),
		logger:  logger,
	}
}

// RegisterPLC 注册PLC客户端
func (pm *PLCManager) RegisterPLC(name string, client PLCClient) {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	pm.clients[name] = client
}

// GetPLC 获取PLC客户端
func (pm *PLCManager) GetPLC(name string) (PLCClient, bool) {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	client, exists := pm.clients[name]
	return client, exists
}

// ConnectAll 连接所有PLC
func (pm *PLCManager) ConnectAll(ctx context.Context) error {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	for name, client := range pm.clients {
		if err := client.Connect(ctx); err != nil {
			pm.logger.Error(ctx, "Failed to connect PLC", err, "name", name)
			return fmt.Errorf("failed to connect PLC %s: %w", name, err)
		}
	}

	return nil
}

// DisconnectAll 断开所有PLC连接
func (pm *PLCManager) DisconnectAll() error {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	var lastErr error
	for name, client := range pm.clients {
		if err := client.Disconnect(); err != nil {
			pm.logger.Error(context.Background(), "Failed to disconnect PLC", err, "name", name)
			lastErr = err
		}
	}

	return lastErr
}

// GetAllStatus 获取所有PLC状态
func (pm *PLCManager) GetAllStatus() map[string]PLCStatus {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	status := make(map[string]PLCStatus)
	for name, client := range pm.clients {
		status[name] = client.GetStatus()
	}

	return status
}

// HealthCheck 健康检查
func (pm *PLCManager) HealthCheck(ctx context.Context) map[string]error {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	results := make(map[string]error)
	for name, client := range pm.clients {
		results[name] = client.Ping(ctx)
	}

	return results
}