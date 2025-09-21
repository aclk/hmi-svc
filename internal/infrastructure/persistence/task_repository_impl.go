package persistence

import (
	"context"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"

	"go-backend/internal/domain/task/entity"
	"go-backend/internal/domain/task/repository"
)

// taskRepositoryImpl 任务仓储实现
type taskRepositoryImpl struct {
	db *gorm.DB
}

// NewTaskRepository 创建任务仓储实例
func NewTaskRepository(db *gorm.DB) repository.TaskRepository {
	return &taskRepositoryImpl{db: db}
}

// 基础 CRUD 操作

func (r *taskRepositoryImpl) Create(ctx context.Context, task *entity.Task) error {
	return r.db.WithContext(ctx).Create(task).Error
}

func (r *taskRepositoryImpl) GetByID(ctx context.Context, id string) (*entity.Task, error) {
	var task entity.Task
	err := r.db.WithContext(ctx).First(&task, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &task, nil
}

func (r *taskRepositoryImpl) GetByTaskNumber(ctx context.Context, taskNumber string) (*entity.Task, error) {
	var task entity.Task
	err := r.db.WithContext(ctx).First(&task, "task_number = ?", taskNumber).Error
	if err != nil {
		return nil, err
	}
	return &task, nil
}

func (r *taskRepositoryImpl) Update(ctx context.Context, task *entity.Task) error {
	return r.db.WithContext(ctx).Save(task).Error
}

func (r *taskRepositoryImpl) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&entity.Task{}, "id = ?", id).Error
}

// 批量操作

func (r *taskRepositoryImpl) CreateBatch(ctx context.Context, tasks []*entity.Task) error {
	return r.db.WithContext(ctx).CreateInBatches(tasks, 100).Error
}

func (r *taskRepositoryImpl) GetByIDs(ctx context.Context, ids []string) ([]*entity.Task, error) {
	var tasks []*entity.Task
	err := r.db.WithContext(ctx).Find(&tasks, "id IN ?", ids).Error
	return tasks, err
}

