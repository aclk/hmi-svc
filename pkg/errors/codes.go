package errors

// ErrorCode 错误代码类型
type ErrorCode string

// 通用错误代码
const (
	// 请求相关错误 (1000-1999)
	CodeBadRequest          ErrorCode = "BAD_REQUEST"           // 1000: 请求格式错误
	CodeInvalidParameter    ErrorCode = "INVALID_PARAMETER"     // 1001: 参数无效
	CodeMissingParameter    ErrorCode = "MISSING_PARAMETER"     // 1002: 缺少必需参数
	CodeParameterOutOfRange ErrorCode = "PARAMETER_OUT_OF_RANGE" // 1003: 参数超出范围
	CodeInvalidFormat       ErrorCode = "INVALID_FORMAT"        // 1004: 格式无效
	CodeInvalidJSON         ErrorCode = "INVALID_JSON"          // 1005: JSON格式错误

	// 认证授权错误 (2000-2999)
	CodeUnauthorized        ErrorCode = "UNAUTHORIZED"         // 2000: 未认证
	CodeInvalidCredentials  ErrorCode = "INVALID_CREDENTIALS"  // 2001: 凭据无效
	CodeTokenExpired        ErrorCode = "TOKEN_EXPIRED"        // 2002: Token过期
	CodeTokenInvalid        ErrorCode = "TOKEN_INVALID"        // 2003: Token无效
	CodeForbidden           ErrorCode = "FORBIDDEN"            // 2004: 无权限
	CodeInsufficientPermission ErrorCode = "INSUFFICIENT_PERMISSION" // 2005: 权限不足
	CodeAccountLocked       ErrorCode = "ACCOUNT_LOCKED"       // 2006: 账户被锁定
	CodeAccountDisabled     ErrorCode = "ACCOUNT_DISABLED"     // 2007: 账户被禁用

	// 资源相关错误 (3000-3999)
	CodeNotFound           ErrorCode = "NOT_FOUND"            // 3000: 资源未找到
	CodeAlreadyExists      ErrorCode = "ALREADY_EXISTS"       // 3001: 资源已存在
	CodeConflict           ErrorCode = "CONFLICT"             // 3002: 资源冲突
	CodeResourceInUse      ErrorCode = "RESOURCE_IN_USE"      // 3003: 资源正在使用
	CodeResourceLocked     ErrorCode = "RESOURCE_LOCKED"      // 3004: 资源被锁定
	CodeResourceNotReady   ErrorCode = "RESOURCE_NOT_READY"   // 3005: 资源未就绪
	CodeQuotaExceeded      ErrorCode = "QUOTA_EXCEEDED"       // 3006: 配额超限

	// 业务逻辑错误 (4000-4999)
	CodeBusinessLogicError ErrorCode = "BUSINESS_LOGIC_ERROR" // 4000: 业务逻辑错误
	CodeOperationNotAllowed ErrorCode = "OPERATION_NOT_ALLOWED" // 4001: 操作不被允许
	CodeInvalidState       ErrorCode = "INVALID_STATE"        // 4002: 状态无效
	CodeDependencyFailed   ErrorCode = "DEPENDENCY_FAILED"    // 4003: 依赖失败
	CodePreconditionFailed ErrorCode = "PRECONDITION_FAILED"  // 4004: 前置条件失败

	// 系统错误 (5000-5999)
	CodeInternalError      ErrorCode = "INTERNAL_ERROR"       // 5000: 内部错误
	CodeDatabaseError      ErrorCode = "DATABASE_ERROR"       // 5001: 数据库错误
	CodeNetworkError       ErrorCode = "NETWORK_ERROR"        // 5002: 网络错误
	CodeTimeoutError       ErrorCode = "TIMEOUT_ERROR"        // 5003: 超时错误
	CodeServiceUnavailable ErrorCode = "SERVICE_UNAVAILABLE"  // 5004: 服务不可用
	CodeConfigurationError ErrorCode = "CONFIGURATION_ERROR"  // 5005: 配置错误
	CodeExternalServiceError ErrorCode = "EXTERNAL_SERVICE_ERROR" // 5006: 外部服务错误

	// 限流错误 (6000-6999)
	CodeRateLimited        ErrorCode = "RATE_LIMITED"         // 6000: 请求限流
	CodeTooManyRequests    ErrorCode = "TOO_MANY_REQUESTS"    // 6001: 请求过多
	CodeConcurrencyLimited ErrorCode = "CONCURRENCY_LIMITED"  // 6002: 并发限制
)

