package response

import (
	"math"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// Builder 响应构建器
type Builder struct {
	ctx      *gin.Context
	response APIResponse
}

// NewBuilder 创建新的响应构建器
func NewBuilder(c *gin.Context) *Builder {
	requestID := c.GetString("request_id")
	if requestID == "" {
		requestID = uuid.New().String()
		c.Set("request_id", requestID)
	}

	version := c.GetString("api_version")
	if version == "" {
		version = "v1"
	}

	return &Builder{
		ctx: c,
		response: APIResponse{
			Success: true,
			Code:    StatusOK,      // 默认成功状态码
			Message: "Success",     // 默认成功消息
			Meta: &Meta{
				Timestamp: time.Now().UTC(),
				RequestID: requestID,
				Version:   version,
			},
			Errors: make([]Error, 0),
		},
	}
}

// Success 设置成功响应
func (b *Builder) Success() *Builder {
	b.response.Success = true
	b.response.Code = StatusOK
	if b.response.Message == "" {
		b.response.Message = "Success"
	}
	return b
}

// Error 设置错误响应
func (b *Builder) Error() *Builder {
	b.response.Success = false
	return b
}

// Message 设置响应消息
func (b *Builder) Message(message string) *Builder {
	b.response.Message = message
	return b
}

// WithMessage 设置响应消息 (别名方法)
func (b *Builder) WithMessage(message string) *Builder {
	return b.Message(message)
}

// Code 设置响应代码
func (b *Builder) Code(code int) *Builder {
	b.response.Code = code
	return b
}

// WithCode 设置响应代码 (别名方法)
func (b *Builder) WithCode(code int) *Builder {
	return b.Code(code)
}

// Data 设置响应数据
func (b *Builder) Data(data interface{}) *Builder {
	b.response.Data = data
	return b
}

// WithData 设置响应数据 (别名方法)
func (b *Builder) WithData(data interface{}) *Builder {
	return b.Data(data)
}

// List 设置列表响应数据
func (b *Builder) List(items interface{}, pagination *Pagination) *Builder {
	b.response.Data = ListResponse{
		Items:      items,
		Pagination: pagination,
	}
	if pagination != nil {
		b.response.Meta.Pagination = pagination
	}
	return b
}

// AddError 添加错误信息
func (b *Builder) AddError(code, message string) *Builder {
	b.response.Success = false
	if b.response.Message == "Success" || b.response.Message == "" {
		b.response.Message = message // 设置主错误消息
	}
	b.response.Errors = append(b.response.Errors, Error{
		Code:      code,
		Message:   message,
		Timestamp: time.Now().UTC(),
	})
	return b
}

// AddFieldError 添加字段验证错误
func (b *Builder) AddFieldError(field, code, message string) *Builder {
	b.response.Success = false
	b.response.Errors = append(b.response.Errors, Error{
		Code:      code,
		Message:   message,
		Field:     field,
		Timestamp: time.Now().UTC(),
	})
	return b
}

// AddDetailedError 添加详细错误信息
func (b *Builder) AddDetailedError(code, message, details string, metadata map[string]interface{}) *Builder {
	b.response.Success = false
	b.response.Errors = append(b.response.Errors, Error{
		Code:      code,
		Message:   message,
		Details:   details,
		Metadata:  metadata,
		Timestamp: time.Now().UTC(),
	})
	return b
}

// WithError 添加错误 (别名方法，兼容旧API)
func (b *Builder) WithError(err error) *Builder {
	if err != nil {
		b.AddError("ERROR", err.Error())
	}
	return b
}

// Build 构建并发送响应 (根据状态码自动选择合适的响应方法)
func (b *Builder) Build() {
	// 根据响应码决定使用哪种发送方法
	if b.response.Success {
		if b.response.Code == StatusCreated {
			b.Created()
		} else if b.response.Code == StatusAccepted {
			b.Accepted()
		} else if b.response.Code == StatusNoContent {
			b.NoContent()
		} else {
			b.OK()
		}
	} else {
		// 错误响应，直接使用JSON发送
		b.JSON(b.response.Code)
	}
}

// SetPagination 设置分页信息
func (b *Builder) SetPagination(page, size int, total int64) *Builder {
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}

	pages := int(math.Ceil(float64(total) / float64(size)))
	hasNext := page < pages
	hasPrev := page > 1

	var nextPage, prevPage *int
	if hasNext {
		next := page + 1
		nextPage = &next
	}
	if hasPrev {
		prev := page - 1
		prevPage = &prev
	}

	pagination := &Pagination{
		Page:     page,
		Size:     size,
		Total:    total,
		Pages:    pages,
		HasNext:  hasNext,
		HasPrev:  hasPrev,
		NextPage: nextPage,
		PrevPage: prevPage,
	}

	b.response.Meta.Pagination = pagination
	return b
}

// SetPerformance 设置性能指标
func (b *Builder) SetPerformance(duration time.Duration, dbQueries, cacheHits, cacheMisses int) *Builder {
	b.response.Meta.Performance = &Performance{
		Duration:    duration.String(),
		DBQueries:   dbQueries,
		CacheHits:   cacheHits,
		CacheMisses: cacheMisses,
	}
	return b
}

// JSON 发送JSON响应
func (b *Builder) JSON(statusCode int) {
	// 记录响应时间
	if startTime, exists := b.ctx.Get("start_time"); exists {
		if start, ok := startTime.(time.Time); ok {
			duration := time.Since(start)
			if b.response.Meta.Performance == nil {
				b.response.Meta.Performance = &Performance{}
			}
			b.response.Meta.Performance.Duration = duration.String()
		}
	}

	b.ctx.JSON(statusCode, b.response)
}

