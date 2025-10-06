package service

import (
	"context"
	"go-backend/internal/domain/audit/dto"
	"go-backend/internal/domain/audit/repository"
	"go-backend/internal/shared/types"
	"go-backend/pkg/response"
)

// AuditQueryService 审计查询服务
type AuditQueryService struct {
	repo   repository.OperationLogRepository
	logger types.Logger
}

// NewAuditQueryService 创建审计查询服务
func NewAuditQueryService(
	repo repository.OperationLogRepository,
	logger types.Logger,
) *AuditQueryService {
	return &AuditQueryService{
		repo:   repo,
		logger: logger,
	}
}

// GetOperationLogs 获取操作日志列表
func (s *AuditQueryService) GetOperationLogs(
	ctx context.Context,
	req *dto.QueryOperationLogsRequest,
) (*response.Response[*dto.OperationLogsResponse], error) {
	// 参数验证和默认值设置
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 || req.PageSize > 100 {
		req.PageSize = 20
	}

	s.logger.Info("查询操作日志",
		"page", req.Page,
		"pageSize", req.PageSize,
		"userId", req.UserID,
		"username", req.Username,
		"deviceId", req.DeviceID,
		"operationType", req.OperationType,
		"result", req.Result,
		"keyword", req.Keyword,
	)

	// 构建查询过滤器
	filter := &repository.LogFilter{
		UserID:        req.UserID,
		Username:      req.Username,
		DeviceID:      req.DeviceID,
		OperationType: req.OperationType,
		Result:        req.Result,
		ClientIP:      req.ClientIP,
		Keyword:       req.Keyword,
		StartTime:     req.StartTime,
		EndTime:       req.EndTime,
		Page:          req.Page,
		PageSize:      req.PageSize,
	}

	// 查询数据
	logs, total, err := s.repo.FindByFilter(ctx, filter)
	if err != nil {
		s.logger.Error("查询操作日志失败", "error", err)
		return response.ErrorWithMessage[*dto.OperationLogsResponse](
			"查询操作日志失败", "QUERY_FAILED"), nil
	}

	// 转换为响应格式
	logResponses := dto.ToOperationLogResponseList(logs)
	totalPage := (total + int64(req.PageSize) - 1) / int64(req.PageSize)

	result := &dto.OperationLogsResponse{
		Data: logResponses,
		Pagination: &dto.PaginationResponse{
			Page:      req.Page,
			PageSize:  req.PageSize,
			Total:     total,
			TotalPage: totalPage,
		},
	}

	s.logger.Info("查询操作日志成功", "count", len(logs), "total", total)
	return response.SuccessWithData(result, "查询操作日志成功"), nil
}

// GetLogStats 获取日志统计信息
func (s *AuditQueryService) GetLogStats(ctx context.Context) (*response.Response[*dto.LogStatsResponse], error) {
	s.logger.Info("获取日志统计信息")

	stats, err := s.repo.GetLogStats(ctx)
	if err != nil {
		s.logger.Error("获取日志统计失败", "error", err)
		return response.ErrorWithMessage[*dto.LogStatsResponse](
			"获取日志统计失败", "STATS_FAILED"), nil
	}

	// 转换为响应格式
	result := &dto.LogStatsResponse{
		TotalCount:   stats.TotalCount,
		TodayCount:   stats.TodayCount,
		SuccessCount: stats.SuccessCount,
		FailureCount: stats.FailureCount,
		SuccessRate:  stats.SuccessRate,
		TopOperations: convertOperationStats(stats.TopOperations),
		TopUsers:      convertUserStats(stats.TopUsers),
		HourlyStats:   convertHourlyStats(stats.HourlyStats),
		OperationTypes: stats.OperationTypes,
	}

	s.logger.Info("获取日志统计成功")
	return response.SuccessWithData(result, "获取日志统计成功"), nil
}

// GetOperationLogByID 根据ID获取操作日志
func (s *AuditQueryService) GetOperationLogByID(
	ctx context.Context,
	id string,
) (*response.Response[*dto.OperationLogResponse], error) {
	if id == "" {
		return response.ErrorWithMessage[*dto.OperationLogResponse](
			"日志ID不能为空", "INVALID_ID"), nil
	}

	s.logger.Info("根据ID获取操作日志", "id", id)

	log, err := s.repo.FindByID(ctx, id)
	if err != nil {
		s.logger.Error("获取操作日志失败", "error", err, "id", id)
		return response.ErrorWithMessage[*dto.OperationLogResponse](
			"获取操作日志失败", "LOG_NOT_FOUND"), nil
	}

	if log == nil {
		return response.ErrorWithMessage[*dto.OperationLogResponse](
			"操作日志不存在", "LOG_NOT_FOUND"), nil
	}

	result := dto.ToOperationLogResponse(log)
	s.logger.Info("获取操作日志成功", "id", id)
	return response.SuccessWithData(result, "获取操作日志成功"), nil
}

// convertOperationStats 转换操作统计
func convertOperationStats(stats []repository.OperationStat) []dto.OperationStatResponse {
	result := make([]dto.OperationStatResponse, len(stats))
	for i, stat := range stats {
		result[i] = dto.OperationStatResponse{
			OperationType: stat.OperationType,
			Count:         stat.Count,
			Percentage:    stat.Percentage,
		}
	}
	return result
}

// convertUserStats 转换用户统计
func convertUserStats(stats []repository.UserStat) []dto.UserStatResponse {
	result := make([]dto.UserStatResponse, len(stats))
	for i, stat := range stats {
		result[i] = dto.UserStatResponse{
			Username:    stat.Username,
			DisplayName: stat.DisplayName,
			Count:       stat.Count,
			Percentage:  stat.Percentage,
		}
	}
	return result
}

// convertHourlyStats 转换小时统计
func convertHourlyStats(stats []repository.HourlyStat) []dto.HourlyStatResponse {
	result := make([]dto.HourlyStatResponse, len(stats))
	for i, stat := range stats {
		result[i] = dto.HourlyStatResponse{
			Hour:         stat.Hour,
			Count:        stat.Count,
			SuccessCount: stat.SuccessCount,
			FailureCount: stat.FailureCount,
		}
	}
	return result
}