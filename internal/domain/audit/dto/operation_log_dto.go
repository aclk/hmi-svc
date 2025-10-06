package dto

import (
	"time"
	"go-backend/internal/domain/audit/entity"
)

// CreateOperationLogRequest 创建操作日志请求
type CreateOperationLogRequest struct {
	UserID          string                  `json:"userId" binding:"required"`
	Username        string                  `json:"username" binding:"required"`
	UserDisplayName string                  `json:"userDisplayName"`
	DeviceID        string                  `json:"deviceId"`
	DeviceName      string                  `json:"deviceName"`
	OperationType   entity.OperationType   `json:"operationType" binding:"required"`
	OperationDesc   string                  `json:"operationDesc"`
	TargetObject    string                  `json:"targetObject"`
	ClientIP        string                  `json:"clientIp"`
	UserAgent       string                  `json:"userAgent"`
}

// OperationLogResponse 操作日志响应
type OperationLogResponse struct {
	ID              string                 `json:"id"`
	UserID          string                 `json:"userId"`
	Username        string                 `json:"username"`
	UserDisplayName string                 `json:"userDisplayName"`
	DeviceID        string                 `json:"deviceId"`
	DeviceName      string                 `json:"deviceName"`
	OperationType   entity.OperationType   `json:"operationType"`
	OperationDesc   string                 `json:"operationDesc"`
	TargetObject    string                 `json:"targetObject"`
	Result          entity.OperationResult `json:"result"`
	ErrorMessage    string                 `json:"errorMessage,omitempty"`
	ClientIP        string                 `json:"clientIp"`
	UserAgent       string                 `json:"userAgent"`
	CreatedAt       time.Time              `json:"createdAt"`
	UpdatedAt       time.Time              `json:"updatedAt"`
}

// QueryOperationLogsRequest 查询操作日志请求
type QueryOperationLogsRequest struct {
	UserID        string                  `form:"userId"`
	Username      string                  `form:"username"`
	DeviceID      string                  `form:"deviceId"`
	OperationType entity.OperationType   `form:"operationType"`
	Result        entity.OperationResult `form:"result"`
	ClientIP      string                  `form:"clientIp"`
	Keyword       string                  `form:"keyword"`
	StartTime     string                  `form:"startTime"`
	EndTime       string                  `form:"endTime"`
	Page          int                     `form:"page,default=1"`
	PageSize      int                     `form:"pageSize,default=20"`
}

// OperationLogsResponse 操作日志列表响应
type OperationLogsResponse struct {
	Data       []*OperationLogResponse `json:"data"`
	Pagination *PaginationResponse     `json:"pagination"`
}

// PaginationResponse 分页响应
type PaginationResponse struct {
	Page      int   `json:"page"`
	PageSize  int   `json:"pageSize"`
	Total     int64 `json:"total"`
	TotalPage int64 `json:"totalPage"`
}

// LogStatsResponse 日志统计响应
type LogStatsResponse struct {
	TotalCount     int64                    `json:"totalCount"`
	TodayCount     int64                    `json:"todayCount"`
	SuccessCount   int64                    `json:"successCount"`
	FailureCount   int64                    `json:"failureCount"`
	SuccessRate    float64                  `json:"successRate"`
	TopOperations  []OperationStatResponse  `json:"topOperations"`
	TopUsers       []UserStatResponse       `json:"topUsers"`
	HourlyStats    []HourlyStatResponse     `json:"hourlyStats"`
	OperationTypes map[string]int64         `json:"operationTypes"`
}

// OperationStatResponse 操作统计响应
type OperationStatResponse struct {
	OperationType string  `json:"operationType"`
	Count         int64   `json:"count"`
	Percentage    float64 `json:"percentage"`
}

// UserStatResponse 用户统计响应
type UserStatResponse struct {
	Username    string  `json:"username"`
	DisplayName string  `json:"displayName"`
	Count       int64   `json:"count"`
	Percentage  float64 `json:"percentage"`
}

// HourlyStatResponse 小时统计响应
type HourlyStatResponse struct {
	Hour         int   `json:"hour"`
	Count        int64 `json:"count"`
	SuccessCount int64 `json:"successCount"`
	FailureCount int64 `json:"failureCount"`
}

// ToOperationLogResponse 转换为操作日志响应
func ToOperationLogResponse(log *entity.OperationLog) *OperationLogResponse {
	return &OperationLogResponse{
		ID:              log.ID(),
		UserID:          log.UserID(),
		Username:        log.Username(),
		UserDisplayName: log.UserDisplayName(),
		DeviceID:        log.DeviceID(),
		DeviceName:      log.DeviceName(),
		OperationType:   log.OperationType(),
		OperationDesc:   log.OperationDesc(),
		TargetObject:    log.TargetObject(),
		Result:          log.Result(),
		ErrorMessage:    log.ErrorMessage(),
		ClientIP:        log.ClientIP(),
		UserAgent:       log.UserAgent(),
		CreatedAt:       log.CreatedAt(),
		UpdatedAt:       log.UpdatedAt(),
	}
}

// ToOperationLogResponseList 转换为操作日志列表响应
func ToOperationLogResponseList(logs []*entity.OperationLog) []*OperationLogResponse {
	responses := make([]*OperationLogResponse, len(logs))
	for i, log := range logs {
		responses[i] = ToOperationLogResponse(log)
	}
	return responses
}