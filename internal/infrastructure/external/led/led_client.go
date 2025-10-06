package led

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

// LEDClient LED显示屏网络客户端
type LEDClient struct {
	httpClient  *http.Client
	config      LEDConfig
	isConnected bool
	mutex       sync.RWMutex
}

// LEDConfig LED显示屏配置
type LEDConfig struct {
	Host           string        `json:"host"`            // LED显示屏IP地址
	Port           int           `json:"port"`            // LED显示屏端口
	Timeout        time.Duration `json:"timeout"`         // 请求超时时间
	RetryCount     int           `json:"retry_count"`     // 重试次数
	RetryInterval  time.Duration `json:"retry_interval"`  // 重试间隔
	KeepAlive      bool          `json:"keep_alive"`      // 保持连接
	MaxIdleConns   int           `json:"max_idle_conns"`  // 最大空闲连接数
	RequestTimeout time.Duration `json:"request_timeout"` // 单次请求超时
	ScreenWidth    int           `json:"screen_width"`    // 屏幕宽度(像素)
	ScreenHeight   int           `json:"screen_height"`   // 屏幕高度(像素)
}

// LEDDisplay LED显示内容
type LEDDisplay struct {
	Text          string            `json:"text"`           // 显示文本
	FontSize      int               `json:"font_size"`      // 字体大小
	FontColor     string            `json:"font_color"`     // 字体颜色 (RGB: "#FF0000")
	BackColor     string            `json:"back_color"`     // 背景颜色
	Position      LEDPosition       `json:"position"`       // 显示位置
	Animation     LEDAnimation      `json:"animation"`      // 动画效果
	Duration      int               `json:"duration"`       // 显示时长(秒)，0为永久显示
	Priority      int               `json:"priority"`       // 优先级 (1-10, 10最高)
	ScrollSpeed   int               `json:"scroll_speed"`   // 滚动速度 (1-10)
	Brightness    int               `json:"brightness"`     // 亮度 (0-100)
	Effects       map[string]string `json:"effects"`        // 特效设置
	Timestamp     time.Time         `json:"timestamp"`      // 创建时间
}

// LEDPosition 显示位置
type LEDPosition struct {
	X     int    `json:"x"`      // X坐标
	Y     int    `json:"y"`      // Y坐标
	Align string `json:"align"`  // 对齐方式: "left", "center", "right"
	VAlign string `json:"valign"` // 垂直对齐: "top", "middle", "bottom"
}

// LEDAnimation 动画效果
type LEDAnimation struct {
	Type     string `json:"type"`     // 动画类型: "none", "scroll", "fade", "blink", "flash"
	Speed    int    `json:"speed"`    // 动画速度 (1-10)
	Direction string `json:"direction"` // 方向: "left", "right", "up", "down"
	Loop     bool   `json:"loop"`     // 是否循环
}

// LEDStatus LED显示屏状态
type LEDStatus struct {
	IsOnline      bool      `json:"is_online"`       // 设备是否在线
	IsActive      bool      `json:"is_active"`       // 显示屏是否激活
	Brightness    int       `json:"brightness"`      // 当前亮度
	Temperature   float64   `json:"temperature"`     // 设备温度
	Voltage       float64   `json:"voltage"`         // 工作电压
	CurrentContent string   `json:"current_content"` // 当前显示内容
	LastUpdate    time.Time `json:"last_update"`     // 最后更新时间
	Uptime        int64     `json:"uptime"`          // 运行时间(秒)
	FirmwareVer   string    `json:"firmware_version"` // 固件版本
	ErrorCode     int       `json:"error_code"`      // 错误代码
	ErrorMessage  string    `json:"error_message"`   // 错误信息
}

// LEDCommand LED显示屏命令
type LEDCommand struct {
	Command   string                 `json:"command"`    // 命令类型
	Params    map[string]interface{} `json:"params"`     // 命令参数
	RequestID string                 `json:"request_id"` // 请求ID
	Timestamp time.Time              `json:"timestamp"`  // 命令时间
}

// LEDResponse LED显示屏响应
type LEDResponse struct {
	Success   bool        `json:"success"`    // 执行是否成功
	Data      interface{} `json:"data"`       // 响应数据
	Error     string      `json:"error"`      // 错误信息
	RequestID string      `json:"request_id"` // 对应的请求ID
	Timestamp time.Time   `json:"timestamp"`  // 响应时间
}

