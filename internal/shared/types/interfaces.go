package types

import (
	"context"
	"time"
)

// Repository 基础仓储接口
type Repository interface {
	// Health 健康检查
	Health(ctx context.Context) error
}

// Service 基础服务接口
type Service interface {
	// Health 健康检查
	Health(ctx context.Context) error
}

// Handler 基础处理器接口
type Handler interface {
	// RegisterRoutes 注册路由
	RegisterRoutes(group RouteGroup)
}

// RouteGroup 路由组接口
type RouteGroup interface {
	// GET 添加GET路由
	GET(relativePath string, handlers ...interface{})
	// POST 添加POST路由
	POST(relativePath string, handlers ...interface{})
	// PUT 添加PUT路由
	PUT(relativePath string, handlers ...interface{})
	// DELETE 添加DELETE路由
	DELETE(relativePath string, handlers ...interface{})
	// PATCH 添加PATCH路由
	PATCH(relativePath string, handlers ...interface{})
	// Group 创建子路由组
	Group(relativePath string, handlers ...interface{}) RouteGroup
}

// Database 数据库接口
type Database interface {
	Repository
	// Begin 开始事务
	Begin(ctx context.Context) (Transaction, error)
	// Close 关闭连接
	Close() error
}

// Transaction 事务接口
type Transaction interface {
	// Commit 提交事务
	Commit() error
	// Rollback 回滚事务
	Rollback() error
}

// Cache 缓存接口
type Cache interface {
	// Get 获取缓存
	Get(ctx context.Context, key string) (interface{}, error)
	// Set 设置缓存
	Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error
	// Delete 删除缓存
	Delete(ctx context.Context, key string) error
	// Exists 检查是否存在
	Exists(ctx context.Context, key string) (bool, error)
	// Health 健康检查
	Health(ctx context.Context) error
}

// Logger 日志接口
type Logger interface {
	// Debug 调试日志
	Debug(args ...interface{})
	// Info 信息日志
	Info(args ...interface{})
	// Warn 警告日志
	Warn(args ...interface{})
	// Error 错误日志
	Error(args ...interface{})
	// Fatal 致命错误日志
	Fatal(args ...interface{})
	// WithFields 添加字段
	WithFields(fields map[string]interface{}) Logger
	// WithField 添加单个字段
	WithField(key string, value interface{}) Logger
}

// Config 配置接口
type Config interface {
	// Get 获取配置值
	Get(key string) interface{}
	// GetString 获取字符串配置
	GetString(key string) string
	// GetInt 获取整数配置
	GetInt(key string) int
	// GetBool 获取布尔配置
	GetBool(key string) bool
	// GetDuration 获取时间间隔配置
	GetDuration(key string) time.Duration
	// IsSet 检查配置是否设置
	IsSet(key string) bool
}

// EventBus 事件总线接口
type EventBus interface {
	// Publish 发布事件
	Publish(ctx context.Context, topic string, event interface{}) error
	// Subscribe 订阅事件
	Subscribe(topic string, handler EventHandler) error
	// Unsubscribe 取消订阅
	Unsubscribe(topic string, handler EventHandler) error
}

// EventHandler 事件处理器接口
type EventHandler interface {
	// Handle 处理事件
	Handle(ctx context.Context, event interface{}) error
}

// Metrics 指标接口
type Metrics interface {
	// Counter 计数器
	Counter(name string, labels map[string]string) Counter
	// Gauge 仪表盘
	Gauge(name string, labels map[string]string) Gauge
	// Histogram 直方图
	Histogram(name string, labels map[string]string) Histogram
}

// Counter 计数器接口
type Counter interface {
	// Inc 增加
	Inc()
	// Add 添加值
	Add(delta float64)
}

// Gauge 仪表盘接口
type Gauge interface {
	// Set 设置值
	Set(value float64)
	// Inc 增加
	Inc()
	// Dec 减少
	Dec()
	// Add 添加值
	Add(delta float64)
}

// Histogram 直方图接口
type Histogram interface {
	// Observe 观察值
	Observe(value float64)
}

// HealthChecker 健康检查接口
type HealthChecker interface {
	// Check 执行健康检查
	Check(ctx context.Context) HealthResult
	// Name 检查器名称
	Name() string
}

