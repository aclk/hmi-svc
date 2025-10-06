package plc

import (
	"context"
	"encoding/binary"
	"fmt"
	"sync"
	"time"

	"github.com/goburrow/modbus"
)

// VLMPLCClient VLM专用PLC客户端
type VLMPLCClient struct {
	client         modbus.Client
	handler        *modbus.TCPClientHandler
	isConnected    bool
	lastHeartbeat  time.Time
	mutex          sync.RWMutex
	config         VLMPLCConfig
	commandQueue   chan PLCCommand
	responseMap    map[string]chan PLCResponse
	responseMutex  sync.RWMutex
	registerMap    *PLCRegisterMap  // 寄存器映射表，用于详细日志记录
}

// VLMPLCConfig VLM PLC配置
type VLMPLCConfig struct {
	Host                string        `json:"host"`
	Port                int           `json:"port"`
	SlaveID             byte          `json:"slave_id"`
	Timeout             time.Duration `json:"timeout"`
	ReconnectInterval   time.Duration `json:"reconnect_interval"`
	HeartbeatInterval   time.Duration `json:"heartbeat_interval"`
	MaxRetries          int           `json:"max_retries"`
	QueueSize           int           `json:"queue_size"`

	// VLM特定配置
	TrayControlBaseAddr     uint16 `json:"tray_control_base_addr"`     // 托盘控制基地址
	MaterialBoxBaseAddr     uint16 `json:"material_box_base_addr"`     // 料盒控制基地址
	LaserControlAddr        uint16 `json:"laser_control_addr"`         // 激光控制地址
	LEDControlAddr          uint16 `json:"led_control_addr"`           // LED控制地址
	GratingControlAddr      uint16 `json:"grating_control_addr"`       // 光栅控制地址
	ExitControlAddr         uint16 `json:"exit_control_addr"`          // 出口控制地址
	SystemStatusAddr        uint16 `json:"system_status_addr"`         // 系统状态地址
}

// PLCCommand PLC命令
type PLCCommand struct {
	ID          string                 `json:"id"`
	Type        PLCCommandType         `json:"type"`
	SubType     string                 `json:"sub_type"`     // 子类型
	Target      string                 `json:"target"`       // 目标对象
	Parameters  map[string]interface{} `json:"parameters"`   // 参数
	Priority    int                    `json:"priority"`     // 优先级
	Timeout     time.Duration          `json:"timeout"`      // 超时时间
	RetryCount  int                    `json:"retry_count"`  // 重试次数
	CreatedAt   time.Time              `json:"created_at"`
	ResponseChan chan PLCResponse       `json:"-"`            // 响应通道
}

// PLCCommandType PLC命令类型
type PLCCommandType string

const (
	// 托盘控制命令
	PLCCmdTrayMove         PLCCommandType = "tray_move"          // 托盘移动
	PLCCmdTrayStop         PLCCommandType = "tray_stop"          // 托盘停止
	PLCCmdTrayToExit       PLCCommandType = "tray_to_exit"       // 托盘到出口
	PLCCmdTrayToStorage    PLCCommandType = "tray_to_storage"    // 托盘到存储位
	PLCCmdTrayPosition     PLCCommandType = "tray_position"      // 获取托盘位置

	// 料盒控制命令
	PLCCmdMaterialBoxPick  PLCCommandType = "material_box_pick"  // 料盒拾取
	PLCCmdMaterialBoxPlace PLCCommandType = "material_box_place" // 料盒放置
	PLCCmdMaterialBoxMove  PLCCommandType = "material_box_move"  // 料盒移动
	PLCCmdAssembleBoxes    PLCCommandType = "assemble_boxes"     // 组装料盒
	PLCCmdDisassembleBoxes PLCCommandType = "disassemble_boxes"  // 拆装料盒

	// 激光控制命令
	PLCCmdLaserCalibrate   PLCCommandType = "laser_calibrate"    // 激光校准
	PLCCmdLaserPosition    PLCCommandType = "laser_position"     // 激光定位
	PLCCmdLaserScan        PLCCommandType = "laser_scan"         // 激光扫描

	// LED控制命令
	PLCCmdLEDDisplay       PLCCommandType = "led_display"        // LED显示
	PLCCmdLEDScroll        PLCCommandType = "led_scroll"         // LED滚动
	PLCCmdLEDFixed         PLCCommandType = "led_fixed"          // LED固定显示
	PLCCmdLEDClear         PLCCommandType = "led_clear"          // LED清屏

	// 光栅控制命令
	PLCCmdGratingMeasure   PLCCommandType = "grating_measure"    // 光栅测高
	PLCCmdGratingCalibrate PLCCommandType = "grating_calibrate"  // 光栅校准

	// 系统控制命令
	PLCCmdSystemStatus     PLCCommandType = "system_status"      // 系统状态
	PLCCmdEmergencyStop    PLCCommandType = "emergency_stop"     // 紧急停止
	PLCCmdSystemReset      PLCCommandType = "system_reset"       // 系统复位
	PLCCmdHeartbeat        PLCCommandType = "heartbeat"          // 心跳
)