func (r *taskRepositoryImpl) UpdateBatch(ctx context.Context, tasks []*entity.Task) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, task := range tasks {
			if err := tx.Save(task).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// 查询操作

func (r *taskRepositoryImpl) List(ctx context.Context, filter repository.TaskFilter) ([]*entity.Task, error) {
	var tasks []*entity.Task
	query := r.buildFilterQuery(r.db.WithContext(ctx), filter)
	err := query.Find(&tasks).Error
	return tasks, err
}

func (r *taskRepositoryImpl) Count(ctx context.Context, filter repository.TaskFilter) (int64, error) {
	var count int64
	query := r.buildFilterQuery(r.db.WithContext(ctx).Model(&entity.Task{}), filter)
	err := query.Count(&count).Error
	return count, err
}

func (r *taskRepositoryImpl) ListWithPagination(ctx context.Context, filter repository.TaskFilter, offset, limit int) ([]*entity.Task, int64, error) {
	var tasks []*entity.Task
	var count int64

	baseQuery := r.buildFilterQuery(r.db.WithContext(ctx), filter)

	// 获取总数
	if err := baseQuery.Model(&entity.Task{}).Count(&count).Error; err != nil {
		return nil, 0, err
	}

	// 获取分页数据
	query := r.buildFilterQuery(r.db.WithContext(ctx), filter)
	err := query.Offset(offset).Limit(limit).Find(&tasks).Error

	return tasks, count, err
}

// 状态查询

func (r *taskRepositoryImpl) GetByStatus(ctx context.Context, status entity.TaskStatus) ([]*entity.Task, error) {
	var tasks []*entity.Task
	err := r.db.WithContext(ctx).Where("status = ?", status).Find(&tasks).Error
	return tasks, err
}

func (r *taskRepositoryImpl) GetByStatusAndWorkStation(ctx context.Context, status entity.TaskStatus, workStation string) ([]*entity.Task, error) {
	var tasks []*entity.Task
	err := r.db.WithContext(ctx).Where("status = ? AND work_station = ?", status, workStation).Find(&tasks).Error
	return tasks, err
}

func (r *taskRepositoryImpl) GetByOperator(ctx context.Context, operatorID string) ([]*entity.Task, error) {
	var tasks []*entity.Task
	err := r.db.WithContext(ctx).Where("operator_id = ?", operatorID).Find(&tasks).Error
	return tasks, err
}

func (r *taskRepositoryImpl) GetAssignedTasks(ctx context.Context, operatorID string) ([]*entity.Task, error) {
	var tasks []*entity.Task
	err := r.db.WithContext(ctx).Where("operator_id = ? AND status IN ?", operatorID,
		[]entity.TaskStatus{entity.TaskStatusAssigned, entity.TaskStatusInProgress}).Find(&tasks).Error
	return tasks, err
}

// 优先级和调度查询

func (r *taskRepositoryImpl) GetByPriority(ctx context.Context, priority entity.TaskPriority) ([]*entity.Task, error) {
	var tasks []*entity.Task
	err := r.db.WithContext(ctx).Where("priority = ?", priority).Find(&tasks).Error
	return tasks, err
}

func (r *taskRepositoryImpl) GetPendingTasksByPriority(ctx context.Context, workStation string) ([]*entity.Task, error) {
	var tasks []*entity.Task
	err := r.db.WithContext(ctx).
		Where("work_station = ? AND status IN ?", workStation,
			[]entity.TaskStatus{entity.TaskStatusQueued, entity.TaskStatusCreated}).
		Order("priority DESC, created_at ASC").
		Find(&tasks).Error
	return tasks, err
}

func (r *taskRepositoryImpl) GetOverdueTasks(ctx context.Context) ([]*entity.Task, error) {
	var tasks []*entity.Task
	now := time.Now()
	err := r.db.WithContext(ctx).
		Where("due_date IS NOT NULL AND due_date < ? AND status != ?", now, entity.TaskStatusCompleted).
		Find(&tasks).Error
	return tasks, err
}

func (r *taskRepositoryImpl) GetTasksInTimeRange(ctx context.Context, start, end time.Time) ([]*entity.Task, error) {
	var tasks []*entity.Task
	err := r.db.WithContext(ctx).
		Where("created_at BETWEEN ? AND ?", start, end).
		Find(&tasks).Error
	return tasks, err
}

// 工作站查询

func (r *taskRepositoryImpl) GetByWorkStation(ctx context.Context, workStation string) ([]*entity.Task, error) {
	var tasks []*entity.Task
	err := r.db.WithContext(ctx).Where("work_station = ?", workStation).Find(&tasks).Error
	return tasks, err
}

func (r *taskRepositoryImpl) GetActiveTasksByWorkStation(ctx context.Context, workStation string) ([]*entity.Task, error) {
	var tasks []*entity.Task
	err := r.db.WithContext(ctx).
		Where("work_station = ? AND status IN ?", workStation,
			[]entity.TaskStatus{entity.TaskStatusInProgress, entity.TaskStatusAssigned}).
		Find(&tasks).Error
	return tasks, err
}

// 位置查询

func (r *taskRepositoryImpl) GetBySourceLocation(ctx context.Context, trayID, unitID string) ([]*entity.Task, error) {
	var tasks []*entity.Task
	err := r.db.WithContext(ctx).
		Where("JSON_EXTRACT(source_location, '$.tray_id') = ? AND JSON_EXTRACT(source_location, '$.unit_id') = ?",
			trayID, unitID).
		Find(&tasks).Error
	return tasks, err
}

func (r *taskRepositoryImpl) GetByTargetLocation(ctx context.Context, trayID, unitID string) ([]*entity.Task, error) {
	var tasks []*entity.Task
	err := r.db.WithContext(ctx).
		Where("JSON_EXTRACT(target_location, '$.tray_id') = ? AND JSON_EXTRACT(target_location, '$.unit_id') = ?",
			trayID, unitID).
		Find(&tasks).Error
	return tasks, err
}

func (r *taskRepositoryImpl) GetTasksByLocation(ctx context.Context, trayID string) ([]*entity.Task, error) {
	var tasks []*entity.Task
	err := r.db.WithContext(ctx).
		Where("JSON_EXTRACT(source_location, '$.tray_id') = ? OR JSON_EXTRACT(target_location, '$.tray_id') = ?",
			trayID, trayID).
		Find(&tasks).Error
	return tasks, err
}

// 订单和批次查询

func (r *taskRepositoryImpl) GetByOrderID(ctx context.Context, orderID string) ([]*entity.Task, error) {
	var tasks []*entity.Task
	err := r.db.WithContext(ctx).Where("order_id = ?", orderID).Find(&tasks).Error
	return tasks, err
}

func (r *taskRepositoryImpl) GetByWaveID(ctx context.Context, waveID string) ([]*entity.Task, error) {
	var tasks []*entity.Task
	err := r.db.WithContext(ctx).Where("wave_id = ?", waveID).Find(&tasks).Error
	return tasks, err
}

func (r *taskRepositoryImpl) GetByOrderLineID(ctx context.Context, orderLineID string) ([]*entity.Task, error) {
	var tasks []*entity.Task
	err := r.db.WithContext(ctx).Where("order_line_id = ?", orderLineID).Find(&tasks).Error
	return tasks, err
}

// 统计和分析

func (r *taskRepositoryImpl) GetTaskStatistics(ctx context.Context, filter repository.TaskFilter) (*repository.TaskStatistics, error) {
	stats := &repository.TaskStatistics{
		TasksByStatus:      make(map[entity.TaskStatus]int64),
		TasksByType:        make(map[entity.TaskType]int64),
		TasksByPriority:    make(map[entity.TaskPriority]int64),
		TasksByWorkStation: make(map[string]int64),
		CreatedAt:          time.Now(),
	}

	baseQuery := r.buildFilterQuery(r.db.WithContext(ctx).Model(&entity.Task{}), filter)

	// 总任务数
	if err := baseQuery.Count(&stats.TotalTasks).Error; err != nil {
		return nil, err
	}

	// 按状态统计
	var statusStats []struct {
		Status entity.TaskStatus
		Count  int64
	}
	if err := r.db.WithContext(ctx).Model(&entity.Task{}).
		Select("status, COUNT(*) as count").
		Group("status").
		Scan(&statusStats).Error; err != nil {
		return nil, err
	}
	for _, stat := range statusStats {
		stats.TasksByStatus[stat.Status] = stat.Count
	}

	// 按类型统计
	var typeStats []struct {
		TaskType entity.TaskType
		Count    int64
	}
	if err := r.db.WithContext(ctx).Model(&entity.Task{}).
		Select("task_type, COUNT(*) as count").
		Group("task_type").
		Scan(&typeStats).Error; err != nil {
		return nil, err
	}
	for _, stat := range typeStats {
		stats.TasksByType[stat.TaskType] = stat.Count
	}

	// 超期任务
	now := time.Now()
	if err := r.db.WithContext(ctx).Model(&entity.Task{}).
		Where("due_date IS NOT NULL AND due_date < ? AND status != ?", now, entity.TaskStatusCompleted).
		Count(&stats.OverdueTasks).Error; err != nil {
		return nil, err
	}

	return stats, nil
}

func (r *taskRepositoryImpl) GetPerformanceMetrics(ctx context.Context, startTime, endTime time.Time) (*repository.PerformanceMetrics, error) {
	metrics := &repository.PerformanceMetrics{
		TimePeriod: fmt.Sprintf("%s - %s", startTime.Format("2006-01-02"), endTime.Format("2006-01-02")),
		CreatedAt:  time.Now(),
	}

	// 基础统计
	if err := r.db.WithContext(ctx).Model(&entity.Task{}).
		Where("created_at BETWEEN ? AND ?", startTime, endTime).
		Count(&metrics.TotalTasks).Error; err != nil {
		return nil, err
	}

	if err := r.db.WithContext(ctx).Model(&entity.Task{}).
		Where("created_at BETWEEN ? AND ? AND status = ?", startTime, endTime, entity.TaskStatusCompleted).
		Count(&metrics.CompletedTasks).Error; err != nil {
		return nil, err
	}

	if err := r.db.WithContext(ctx).Model(&entity.Task{}).
		Where("created_at BETWEEN ? AND ? AND status = ?", startTime, endTime, entity.TaskStatusFailed).
		Count(&metrics.FailedTasks).Error; err != nil {
		return nil, err
	}

	// 计算比率
	if metrics.TotalTasks > 0 {
		metrics.CompletionRate = float64(metrics.CompletedTasks) / float64(metrics.TotalTasks) * 100
		metrics.FailureRate = float64(metrics.FailedTasks) / float64(metrics.TotalTasks) * 100
	}

	return metrics, nil
}

func (r *taskRepositoryImpl) GetOperatorPerformance(ctx context.Context, operatorID string, startTime, endTime time.Time) (*repository.OperatorPerformance, error) {
	perf := &repository.OperatorPerformance{
		OperatorID:  operatorID,
		TimePeriod:  fmt.Sprintf("%s - %s", startTime.Format("2006-01-02"), endTime.Format("2006-01-02")),
		TasksByType: make(map[entity.TaskType]int64),
		CreatedAt:   time.Now(),
	}

	// 基础统计
	if err := r.db.WithContext(ctx).Model(&entity.Task{}).
		Where("operator_id = ? AND created_at BETWEEN ? AND ?", operatorID, startTime, endTime).
		Count(&perf.TotalTasks).Error; err != nil {
		return nil, err
	}

	return perf, nil
}

// 队列操作

func (r *taskRepositoryImpl) GetQueueByID(ctx context.Context, queueID string) (*entity.TaskQueue, error) {
	var queue entity.TaskQueue
	err := r.db.WithContext(ctx).First(&queue, "id = ?", queueID).Error
	if err != nil {
		return nil, err
	}
	return &queue, nil
}

func (r *taskRepositoryImpl) GetQueuesByWorkStation(ctx context.Context, workStation string) ([]*entity.TaskQueue, error) {
	var queues []*entity.TaskQueue
	err := r.db.WithContext(ctx).Where("work_station = ?", workStation).Find(&queues).Error
	return queues, err
}

func (r *taskRepositoryImpl) GetActiveQueues(ctx context.Context) ([]*entity.TaskQueue, error) {
	var queues []*entity.TaskQueue
	err := r.db.WithContext(ctx).Where("status = ?", entity.QueueStatusActive).Find(&queues).Error
	return queues, err
}

func (r *taskRepositoryImpl) CreateQueue(ctx context.Context, queue *entity.TaskQueue) error {
	return r.db.WithContext(ctx).Create(queue).Error
}

func (r *taskRepositoryImpl) UpdateQueue(ctx context.Context, queue *entity.TaskQueue) error {
	return r.db.WithContext(ctx).Save(queue).Error
}

func (r *taskRepositoryImpl) DeleteQueue(ctx context.Context, queueID string) error {
	return r.db.WithContext(ctx).Delete(&entity.TaskQueue{}, "id = ?", queueID).Error
}

// 执行记录操作

func (r *taskRepositoryImpl) CreateExecution(ctx context.Context, execution *entity.TaskExecution) error {
	return r.db.WithContext(ctx).Create(execution).Error
}

func (r *taskRepositoryImpl) GetExecutionsByTaskID(ctx context.Context, taskID string) ([]*entity.TaskExecution, error) {
	var executions []*entity.TaskExecution
	err := r.db.WithContext(ctx).Where("task_id = ?", taskID).Order("execution_step ASC").Find(&executions).Error
	return executions, err
}

func (r *taskRepositoryImpl) GetExecutionsByOperator(ctx context.Context, operatorID string, limit int) ([]*entity.TaskExecution, error) {
	var executions []*entity.TaskExecution
	err := r.db.WithContext(ctx).Where("operator_id = ?", operatorID).
		Order("started_at DESC").Limit(limit).Find(&executions).Error
	return executions, err
}

func (r *taskRepositoryImpl) UpdateExecution(ctx context.Context, execution *entity.TaskExecution) error {
	return r.db.WithContext(ctx).Save(execution).Error
}

// 辅助方法 - 构建过滤查询

func (r *taskRepositoryImpl) buildFilterQuery(query *gorm.DB, filter repository.TaskFilter) *gorm.DB {
	if filter.TaskType != nil {
		query = query.Where("task_type = ?", *filter.TaskType)
	}
	if filter.Status != nil {
		query = query.Where("status = ?", *filter.Status)
	}
	if filter.Priority != nil {
		query = query.Where("priority = ?", *filter.Priority)
	}
	if filter.WorkStation != nil {
		query = query.Where("work_station = ?", *filter.WorkStation)
	}
	if filter.OperatorID != nil {
		query = query.Where("operator_id = ?", *filter.OperatorID)
	}
	if filter.OrderID != nil {
		query = query.Where("order_id = ?", *filter.OrderID)
	}
	if filter.ItemCode != nil {
		query = query.Where("item_code = ?", *filter.ItemCode)
	}
	if filter.CreatedAfter != nil {
		query = query.Where("created_at >= ?", *filter.CreatedAfter)
	}
	if filter.CreatedBefore != nil {
		query = query.Where("created_at <= ?", *filter.CreatedBefore)
	}
	if filter.IsOverdue != nil && *filter.IsOverdue {
		now := time.Now()
		query = query.Where("due_date IS NOT NULL AND due_date < ? AND status != ?", now, entity.TaskStatusCompleted)
	}

	// 排序
	if filter.SortBy != "" {
		order := "ASC"
		if strings.ToUpper(filter.SortOrder) == "DESC" {
			order = "DESC"
		}
		query = query.Order(fmt.Sprintf("%s %s", filter.SortBy, order))
	} else {
		// 默认按优先级和创建时间排序
		query = query.Order("priority DESC, created_at ASC")
	}

	return query
}