// HealthResult 健康检查结果
type HealthResult struct {
	Status  string                 `json:"status"`  // pass, warn, fail
	Message string                 `json:"message"` // 检查消息
	Details map[string]interface{} `json:"details,omitempty"`
}

// ValidatorService 验证服务接口
type ValidatorService interface {
	// Validate 验证结构体
	Validate(s interface{}) error
	// ValidateVar 验证变量
	ValidateVar(field interface{}, tag string) error
}

// AuthService 认证服务接口
type AuthService interface {
	Service
	// Login 用户登录
	Login(ctx context.Context, username, password string) (AuthResult, error)
	// Logout 用户登出
	Logout(ctx context.Context, token string) error
	// ValidateToken 验证令牌
	ValidateToken(ctx context.Context, token string) (TokenClaims, error)
	// RefreshToken 刷新令牌
	RefreshToken(ctx context.Context, refreshToken string) (AuthResult, error)
}

// AuthResult 认证结果
type AuthResult struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	ExpiresAt    time.Time `json:"expires_at"`
	User         UserInfo  `json:"user"`
}

// TokenClaims 令牌声明
type TokenClaims struct {
	UserID      uint      `json:"user_id"`
	Username    string    `json:"username"`
	Role        string    `json:"role"`
	Permissions []string  `json:"permissions"`
	ExpiresAt   time.Time `json:"expires_at"`
}

// UserInfo 用户信息
type UserInfo struct {
	ID          uint     `json:"id"`
	Username    string   `json:"username"`
	Email       string   `json:"email"`
	Role        string   `json:"role"`
	Permissions []string `json:"permissions"`
	Status      string   `json:"status"`
}

// PaginationRequest 分页请求
type PaginationRequest struct {
	Page int `json:"page" form:"page" binding:"min=1"`
	Size int `json:"size" form:"size" binding:"min=1,max=100"`
}

// SortRequest 排序请求
type SortRequest struct {
	SortBy    string `json:"sort_by" form:"sort_by"`
	SortOrder string `json:"sort_order" form:"sort_order" binding:"oneof=asc desc"`
}

// FilterRequest 筛选请求
type FilterRequest struct {
	Search string                 `json:"search" form:"search"`
	Status string                 `json:"status" form:"status"`
	Fields map[string]interface{} `json:"fields" form:"fields"`
}

// ListRequest 列表请求
type ListRequest struct {
	PaginationRequest
	SortRequest
	FilterRequest
}

// IDRequest ID请求
type IDRequest struct {
	ID uint `json:"id" uri:"id" binding:"required,min=1"`
}

// UUIDRequest UUID请求
type UUIDRequest struct {
	ID string `json:"id" uri:"id" binding:"required,uuid"`
}

// BatchRequest 批量请求
type BatchRequest struct {
	IDs []uint `json:"ids" binding:"required,min=1,dive,min=1"`
}

// StatusRequest 状态请求
type StatusRequest struct {
	Status string `json:"status" binding:"required,oneof=active inactive"`
}

// Domain interfaces for business logic

// DomainService 领域服务接口
type DomainService interface {
	Service
}

// DomainRepository 领域仓储接口
type DomainRepository interface {
	Repository
}

// AggregateRoot 聚合根接口
type AggregateRoot interface {
	// ID 获取唯一标识
	ID() interface{}
	// Version 获取版本号
	Version() int
	// DomainEvents 获取领域事件
	DomainEvents() []DomainEvent
	// ClearDomainEvents 清除领域事件
	ClearDomainEvents()
}

// DomainEvent 领域事件接口
type DomainEvent interface {
	// EventType 事件类型
	EventType() string
	// AggregateID 聚合ID
	AggregateID() interface{}
	// OccurredAt 发生时间
	OccurredAt() time.Time
	// EventData 事件数据
	EventData() interface{}
}

// ValueObject 值对象接口
type ValueObject interface {
	// Equals 比较相等性
	Equals(other ValueObject) bool
	// String 字符串表示
	String() string
}

// Entity 实体接口
type Entity interface {
	// ID 获取唯一标识
	ID() interface{}
	// Equals 比较相等性（基于ID）
	Equals(other Entity) bool
}