package middleware

import (
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"

	"go-backend/pkg/response"
)

// ValidationConfig 验证中间件配置
type ValidationConfig struct {
	FailFast        bool
	TranslateErrors bool
	CustomMessages  map[string]string
	CustomRules     map[string]validator.Func
}

// DefaultValidationConfig 默认验证配置
func DefaultValidationConfig() ValidationConfig {
	return ValidationConfig{
		FailFast:        false,
		TranslateErrors: true,
		CustomMessages: map[string]string{
			"required":    "This field is required",
			"email":       "Must be a valid email address",
			"min":         "Must be at least %s characters",
			"max":         "Must not exceed %s characters",
			"numeric":     "Must be a number",
			"alphanum":    "Must contain only alphanumeric characters",
			"url":         "Must be a valid URL",
			"uuid":        "Must be a valid UUID",
			"phone":       "Must be a valid phone number",
			"ip":          "Must be a valid IP address",
			"datetime":    "Must be a valid datetime",
			"oneof":       "Must be one of: %s",
		},
		CustomRules: make(map[string]validator.Func),
	}
}

var (
	globalValidator *validator.Validate
	validationConfig ValidationConfig
)

// InitValidator 初始化验证器
func InitValidator(config ...ValidationConfig) {
	globalValidator = validator.New()

	cfg := DefaultValidationConfig()
	if len(config) > 0 {
		cfg = config[0]
	}
	validationConfig = cfg

	// 注册自定义标签名
	globalValidator.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	})

	// 注册自定义验证规则
	registerCustomValidations()

	// 注册自定义规则
	for tag, fn := range cfg.CustomRules {
		globalValidator.RegisterValidation(tag, fn)
	}
}

// registerCustomValidations 注册自定义验证规则
func registerCustomValidations() {
	// 手机号验证
	globalValidator.RegisterValidation("phone", validatePhone)

	// 强密码验证
	globalValidator.RegisterValidation("strong_password", validateStrongPassword)

	// 机器代码验证
	globalValidator.RegisterValidation("machine_code", validateMachineCode)

	// 托盘代码验证
	globalValidator.RegisterValidation("tray_code", validateTrayCode)

	// 网格代码验证
	globalValidator.RegisterValidation("grid_code", validateGridCode)

	// 物料代码验证
	globalValidator.RegisterValidation("item_code", validateItemCode)

	// 批次号验证
	globalValidator.RegisterValidation("batch_number", validateBatchNumber)

	// 日期时间范围验证
	globalValidator.RegisterValidation("datetime_future", validateDatetimeFuture)
	globalValidator.RegisterValidation("datetime_past", validateDatetimePast)

	// JSON格式验证
	globalValidator.RegisterValidation("json", validateJSON)

	// 文件路径验证
	globalValidator.RegisterValidation("file_path", validateFilePath)

	// 端口号验证
	globalValidator.RegisterValidation("port", validatePort)

	// 颜色代码验证
	globalValidator.RegisterValidation("color", validateColor)
}

// Validation 输入验证中间件
func Validation() gin.HandlerFunc {
	if globalValidator == nil {
		InitValidator()
	}

	return func(c *gin.Context) {
		c.Set("validator", globalValidator)
		c.Next()
	}
}

// ValidateJSON 验证JSON请求体
func ValidateJSON(obj interface{}) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := c.ShouldBindJSON(obj); err != nil {
			handleValidationError(c, err)
			c.Abort()
			return
		}

		// 设置验证后的对象到上下文
		c.Set("validated_data", obj)
		c.Next()
	}
}

// ValidateQuery 验证查询参数
func ValidateQuery(obj interface{}) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := c.ShouldBindQuery(obj); err != nil {
			handleValidationError(c, err)
			c.Abort()
			return
		}

		c.Set("validated_query", obj)
		c.Next()
	}
}

// ValidateURI 验证URI参数
func ValidateURI(obj interface{}) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := c.ShouldBindUri(obj); err != nil {
			handleValidationError(c, err)
			c.Abort()
			return
		}

		c.Set("validated_uri", obj)
		c.Next()
	}
}

