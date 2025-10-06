package audit

import (
	"context"
	"strconv"

	"go-backend/internal/domain/audit/entity"
	"go-backend/internal/domain/audit/repository"
	"go-backend/internal/shared/types"
)

// MockOperationLogRepository 模拟操作日志仓储实现
type MockOperationLogRepository struct {
	logger types.Logger
	logs   []*entity.OperationLog
}

// NewMockOperationLogRepository 创建模拟操作日志仓储
func NewMockOperationLogRepository(logger types.Logger) repository.OperationLogRepository {
	return &MockOperationLogRepository{
		logger: logger,
		logs:   make([]*entity.OperationLog, 0),
	}
}

// Save 保存操作日志
func (r *MockOperationLogRepository) Save(ctx context.Context, log *entity.OperationLog) error {
	r.logs = append(r.logs, log)
	r.logger.Debug("保存操作日志", "logId", log.ID())
	return nil
}

// BatchSave 批量保存操作日志
func (r *MockOperationLogRepository) BatchSave(ctx context.Context, logs []*entity.OperationLog) error {
	r.logs = append(r.logs, logs...)
	r.logger.Debug("批量保存操作日志", "count", len(logs))
	return nil
}

// FindByID 根据ID查找操作日志
func (r *MockOperationLogRepository) FindByID(ctx context.Context, id string) (*entity.OperationLog, error) {
	for _, log := range r.logs {
		if log.ID() == id {
			return log, nil
		}
	}
	return nil, nil
}

// FindByFilter 根据过滤条件查找操作日志列表
func (r *MockOperationLogRepository) FindByFilter(ctx context.Context, filter *repository.LogFilter) ([]*entity.OperationLog, int64, error) {
	// 生成模拟数据
	mockLogs := r.generateMockLogs(filter.Page, filter.PageSize)
	total := int64(1256)

	return mockLogs, total, nil
}

// GetLogStats 获取日志统计信息
func (r *MockOperationLogRepository) GetLogStats(ctx context.Context) (*repository.LogStats, error) {
	return &repository.LogStats{
		TotalCount:   1256,
		TodayCount:   89,
		SuccessCount: 1189,
		FailureCount: 67,
		SuccessRate:  94.67,
		TopOperations: []repository.OperationStat{
			{OperationType: "tray.move", Count: 456, Percentage: 36.3},
			{OperationType: "device.start", Count: 234, Percentage: 18.6},
			{OperationType: "user.login", Count: 189, Percentage: 15.0},
		},
		TopUsers: []repository.UserStat{
			{Username: "operator01", DisplayName: "操作员001", Count: 534, Percentage: 42.5},
			{Username: "admin", DisplayName: "系统管理员", Count: 289, Percentage: 23.0},
		},
		HourlyStats:    make([]repository.HourlyStat, 24),
		OperationTypes: map[string]int64{"device": 542, "tray": 389, "user": 234, "system": 91},
	}, nil
}

// Delete 删除操作日志
func (r *MockOperationLogRepository) Delete(ctx context.Context, id string) error {
	for i, log := range r.logs {
		if log.ID() == id {
			r.logs = append(r.logs[:i], r.logs[i+1:]...)
			return nil
		}
	}
	return nil
}

// DeleteOldLogs 删除过期日志
func (r *MockOperationLogRepository) DeleteOldLogs(ctx context.Context, days int) (int64, error) {
	// 模拟删除
	return 0, nil
}

// generateMockLogs 生成模拟日志数据
func (r *MockOperationLogRepository) generateMockLogs(page, pageSize int) []*entity.OperationLog {
	logs := make([]*entity.OperationLog, 0, pageSize)

	operationTypes := []entity.OperationType{
		entity.OperationTypeDeviceStart,
		entity.OperationTypeDeviceStop,
		entity.OperationTypeTrayMove,
		entity.OperationTypeTrayExtract,
		entity.OperationTypeUserLogin,
	}

	users := []struct {
		id          string
		username    string
		displayName string
	}{
		{"1", "admin", "系统管理员"},
		{"2", "operator01", "操作员001"},
		{"3", "operator02", "操作员002"},
	}

	devices := []struct {
		id   string
		name string
	}{
		{"vlm_001", "VLM设备1号"},
		{"vlm_002", "VLM设备2号"},
		{"plc_main", "主控PLC"},
	}

	for i := 0; i < pageSize; i++ {
		user := users[i%len(users)]
		device := devices[i%len(devices)]
		opType := operationTypes[i%len(operationTypes)]

		log := entity.NewOperationLog(
			user.id,
			user.username,
			user.displayName,
			device.id,
			device.name,
			opType,
			entity.GetOperationTypeDescription(opType),
			"目标对象"+strconv.Itoa(i+1),
			"192.168.1."+strconv.Itoa(100+i%50),
			"VLM-HMI/1.0",
		)

		// 随机设置一些失败状态
		if i%10 == 9 {
			log.RecordFailure("操作执行失败：设备响应超时")
		}

		logs = append(logs, log)
	}

	return logs
}