// PLCResponse PLC响应
type PLCResponse struct {
	CommandID    string                 `json:"command_id"`
	Success      bool                   `json:"success"`
	Data         map[string]interface{} `json:"data"`
	Error        string                 `json:"error,omitempty"`
	ExecutionTime time.Duration         `json:"execution_time"`
	Timestamp    time.Time              `json:"timestamp"`
}

// TrayMoveParams 托盘移动参数
type TrayMoveParams struct {
	TrayID          string  `json:"tray_id"`
	TargetPosition  int     `json:"target_position"`   // 目标位置
	Speed           int     `json:"speed"`             // 移动速度
	Acceleration    int     `json:"acceleration"`      // 加速度
	WaitForComplete bool    `json:"wait_for_complete"` // 是否等待完成
}

// MaterialBoxMoveParams 料盒移动参数
type MaterialBoxMoveParams struct {
	MaterialBoxID   string      `json:"material_box_id"`
	SourcePosition  Coordinates `json:"source_position"`  // 源位置
	TargetPosition  Coordinates `json:"target_position"`  // 目标位置
	UseLaser        bool        `json:"use_laser"`        // 是否使用激光定位
	Precision       float64     `json:"precision"`        // 精度要求(mm)
}

// LaserPositionParams 激光定位参数
type LaserPositionParams struct {
	TargetID     string      `json:"target_id"`      // 目标对象ID
	ScanArea     ScanArea    `json:"scan_area"`      // 扫描区域
	Precision    float64     `json:"precision"`      // 精度要求
	MaxAttempts  int         `json:"max_attempts"`   // 最大尝试次数
}

// LEDDisplayParams LED显示参数
type LEDDisplayParams struct {
	DisplayID   string         `json:"display_id"`    // 显示器ID
	Content     string         `json:"content"`       // 显示内容
	Mode        LEDDisplayMode `json:"mode"`          // 显示模式
	Color       RGBColor       `json:"color"`         // 颜色
	Brightness  int            `json:"brightness"`    // 亮度
	Duration    int            `json:"duration"`      // 显示时长
	ScrollSpeed int            `json:"scroll_speed"`  // 滚动速度（仅滚动模式）
}

// LEDDisplayMode LED显示模式
type LEDDisplayMode string

const (
	LEDModeFixed  LEDDisplayMode = "fixed"  // 固定显示
	LEDModeScroll LEDDisplayMode = "scroll" // 滚动显示
	LEDModeBlink  LEDDisplayMode = "blink"  // 闪烁显示
)

// GratingMeasureParams 光栅测高参数
type GratingMeasureParams struct {
	GratingID        string  `json:"grating_id"`         // 光栅ID
	ReferenceTrayID  string  `json:"reference_tray_id"`  // 参考托盘ID
	MeasureCount     int     `json:"measure_count"`      // 测量次数
	AveragingWindow  int     `json:"averaging_window"`   // 平均窗口
}

// Coordinates 坐标
type Coordinates struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	Z float64 `json:"z"`
}

// ScanArea 扫描区域
type ScanArea struct {
	StartX float64 `json:"start_x"`
	StartY float64 `json:"start_y"`
	EndX   float64 `json:"end_x"`
	EndY   float64 `json:"end_y"`
}

