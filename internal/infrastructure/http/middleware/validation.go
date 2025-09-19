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
	case "len":
		return fmt.Sprintf("%s must be exactly %s characters", field, param)
	case "numeric":
		return fmt.Sprintf("%s must be numeric", field)
	case "alphanum":
		return fmt.Sprintf("%s must contain only alphanumeric characters", field)
	case "url":
		return fmt.Sprintf("%s must be a valid URL", field)
	case "uuid":
		return fmt.Sprintf("%s must be a valid UUID", field)
	case "oneof":
		return fmt.Sprintf("%s must be one of: %s", field, param)
	case "gt":
		return fmt.Sprintf("%s must be greater than %s", field, param)
	case "gte":
		return fmt.Sprintf("%s must be greater than or equal to %s", field, param)
	case "lt":
		return fmt.Sprintf("%s must be less than %s", field, param)
	case "lte":
		return fmt.Sprintf("%s must be less than or equal to %s", field, param)
	case "phone":
		return fmt.Sprintf("%s must be a valid phone number", field)
	case "strong_password":
		return fmt.Sprintf("%s must contain at least 8 characters, including uppercase, lowercase, number and special character", field)
	case "machine_code":
		return fmt.Sprintf("%s must be a valid machine code (e.g., VLM-001)", field)
	case "tray_code":
		return fmt.Sprintf("%s must be a valid tray code (e.g., T001)", field)
	case "grid_code":
		return fmt.Sprintf("%s must be a valid grid code (e.g., A1-01)", field)
	case "item_code":
		return fmt.Sprintf("%s must be a valid item code", field)
	case "batch_number":
		return fmt.Sprintf("%s must be a valid batch number", field)
	case "datetime_future":
		return fmt.Sprintf("%s must be a future datetime", field)
	case "datetime_past":
		return fmt.Sprintf("%s must be a past datetime", field)
	case "json":
		return fmt.Sprintf("%s must be valid JSON", field)
	case "file_path":
		return fmt.Sprintf("%s must be a valid file path", field)
	case "port":
		return fmt.Sprintf("%s must be a valid port number (1-65535)", field)
	case "color":
		return fmt.Sprintf("%s must be a valid color code", field)
	default:
		return fmt.Sprintf("%s is invalid", field)
	}
}

// 自定义验证函数

// validatePhone 验证手机号
func validatePhone(fl validator.FieldLevel) bool {
	phone := fl.Field().String()
	// 简单的手机号验证（可根据需要调整）
	matched, _ := regexp.MatchString(`^1[3-9]\d{9}$`, phone)
	return matched
}

// validateStrongPassword 验证强密码
func validateStrongPassword(fl validator.FieldLevel) bool {
	password := fl.Field().String()

	if len(password) < 8 {
		return false
	}

	// 至少包含一个大写字母
	hasUpper, _ := regexp.MatchString(`[A-Z]`, password)
	// 至少包含一个小写字母
	hasLower, _ := regexp.MatchString(`[a-z]`, password)
	// 至少包含一个数字
	hasNumber, _ := regexp.MatchString(`\d`, password)
	// 至少包含一个特殊字符
	hasSpecial, _ := regexp.MatchString(`[!@#$%^&*()_+\-=\[\]{};':"\\|,.<>\/?]`, password)

	return hasUpper && hasLower && hasNumber && hasSpecial
}

// validateMachineCode 验证机器代码
func validateMachineCode(fl validator.FieldLevel) bool {
	code := fl.Field().String()
	// 机器代码格式：VLM-001, HCM-001等
	matched, _ := regexp.MatchString(`^[A-Z]{2,4}-\d{3}$`, code)
	return matched
}

// validateTrayCode 验证托盘代码
func validateTrayCode(fl validator.FieldLevel) bool {
	code := fl.Field().String()
	// 托盘代码格式：T001, TRAY001等
	matched, _ := regexp.MatchString(`^T(RAY)?\d{3,6}$`, code)
	return matched
}

// validateGridCode 验证网格代码
func validateGridCode(fl validator.FieldLevel) bool {
	code := fl.Field().String()
	// 网格代码格式：A1-01, B2-15等
	matched, _ := regexp.MatchString(`^[A-Z]\d+-\d{2}$`, code)
	return matched
}

// validateItemCode 验证物料代码
func validateItemCode(fl validator.FieldLevel) bool {
	code := fl.Field().String()
	// 物料代码格式：ITEM001, PART-001等
	matched, _ := regexp.MatchString(`^[A-Z]{2,8}[-]?\d{3,6}$`, code)
	return matched
}

// validateBatchNumber 验证批次号
func validateBatchNumber(fl validator.FieldLevel) bool {
	batch := fl.Field().String()
	// 批次号格式：B20230101, BATCH-20230101等
	matched, _ := regexp.MatchString(`^[A-Z]{1,6}[-]?\d{8}$`, batch)
	return matched
}

// validateDatetimeFuture 验证未来时间
func validateDatetimeFuture(fl validator.FieldLevel) bool {
	// 这里应该实现具体的时间验证逻辑
	// 为了示例，暂时返回true
	return true
}

// validateDatetimePast 验证过去时间
func validateDatetimePast(fl validator.FieldLevel) bool {
	// 这里应该实现具体的时间验证逻辑
	// 为了示例，暂时返回true
	return true
}

// validateJSON 验证JSON格式
func validateJSON(fl validator.FieldLevel) bool {
	jsonStr := fl.Field().String()
	var js interface{}
	return json.Unmarshal([]byte(jsonStr), &js) == nil
}

// validateFilePath 验证文件路径
func validateFilePath(fl validator.FieldLevel) bool {
	path := fl.Field().String()
	// 简单的文件路径验证
	matched, _ := regexp.MatchString(`^[a-zA-Z0-9._/-]+$`, path)
	return matched
}

// validatePort 验证端口号
func validatePort(fl validator.FieldLevel) bool {
	port := fl.Field().Int()
	return port >= 1 && port <= 65535
}

// validateColor 验证颜色代码
func validateColor(fl validator.FieldLevel) bool {
	color := fl.Field().String()
	// 支持HEX颜色代码
	matched, _ := regexp.MatchString(`^#([A-Fa-f0-9]{6}|[A-Fa-f0-9]{3})$`, color)
	return matched
}

// GetValidator 获取验证器实例
func GetValidator() *validator.Validate {
	if globalValidator == nil {
		InitValidator()
	}
	return globalValidator
}