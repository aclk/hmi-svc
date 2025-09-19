package middleware

import (
	"fmt"
	"log"
	"net/http"
	"runtime/debug"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"go-backend/pkg/errors"
	"go-backend/pkg/response"
)

// ErrorHandlerConfig 错误处理中间件配置
type ErrorHandlerConfig struct {
	EnableStackTrace bool
	EnableDebugMode  bool
	LogErrors        bool
}

// DefaultErrorHandlerConfig 默认错误处理配置
func DefaultErrorHandlerConfig() ErrorHandlerConfig {
	return ErrorHandlerConfig{
		EnableStackTrace: false,
		EnableDebugMode:  false,
		LogErrors:        true,
	}
}

// ErrorHandler 创建错误处理中间件
func ErrorHandler(config ...ErrorHandlerConfig) gin.HandlerFunc {
	cfg := DefaultErrorHandlerConfig()
	if len(config) > 0 {
		cfg = config[0]
	}

	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				// 处理panic
				handlePanic(c, r, cfg)
			}
		}()

		// 执行后续中间件和处理器
		c.Next()

		// 检查是否有错误
		if len(c.Errors) > 0 {
			handleErrors(c, c.Errors, cfg)
		}
	}
}

// handlePanic 处理panic恢复
func handlePanic(c *gin.Context, recovered interface{}, cfg ErrorHandlerConfig) {
	var err error

	switch x := recovered.(type) {
	case string:
		err = fmt.Errorf("panic: %s", x)
	case error:
		err = x
	default:
		err = fmt.Errorf("panic: %v", x)
	}

	// 记录panic日志
	if cfg.LogErrors {
		log.Printf("Panic recovered: %v\nStack trace:\n%s", err, debug.Stack())
	}

	// 创建内部错误响应
	appErr := errors.InternalError("Internal server error occurred")
	if cfg.EnableDebugMode {
		appErr.WithDetails(err.Error())
	}
	if cfg.EnableStackTrace {
		appErr.WithStackTrace()
	}

	sendErrorResponse(c, appErr, cfg)
}

// handleErrors 处理收集的错误
func handleErrors(c *gin.Context, ginErrors gin.ErrorsSlice, cfg ErrorHandlerConfig) {
	// 获取最后一个错误（通常是最重要的）
	lastError := ginErrors.Last()

	var appErr *errors.AppError
	var ok bool

	// 尝试转换为AppError
	if appErr, ok = lastError.Err.(*errors.AppError); !ok {
		// 如果不是AppError，检查是否是验证错误
		if validationErrors, isValidation := lastError.Err.(validator.ValidationErrors); isValidation {
			handleValidationErrors(c, validationErrors, cfg)
			return
		}

		// 其他类型的错误，包装为AppError
		appErr = errors.Wrap(lastError.Err, errors.CodeInternalError, "An error occurred")
		if cfg.EnableDebugMode {
			appErr.WithDetails(lastError.Err.Error())
		}
	}

	// 记录错误日志
	if cfg.LogErrors {
		logError(c, appErr)
	}

	sendErrorResponse(c, appErr, cfg)
}

// handleValidationErrors 处理验证错误
func handleValidationErrors(c *gin.Context, validationErrors validator.ValidationErrors, cfg ErrorHandlerConfig) {
	builder := response.NewBuilder(c).Error()

	for _, err := range validationErrors {
		field := strings.ToLower(err.Field())
		message := getValidationErrorMessage(err)

		builder.AddFieldError(field, "VALIDATION_ERROR", message)
	}

	if cfg.LogErrors {
		log.Printf("Validation errors for request %s: %v", c.GetString("request_id"), validationErrors)
	}

	builder.UnprocessableEntity()
}

// sendErrorResponse 发送错误响应
func sendErrorResponse(c *gin.Context, appErr *errors.AppError, cfg ErrorHandlerConfig) {
	// 避免重复响应
	if c.Writer.Written() {
		return
	}

	builder := response.NewBuilder(c).Error()

	// 添加错误信息
	errorResp := response.Error{
		Code:      string(appErr.Code),
		Message:   appErr.Message,
		Details:   appErr.Details,
		Field:     appErr.Field,
		Metadata:  appErr.Metadata,
		Timestamp: appErr.Timestamp,
	}

	builder.AddDetailedError(
		string(appErr.Code),
		appErr.Message,
		appErr.Details,
		appErr.Metadata,
	)

	// 在调试模式下添加堆栈跟踪
	if cfg.EnableStackTrace && appErr.StackTrace != "" {
		if errorResp.Metadata == nil {
			errorResp.Metadata = make(map[string]interface{})
		}
		errorResp.Metadata["stack_trace"] = appErr.StackTrace
	}

	// 获取HTTP状态码
	httpStatus := errors.GetHTTPStatus(appErr.Code)
	builder.JSON(httpStatus)
}