// NewLEDClient 创建LED显示屏客户端
func NewLEDClient(config LEDConfig) *LEDClient {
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

	return &LEDClient{
		httpClient: httpClient,
		config:     config,
	}
}

// Connect 连接到LED显示屏
func (lc *LEDClient) Connect(ctx context.Context) error {
	lc.mutex.Lock()
	defer lc.mutex.Unlock()

	if lc.isConnected {
		return nil
	}

	// 测试连接
	err := lc.ping(ctx)
	if err != nil {
		return fmt.Errorf("连接LED显示屏失败: %w", err)
	}

	lc.isConnected = true
	return nil
}

// Disconnect 断开连接
func (lc *LEDClient) Disconnect() error {
	lc.mutex.Lock()
	defer lc.mutex.Unlock()

	lc.isConnected = false
	return nil
}

// IsConnected 检查连接状态
func (lc *LEDClient) IsConnected() bool {
	lc.mutex.RLock()
	defer lc.mutex.RUnlock()
	return lc.isConnected
}

// DisplayText 显示文本
func (lc *LEDClient) DisplayText(ctx context.Context, display LEDDisplay) error {
	if !lc.IsConnected() {
		return fmt.Errorf("LED显示屏未连接")
	}

	command := LEDCommand{
		Command: "display_text",
		Params: map[string]interface{}{
			"display": display,
		},
		RequestID: fmt.Sprintf("display_%d", time.Now().UnixNano()),
		Timestamp: time.Now(),
	}

	return lc.sendCommand(ctx, command)
}

// ClearScreen 清空屏幕
func (lc *LEDClient) ClearScreen(ctx context.Context) error {
	if !lc.IsConnected() {
		return fmt.Errorf("LED显示屏未连接")
	}

	command := LEDCommand{
		Command:   "clear_screen",
		RequestID: fmt.Sprintf("clear_%d", time.Now().UnixNano()),
		Timestamp: time.Now(),
	}

	return lc.sendCommand(ctx, command)
}

// SetBrightness 设置亮度
func (lc *LEDClient) SetBrightness(ctx context.Context, brightness int) error {
	if brightness < 0 || brightness > 100 {
		return fmt.Errorf("无效的亮度值: %d (有效范围: 0-100)", brightness)
	}

	command := LEDCommand{
		Command: "set_brightness",
		Params: map[string]interface{}{
			"brightness": brightness,
		},
		RequestID: fmt.Sprintf("brightness_%d", time.Now().UnixNano()),
		Timestamp: time.Now(),
	}

	return lc.sendCommand(ctx, command)
}

// PowerOn 开启显示屏
func (lc *LEDClient) PowerOn(ctx context.Context) error {
	command := LEDCommand{
		Command:   "power_on",
		RequestID: fmt.Sprintf("power_on_%d", time.Now().UnixNano()),
		Timestamp: time.Now(),
	}

	return lc.sendCommand(ctx, command)
}

// PowerOff 关闭显示屏
func (lc *LEDClient) PowerOff(ctx context.Context) error {
	command := LEDCommand{
		Command:   "power_off",
		RequestID: fmt.Sprintf("power_off_%d", time.Now().UnixNano()),
		Timestamp: time.Now(),
	}

	return lc.sendCommand(ctx, command)
}

