package response

import (
	"time"
)

// APIResponse 统一API响应结构 - 兼容前后端格式
type APIResponse struct {
	Success bool        `json:"success"`
	Code    int         `json:"code"`              // 前端兼容字段
	Message string      `json:"message"`           // 前端兼容字段
	Data    interface{} `json:"data,omitempty"`
	Meta    *Meta       `json:"meta,omitempty"`    // 可选元数据
	Errors  []Error     `json:"errors,omitempty"`
}

// Meta 响应元数据
type Meta struct {
	Timestamp   time.Time   `json:"timestamp"`
	RequestID   string      `json:"request_id"`
	Version     string      `json:"version"`
	Pagination  *Pagination `json:"pagination,omitempty"`
	Performance *Performance `json:"performance,omitempty"`
}

// Pagination 分页信息
type Pagination struct {
	Page       int   `json:"page"`
	Size       int   `json:"size"`
	Total      int64 `json:"total"`
	Pages      int   `json:"pages"`
	HasNext    bool  `json:"has_next"`
	HasPrev    bool  `json:"has_prev"`
	NextPage   *int  `json:"next_page,omitempty"`
	PrevPage   *int  `json:"prev_page,omitempty"`
}

// Performance 性能指标
type Performance struct {
	Duration    string `json:"duration"`          // 请求处理时间
	DBQueries   int    `json:"db_queries"`        // 数据库查询次数
	CacheHits   int    `json:"cache_hits"`        // 缓存命中次数
	CacheMisses int    `json:"cache_misses"`      // 缓存未命中次数
}

// Error 错误信息结构
type Error struct {
	Code      string            `json:"code"`                // 错误代码
	Message   string            `json:"message"`             // 错误消息
	Details   string            `json:"details,omitempty"`   // 详细描述
	Field     string            `json:"field,omitempty"`     // 相关字段
	Metadata  map[string]interface{} `json:"metadata,omitempty"` // 额外元数据
	Timestamp time.Time         `json:"timestamp"`           // 错误发生时间
}

// ListResponse 列表响应的便捷类型
type ListResponse struct {
	Items      interface{} `json:"items"`
	Pagination *Pagination `json:"pagination"`
}

// PaginationParams 分页参数
type PaginationParams struct {
	Page int `json:"page" form:"page" binding:"min=1" example:"1"`
	Size int `json:"size" form:"size" binding:"min=1,max=100" example:"20"`
}

// SortParams 排序参数
type SortParams struct {
	SortBy    string `json:"sort_by" form:"sort_by" example:"created_at"`
	SortOrder string `json:"sort_order" form:"sort_order" binding:"oneof=asc desc" example:"desc"`
}

// FilterParams 通用筛选参数
type FilterParams struct {
	Search string                 `json:"search" form:"search" example:"keyword"`
	Status string                 `json:"status" form:"status" example:"active"`
	Fields map[string]interface{} `json:"fields" form:"fields"`
}

// RequestParams 通用请求参数
type RequestParams struct {
	PaginationParams
	SortParams
	FilterParams
}

// OperationResult 操作结果
type OperationResult struct {
	Affected int64  `json:"affected"` // 影响的记录数
	Message  string `json:"message"`  // 操作消息
}

// BatchResult 批量操作结果
type BatchResult struct {
	Total     int   `json:"total"`     // 总数
	Success   int   `json:"success"`   // 成功数
	Failed    int   `json:"failed"`    // 失败数
	Errors    []Error `json:"errors,omitempty"` // 失败详情
}

// HealthStatus 健康检查状态
type HealthStatus struct {
	Status    string                 `json:"status"`    // overall, database, external
	Version   string                 `json:"version"`   // 版本号
	Timestamp time.Time              `json:"timestamp"` // 检查时间
	Duration  string                 `json:"duration"`  // 响应时间
	Checks    map[string]CheckResult `json:"checks"`    // 各组件检查结果
}

// CheckResult 单个检查结果
type CheckResult struct {
	Status  string    `json:"status"`  // pass, warn, fail
	Message string    `json:"message"` // 检查消息
	Time    time.Time `json:"time"`    // 检查时间
	Details map[string]interface{} `json:"details,omitempty"` // 详细信息
}

// Constants for response status
const (
	StatusSuccess = "success"
	StatusError   = "error"
	StatusWarning = "warning"
)

// HTTP Status Code constants
const (
	StatusOK                  = 200
	StatusCreated             = 201
	StatusAccepted            = 202
	StatusNoContent           = 204
	StatusBadRequest          = 400
	StatusUnauthorized        = 401
	StatusForbidden           = 403
	StatusNotFound            = 404
	StatusMethodNotAllowed    = 405
	StatusConflict            = 409
	StatusGone                = 410
	StatusUnprocessableEntity = 422
	StatusTooManyRequests     = 429
	StatusInternalServerError = 500
	StatusBadGateway          = 502
	StatusServiceUnavailable  = 503
)