// RGBColor RGB颜色
type RGBColor struct {
	R int `json:"r"`
	G int `json:"g"`
	B int `json:"b"`
}

// NewVLMPLCClient 创建VLM PLC客户端
func NewVLMPLCClient(config VLMPLCConfig, registerMap *PLCRegisterMap) *VLMPLCClient {
	handler := modbus.NewTCPClientHandler(fmt.Sprintf("%s:%d", config.Host, config.Port))
	handler.Timeout = config.Timeout
	handler.SlaveId = config.SlaveID

	client := &VLMPLCClient{
		handler:      handler,
		client:       modbus.NewClient(handler),
		config:       config,
		commandQueue: make(chan PLCCommand, config.QueueSize),
		responseMap:  make(map[string]chan PLCResponse),
		registerMap:  registerMap,
	}

	// 启动命令处理协程
	go client.commandProcessor()
	go client.heartbeatWorker()

	return client
}

// Connect 连接到PLC
func (c *VLMPLCClient) Connect() error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	err := c.handler.Connect()
	if err != nil {
		return fmt.Errorf("failed to connect to PLC: %w", err)
	}

	c.isConnected = true
	c.lastHeartbeat = time.Now()

	return nil
}

// Disconnect 断开PLC连接
func (c *VLMPLCClient) Disconnect() error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.handler != nil {
		if err := c.handler.Close(); err != nil {
			c.isConnected = false
			return fmt.Errorf("failed to close VLM PLC handler: %w", err)
		}
	}
	c.isConnected = false
	return nil
}

// IsConnected 检查连接状态
func (c *VLMPLCClient) IsConnected() bool {
	c.mutex.RLock()
	defer c.mutex.RUnlock()
	return c.isConnected
}

