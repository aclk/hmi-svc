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

// LEDDisplayMode LED显示模式
type LEDDisplayMode string

const (
	LEDModeStatic    LEDDisplayMode = "static"    // 静态显示
	LEDModeScroll    LEDDisplayMode = "scroll"    // 滚动显示
	LEDModeBlink     LEDDisplayMode = "blink"     // 闪烁显示
	LEDModeFade      LEDDisplayMode = "fade"      // 渐变显示
	LEDModeRainbow   LEDDisplayMode = "rainbow"   // 彩虹模式
	LEDModeWarning   LEDDisplayMode = "warning"   // 警告模式
)

// LEDColor LED颜色
type LEDColor struct {
	R uint8 `json:"r"` // 红色 0-255
	G uint8 `json:"g"` // 绿色 0-255
	B uint8 `json:"b"` // 蓝色 0-255
	A uint8 `json:"a"` // 透明度 0-255
}

// LEDDisplayConfig LED显示配置
type LEDDisplayConfig struct {
	Width      int            `json:"width"`       // 显示宽度 (像素)
	Height     int            `json:"height"`      // 显示高度 (像素)
	Brightness uint8          `json:"brightness"`  // 亮度 0-255
	Mode       LEDDisplayMode `json:"mode"`        // 显示模式
	Color      LEDColor       `json:"color"`       // 主颜色
	ScrollSpeed int           `json:"scroll_speed"` // 滚动速度 (ms)
	BlinkRate  int            `json:"blink_rate"`   // 闪烁频率 (ms)
}