// logError 记录错误日志
func logError(c *gin.Context, appErr *errors.AppError) {
	requestID := c.GetString("request_id")
	userID := c.GetString("user_id")

	logFields := map[string]interface{}{
		"request_id": requestID,
		"user_id":    userID,
		"method":     c.Request.Method,
		"path":       c.Request.URL.Path,
		"ip":         c.ClientIP(),
		"user_agent": c.Request.UserAgent(),
		"error_code": appErr.Code,
		"error_msg":  appErr.Message,
		"timestamp":  appErr.Timestamp,
	}

	if appErr.Field != "" {
		logFields["field"] = appErr.Field
	}

	if appErr.Metadata != nil {
		logFields["metadata"] = appErr.Metadata
	}

	// 根据错误类型选择日志级别
	if errors.IsServerError(appErr.Code) {
		log.Printf("ERROR: %+v", logFields)
		if appErr.Cause != nil {
			log.Printf("Caused by: %v", appErr.Cause)
		}
	} else {
		log.Printf("WARN: %+v", logFields)
	}
}

// getValidationErrorMessage 获取验证错误消息
func getValidationErrorMessage(err validator.FieldError) string {
	switch err.Tag() {
	case "required":
		return fmt.Sprintf("%s is required", err.Field())
	case "email":
		return fmt.Sprintf("%s must be a valid email address", err.Field())
	case "min":
		return fmt.Sprintf("%s must be at least %s", err.Field(), err.Param())
	case "max":
		return fmt.Sprintf("%s must not exceed %s", err.Field(), err.Param())
	case "len":
		return fmt.Sprintf("%s must be exactly %s characters", err.Field(), err.Param())
	case "alphanum":
		return fmt.Sprintf("%s must contain only alphanumeric characters", err.Field())
	case "numeric":
		return fmt.Sprintf("%s must be numeric", err.Field())
	case "oneof":
		return fmt.Sprintf("%s must be one of: %s", err.Field(), err.Param())
	case "url":
		return fmt.Sprintf("%s must be a valid URL", err.Field())
	case "uuid":
		return fmt.Sprintf("%s must be a valid UUID", err.Field())
	default:
		return fmt.Sprintf("%s is invalid", err.Field())
	}
}

// AbortWithError 终止请求并设置错误
func AbortWithError(c *gin.Context, appErr *errors.AppError) {
	c.Error(appErr)
	c.Abort()
}

// AbortWithErrorCode 使用错误代码终止请求
func AbortWithErrorCode(c *gin.Context, code errors.ErrorCode, message string) {
	appErr := errors.New(code, message)
	AbortWithError(c, appErr)
}

// AbortWithValidationError 终止请求并设置验证错误
func AbortWithValidationError(c *gin.Context, field, message string) {
	appErr := errors.ValidationError(field, message)
	AbortWithError(c, appErr)
}

// AbortWithInternalError 终止请求并设置内部错误
func AbortWithInternalError(c *gin.Context, err error) {
	appErr := errors.Wrap(err, errors.CodeInternalError, "Internal server error")
	AbortWithError(c, appErr)
}

// RecoverMiddleware 专门的panic恢复中间件
func RecoverMiddleware() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered interface{}) {
		var err error

		switch x := recovered.(type) {
		case string:
			err = fmt.Errorf("panic: %s", x)
		case error:
			err = x
		default:
			err = fmt.Errorf("panic: %v", x)
		}

		log.Printf("Panic recovered in request %s: %v\nStack: %s",
			c.GetString("request_id"), err, debug.Stack())

		appErr := errors.InternalError("Internal server error occurred")
		response.InternalError(c, appErr.Message)
	})
}

// RequestLogger 请求日志中间件
func RequestLogger() gin.HandlerFunc {
	return gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		return fmt.Sprintf("[%s] %s %s %d %s %s %s\n",
			param.TimeStamp.Format(time.RFC3339),
			param.Method,
			param.Path,
			param.StatusCode,
			param.Latency,
			param.ClientIP,
			param.Request.UserAgent(),
		)
	})
}