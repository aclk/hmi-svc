package websocket

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"strings"
	"time"

	"go-backend/internal/shared/types"
)

// WSMessage 标准WebSocket消息格式
type WSMessage struct {
	Type      string      `json:"type"`       // 消息类型
	Data      interface{} `json:"data"`       // 消息数据
	Timestamp int64       `json:"timestamp"`  // 时间戳
	RequestID string      `json:"requestId"`  // 请求ID（用于请求-响应匹配）
	ClientID  string      `json:"clientId"`   // 客户端ID
	SessionID string      `json:"sessionId"`  // 会话ID
	Error     *WSError    `json:"error,omitempty"` // 错误信息
}

// WSError WebSocket错误格式
type WSError struct {
	Code    int    `json:"code"`    // 错误码
	Message string `json:"message"` // 错误消息
	Details string `json:"details,omitempty"` // 错误详情
}

// WSRequest WebSocket请求消息
type WSRequest struct {
	WSMessage
	Action string                 `json:"action"` // 具体动作
	Params map[string]interface{} `json:"params"` // 参数
}

// WSResponse WebSocket响应消息
type WSResponse struct {
	WSMessage
	Success bool        `json:"success"` // 是否成功
	Result  interface{} `json:"result"`   // 结果数据
}

// PositionRequest 手动定位请求
type PositionRequest struct {
	DeviceID   string  `json:"deviceId"`   // 设备ID
	TargetX    float64 `json:"targetX"`    // 目标X坐标
	TargetY    float64 `json:"targetY"`    // 目标Y坐标
	TargetZ    float64 `json:"targetZ"`    // 目标Z坐标
	Speed      float64 `json:"speed"`      // 移动速度
	Precision  float64 `json:"precision"`  // 精度要求
	Timeout    int     `json:"timeout"`    // 超时时间（秒）
	ForceMove  bool    `json:"forceMove"`  // 强制移动
	AutoReturn bool    `json:"autoReturn"` // 自动返回原位
}

// PositionResponse 定位响应
type PositionResponse struct {
	TaskID     string    `json:"taskId"`     // 任务ID
	DeviceID   string    `json:"deviceId"`   // 设备ID
	Status     string    `json:"status"`     // 状态：pending, executing, completed, failed
	Progress   float64   `json:"progress"`   // 进度百分比
	CurrentX   float64   `json:"currentX"`   // 当前X坐标
	CurrentY   float64   `json:"currentY"`   // 当前Y坐标
	CurrentZ   float64   `json:"currentZ"`   // 当前Z坐标
	StartTime  time.Time `json:"startTime"`  // 开始时间
	ETA        time.Time `json:"eta"`        // 预计完成时间
	ErrorMsg   string    `json:"errorMsg"`   // 错误消息
	Distance   float64   `json:"distance"`   // 剩余距离
}

// RunningStatusRequest 运行状态请求
type RunningStatusRequest struct {
	DeviceIDs  []string          `json:"deviceIds"`  // 设备ID列表（为空则查询所有）
	Metrics    []string          `json:"metrics"`    // 指标类型
	Interval   int               `json:"interval"`   // 轮询间隔（秒）
	Duration   int               `json:"duration"`   // 持续时间（秒，0表示持续）
	Thresholds map[string]float64 `json:"thresholds"` // 阈值设置
}

// RunningStatusResponse 运行状态响应
type RunningStatusResponse struct {
	Timestamp   time.Time              `json:"timestamp"`   // 时间戳
	SystemStatus SystemStatusInfo       `json:"systemStatus"` // 系统状态
	Devices     []DeviceStatusInfo     `json:"devices"`     // 设备状态列表
	Performance map[string]interface{} `json:"performance"` // 性能指标
	Alerts      []StatusAlert          `json:"alerts"`      // 告警信息
}

