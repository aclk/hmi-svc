package errors

import (
	"fmt"
	"runtime"
	"time"
)

// AppError 应用程序错误
type AppError struct {
	Code       ErrorCode              `json:"code"`
	Message    string                 `json:"message"`
	Details    string                 `json:"details,omitempty"`
	Field      string                 `json:"field,omitempty"`
	Metadata   map[string]interface{} `json:"metadata,omitempty"`
	Cause      error                  `json:"-"`
	Timestamp  time.Time              `json:"timestamp"`
	StackTrace string                 `json:"stack_trace,omitempty"`
}

// Error 实现error接口
func (e *AppError) Error() string {
	if e.Details != "" {
		return fmt.Sprintf("[%s] %s: %s", e.Code, e.Message, e.Details)
	}
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

// Unwrap 支持错误链
func (e *AppError) Unwrap() error {
	return e.Cause
}

// WithDetails 添加详细信息
func (e *AppError) WithDetails(details string) *AppError {
	e.Details = details
	return e
}

// WithField 添加字段信息
func (e *AppError) WithField(field string) *AppError {
	e.Field = field
	return e
}

// WithMetadata 添加元数据
func (e *AppError) WithMetadata(key string, value interface{}) *AppError {
	if e.Metadata == nil {
		e.Metadata = make(map[string]interface{})
	}
	e.Metadata[key] = value
	return e
}

// WithCause 添加原因错误
func (e *AppError) WithCause(err error) *AppError {
	e.Cause = err
	return e
}

// WithStackTrace 添加堆栈跟踪
func (e *AppError) WithStackTrace() *AppError {
	e.StackTrace = getStackTrace()
	return e
}

// New 创建新的应用错误
func New(code ErrorCode, message string) *AppError {
	return &AppError{
		Code:      code,
		Message:   message,
		Timestamp: time.Now().UTC(),
	}
}

// NewWithCause 创建带原因的应用错误
func NewWithCause(code ErrorCode, message string, cause error) *AppError {
	return &AppError{
		Code:      code,
		Message:   message,
		Cause:     cause,
		Timestamp: time.Now().UTC(),
	}
}

// FromCode 从错误代码创建错误
func FromCode(code ErrorCode) *AppError {
	info := GetErrorInfo(code)
	return &AppError{
		Code:      code,
		Message:   info.Message,
		Timestamp: time.Now().UTC(),
	}
}

// Wrap 包装标准错误
func Wrap(err error, code ErrorCode, message string) *AppError {
	if err == nil {
		return nil
	}

	// 如果已经是AppError，返回新的包装
	if appErr, ok := err.(*AppError); ok {
		return &AppError{
			Code:      code,
			Message:   message,
			Cause:     appErr,
			Timestamp: time.Now().UTC(),
		}
	}

	return &AppError{
		Code:      code,
		Message:   message,
		Cause:     err,
		Timestamp: time.Now().UTC(),
	}
}

// WrapWithDetails 包装错误并添加详细信息
func WrapWithDetails(err error, code ErrorCode, message, details string) *AppError {
	appErr := Wrap(err, code, message)
	if appErr != nil {
		appErr.Details = details
	}
	return appErr
}

// 便捷构造函数

// BadRequest 创建错误请求错误
func BadRequest(message string) *AppError {
	return New(CodeBadRequest, message)
}

// InvalidParameter 创建参数无效错误
func InvalidParameter(parameter, message string) *AppError {
	return New(CodeInvalidParameter, message).WithField(parameter)
}

// MissingParameter 创建缺少参数错误
func MissingParameter(parameter string) *AppError {
	return New(CodeMissingParameter, fmt.Sprintf("Missing required parameter: %s", parameter)).WithField(parameter)
}

// Unauthorized 创建未授权错误
func Unauthorized(message string) *AppError {
	return New(CodeUnauthorized, message)
}

// Forbidden 创建禁止访问错误
func Forbidden(message string) *AppError {
	return New(CodeForbidden, message)
}

// NotFound 创建资源未找到错误
func NotFound(resource string) *AppError {
	return New(CodeNotFound, fmt.Sprintf("%s not found", resource))
}

// AlreadyExists 创建资源已存在错误
func AlreadyExists(resource string) *AppError {
	return New(CodeAlreadyExists, fmt.Sprintf("%s already exists", resource))
}

// Conflict 创建冲突错误
func Conflict(message string) *AppError {
	return New(CodeConflict, message)
}

// InternalError 创建内部错误
func InternalError(message string) *AppError {
	return New(CodeInternalError, message).WithStackTrace()
}

// DatabaseError 创建数据库错误
func DatabaseError(operation string, err error) *AppError {
	return NewWithCause(CodeDatabaseError, fmt.Sprintf("Database %s failed", operation), err).WithStackTrace()
}

// NetworkError 创建网络错误
func NetworkError(service string, err error) *AppError {
	return NewWithCause(CodeNetworkError, fmt.Sprintf("Network error connecting to %s", service), err)
}

// ValidationError 创建验证错误
func ValidationError(field, message string) *AppError {
	return New(CodeInvalidParameter, message).WithField(field)
}

// BusinessLogicError 创建业务逻辑错误
func BusinessLogicError(message string) *AppError {
	return New(CodeBusinessLogicError, message)
}

// 机器控制领域错误

// PLCConnectionFailed 创建PLC连接失败错误
func PLCConnectionFailed(address string, err error) *AppError {
	return NewWithCause(CodePLCConnectionFailed, fmt.Sprintf("Failed to connect to PLC at %s", address), err)
}

// PLCCommandFailed 创建PLC命令失败错误
func PLCCommandFailed(command string, err error) *AppError {
	return NewWithCause(CodePLCCommandFailed, fmt.Sprintf("PLC command '%s' failed", command), err)
}

// MachineNotReady 创建机器未就绪错误
func MachineNotReady(machineID string) *AppError {
	return New(CodeMachineNotReady, fmt.Sprintf("Machine %s is not ready", machineID))
}

// PositionOccupied 创建位置被占用错误
func PositionOccupied(position string) *AppError {
	return New(CodePositionOccupied, fmt.Sprintf("Position %s is occupied", position))
}

// TagNotFound 创建标签未找到错误
func TagNotFound(tagName string) *AppError {
	return New(CodeTagNotFound, fmt.Sprintf("PLC tag '%s' not found", tagName))
}

// 仓储管理领域错误

// GridNotFound 创建网格未找到错误
func GridNotFound(gridID string) *AppError {
	return New(CodeGridNotFound, fmt.Sprintf("Grid %s not found", gridID))
}

// GridOccupied 创建网格被占用错误
func GridOccupied(gridID string) *AppError {
	return New(CodeGridOccupied, fmt.Sprintf("Grid %s is occupied", gridID))
}

// TrayNotFound 创建托盘未找到错误
func TrayNotFound(trayCode string) *AppError {
	return New(CodeTrayNotFound, fmt.Sprintf("Tray %s not found", trayCode))
}

// InsufficientStock 创建库存不足错误
func InsufficientStock(itemCode string, required, available int) *AppError {
	return New(CodeInsufficientStock, fmt.Sprintf("Insufficient stock for %s: required %d, available %d", itemCode, required, available))
}

// WMS集成领域错误

// WMSConnectionFailed 创建WMS连接失败错误
func WMSConnectionFailed(endpoint string, err error) *AppError {
	return NewWithCause(CodeWMSConnectionFailed, fmt.Sprintf("Failed to connect to WMS at %s", endpoint), err)
}

// WMSSyncFailed 创建WMS同步失败错误
func WMSSyncFailed(operation string, err error) *AppError {
	return NewWithCause(CodeWMSSyncFailed, fmt.Sprintf("WMS sync operation '%s' failed", operation), err)
}

// 工具函数

// Is 检查错误是否为指定类型
func Is(err error, code ErrorCode) bool {
	if appErr, ok := err.(*AppError); ok {
		return appErr.Code == code
	}
	return false
}

// As 尝试将错误转换为AppError
func As(err error) (*AppError, bool) {
	if appErr, ok := err.(*AppError); ok {
		return appErr, true
	}
	return nil, false
}

// GetCode 获取错误代码
func GetCode(err error) ErrorCode {
	if appErr, ok := err.(*AppError); ok {
		return appErr.Code
	}
	return CodeInternalError
}

// GetHTTPStatusFromError 从错误获取HTTP状态码
func GetHTTPStatusFromError(err error) int {
	if appErr, ok := err.(*AppError); ok {
		return GetHTTPStatus(appErr.Code)
	}
	return 500
}

// 获取堆栈跟踪
func getStackTrace() string {
	buf := make([]byte, 2048)
	n := runtime.Stack(buf, false)
	return string(buf[:n])
}

// ErrorChain 错误链工具
type ErrorChain []*AppError

// Add 添加错误到链中
func (ec *ErrorChain) Add(err *AppError) {
	*ec = append(*ec, err)
}

// HasCode 检查链中是否包含指定错误代码
func (ec ErrorChain) HasCode(code ErrorCode) bool {
	for _, err := range ec {
		if err.Code == code {
			return true
		}
	}
	return false
}

// First 获取第一个错误
func (ec ErrorChain) First() *AppError {
	if len(ec) > 0 {
		return ec[0]
	}
	return nil
}

// Last 获取最后一个错误
func (ec ErrorChain) Last() *AppError {
	if len(ec) > 0 {
		return ec[len(ec)-1]
	}
	return nil
}