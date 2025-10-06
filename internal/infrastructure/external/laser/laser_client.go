package laser

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

// LaserClient 激光设备网络客户端
type LaserClient struct {
	httpClient  *http.Client
	config      LaserConfig
	isConnected bool
	mutex       sync.RWMutex
}

// LaserConfig 激光设备配置
type LaserConfig struct {
	Host           string        `json:"host"`            // 激光设备IP地址
	Port           int           `json:"port"`            // 激光设备端口
	Timeout        time.Duration `json:"timeout"`         // 请求超时时间
	RetryCount     int           `json:"retry_count"`     // 重试次数
	RetryInterval  time.Duration `json:"retry_interval"`  // 重试间隔
	KeepAlive      bool          `json:"keep_alive"`      // 保持连接
	MaxIdleConns   int           `json:"max_idle_conns"`  // 最大空闲连接数
	RequestTimeout time.Duration `json:"request_timeout"` // 单次请求超时
}

// LaserMeasurement 激光测量结果
type LaserMeasurement struct {
	Distance     float64   `json:"distance"`      // 测量距离 (mm)
	Quality      int       `json:"quality"`       // 信号质量 (0-100)
	Temperature  float64   `json:"temperature"`   // 设备温度 (°C)
	Voltage      float64   `json:"voltage"`       // 工作电压 (V)
	IsValid      bool      `json:"is_valid"`      // 测量是否有效
	ErrorCode    int       `json:"error_code"`    // 错误代码
	ErrorMessage string    `json:"error_message"` // 错误信息
	Timestamp    time.Time `json:"timestamp"`     // 测量时间
}

// LaserStatus 激光设备状态
type LaserStatus struct {
	IsOnline      bool      `json:"is_online"`       // 设备是否在线
	IsActive      bool      `json:"is_active"`       // 激光是否激活
	PowerLevel    int       `json:"power_level"`     // 功率等级 (0-100)
	Mode          string    `json:"mode"`            // 工作模式
	LastHeartbeat time.Time `json:"last_heartbeat"`  // 最后心跳时间
	Uptime        int64     `json:"uptime"`          // 运行时间 (秒)
	FirmwareVer   string    `json:"firmware_version"` // 固件版本
}

// LaserCommand 激光设备命令
type LaserCommand struct {
	Command   string                 `json:"command"`    // 命令类型
	Params    map[string]interface{} `json:"params"`     // 命令参数
	RequestID string                 `json:"request_id"` // 请求ID
	Timestamp time.Time              `json:"timestamp"`  // 命令时间
}

// LaserResponse 激光设备响应
type LaserResponse struct {
	Success   bool        `json:"success"`    // 执行是否成功
	Data      interface{} `json:"data"`       // 响应数据
	Error     string      `json:"error"`      // 错误信息
	RequestID string      `json:"request_id"` // 对应的请求ID
	Timestamp time.Time   `json:"timestamp"`  // 响应时间
}

// NewLaserClient 创建激光设备客户端
func NewLaserClient(config LaserConfig) *LaserClient {
	// 配置HTTP客户端
	transport := &http.Transport{
		MaxIdleConns:        config.MaxIdleConns,
		MaxIdleConnsPerHost: config.MaxIdleConns,
		DisableKeepAlives:   !config.KeepAlive,
		IdleConnTimeout:     30 * time.Second,
	}

	httpClient := &http.Client{
		Transport: transport,
		Timeout:   config.RequestTimeout,
	}

	return &LaserClient{
		httpClient: httpClient,
		config:     config,
	}
}

// Connect 连接到激光设备
func (lc *LaserClient) Connect(ctx context.Context) error {
	lc.mutex.Lock()
	defer lc.mutex.Unlock()

	if lc.isConnected {
		return nil
	}

	// 测试连接
	err := lc.ping(ctx)
	if err != nil {
		return fmt.Errorf("连接激光设备失败: %w", err)
	}

	lc.isConnected = true
	return nil
}

// Disconnect 断开连接
func (lc *LaserClient) Disconnect() error {
	lc.mutex.Lock()
	defer lc.mutex.Unlock()

	lc.isConnected = false
	return nil
}

// IsConnected 检查连接状态
func (lc *LaserClient) IsConnected() bool {
	lc.mutex.RLock()
	defer lc.mutex.RUnlock()
	return lc.isConnected
}

// GetMeasurement 获取激光测量结果
func (lc *LaserClient) GetMeasurement(ctx context.Context) (*LaserMeasurement, error) {
	if !lc.IsConnected() {
		return nil, fmt.Errorf("激光设备未连接")
	}

	endpoint := fmt.Sprintf("http://%s:%d/api/measurement", lc.config.Host, lc.config.Port)

	resp, err := lc.sendRequest(ctx, "GET", endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("获取激光测量数据失败: %w", err)
	}

	if !resp.Success {
		return nil, fmt.Errorf("激光测量失败: %s", resp.Error)
	}

	// 解析测量数据
	measurement := &LaserMeasurement{
		Timestamp: time.Now(),
	}

	if data, ok := resp.Data.(map[string]interface{}); ok {
		if distance, ok := data["distance"].(float64); ok {
			measurement.Distance = distance
		}
		if quality, ok := data["quality"].(float64); ok {
			measurement.Quality = int(quality)
		}
		if temp, ok := data["temperature"].(float64); ok {
			measurement.Temperature = temp
		}
		if voltage, ok := data["voltage"].(float64); ok {
			measurement.Voltage = voltage
		}
		if valid, ok := data["is_valid"].(bool); ok {
			measurement.IsValid = valid
		}
		if errorCode, ok := data["error_code"].(float64); ok {
			measurement.ErrorCode = int(errorCode)
		}
		if errorMsg, ok := data["error_message"].(string); ok {
			measurement.ErrorMessage = errorMsg
		}
	}

	return measurement, nil
}

