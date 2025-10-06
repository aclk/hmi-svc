package repository

import (
	"context"
	"go-backend/internal/domain/audit/entity"
)

// LogFilter 日志查询过滤器
type LogFilter struct {
	UserID        string                      `json:"userId,omitempty"`
	Username      string                      `json:"username,omitempty"`
	DeviceID      string                      `json:"deviceId,omitempty"`
	OperationType entity.OperationType       `json:"operationType,omitempty"`
	Result        entity.OperationResult     `json:"result,omitempty"`
	ClientIP      string                      `json:"clientIp,omitempty"`
	Keyword       string                      `json:"keyword,omitempty"`
	StartTime     string                      `json:"startTime,omitempty"`
	EndTime       string                      `json:"endTime,omitempty"`
	Page          int                         `json:"page"`
	PageSize      int                         `json:"pageSize"`
}

// LogStats 日志统计信息
type LogStats struct {
	TotalCount     int64                    `json:"totalCount"`
	TodayCount     int64                    `json:"todayCount"`
	SuccessCount   int64                    `json:"successCount"`
	FailureCount   int64                    `json:"failureCount"`
	SuccessRate    float64                  `json:"successRate"`
	TopOperations  []OperationStat          `json:"topOperations"`
	TopUsers       []UserStat               `json:"topUsers"`
	HourlyStats    []HourlyStat             `json:"hourlyStats"`
	OperationTypes map[string]int64         `json:"operationTypes"`
}

// OperationStat 操作统计
type OperationStat struct {
	OperationType string  `json:"operationType"`
	Count         int64   `json:"count"`
	Percentage    float64 `json:"percentage"`
}

// UserStat 用户统计
type UserStat struct {
	Username    string  `json:"username"`
	DisplayName string  `json:"displayName"`
	Count       int64   `json:"count"`
	Percentage  float64 `json:"percentage"`
}

// HourlyStat 小时统计
type HourlyStat struct {
	Hour         int   `json:"hour"`
	Count        int64 `json:"count"`
	SuccessCount int64 `json:"successCount"`
	FailureCount int64 `json:"failureCount"`
}

// OperationLogRepository 操作日志仓储接口
type OperationLogRepository interface {
	// Save 保存操作日志
	Save(ctx context.Context, log *entity.OperationLog) error

	// FindByID 根据ID查找操作日志
	FindByID(ctx context.Context, id string) (*entity.OperationLog, error)

	// FindByFilter 根据过滤条件查找操作日志列表
	FindByFilter(ctx context.Context, filter *LogFilter) ([]*entity.OperationLog, int64, error)

	// GetLogStats 获取日志统计信息
	GetLogStats(ctx context.Context) (*LogStats, error)

	// Delete 删除操作日志
	Delete(ctx context.Context, id string) error

	// DeleteOldLogs 删除过期日志
	DeleteOldLogs(ctx context.Context, days int) (int64, error)

	// BatchSave 批量保存操作日志
	BatchSave(ctx context.Context, logs []*entity.OperationLog) error
}