// LEDMessage LED消息
type LEDMessage struct {
	ID        string    `json:"id"`
	Text      string    `json:"text"`
	Color     LEDColor  `json:"color"`
	Priority  int       `json:"priority"`   // 优先级 1-10
	Duration  int       `json:"duration"`   // 显示时长 (秒)
	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`
	Active    bool      `json:"active"`
}

// LEDDisplaySimulator LED显示屏模拟器
type LEDDisplaySimulator struct {
	id        string
	name      string
	address   string
	port      int
	isOnline  bool
	isRunning bool

	// LED显示屏参数
	config         LEDDisplayConfig
	currentMessage *LEDMessage
	messageQueue   []*LEDMessage
	maxMessages    int

	// 状态信息
	status       LEDDisplayStatus
	mutex        sync.RWMutex
	logger       types.Logger
	updateTicker *time.Ticker
	ctx          context.Context
	cancel       context.CancelFunc
}

// LEDDisplayStatus LED显示屏状态
type LEDDisplayStatus struct {
	ID              string            `json:"id"`
	Name            string            `json:"name"`
	Address         string            `json:"address"`
	Port            int               `json:"port"`
	IsOnline        bool              `json:"is_online"`
	IsRunning       bool              `json:"is_running"`
	StartTime       time.Time         `json:"start_time"`
	LastUpdate      time.Time         `json:"last_update"`
	MessageCount    int64             `json:"message_count"`
	ErrorCount      int64             `json:"error_count"`

	// LED显示屏特定状态
	Config          LEDDisplayConfig  `json:"config"`
	CurrentMessage  *LEDMessage       `json:"current_message"`
	QueueLength     int               `json:"queue_length"`
	Temperature     float64           `json:"temperature"`    // 温度 (°C)
	PowerConsumption float64          `json:"power_consumption"` // 功耗 (W)
	PixelCount      int               `json:"pixel_count"`
	DeadPixels      int               `json:"dead_pixels"`

	// 系统信息
	SystemInfo      map[string]interface{} `json:"system_info"`
}

// NewLEDDisplaySimulator 创建LED显示屏模拟器
// 注意: 模拟器是长期运行的服务,使用Background context作为根context是合理的
// 未来重构建议: 添加接收父context参数的构造方法
func NewLEDDisplaySimulator(id, name, address string, port int, logger types.Logger) *LEDDisplaySimulator {
	ctx, cancel := context.WithCancel(context.Background())

	simulator := &LEDDisplaySimulator{
		id:       id,
		name:     name,
		address:  address,
		port:     port,
		isOnline: false,
		isRunning: false,

		// 默认配置
		config: LEDDisplayConfig{
			Width:       128,  // 128像素宽
			Height:      32,   // 32像素高
			Brightness:  200,  // 默认亮度
			Mode:        LEDModeStatic,
			Color:       LEDColor{R: 0, G: 255, B: 0, A: 255}, // 绿色
			ScrollSpeed: 100,  // 100ms滚动速度
			BlinkRate:   500,  // 500ms闪烁频率
		},

		messageQueue: make([]*LEDMessage, 0),
		maxMessages:  50, // 最多保存50条消息

		logger: logger,
		ctx:    ctx,
		cancel: cancel,
		status: LEDDisplayStatus{
			ID:      id,
			Name:    name,
			Address: address,
			Port:    port,
			SystemInfo: make(map[string]interface{}),
		},
	}

	// 初始化默认消息
	simulator.initializeDefaultMessages()

	return simulator
}

// GetID 获取模拟器ID
func (l *LEDDisplaySimulator) GetID() string {
	return l.id
}

// GetName 获取模拟器名称
func (l *LEDDisplaySimulator) GetName() string {
	return l.name
}

// GetType 获取设备类型
func (l *LEDDisplaySimulator) GetType() DeviceType {
	return DeviceTypeLED
}

// IsRunning 检查是否运行中
func (l *LEDDisplaySimulator) IsRunning() bool {
	l.mutex.RLock()
	defer l.mutex.RUnlock()
	return l.isRunning
}

// Start 启动模拟器
func (l *LEDDisplaySimulator) Start() error {
	l.mutex.Lock()
	defer l.mutex.Unlock()

	if l.isRunning {
		return fmt.Errorf("LED display simulator %s is already running", l.id)
	}

	l.isOnline = true
	l.isRunning = true
	l.status.IsOnline = true
	l.status.IsRunning = true
	l.status.StartTime = time.Now()
	l.status.LastUpdate = time.Now()

	// 启动显示更新定时器 (100ms更新)
	l.updateTicker = time.NewTicker(100 * time.Millisecond)
	go l.runDisplayUpdate()

	l.logger.Info("LED显示屏模拟器启动成功",
		"id", l.id,
		"name", l.name,
		"address", fmt.Sprintf("%s:%d", l.address, l.port),
		"config", l.config,
	)

	return nil
}

// Stop 停止模拟器
func (l *LEDDisplaySimulator) Stop() error {
	l.mutex.Lock()
	defer l.mutex.Unlock()

	if !l.isRunning {
		return fmt.Errorf("LED display simulator %s is not running", l.id)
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

	l.logger.Info("LED显示屏模拟器停止", "id", l.id, "name", l.name)
	return nil
}

// initializeDefaultMessages 初始化默认消息
func (l *LEDDisplaySimulator) initializeDefaultMessages() {
	// 欢迎消息
	welcomeMsg := &LEDMessage{
		ID:        "msg_welcome",
		Text:      "VLM系统启动成功",
		Color:     LEDColor{R: 0, G: 255, B: 0, A: 255}, // 绿色
		Priority:  5,
		Duration:  10,
		StartTime: time.Now(),
		EndTime:   time.Now().Add(10 * time.Second),
		Active:    true,
	}
	l.messageQueue = append(l.messageQueue, welcomeMsg)
	l.currentMessage = welcomeMsg

	// 状态消息
	statusMsg := &LEDMessage{
		ID:        "msg_status",
		Text:      "系统运行正常",
		Color:     LEDColor{R: 0, G: 255, B: 255, A: 255}, // 青色
		Priority:  3,
		Duration:  0, // 持续显示
		StartTime: time.Now().Add(15 * time.Second),
		Active:    false,
	}
	l.messageQueue = append(l.messageQueue, statusMsg)
}

// runDisplayUpdate 运行显示更新循环
func (l *LEDDisplaySimulator) runDisplayUpdate() {
	for {
		select {
		case <-l.updateTicker.C:
			l.updateDisplay()
			l.updateStatus()

		case <-l.ctx.Done():
			return
		}
	}
}

// updateDisplay 更新显示内容
func (l *LEDDisplaySimulator) updateDisplay() {
	l.mutex.Lock()
	defer l.mutex.Unlock()

	now := time.Now()

	// 检查当前消息是否过期
	if l.currentMessage != nil {
		if l.currentMessage.Duration > 0 && now.After(l.currentMessage.EndTime) {
			l.currentMessage.Active = false
			l.currentMessage = nil
		}
	}

	// 如果没有当前消息，从队列中选择下一个
	if l.currentMessage == nil {
		l.selectNextMessage()
	}

	// 生成随机事件消息
	if rand.Float32() < 0.01 { // 1% 概率生成新消息
		l.generateRandomMessage()
	}

	// 模拟显示模式效果
	l.simulateDisplayMode()
}

// selectNextMessage 选择下一个消息
func (l *LEDDisplaySimulator) selectNextMessage() {
	var nextMessage *LEDMessage
	highestPriority := 0

	now := time.Now()

	// 按优先级选择消息
	for _, msg := range l.messageQueue {
		if !msg.Active && (msg.StartTime.IsZero() || now.After(msg.StartTime)) {
			if msg.Priority > highestPriority {
				highestPriority = msg.Priority
				nextMessage = msg
			}
		}
	}

	if nextMessage != nil {
		nextMessage.Active = true
		if nextMessage.Duration > 0 {
			nextMessage.EndTime = now.Add(time.Duration(nextMessage.Duration) * time.Second)
		}
		l.currentMessage = nextMessage
		l.status.MessageCount++

		l.logger.Info("LED显示屏切换消息",
			"simulator", l.id,
			"message_id", nextMessage.ID,
			"text", nextMessage.Text,
			"priority", nextMessage.Priority,
		)
	}
}

// generateRandomMessage 生成随机事件消息
func (l *LEDDisplaySimulator) generateRandomMessage() {
	messages := []struct {
		text     string
		color    LEDColor
		priority int
		duration int
	}{
		{"托盘01到达取货位", LEDColor{R: 0, G: 255, B: 0, A: 255}, 7, 5},
		{"托盘02返回存储位", LEDColor{R: 0, G: 255, B: 255, A: 255}, 6, 5},
		{"系统温度正常", LEDColor{R: 0, G: 255, B: 0, A: 255}, 4, 3},
		{"正在执行库存检查", LEDColor{R: 255, G: 255, B: 0, A: 255}, 5, 8},
		{"设备维护提醒", LEDColor{R: 255, G: 165, B: 0, A: 255}, 8, 10},
		{"网络连接正常", LEDColor{R: 0, G: 255, B: 0, A: 255}, 3, 3},
		{"操作员请注意", LEDColor{R: 255, G: 255, B: 0, A: 255}, 9, 7},
	}

	msgTemplate := messages[rand.Intn(len(messages))]
	msg := &LEDMessage{
		ID:        fmt.Sprintf("msg_auto_%d", time.Now().Unix()),
		Text:      msgTemplate.text,
		Color:     msgTemplate.color,
		Priority:  msgTemplate.priority,
		Duration:  msgTemplate.duration,
		StartTime: time.Now(),
		Active:    false,
	}

	// 添加到队列
	l.messageQueue = append(l.messageQueue, msg)

	// 保持队列长度
	if len(l.messageQueue) > l.maxMessages {
		l.messageQueue = l.messageQueue[1:]
	}
}

// simulateDisplayMode 模拟显示模式效果
func (l *LEDDisplaySimulator) simulateDisplayMode() {
	switch l.config.Mode {
	case LEDModeScroll:
		// 模拟滚动效果 (改变颜色强度)
		l.config.Brightness = uint8(180 + 75*math.Abs(math.Sin(float64(time.Now().UnixMilli())/float64(l.config.ScrollSpeed))))

	case LEDModeBlink:
		// 模拟闪烁效果
		cycle := time.Now().UnixMilli() / int64(l.config.BlinkRate)
		if cycle%2 == 0 {
			l.config.Brightness = 255
		} else {
			l.config.Brightness = 50
		}

	case LEDModeFade:
		// 模拟渐变效果
		t := float64(time.Now().UnixMilli() % 2000) / 2000.0 // 2秒周期
		l.config.Brightness = uint8(100 + 155*math.Sin(t*math.Pi*2))

	case LEDModeRainbow:
		// 模拟彩虹效果 (改变颜色)
		hue := int(time.Now().UnixMilli()/50) % 360 // 50ms变化一次色相
		l.config.Color = hueToRGB(hue)

	case LEDModeWarning:
		// 模拟警告模式 (红黄交替)
		cycle := time.Now().UnixMilli() / 300 // 300ms切换
		if cycle%2 == 0 {
			l.config.Color = LEDColor{R: 255, G: 0, B: 0, A: 255} // 红色
		} else {
			l.config.Color = LEDColor{R: 255, G: 255, B: 0, A: 255} // 黄色
		}

	default: // LEDModeStatic
		// 静态显示，保持设定的亮度和颜色
	}
}

// hueToRGB 色相转RGB
func hueToRGB(hue int) LEDColor {
	h := float64(hue % 360) / 60.0
	c := 255.0
	x := c * (1 - math.Abs(math.Mod(h, 2)-1))

	var r, g, b float64

	switch int(h) {
	case 0:
		r, g, b = c, x, 0
	case 1:
		r, g, b = x, c, 0
	case 2:
		r, g, b = 0, c, x
	case 3:
		r, g, b = 0, x, c
	case 4:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}

	return LEDColor{
		R: uint8(r),
		G: uint8(g),
		B: uint8(b),
		A: 255,
	}
}

// updateStatus 更新状态信息
func (l *LEDDisplaySimulator) updateStatus() {
	l.status.LastUpdate = time.Now()
	l.status.Config = l.config
	l.status.CurrentMessage = l.currentMessage
	l.status.QueueLength = len(l.messageQueue)
	l.status.Temperature = 35 + rand.Float64()*20 // 35-55°C
	l.status.PowerConsumption = 15 + rand.Float64()*10 // 15-25W
	l.status.PixelCount = l.config.Width * l.config.Height
	l.status.DeadPixels = rand.Intn(3) // 0-2个坏点

	// 更新系统信息
	l.status.SystemInfo = map[string]interface{}{
		"uptime_hours":        time.Since(l.status.StartTime).Hours(),
		"display_technology":  "Full Color LED Matrix",
		"pixel_pitch":         "P2.5",
		"viewing_angle":       "160°",
		"refresh_rate":        "60Hz",
		"color_depth":         "16.7M colors",
		"input_voltage":       "DC 5V",
		"communication":       "TCP/IP, RS485",
		"firmware_version":    "v2.8.5",
		"last_maintenance":    time.Now().Add(-7 * 24 * time.Hour).Format("2006-01-02"),
	}
}

// GetStatus 获取模拟器状态
func (l *LEDDisplaySimulator) GetStatus() interface{} {
	l.mutex.RLock()
	defer l.mutex.RUnlock()
	return l.status
}

// SendMessage 发送消息到显示屏
func (l *LEDDisplaySimulator) SendMessage(message *LEDMessage) error {
	l.mutex.Lock()
	defer l.mutex.Unlock()

	if !l.isOnline {
		return fmt.Errorf("LED display simulator %s is offline", l.id)
	}

	// 添加到队列
	l.messageQueue = append(l.messageQueue, message)

	// 保持队列长度
	if len(l.messageQueue) > l.maxMessages {
		l.messageQueue = l.messageQueue[1:]
	}

	l.logger.Info("LED显示屏接收新消息",
		"simulator", l.id,
		"message_id", message.ID,
		"text", message.Text,
		"priority", message.Priority,
	)

	return nil
}

// UpdateConfig 更新显示配置
func (l *LEDDisplaySimulator) UpdateConfig(config LEDDisplayConfig) error {
	l.mutex.Lock()
	defer l.mutex.Unlock()

	if !l.isOnline {
		return fmt.Errorf("LED display simulator %s is offline", l.id)
	}

	l.config = config

	l.logger.Info("LED显示屏配置更新",
		"simulator", l.id,
		"new_config", config,
	)

	return nil
}

// ClearDisplay 清空显示
func (l *LEDDisplaySimulator) ClearDisplay() error {
	l.mutex.Lock()
	defer l.mutex.Unlock()

	if !l.isOnline {
		return fmt.Errorf("LED display simulator %s is offline", l.id)
	}

	l.currentMessage = nil
	l.messageQueue = make([]*LEDMessage, 0)

	l.logger.Info("LED显示屏清空", "simulator", l.id)
	return nil
}

// GetMessageQueue 获取消息队列
func (l *LEDDisplaySimulator) GetMessageQueue() []*LEDMessage {
	l.mutex.RLock()
	defer l.mutex.RUnlock()

	queue := make([]*LEDMessage, len(l.messageQueue))
	copy(queue, l.messageQueue)
	return queue
}

// SetOnlineStatus 设置在线状态
func (l *LEDDisplaySimulator) SetOnlineStatus(online bool) {
	l.mutex.Lock()
	defer l.mutex.Unlock()

	l.isOnline = online
	l.status.IsOnline = online

	status := "离线"
	if online {
		status = "在线"
	}
	l.logger.Info("LED显示屏状态更新",
		"simulator", l.id,
		"name", l.name,
		"status", status,
	)
}