// GetStatus 获取激光设备状态
func (lc *LaserClient) GetStatus(ctx context.Context) (*LaserStatus, error) {
	if !lc.IsConnected() {
		return nil, fmt.Errorf("激光设备未连接")
	}

	endpoint := fmt.Sprintf("http://%s:%d/api/status", lc.config.Host, lc.config.Port)

	resp, err := lc.sendRequest(ctx, "GET", endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("获取激光设备状态失败: %w", err)
	}

	if !resp.Success {
		return nil, fmt.Errorf("获取激光设备状态失败: %s", resp.Error)
	}

	// 解析状态数据
	status := &LaserStatus{}

	if data, ok := resp.Data.(map[string]interface{}); ok {
		if online, ok := data["is_online"].(bool); ok {
			status.IsOnline = online
		}
		if active, ok := data["is_active"].(bool); ok {
			status.IsActive = active
		}
		if power, ok := data["power_level"].(float64); ok {
			status.PowerLevel = int(power)
		}
		if mode, ok := data["mode"].(string); ok {
			status.Mode = mode
		}
		if uptime, ok := data["uptime"].(float64); ok {
			status.Uptime = int64(uptime)
		}
		if firmware, ok := data["firmware_version"].(string); ok {
			status.FirmwareVer = firmware
		}
		status.LastHeartbeat = time.Now()
	}

	return status, nil
}

// StartMeasurement 启动激光测量
func (lc *LaserClient) StartMeasurement(ctx context.Context, params map[string]interface{}) error {
	command := LaserCommand{
		Command:   "start_measurement",
		Params:    params,
		RequestID: fmt.Sprintf("start_%d", time.Now().UnixNano()),
		Timestamp: time.Now(),
	}

	return lc.sendCommand(ctx, command)
}

// StopMeasurement 停止激光测量
func (lc *LaserClient) StopMeasurement(ctx context.Context) error {
	command := LaserCommand{
		Command:   "stop_measurement",
		RequestID: fmt.Sprintf("stop_%d", time.Now().UnixNano()),
		Timestamp: time.Now(),
	}

	return lc.sendCommand(ctx, command)
}

// SetPowerLevel 设置激光功率等级
func (lc *LaserClient) SetPowerLevel(ctx context.Context, level int) error {
	if level < 0 || level > 100 {
		return fmt.Errorf("无效的功率等级: %d (有效范围: 0-100)", level)
	}

	command := LaserCommand{
		Command: "set_power",
		Params: map[string]interface{}{
			"level": level,
		},
		RequestID: fmt.Sprintf("power_%d", time.Now().UnixNano()),
		Timestamp: time.Now(),
	}

	return lc.sendCommand(ctx, command)
}

// Calibrate 校准激光设备
func (lc *LaserClient) Calibrate(ctx context.Context, referenceDistance float64) error {
	command := LaserCommand{
		Command: "calibrate",
		Params: map[string]interface{}{
			"reference_distance": referenceDistance,
		},
		RequestID: fmt.Sprintf("calibrate_%d", time.Now().UnixNano()),
		Timestamp: time.Now(),
	}

	return lc.sendCommand(ctx, command)
}

// ping 测试设备连接
func (lc *LaserClient) ping(ctx context.Context) error {
	endpoint := fmt.Sprintf("http://%s:%d/api/ping", lc.config.Host, lc.config.Port)

	_, err := lc.sendRequest(ctx, "GET", endpoint, nil)
	return err
}

// sendCommand 发送命令到激光设备
func (lc *LaserClient) sendCommand(ctx context.Context, command LaserCommand) error {
	endpoint := fmt.Sprintf("http://%s:%d/api/command", lc.config.Host, lc.config.Port)

	resp, err := lc.sendRequest(ctx, "POST", endpoint, command)
	if err != nil {
		return fmt.Errorf("发送激光设备命令失败: %w", err)
	}

	if !resp.Success {
		return fmt.Errorf("激光设备命令执行失败: %s", resp.Error)
	}

	return nil
}

// sendRequest 发送HTTP请求
func (lc *LaserClient) sendRequest(ctx context.Context, method, endpoint string, payload interface{}) (*LaserResponse, error) {
	var body io.Reader

	if payload != nil {
		jsonData, err := json.Marshal(payload)
		if err != nil {
			return nil, fmt.Errorf("序列化请求数据失败: %w", err)
		}
		body = bytes.NewBuffer(jsonData)
	}

	req, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return nil, fmt.Errorf("创建HTTP请求失败: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "VLM-HMI-LaserClient/1.0")

	// 执行请求，带重试机制
	var resp *http.Response
	for i := 0; i <= lc.config.RetryCount; i++ {
		resp, err = lc.httpClient.Do(req)
		if err == nil {
			break
		}

		if i < lc.config.RetryCount {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(lc.config.RetryInterval):
				// 继续重试
			}
		}
	}

	if err != nil {
		return nil, fmt.Errorf("HTTP请求失败: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	respData, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应数据失败: %w", err)
	}

	// 解析响应
	var laserResp LaserResponse
	err = json.Unmarshal(respData, &laserResp)
	if err != nil {
		return nil, fmt.Errorf("解析响应数据失败: %w", err)
	}

	return &laserResp, nil
}

// GetConfig 获取配置
func (lc *LaserClient) GetConfig() LaserConfig {
	return lc.config
}

// UpdateConfig 更新配置
func (lc *LaserClient) UpdateConfig(config LaserConfig) {
	lc.mutex.Lock()
	defer lc.mutex.Unlock()
	lc.config = config
}