// 机器控制领域特定错误 (7000-7999)
const (
	CodePLCConnectionFailed ErrorCode = "PLC_CONNECTION_FAILED" // 7000: PLC连接失败
	CodePLCCommandFailed    ErrorCode = "PLC_COMMAND_FAILED"    // 7001: PLC命令失败
	CodeMachineNotReady     ErrorCode = "MACHINE_NOT_READY"     // 7002: 机器未就绪
	CodeMachineInMaintenance ErrorCode = "MACHINE_IN_MAINTENANCE" // 7003: 机器维护中
	CodePositionOccupied    ErrorCode = "POSITION_OCCUPIED"     // 7004: 位置被占用
	CodePositionInvalid     ErrorCode = "POSITION_INVALID"      // 7005: 位置无效
	CodeTagNotFound         ErrorCode = "TAG_NOT_FOUND"         // 7006: 标签未找到
	CodeTagReadFailed       ErrorCode = "TAG_READ_FAILED"       // 7007: 标签读取失败
	CodeTagWriteFailed      ErrorCode = "TAG_WRITE_FAILED"      // 7008: 标签写入失败
)

// 仓储管理领域特定错误 (8000-8999)
const (
	CodeGridNotFound       ErrorCode = "GRID_NOT_FOUND"        // 8000: 网格未找到
	CodeGridOccupied       ErrorCode = "GRID_OCCUPIED"         // 8001: 网格被占用
	CodeGridEmpty          ErrorCode = "GRID_EMPTY"            // 8002: 网格为空
	CodeTrayNotFound       ErrorCode = "TRAY_NOT_FOUND"        // 8003: 托盘未找到
	CodeTrayInUse          ErrorCode = "TRAY_IN_USE"           // 8004: 托盘使用中
	CodeGoodsNotFound      ErrorCode = "GOODS_NOT_FOUND"       // 8005: 货物未找到
	CodeInsufficientStock  ErrorCode = "INSUFFICIENT_STOCK"    // 8006: 库存不足
	CodeInstructionFailed  ErrorCode = "INSTRUCTION_FAILED"    // 8007: 指令执行失败
	CodeInventoryMismatch  ErrorCode = "INVENTORY_MISMATCH"    // 8008: 库存不匹配
)

// WMS集成领域特定错误 (9000-9999)
const (
	CodeWMSConnectionFailed ErrorCode = "WMS_CONNECTION_FAILED" // 9000: WMS连接失败
	CodeWMSAuthFailed       ErrorCode = "WMS_AUTH_FAILED"       // 9001: WMS认证失败
	CodeWMSSyncFailed       ErrorCode = "WMS_SYNC_FAILED"       // 9002: WMS同步失败
	CodeWMSDataInvalid      ErrorCode = "WMS_DATA_INVALID"      // 9003: WMS数据无效
	CodeWMSTimeoutError     ErrorCode = "WMS_TIMEOUT_ERROR"     // 9004: WMS超时错误
)

// ErrorInfo 错误信息结构
type ErrorInfo struct {
	Code        ErrorCode `json:"code"`
	Message     string    `json:"message"`
	HTTPStatus  int       `json:"http_status"`
	Description string    `json:"description"`
}

// GetErrorInfo 获取错误信息
func GetErrorInfo(code ErrorCode) ErrorInfo {
	return errorRegistry[code]
}