// SystemStatusInfo 系统状态信息
type SystemStatusInfo struct {
	Status       string    `json:"status"`        // overall, warning, critical
	LoadAverage  float64   `json:"loadAverage"`   // 负载平均值
	CPUUsage     float64   `json:"cpuUsage"`      // CPU使用率
	MemoryUsage  float64   `json:"memoryUsage"`   // 内存使用率
	DiskUsage    float64   `json:"diskUsage"`     // 磁盘使用率
	NetworkStatus string   `json:"networkStatus"` // 网络状态
	ActiveTasks  int       `json:"activeTasks"`   // 活跃任务数
	LastUpdate   time.Time `json:"lastUpdate"`    // 最后更新时间
}

// DeviceStatusInfo 设备状态信息
type DeviceStatusInfo struct {
	DeviceID      string                 `json:"deviceId"`      // 设备ID
	Name          string                 `json:"name"`          // 设备名称
	Type          string                 `json:"type"`          // 设备类型
	Status        string                 `json:"status"`        // online, offline, error, maintenance
	IsRunning     bool                   `json:"isRunning"`     // 是否运行中
	CurrentTask   string                 `json:"currentTask"`   // 当前任务
	Progress      float64                `json:"progress"`      // 任务进度
	Temperature   float64                `json:"temperature"`   // 温度
	Power         float64                `json:"power"`         // 功耗
	OperatingTime int64                  `json:"operatingTime"` // 运行时间（秒）
	ErrorCount    int                    `json:"errorCount"`    // 错误计数
	LastSeen      time.Time              `json:"lastSeen"`      // 最后在线时间
	Metadata      map[string]interface{} `json:"metadata"`      // 元数据
}

// StatusAlert 状态告警
type StatusAlert struct {
	ID          string    `json:"id"`          // 告警ID
	Level       string    `json:"level"`       // info, warning, error, critical
	Type        string    `json:"type"`        // 告警类型
	DeviceID    string    `json:"deviceId"`    // 设备ID
	Message     string    `json:"message"`     // 告警消息
	Value       float64   `json:"value"`       // 当前值
	Threshold   float64   `json:"threshold"`   // 阈值
	Timestamp   time.Time `json:"timestamp"`   // 发生时间
	Acknowledged bool     `json:"acknowledged"` // 是否已确认
}

// HealthCheckRequest 健康检查请求
type HealthCheckRequest struct {
	CheckType   string            `json:"checkType"`   // 检查类型：basic, full, custom
	Components  []string          `json:"components"`  // 检查组件列表
	Interval    int               `json:"interval"`    // 检查间隔（秒）
	Thresholds  map[string]float64 `json:"thresholds"` // 阈值设置
	Options     map[string]interface{} `json:"options"` // 额外选项
}

// HealthCheckResponse 健康检查响应
type HealthCheckResponse struct {
	CheckID      string                `json:"checkId"`      // 检查ID
	Overall      string                `json:"overall"`      // overall, warning, critical
	Timestamp    time.Time             `json:"timestamp"`    // 检查时间
	Components   map[string]ComponentHealth `json:"components"`   // 组件健康状态
	Summary      HealthSummary         `json:"summary"`      // 健康摘要
	Recommendations []string           `json:"recommendations"` // 建议
}

// ComponentHealth 组件健康状态
type ComponentHealth struct {
	Name      string            `json:"name"`      // 组件名称
	Status    string            `json:"status"`    // healthy, warning, critical, unknown
	Response  int64             `json:"response"`  // 响应时间（毫秒）
	Details   map[string]interface{} `json:"details"`   // 详细信息
	LastCheck time.Time         `json:"lastCheck"` // 最后检查时间
}

// HealthSummary 健康摘要
type HealthSummary struct {
	Healthy   int `json:"healthy"`   // 健康组件数
	Warning   int `json:"warning"`   // 警告组件数
	Critical  int `json:"critical"`  // 严重组件数
	Unknown   int `json:"unknown"`   // 未知状态组件数
}

// DiagnosticsRequest 设备诊断请求
type DiagnosticsRequest struct {
	DeviceID    string            `json:"deviceId"`    // 设备ID
	TestType    string            `json:"testType"`    // 测试类型
	Parameters  map[string]interface{} `json:"parameters"`  // 测试参数
	DeepScan    bool              `json:"deepScan"`    // 深度扫描
	AutoRepair  bool              `json:"autoRepair"`  // 自动修复
	ExportReport bool             `json:"exportReport"` // 导出报告
}