// GetStatus 获取LED显示屏状态
func (lc *LEDClient) GetStatus(ctx context.Context) (*LEDStatus, error) {
	if !lc.IsConnected() {
		return nil, fmt.Errorf("LED显示屏未连接")
	}

	endpoint := fmt.Sprintf("http://%s:%d/api/status", lc.config.Host, lc.config.Port)

	resp, err := lc.sendRequest(ctx, "GET", endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("获取LED显示屏状态失败: %w", err)
	}

	if !resp.Success {
		return nil, fmt.Errorf("获取LED显示屏状态失败: %s", resp.Error)
	}

	// 解析状态数据
	status := &LEDStatus{}

	if data, ok := resp.Data.(map[string]interface{}); ok {
		if online, ok := data["is_online"].(bool); ok {
			status.IsOnline = online
		}
		if active, ok := data["is_active"].(bool); ok {
			status.IsActive = active
		}
		if brightness, ok := data["brightness"].(float64); ok {
			status.Brightness = int(brightness)
		}
		if temp, ok := data["temperature"].(float64); ok {
			status.Temperature = temp
		}
		if voltage, ok := data["voltage"].(float64); ok {
			status.Voltage = voltage
		}
		if content, ok := data["current_content"].(string); ok {
			status.CurrentContent = content
		}
		if uptime, ok := data["uptime"].(float64); ok {
			status.Uptime = int64(uptime)
		}
		if firmware, ok := data["firmware_version"].(string); ok {
			status.FirmwareVer = firmware
		}
		if errorCode, ok := data["error_code"].(float64); ok {
			status.ErrorCode = int(errorCode)
		}
		if errorMsg, ok := data["error_message"].(string); ok {
			status.ErrorMessage = errorMsg
		}
		status.LastUpdate = time.Now()
	}

	return status, nil
}

// DisplayMessage 显示消息（便捷方法）
func (lc *LEDClient) DisplayMessage(ctx context.Context, message string, duration int) error {
	display := LEDDisplay{
		Text:     message,
		FontSize: 16,
		FontColor: "#FFFFFF", // 白色字体
		BackColor: "#000000", // 黑色背景
		Position: LEDPosition{
			X:      0,
			Y:      0,
			Align:  "center",
			VAlign: "middle",
		},
		Animation: LEDAnimation{
			Type:  "none",
			Speed: 5,
			Loop:  false,
		},
		Duration:    duration,
		Priority:    5,
		ScrollSpeed: 5,
		Brightness:  80,
		Timestamp:   time.Now(),
	}

	return lc.DisplayText(ctx, display)
}

// DisplayScrollingText 显示滚动文本
func (lc *LEDClient) DisplayScrollingText(ctx context.Context, text string, direction string, speed int) error {
	display := LEDDisplay{
		Text:     text,
		FontSize: 14,
		FontColor: "#00FF00", // 绿色字体
		BackColor: "#000000", // 黑色背景
		Position: LEDPosition{
			X:      0,
			Y:      0,
			Align:  "left",
			VAlign: "middle",
		},
		Animation: LEDAnimation{
			Type:      "scroll",
			Speed:     speed,
			Direction: direction,
			Loop:      true,
		},
		Duration:    0, // 永久显示
		Priority:    3,
		ScrollSpeed: speed,
		Brightness:  90,
		Timestamp:   time.Now(),
	}

	return lc.DisplayText(ctx, display)
}

// ping 测试设备连接
func (lc *LEDClient) ping(ctx context.Context) error {
	endpoint := fmt.Sprintf("http://%s:%d/api/ping", lc.config.Host, lc.config.Port)

	_, err := lc.sendRequest(ctx, "GET", endpoint, nil)
	return err
}

// sendCommand 发送命令到LED显示屏
func (lc *LEDClient) sendCommand(ctx context.Context, command LEDCommand) error {
	endpoint := fmt.Sprintf("http://%s:%d/api/command", lc.config.Host, lc.config.Port)

	resp, err := lc.sendRequest(ctx, "POST", endpoint, command)
	if err != nil {
		return fmt.Errorf("发送LED显示屏命令失败: %w", err)
	}

	if !resp.Success {
		return fmt.Errorf("LED显示屏命令执行失败: %s", resp.Error)
	}

	return nil
}

// sendRequest 发送HTTP请求
func (lc *LEDClient) sendRequest(ctx context.Context, method, endpoint string, payload interface{}) (*LEDResponse, error) {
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
	req.Header.Set("User-Agent", "VLM-HMI-LEDClient/1.0")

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
	var ledResp LEDResponse
	err = json.Unmarshal(respData, &ledResp)
	if err != nil {
		return nil, fmt.Errorf("解析响应数据失败: %w", err)
	}

	return &ledResp, nil
}

// GetConfig 获取配置
func (lc *LEDClient) GetConfig() LEDConfig {
	return lc.config
}

// UpdateConfig 更新配置
func (lc *LEDClient) UpdateConfig(config LEDConfig) {
	lc.mutex.Lock()
	defer lc.mutex.Unlock()
	lc.config = config
}