// ExecuteCommand 执行PLC命令
func (c *VLMPLCClient) ExecuteCommand(ctx context.Context, cmd PLCCommand) (*PLCResponse, error) {
	if !c.IsConnected() {
		return nil, fmt.Errorf("PLC not connected")
	}

	// 创建响应通道
	responseChan := make(chan PLCResponse, 1)
	cmd.ResponseChan = responseChan
	cmd.CreatedAt = time.Now()

	// 注册响应通道
	c.responseMutex.Lock()
	c.responseMap[cmd.ID] = responseChan
	c.responseMutex.Unlock()

	// 清理响应通道
	defer func() {
		c.responseMutex.Lock()
		delete(c.responseMap, cmd.ID)
		c.responseMutex.Unlock()
		close(responseChan)
	}()

	// 发送命令到队列
	select {
	case c.commandQueue <- cmd:
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	// 等待响应
	select {
	case response := <-responseChan:
		return &response, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(cmd.Timeout):
		return nil, fmt.Errorf("command timeout")
	}
}

// 托盘控制方法

// MoveTrayToExit 移动托盘到出口
func (c *VLMPLCClient) MoveTrayToExit(ctx context.Context, trayID string, exitLevel int) (*PLCResponse, error) {
	params := map[string]interface{}{
		"tray_id":    trayID,
		"exit_level": exitLevel,
		"speed":      100,
		"wait":       true,
	}

	cmd := PLCCommand{
		ID:         generateCommandID(),
		Type:       PLCCmdTrayToExit,
		Target:     trayID,
		Parameters: params,
		Priority:   5,
		Timeout:    30 * time.Second,
	}

	return c.ExecuteCommand(ctx, cmd)
}

// MoveTrayToStorage 移动托盘到存储位置
func (c *VLMPLCClient) MoveTrayToStorage(ctx context.Context, trayID string, slotID string) (*PLCResponse, error) {
	params := map[string]interface{}{
		"tray_id": trayID,
		"slot_id": slotID,
		"speed":   80,
		"wait":    true,
	}

	cmd := PLCCommand{
		ID:         generateCommandID(),
		Type:       PLCCmdTrayToStorage,
		Target:     trayID,
		Parameters: params,
		Priority:   3,
		Timeout:    45 * time.Second,
	}

	return c.ExecuteCommand(ctx, cmd)
}

// 料盒控制方法

// AssembleMaterialBoxes 组装料盒
func (c *VLMPLCClient) AssembleMaterialBoxes(ctx context.Context, assemblyRequest map[string]interface{}) (*PLCResponse, error) {
	cmd := PLCCommand{
		ID:         generateCommandID(),
		Type:       PLCCmdAssembleBoxes,
		Target:     "assembly_system",
		Parameters: assemblyRequest,
		Priority:   7,
		Timeout:    120 * time.Second,
	}

	return c.ExecuteCommand(ctx, cmd)
}

// PickMaterialBox 拾取料盒
func (c *VLMPLCClient) PickMaterialBox(ctx context.Context, params MaterialBoxMoveParams) (*PLCResponse, error) {
	cmd := PLCCommand{
		ID:         generateCommandID(),
		Type:       PLCCmdMaterialBoxPick,
		Target:     params.MaterialBoxID,
		Parameters: structToMap(params),
		Priority:   6,
		Timeout:    20 * time.Second,
	}

	return c.ExecuteCommand(ctx, cmd)
}

// 激光控制方法

// LaserPositioning 激光定位
func (c *VLMPLCClient) LaserPositioning(ctx context.Context, params LaserPositionParams) (*PLCResponse, error) {
	cmd := PLCCommand{
		ID:         generateCommandID(),
		Type:       PLCCmdLaserPosition,
		Target:     params.TargetID,
		Parameters: structToMap(params),
		Priority:   8,
		Timeout:    10 * time.Second,
	}

	return c.ExecuteCommand(ctx, cmd)
}

// LED控制方法

// DisplayOnLED 在LED上显示内容
func (c *VLMPLCClient) DisplayOnLED(ctx context.Context, params LEDDisplayParams) (*PLCResponse, error) {
	var cmdType PLCCommandType
	switch params.Mode {
	case LEDModeFixed:
		cmdType = PLCCmdLEDFixed
	case LEDModeScroll:
		cmdType = PLCCmdLEDScroll
	default:
		cmdType = PLCCmdLEDDisplay
	}

	cmd := PLCCommand{
		ID:         generateCommandID(),
		Type:       cmdType,
		Target:     params.DisplayID,
		Parameters: structToMap(params),
		Priority:   2,
		Timeout:    5 * time.Second,
	}

	return c.ExecuteCommand(ctx, cmd)
}

// ClearLED 清除LED显示
func (c *VLMPLCClient) ClearLED(ctx context.Context, displayID string) (*PLCResponse, error) {
	params := map[string]interface{}{
		"display_id": displayID,
	}

	cmd := PLCCommand{
		ID:         generateCommandID(),
		Type:       PLCCmdLEDClear,
		Target:     displayID,
		Parameters: params,
		Priority:   1,
		Timeout:    3 * time.Second,
	}

	return c.ExecuteCommand(ctx, cmd)
}

// 光栅控制方法

// MeasureHeight 光栅测高
func (c *VLMPLCClient) MeasureHeight(ctx context.Context, params GratingMeasureParams) (*PLCResponse, error) {
	cmd := PLCCommand{
		ID:         generateCommandID(),
		Type:       PLCCmdGratingMeasure,
		Target:     params.GratingID,
		Parameters: structToMap(params),
		Priority:   4,
		Timeout:    8 * time.Second,
	}

	return c.ExecuteCommand(ctx, cmd)
}

// 系统控制方法

// EmergencyStop 紧急停止
func (c *VLMPLCClient) EmergencyStop(ctx context.Context) (*PLCResponse, error) {
	cmd := PLCCommand{
		ID:         generateCommandID(),
		Type:       PLCCmdEmergencyStop,
		Target:     "system",
		Parameters: map[string]interface{}{},
		Priority:   10, // 最高优先级
		Timeout:    2 * time.Second,
	}

	return c.ExecuteCommand(ctx, cmd)
}

// GetSystemStatus 获取系统状态
func (c *VLMPLCClient) GetSystemStatus(ctx context.Context) (*PLCResponse, error) {
	cmd := PLCCommand{
		ID:         generateCommandID(),
		Type:       PLCCmdSystemStatus,
		Target:     "system",
		Parameters: map[string]interface{}{},
		Priority:   1,
		Timeout:    5 * time.Second,
	}

	return c.ExecuteCommand(ctx, cmd)
}

// 内部方法

// commandProcessor 命令处理器
func (c *VLMPLCClient) commandProcessor() {
	for cmd := range c.commandQueue {
		go c.processCommand(cmd)
	}
}

// processCommand 处理单个命令
func (c *VLMPLCClient) processCommand(cmd PLCCommand) {
	startTime := time.Now()
	response := PLCResponse{
		CommandID: cmd.ID,
		Timestamp: time.Now(),
	}

	// 根据命令类型执行相应的PLC操作
	err := c.executeRawPLCCommand(cmd)
	if err != nil {
		response.Success = false
		response.Error = err.Error()
	} else {
		response.Success = true
		response.Data = map[string]interface{}{
			"command_type": cmd.Type,
			"target":       cmd.Target,
		}
	}

	response.ExecutionTime = time.Since(startTime)

	// 发送响应
	c.responseMutex.RLock()
	if responseChan, exists := c.responseMap[cmd.ID]; exists {
		select {
		case responseChan <- response:
		default:
			// 通道已满或已关闭
		}
	}
	c.responseMutex.RUnlock()
}

// executeRawPLCCommand 执行原始PLC命令
func (c *VLMPLCClient) executeRawPLCCommand(cmd PLCCommand) error {
	if !c.IsConnected() {
		return fmt.Errorf("PLC not connected")
	}

	// 记录命令执行日志
	if c.registerMap != nil {
		cmdDescription := c.registerMap.GetCommandDescription(cmd.Type)
		// Log the command execution start with business context
		// Note: We'll add specific register-level logging in individual command handlers
		fmt.Printf("PLC Command Started: %s - %s [ID: %s, Target: %v]\n", string(cmd.Type), cmdDescription, cmd.ID, cmd.Target)
	}

	// 根据命令类型选择合适的Modbus操作
	switch cmd.Type {
	case PLCCmdTrayMove, PLCCmdTrayToExit, PLCCmdTrayToStorage:
		return c.executeTrayCommand(cmd)
	case PLCCmdMaterialBoxPick, PLCCmdMaterialBoxPlace, PLCCmdAssembleBoxes:
		return c.executeMaterialBoxCommand(cmd)
	case PLCCmdLaserPosition, PLCCmdLaserCalibrate:
		return c.executeLaserCommand(cmd)
	case PLCCmdLEDDisplay, PLCCmdLEDScroll, PLCCmdLEDFixed:
		return c.executeLEDCommand(cmd)
	case PLCCmdGratingMeasure:
		return c.executeGratingCommand(cmd)
	case PLCCmdSystemStatus:
		return c.executeSystemCommand(cmd)
	default:
		return fmt.Errorf("unknown command type: %s", cmd.Type)
	}
}

// executeTrayCommand 执行托盘命令
func (c *VLMPLCClient) executeTrayCommand(cmd PLCCommand) error {
	// 写入托盘控制寄存器
	address := c.config.TrayControlBaseAddr

	// 编码命令参数
	data := make([]uint16, 10)
	data[0] = uint16(cmd.Type[0]) // 命令类型编码

	if trayID, ok := cmd.Parameters["tray_id"].(string); ok {
		// 将托盘ID转换为数值
		data[1] = stringToUint16(trayID)
	}

	if pos, ok := cmd.Parameters["target_position"].(int); ok {
		data[2] = uint16(pos)
	}

	// 记录寄存器操作详细日志
	if c.registerMap != nil {
		// 使用带超时的context进行日志记录,避免阻塞命令执行
		logCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		businessContext := c.registerMap.GetOperationContext(logCtx, "M", address, "write")
		c.registerMap.LogRegisterOperation(logCtx, "写入", "M", address, 10, data, businessContext)
	}

	_, err := c.client.WriteMultipleRegisters(address, 10, uint16SliceToBytes(data))
	return err
}

// executeMaterialBoxCommand 执行料盒命令
func (c *VLMPLCClient) executeMaterialBoxCommand(cmd PLCCommand) error {
	address := c.config.MaterialBoxBaseAddr

	// 简化处理：写入基本控制信息
	data := make([]uint16, 15)
	data[0] = uint16(cmd.Type[0])

	_, err := c.client.WriteMultipleRegisters(address, 15, uint16SliceToBytes(data))
	return err
}

// executeLaserCommand 执行激光命令
func (c *VLMPLCClient) executeLaserCommand(cmd PLCCommand) error {
	address := c.config.LaserControlAddr

	data := make([]uint16, 8)
	data[0] = uint16(cmd.Type[0])

	_, err := c.client.WriteMultipleRegisters(address, 8, uint16SliceToBytes(data))
	return err
}

// executeLEDCommand 执行LED命令
func (c *VLMPLCClient) executeLEDCommand(cmd PLCCommand) error {
	address := c.config.LEDControlAddr

	// LED显示内容编码
	if content, ok := cmd.Parameters["content"].(string); ok {
		// 将字符串转换为字节数组写入PLC
		contentBytes := []byte(content)
		if len(contentBytes) > 200 { // 限制长度
			contentBytes = contentBytes[:200]
		}

		// 写入内容长度
		_, err := c.client.WriteSingleRegister(address, uint16(len(contentBytes)))
		if err != nil {
			return err
		}

		// 写入内容数据
		data := bytesToUint16Slice(contentBytes)
		_, err = c.client.WriteMultipleRegisters(address+1, uint16(len(data)), uint16SliceToBytes(data))
		return err
	}

	return nil
}

// executeGratingCommand 执行光栅命令
func (c *VLMPLCClient) executeGratingCommand(cmd PLCCommand) error {
	address := c.config.GratingControlAddr

	data := make([]uint16, 5)
	data[0] = uint16(cmd.Type[0])

	_, err := c.client.WriteMultipleRegisters(address, 5, uint16SliceToBytes(data))
	return err
}

// executeSystemCommand 执行系统命令
func (c *VLMPLCClient) executeSystemCommand(cmd PLCCommand) error {
	address := c.config.SystemStatusAddr

	// 读取系统状态
	_, err := c.client.ReadHoldingRegisters(address, 20)
	return err
}

// heartbeatWorker 心跳工作器
// 注意: 这是一个长期运行的goroutine,应该接收context参数
// 为保持向后兼容,暂时使用Background context,但建议未来重构为接收context参数
func (c *VLMPLCClient) heartbeatWorker() {
	ticker := time.NewTicker(c.config.HeartbeatInterval)
	defer ticker.Stop()

	for range ticker.C {
		if c.IsConnected() {
			// 每次心跳使用独立的超时context
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			_, err := c.GetSystemStatus(ctx)
			cancel()

			if err != nil {
				// 心跳失败，尝试重连
				c.Disconnect()
				go c.reconnectWorker()
			} else {
				c.mutex.Lock()
				c.lastHeartbeat = time.Now()
				c.mutex.Unlock()
			}
		}
	}
}

// reconnectWorker 重连工作器
func (c *VLMPLCClient) reconnectWorker() {
	ticker := time.NewTicker(c.config.ReconnectInterval)
	defer ticker.Stop()

	for range ticker.C {
		if !c.IsConnected() {
			err := c.Connect()
			if err == nil {
				break // 重连成功
			}
		} else {
			break // 已连接
		}
	}
}

// 辅助函数

func generateCommandID() string {
	return fmt.Sprintf("cmd_%d", time.Now().UnixNano())
}

func structToMap(s interface{}) map[string]interface{} {
	// 简化实现，实际应使用反射
	return map[string]interface{}{
		"data": s,
	}
}

func stringToUint16(s string) uint16 {
	// 简化实现：取字符串哈希的低16位
	hash := uint16(0)
	for _, c := range s {
		hash = hash*31 + uint16(c)
	}
	return hash
}

func uint16SliceToBytes(data []uint16) []byte {
	bytes := make([]byte, len(data)*2)
	for i, val := range data {
		binary.BigEndian.PutUint16(bytes[i*2:], val)
	}
	return bytes
}

func bytesToUint16Slice(data []byte) []uint16 {
	// 确保字节数为偶数
	if len(data)%2 != 0 {
		data = append(data, 0)
	}

	result := make([]uint16, len(data)/2)
	for i := 0; i < len(result); i++ {
		result[i] = binary.BigEndian.Uint16(data[i*2:])
	}
	return result
}