// DiagnosticsResponse 设备诊断响应
type DiagnosticsResponse struct {
	SessionID   string                `json:"sessionId"`   // 诊断会话ID
	DeviceID    string                `json:"deviceId"`    // 设备ID
	Status      string                `json:"status"`      // running, completed, failed
	Progress    float64               `json:"progress"`    // 进度百分比
	StartTime   time.Time             `json:"startTime"`   // 开始时间
	EndTime     *time.Time            `json:"endTime"`     // 结束时间
	Results     []DiagnosticResult    `json:"results"`     // 诊断结果
	Summary     DiagnosticSummary     `json:"summary"`     // 诊断摘要
	Recommendations []string          `json:"recommendations"` // 维修建议
	Report      DiagnosticReport      `json:"report"`      // 诊断报告
}

// DiagnosticResult 诊断结果
type DiagnosticResult struct {
	TestName    string                 `json:"testName"`    // 测试名称
	Status      string                 `json:"status"`      // pass, fail, warning
	Score       float64                `json:"score"`       // 评分
	Message     string                 `json:"message"`     // 结果消息
	Details     map[string]interface{} `json:"details"`     // 详细信息
	Duration    int64                  `json:"duration"`    // 耗时（毫秒）
	Timestamp   time.Time              `json:"timestamp"`   // 测试时间
}

// DiagnosticSummary 诊断摘要
type DiagnosticSummary struct {
	TotalTests     int     `json:"totalTests"`     // 总测试数
	PassedTests    int     `json:"passedTests"`    // 通过测试数
	FailedTests    int     `json:"failedTests"`    // 失败测试数
	WarningTests   int     `json:"warningTests"`   // 警告测试数
	OverallScore   float64 `json:"overallScore"`   // 总体评分
	HealthStatus   string  `json:"healthStatus"`   // 健康状态
}

// DiagnosticReport 诊断报告
type DiagnosticReport struct {
	ID          string                 `json:"id"`          // 报告ID
	GeneratedAt time.Time              `json:"generatedAt"` // 生成时间
	Device      DeviceInfo             `json:"device"`      // 设备信息
	TestResults []DiagnosticResult     `json:"testResults"` // 测试结果
	Analysis    map[string]interface{} `json:"analysis"`    // 分析结果
	Actions     []RecommendedAction    `json:"actions"`     // 建议操作
}

// DeviceInfo 设备信息
type DeviceInfo struct {
	ID           string                 `json:"id"`           // 设备ID
	Name         string                 `json:"name"`         // 设备名称
	Type         string                 `json:"type"`         // 设备类型
	Model        string                 `json:"model"`        // 型号
	Version      string                 `json:"version"`      // 版本
	SerialNumber string                 `json:"serialNumber"` // 序列号
	LastMaintenance time.Time           `json:"lastMaintenance"` // 最后维护时间
	Specifications map[string]interface{} `json:"specifications"` // 技术规格
}

// RecommendedAction 建议操作
type RecommendedAction struct {
	Priority    string `json:"priority"`    // 优先级
	Action      string `json:"action"`      // 操作内容
	Description string `json:"description"` // 描述
	EstimatedTime int  `json:"estimatedTime"` // 预计耗时（分钟）
	Cost        string `json:"cost"`        // 预计成本
}

// 消息类型常量
const (
	// 基础消息类型
	MessageTypeConnect     = "connect"
	MessageTypeDisconnect  = "disconnect"
	MessageTypeError       = "error"
	MessageTypeHeartbeat   = "heartbeat"
	MessageTypeAuth        = "auth"
	MessageTypeAuthResult  = "auth_result"

	// 高级功能消息类型
	MessageTypePosition    = "position"
	MessageTypePositionStatus = "position_status"
	MessageTypeRunningStatus = "running_status"
	MessageTypeHealthCheck = "health_check"
	MessageTypeHealthResult = "health_result"
	MessageTypeDiagnostics = "diagnostics"
	MessageTypeDiagnosticsResult = "diagnostics_result"

	// 系统消息类型
	MessageTypeSystemStatus = "system_status"
	MessageTypeAlert       = "alert"
	MessageTypeNotification = "notification"
)