// ValidateForm 验证表单数据
func ValidateForm(obj interface{}) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := c.ShouldBind(obj); err != nil {
			handleValidationError(c, err)
			c.Abort()
			return
		}

		c.Set("validated_form", obj)
		c.Next()
	}
}

// ValidateMultipart 验证多部分表单数据
func ValidateMultipart(obj interface{}) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := c.ShouldBindWith(obj, binding.FormMultipart); err != nil {
			handleValidationError(c, err)
			c.Abort()
			return
		}

		c.Set("validated_multipart", obj)
		c.Next()
	}
}

// RequireFields 要求指定字段
func RequireFields(fields ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data map[string]interface{}

		// 尝试解析JSON
		if err := c.ShouldBindJSON(&data); err != nil {
			response.BadRequest(c, "Invalid JSON format", err.Error())
			c.Abort()
			return
		}

		var missingFields []string
		for _, field := range fields {
			if _, exists := data[field]; !exists {
				missingFields = append(missingFields, field)
			}
		}

		if len(missingFields) > 0 {
			response.BadRequest(c, "Missing required fields",
				fmt.Sprintf("Required fields: %s", strings.Join(missingFields, ", ")))
			c.Abort()
			return
		}

		c.Set("request_data", data)
		c.Next()
	}
}

// ValidateContentType 验证内容类型
func ValidateContentType(allowedTypes ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		contentType := c.GetHeader("Content-Type")

		// 移除charset等参数
		if idx := strings.Index(contentType, ";"); idx != -1 {
			contentType = contentType[:idx]
		}
		contentType = strings.TrimSpace(contentType)

		for _, allowed := range allowedTypes {
			if contentType == allowed {
				c.Next()
				return
			}
		}

		response.BadRequest(c, "Invalid content type",
			fmt.Sprintf("Allowed types: %s", strings.Join(allowedTypes, ", ")))
		c.Abort()
	}
}

// ValidateFileUpload 验证文件上传
type FileValidationConfig struct {
	MaxSize      int64    // 最大文件大小（字节）
	AllowedExts  []string // 允许的文件扩展名
	AllowedTypes []string // 允许的MIME类型
	Required     bool     // 是否必需
}

func ValidateFileUpload(fieldName string, config FileValidationConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		file, header, err := c.Request.FormFile(fieldName)

		if err != nil {
			if config.Required {
				response.BadRequest(c, "File upload required",
					fmt.Sprintf("Field '%s' requires a file", fieldName))
				c.Abort()
				return
			}
			c.Next()
			return
		}
		defer file.Close()

		// 验证文件大小
		if config.MaxSize > 0 && header.Size > config.MaxSize {
			response.BadRequest(c, "File too large",
				fmt.Sprintf("Maximum file size: %d bytes", config.MaxSize))
			c.Abort()
			return
		}

		// 验证文件扩展名
		if len(config.AllowedExts) > 0 {
			ext := strings.ToLower(filepath.Ext(header.Filename))
			allowed := false
			for _, allowedExt := range config.AllowedExts {
				if ext == strings.ToLower(allowedExt) {
					allowed = true
					break
				}
			}
			if !allowed {
				response.BadRequest(c, "Invalid file extension",
					fmt.Sprintf("Allowed extensions: %s", strings.Join(config.AllowedExts, ", ")))
				c.Abort()
				return
			}
		}

		// 验证MIME类型
		if len(config.AllowedTypes) > 0 {
			buffer := make([]byte, 512)
			file.Read(buffer)
			file.Seek(0, 0) // 重置文件指针

			mimeType := http.DetectContentType(buffer)
			allowed := false
			for _, allowedType := range config.AllowedTypes {
				if strings.HasPrefix(mimeType, allowedType) {
					allowed = true
					break
				}
			}
			if !allowed {
				response.BadRequest(c, "Invalid file type",
					fmt.Sprintf("Allowed types: %s", strings.Join(config.AllowedTypes, ", ")))
				c.Abort()
				return
			}
		}

		c.Set("uploaded_file", header)
		c.Next()
	}
}

