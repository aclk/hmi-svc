package device

import (
	"context"
	"fmt"

	"go-backend/internal/infrastructure/external/grating"
	"go-backend/internal/infrastructure/external/laser"
	"go-backend/internal/infrastructure/external/led"
	"go-backend/internal/infrastructure/external/plc"
)

// PLCClientAdapter PLC客户端适配器
type PLCClientAdapter struct {
	client *plc.VLMPLCClient
	config plc.VLMPLCConfig
}

// Connect 连接
func (a *PLCClientAdapter) Connect(ctx context.Context) error {
	return a.client.Connect()
}

// Disconnect 断开连接
func (a *PLCClientAdapter) Disconnect() error {
	return a.client.Disconnect()
}

// IsConnected 检查连接状态
func (a *PLCClientAdapter) IsConnected() bool {
	return a.client.IsConnected()
}

// Ping 测试连接
func (a *PLCClientAdapter) Ping(ctx context.Context) error {
	// VLM PLC客户端没有专门的ping方法，通过IsConnected检查连接状态
	if !a.client.IsConnected() {
		return fmt.Errorf("PLC设备未连接")
	}
	return nil
}

// GetConfig 获取配置
func (a *PLCClientAdapter) GetConfig() interface{} {
	return a.config
}

// LaserClientAdapter 激光设备客户端适配器
type LaserClientAdapter struct {
	client *laser.LaserClient
}

// Connect 连接
func (a *LaserClientAdapter) Connect(ctx context.Context) error {
	return a.client.Connect(ctx)
}

// Disconnect 断开连接
func (a *LaserClientAdapter) Disconnect() error {
	return a.client.Disconnect()
}

// IsConnected 检查连接状态
func (a *LaserClientAdapter) IsConnected() bool {
	return a.client.IsConnected()
}

// Ping 测试连接
func (a *LaserClientAdapter) Ping(ctx context.Context) error {
	// 激光设备没有专门的ping方法，使用获取状态作为ping
	_, err := a.client.GetStatus(ctx)
	return err
}

// GetConfig 获取配置
func (a *LaserClientAdapter) GetConfig() interface{} {
	return a.client.GetConfig()
}

// LEDClientAdapter LED显示屏客户端适配器
type LEDClientAdapter struct {
	client *led.LEDClient
}

// Connect 连接
func (a *LEDClientAdapter) Connect(ctx context.Context) error {
	return a.client.Connect(ctx)
}

// Disconnect 断开连接
func (a *LEDClientAdapter) Disconnect() error {
	return a.client.Disconnect()
}

// IsConnected 检查连接状态
func (a *LEDClientAdapter) IsConnected() bool {
	return a.client.IsConnected()
}

// Ping 测试连接
func (a *LEDClientAdapter) Ping(ctx context.Context) error {
	// LED显示屏没有专门的ping方法，使用获取状态作为ping
	_, err := a.client.GetStatus(ctx)
	return err
}

// GetConfig 获取配置
func (a *LEDClientAdapter) GetConfig() interface{} {
	return a.client.GetConfig()
}

// GratingClientAdapter 光栅测量设备客户端适配器
type GratingClientAdapter struct {
	client *grating.GratingClient
}

// Connect 连接
func (a *GratingClientAdapter) Connect(ctx context.Context) error {
	return a.client.Connect()
}

// Disconnect 断开连接
func (a *GratingClientAdapter) Disconnect() error {
	return a.client.Disconnect()
}

// IsConnected 检查连接状态
func (a *GratingClientAdapter) IsConnected() bool {
	return a.client.IsConnected()
}

// Ping 测试连接
func (a *GratingClientAdapter) Ping(ctx context.Context) error {
	return a.client.Ping(ctx)
}

// GetConfig 获取配置
func (a *GratingClientAdapter) GetConfig() interface{} {
	return a.client.GetConfig()
}