// 错误码常量
const (
	ErrorCodeSuccess           = 0
	ErrorCodeInvalidRequest    = 1001
	ErrorCodeUnauthorized      = 1002
	ErrorCodeForbidden         = 1003
	ErrorCodeNotFound          = 1004
	ErrorCodeTimeout           = 1005
	ErrorCodeDeviceOffline     = 2001
	ErrorCodeDeviceBusy        = 2002
	ErrorCodePositionFailed    = 2003
	ErrorCodeHealthCheckFailed = 3001
	ErrorCodeDiagnosticsFailed = 4001
	ErrorCodeInternalError     = 5000
)

// CreateWSMessage 创建WebSocket消息
func CreateWSMessage(messageType string, data interface{}) *WSMessage {
	return &WSMessage{
		Type:      messageType,
		Data:      data,
		Timestamp: time.Now().Unix(),
		RequestID: GenerateRequestID(),
	}
}

// CreateWSRequest 创建WebSocket请求
func CreateWSRequest(messageType, action string, params map[string]interface{}) *WSRequest {
	return &WSRequest{
		WSMessage: WSMessage{
			Type:      messageType,
			Timestamp: time.Now().Unix(),
			RequestID: GenerateRequestID(),
		},
		Action: action,
		Params: params,
	}
}

// CreateWSResponse 创建WebSocket响应
func CreateWSResponse(requestID, messageType string, success bool, result interface{}) *WSResponse {
	return &WSResponse{
		WSMessage: WSMessage{
			Type:      messageType,
			Timestamp: time.Now().Unix(),
			RequestID: requestID,
		},
		Success: success,
		Result:  result,
	}
}

// CreateWSError 创建WebSocket错误
func CreateWSError(code int, message, details string) *WSError {
	return &WSError{
		Code:    code,
		Message: message,
		Details: details,
	}
}

// GenerateRequestID 生成请求ID
func GenerateRequestID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return base64.StdEncoding.EncodeToString(b)
}

// ValidateMessage 验证消息格式
func ValidateMessage(msg *WSMessage) error {
	if msg.Type == "" {
		return fmt.Errorf("消息类型不能为空")
	}
	if msg.Timestamp == 0 {
		return fmt.Errorf("时间戳无效")
	}
	return nil
}

// ValidateAuth 验证认证信息
func ValidateAuth(token string, authSvc types.AuthService) (*types.TokenClaims, error) {
	if token == "" {
		return nil, fmt.Errorf("认证令牌不能为空")
	}

	// 移除Bearer前缀
	token = strings.TrimPrefix(token, "Bearer ")

	claims, err := authSvc.ValidateToken(nil, token)
	if err != nil {
		return nil, fmt.Errorf("认证失败: %w", err)
	}

	return &claims, nil
}

// GetErrorMessage 获取错误消息
func GetErrorMessage(code int) string {
	messages := map[int]string{
		ErrorCodeSuccess:           "成功",
		ErrorCodeInvalidRequest:    "无效请求",
		ErrorCodeUnauthorized:      "未授权",
		ErrorCodeForbidden:         "禁止访问",
		ErrorCodeNotFound:          "未找到",
		ErrorCodeTimeout:           "请求超时",
		ErrorCodeDeviceOffline:     "设备离线",
		ErrorCodeDeviceBusy:        "设备忙碌",
		ErrorCodePositionFailed:    "定位失败",
		ErrorCodeHealthCheckFailed: "健康检查失败",
		ErrorCodeDiagnosticsFailed: "诊断失败",
		ErrorCodeInternalError:     "内部错误",
	}

	if msg, exists := messages[code]; exists {
		return msg
	}
	return "未知错误"
}