// handleValidationError 处理验证错误
func handleValidationError(c *gin.Context, err error) {
	builder := response.NewBuilder(c).Error()

	if validationErrors, ok := err.(validator.ValidationErrors); ok {
		// 处理字段验证错误
		for _, err := range validationErrors {
			field := strings.ToLower(err.Field())
			message := getValidationErrorMessage(err)

			builder.AddFieldError(field, "VALIDATION_ERROR", message)
		}

		builder.UnprocessableEntity()
		return
	}

	// 处理其他绑定错误
	if jsonErr, ok := err.(*json.UnmarshalTypeError); ok {
		message := fmt.Sprintf("Invalid type for field '%s': expected %s",
			jsonErr.Field, jsonErr.Type.String())
		builder.AddFieldError(jsonErr.Field, "TYPE_ERROR", message)
		builder.UnprocessableEntity()
		return
	}

	// 默认错误处理
	response.BadRequest(c, "Invalid request format", err.Error())
}

// getValidationErrorMessage 获取验证错误消息
func getValidationErrorMessage(err validator.FieldError) string {
	field := err.Field()
	tag := err.Tag()
	param := err.Param()

	// 检查自定义消息
	if msg, exists := validationConfig.CustomMessages[tag]; exists {
		if param != "" {
			return fmt.Sprintf(msg, param)
		}
		return msg
	}

	// 默认消息
	switch tag {
	case "required":
		return fmt.Sprintf("%s is required", field)
	case "email":
		return fmt.Sprintf("%s must be a valid email address", field)
	case "min":
		return fmt.Sprintf("%s must be at least %s characters", field, param)
	case "max":
		return fmt.Sprintf("%s must not exceed %s characters", field, param)
	default:
		return fmt.Sprintf("%s validation failed", field)
	}
}

// Custom validation functions
func validatePhone(fl validator.FieldLevel) bool {
	phone := fl.Field().String()
	matched, _ := regexp.MatchString(`^1[3-9]\d{9}$`, phone)
	return matched
}

func validateStrongPassword(fl validator.FieldLevel) bool {
	password := fl.Field().String()
	if len(password) < 8 {
		return false
	}
	hasUpper := regexp.MustCompile(`[A-Z]`).MatchString(password)
	hasLower := regexp.MustCompile(`[a-z]`).MatchString(password)
	hasDigit := regexp.MustCompile(`\d`).MatchString(password)
	return hasUpper && hasLower && hasDigit
}

func validateMachineCode(fl validator.FieldLevel) bool {
	code := fl.Field().String()
	matched, _ := regexp.MatchString(`^M\d{3}$`, code)
	return matched
}

func validateTrayCode(fl validator.FieldLevel) bool {
	code := fl.Field().String()
	matched, _ := regexp.MatchString(`^T\d{6}$`, code)
	return matched
}

func validateGridCode(fl validator.FieldLevel) bool {
	code := fl.Field().String()
	matched, _ := regexp.MatchString(`^[A-Z]\d-\d{2}$`, code)
	return matched
}

func validateItemCode(fl validator.FieldLevel) bool {
	code := fl.Field().String()
	matched, _ := regexp.MatchString(`^IT\d{8}$`, code)
	return matched
}

func validateBatchNumber(fl validator.FieldLevel) bool {
	batch := fl.Field().String()
	matched, _ := regexp.MatchString(`^B\d{12}$`, batch)
	return matched
}

func validateDatetimeFuture(fl validator.FieldLevel) bool {
	// Simplified validation - in real implementation, parse datetime and compare
	return true
}

func validateDatetimePast(fl validator.FieldLevel) bool {
	// Simplified validation - in real implementation, parse datetime and compare
	return true
}

func validateJSON(fl validator.FieldLevel) bool {
	jsonStr := fl.Field().String()
	return json.Valid([]byte(jsonStr))
}

func validateFilePath(fl validator.FieldLevel) bool {
	path := fl.Field().String()
	return filepath.IsAbs(path)
}

func validatePort(fl validator.FieldLevel) bool {
	port := fl.Field().Int()
	return port > 0 && port <= 65535
}

func validateColor(fl validator.FieldLevel) bool {
	color := fl.Field().String()
	matched, _ := regexp.MatchString(`^#[0-9A-Fa-f]{6}$`, color)
	return matched
}