// 便捷方法

// OK 发送成功响应 (200)
func (b *Builder) OK() {
	b.Success().JSON(StatusOK)
}

// Created 发送创建成功响应 (201)
func (b *Builder) Created() {
	b.Success().JSON(StatusCreated)
}

// Accepted 发送接受响应 (202)
func (b *Builder) Accepted() {
	b.Success().JSON(StatusAccepted)
}

// NoContent 发送无内容响应 (204)
func (b *Builder) NoContent() {
	b.Success().JSON(StatusNoContent)
}

// BadRequest 发送错误请求响应 (400)
func (b *Builder) BadRequest() {
	b.Error().Code(StatusBadRequest).JSON(StatusBadRequest)
}

// Unauthorized 发送未授权响应 (401)
func (b *Builder) Unauthorized() {
	b.Error().Code(StatusUnauthorized).JSON(StatusUnauthorized)
}

// Forbidden 发送禁止访问响应 (403)
func (b *Builder) Forbidden() {
	b.Error().Code(StatusForbidden).JSON(StatusForbidden)
}

// NotFound 发送未找到响应 (404)
func (b *Builder) NotFound() {
	b.Error().Code(StatusNotFound).JSON(StatusNotFound)
}

// Conflict 发送冲突响应 (409)
func (b *Builder) Conflict() {
	b.Error().Code(StatusConflict).JSON(StatusConflict)
}

// UnprocessableEntity 发送无法处理实体响应 (422)
func (b *Builder) UnprocessableEntity() {
	b.Error().Code(StatusUnprocessableEntity).JSON(StatusUnprocessableEntity)
}

// TooManyRequests 发送请求过多响应 (429)
func (b *Builder) TooManyRequests() {
	b.Error().Code(StatusTooManyRequests).JSON(StatusTooManyRequests)
}

// InternalServerError 发送内部服务器错误响应 (500)
func (b *Builder) InternalServerError() {
	b.Error().Code(StatusInternalServerError).JSON(StatusInternalServerError)
}

// 全局便捷函数

// Success 创建成功响应
func Success(c *gin.Context, data interface{}) {
	NewBuilder(c).Data(data).OK()
}

// SuccessWithMeta 创建带元数据的成功响应
func SuccessWithMeta(c *gin.Context, data interface{}, pagination *Pagination) {
	builder := NewBuilder(c).Data(data)
	if pagination != nil {
		builder.SetPagination(pagination.Page, pagination.Size, pagination.Total)
	}
	builder.OK()
}

// SuccessList 创建列表成功响应
func SuccessList(c *gin.Context, items interface{}, page, size int, total int64) {
	NewBuilder(c).List(items, nil).SetPagination(page, size, total).OK()
}

// Created 创建资源创建成功响应
func Created(c *gin.Context, data interface{}) {
	NewBuilder(c).Data(data).Created()
}

// NoContent 创建无内容响应
func NoContent(c *gin.Context) {
	NewBuilder(c).NoContent()
}

// BadRequestError 创建错误请求响应
func BadRequestError(c *gin.Context, code, message string) {
	NewBuilder(c).AddError(code, message).BadRequest()
}

// ValidationError 创建验证错误响应
func ValidationError(c *gin.Context, errors []Error) {
	builder := NewBuilder(c).Error()
	for _, err := range errors {
		builder.response.Errors = append(builder.response.Errors, err)
	}
	builder.UnprocessableEntity()
}

// UnauthorizedError 创建未授权响应
func UnauthorizedError(c *gin.Context, message string) {
	NewBuilder(c).AddError("UNAUTHORIZED", message).Unauthorized()
}

// ForbiddenError 创建禁止访问响应
func ForbiddenError(c *gin.Context, message string) {
	NewBuilder(c).AddError("FORBIDDEN", message).Forbidden()
}

// NotFoundError 创建未找到响应
func NotFoundError(c *gin.Context, resource string) {
	NewBuilder(c).AddError("NOT_FOUND", resource+" not found").NotFound()
}

// ConflictError 创建冲突响应
func ConflictError(c *gin.Context, message string) {
	NewBuilder(c).AddError("CONFLICT", message).Conflict()
}

// InternalError 创建内部错误响应
func InternalError(c *gin.Context, message string) {
	NewBuilder(c).AddError("INTERNAL_ERROR", message).InternalServerError()
}

// ErrorWithCode 创建自定义错误码响应
func ErrorWithCode(c *gin.Context, statusCode int, code, message string) {
	NewBuilder(c).AddError(code, message).JSON(statusCode)
}

// Direct response functions for middleware compatibility
func Unauthorized(c *gin.Context, message string) {
	UnauthorizedError(c, message)
}

func Forbidden(c *gin.Context, message string) {
	ForbiddenError(c, message)
}

func BadRequest(c *gin.Context, message string, details ...string) {
	builder := NewBuilder(c).AddError("BAD_REQUEST", message)
	if len(details) > 0 {
		builder.AddDetailedError("BAD_REQUEST", message, details[0], nil)
	}
	builder.BadRequest()
}

func TooManyRequests(c *gin.Context, message string) {
	NewBuilder(c).AddError("TOO_MANY_REQUESTS", message).TooManyRequests()
}

func ServiceUnavailable(c *gin.Context, message string) {
	NewBuilder(c).AddError("SERVICE_UNAVAILABLE", message).JSON(StatusServiceUnavailable)
}

func NotFound(c *gin.Context, message string) {
	NotFoundError(c, message)
}