// 错误信息注册表
var errorRegistry = map[ErrorCode]ErrorInfo{
	// 请求相关错误
	CodeBadRequest:          {CodeBadRequest, "Bad Request", 400, "请求格式错误或参数无效"},
	CodeInvalidParameter:    {CodeInvalidParameter, "Invalid Parameter", 400, "提供的参数无效"},
	CodeMissingParameter:    {CodeMissingParameter, "Missing Required Parameter", 400, "缺少必需的参数"},
	CodeParameterOutOfRange: {CodeParameterOutOfRange, "Parameter Out of Range", 400, "参数值超出允许范围"},
	CodeInvalidFormat:       {CodeInvalidFormat, "Invalid Format", 400, "数据格式不正确"},
	CodeInvalidJSON:         {CodeInvalidJSON, "Invalid JSON Format", 400, "JSON格式错误"},

	// 认证授权错误
	CodeUnauthorized:        {CodeUnauthorized, "Unauthorized", 401, "未提供有效的认证信息"},
	CodeInvalidCredentials:  {CodeInvalidCredentials, "Invalid Credentials", 401, "用户名或密码错误"},
	CodeTokenExpired:        {CodeTokenExpired, "Token Expired", 401, "访问令牌已过期"},
	CodeTokenInvalid:        {CodeTokenInvalid, "Invalid Token", 401, "访问令牌无效"},
	CodeForbidden:           {CodeForbidden, "Forbidden", 403, "没有访问权限"},
	CodeInsufficientPermission: {CodeInsufficientPermission, "Insufficient Permission", 403, "权限不足"},
	CodeAccountLocked:       {CodeAccountLocked, "Account Locked", 403, "账户已被锁定"},
	CodeAccountDisabled:     {CodeAccountDisabled, "Account Disabled", 403, "账户已被禁用"},

	// 资源相关错误
	CodeNotFound:         {CodeNotFound, "Resource Not Found", 404, "请求的资源不存在"},
	CodeAlreadyExists:    {CodeAlreadyExists, "Resource Already Exists", 409, "资源已存在"},
	CodeConflict:         {CodeConflict, "Resource Conflict", 409, "资源冲突"},
	CodeResourceInUse:    {CodeResourceInUse, "Resource In Use", 409, "资源正在被使用"},
	CodeResourceLocked:   {CodeResourceLocked, "Resource Locked", 423, "资源被锁定"},
	CodeResourceNotReady: {CodeResourceNotReady, "Resource Not Ready", 503, "资源未就绪"},
	CodeQuotaExceeded:    {CodeQuotaExceeded, "Quota Exceeded", 429, "超出配额限制"},

	// 业务逻辑错误
	CodeBusinessLogicError:  {CodeBusinessLogicError, "Business Logic Error", 422, "业务逻辑验证失败"},
	CodeOperationNotAllowed: {CodeOperationNotAllowed, "Operation Not Allowed", 405, "当前状态不允许此操作"},
	CodeInvalidState:        {CodeInvalidState, "Invalid State", 409, "对象状态无效"},
	CodeDependencyFailed:    {CodeDependencyFailed, "Dependency Failed", 424, "依赖服务失败"},
	CodePreconditionFailed:  {CodePreconditionFailed, "Precondition Failed", 412, "前置条件不满足"},

	// 系统错误
	CodeInternalError:        {CodeInternalError, "Internal Server Error", 500, "服务器内部错误"},
	CodeDatabaseError:        {CodeDatabaseError, "Database Error", 500, "数据库操作失败"},
	CodeNetworkError:         {CodeNetworkError, "Network Error", 502, "网络连接错误"},
	CodeTimeoutError:         {CodeTimeoutError, "Request Timeout", 504, "请求超时"},
	CodeServiceUnavailable:   {CodeServiceUnavailable, "Service Unavailable", 503, "服务暂时不可用"},
	CodeConfigurationError:   {CodeConfigurationError, "Configuration Error", 500, "系统配置错误"},
	CodeExternalServiceError: {CodeExternalServiceError, "External Service Error", 502, "外部服务错误"},

	// 限流错误
	CodeRateLimited:        {CodeRateLimited, "Rate Limited", 429, "请求频率超限"},
	CodeTooManyRequests:    {CodeTooManyRequests, "Too Many Requests", 429, "请求次数过多"},
	CodeConcurrencyLimited: {CodeConcurrencyLimited, "Concurrency Limited", 503, "并发请求超限"},

	// 机器控制领域错误
	CodePLCConnectionFailed:  {CodePLCConnectionFailed, "PLC Connection Failed", 502, "PLC连接失败"},
	CodePLCCommandFailed:     {CodePLCCommandFailed, "PLC Command Failed", 500, "PLC命令执行失败"},
	CodeMachineNotReady:      {CodeMachineNotReady, "Machine Not Ready", 503, "机器未就绪"},
	CodeMachineInMaintenance: {CodeMachineInMaintenance, "Machine In Maintenance", 503, "机器正在维护"},
	CodePositionOccupied:     {CodePositionOccupied, "Position Occupied", 409, "位置已被占用"},
	CodePositionInvalid:      {CodePositionInvalid, "Invalid Position", 400, "位置坐标无效"},
	CodeTagNotFound:          {CodeTagNotFound, "PLC Tag Not Found", 404, "PLC标签未找到"},
	CodeTagReadFailed:        {CodeTagReadFailed, "Tag Read Failed", 500, "标签读取失败"},
	CodeTagWriteFailed:       {CodeTagWriteFailed, "Tag Write Failed", 500, "标签写入失败"},

	// 仓储管理领域错误
	CodeGridNotFound:      {CodeGridNotFound, "Grid Not Found", 404, "网格不存在"},
	CodeGridOccupied:      {CodeGridOccupied, "Grid Occupied", 409, "网格已被占用"},
	CodeGridEmpty:         {CodeGridEmpty, "Grid Empty", 404, "网格为空"},
	CodeTrayNotFound:      {CodeTrayNotFound, "Tray Not Found", 404, "托盘不存在"},
	CodeTrayInUse:         {CodeTrayInUse, "Tray In Use", 409, "托盘正在使用"},
	CodeGoodsNotFound:     {CodeGoodsNotFound, "Goods Not Found", 404, "货物不存在"},
	CodeInsufficientStock: {CodeInsufficientStock, "Insufficient Stock", 409, "库存不足"},
	CodeInstructionFailed: {CodeInstructionFailed, "Instruction Failed", 500, "指令执行失败"},
	CodeInventoryMismatch: {CodeInventoryMismatch, "Inventory Mismatch", 409, "库存数量不匹配"},

	// WMS集成领域错误
	CodeWMSConnectionFailed: {CodeWMSConnectionFailed, "WMS Connection Failed", 502, "WMS系统连接失败"},
	CodeWMSAuthFailed:       {CodeWMSAuthFailed, "WMS Authentication Failed", 401, "WMS系统认证失败"},
	CodeWMSSyncFailed:       {CodeWMSSyncFailed, "WMS Sync Failed", 500, "WMS数据同步失败"},
	CodeWMSDataInvalid:      {CodeWMSDataInvalid, "Invalid WMS Data", 422, "WMS数据格式无效"},
	CodeWMSTimeoutError:     {CodeWMSTimeoutError, "WMS Timeout", 504, "WMS系统响应超时"},
}

// IsClientError 判断是否为客户端错误 (4xx)
func IsClientError(code ErrorCode) bool {
	info := GetErrorInfo(code)
	return info.HTTPStatus >= 400 && info.HTTPStatus < 500
}

// IsServerError 判断是否为服务器错误 (5xx)
func IsServerError(code ErrorCode) bool {
	info := GetErrorInfo(code)
	return info.HTTPStatus >= 500
}

// GetHTTPStatus 获取错误对应的HTTP状态码
func GetHTTPStatus(code ErrorCode) int {
	info := GetErrorInfo(code)
	return info.HTTPStatus
}