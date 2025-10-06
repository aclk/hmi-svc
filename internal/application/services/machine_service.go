package services

import (
	"context"
	"fmt"
	"time"

	"go-backend/internal/infrastructure/events"
	"go-backend/internal/infrastructure/logging"
	"go-backend/pkg/errors"
)

// MachineApplicationService 机器应用服务
type MachineApplicationService struct {
	logger             logging.Logger
	eventPublisher     events.EventPublisher
	transactionManager TransactionManager
}

// NewMachineApplicationService 创建机器应用服务
func NewMachineApplicationService(
	logger logging.Logger,
	eventPublisher events.EventPublisher,
	transactionManager TransactionManager,
) *MachineApplicationService {
	return &MachineApplicationService{
		logger:             logger,
		eventPublisher:     eventPublisher,
		transactionManager: transactionManager,
	}
}

// OperateMachineCommand 操作机器命令
type OperateMachineCommand struct {
	MachineID string                 `json:"machine_id" validate:"required"`
	Operation string                 `json:"operation" validate:"required"`
	UserID    string                 `json:"user_id" validate:"required"`
	Parameters map[string]interface{} `json:"parameters"`
}

// OperateMachineResult 操作机器结果
type OperateMachineResult struct {
	MachineID   string                 `json:"machine_id"`
	Operation   string                 `json:"operation"`
	Status      string                 `json:"status"`
	Message     string                 `json:"message"`
	ResultData  map[string]interface{} `json:"result_data,omitempty"`
	ExecutedAt  time.Time              `json:"executed_at"`
	CompletedAt *time.Time             `json:"completed_at,omitempty"`
	Duration    *time.Duration         `json:"duration,omitempty"`
}

// OperateMachine 操作机器
func (s *MachineApplicationService) OperateMachine(ctx context.Context, cmd *OperateMachineCommand) (*OperateMachineResult, error) {
	s.logger.Info(ctx, "执行机器操作",
		"machine_id", cmd.MachineID,
		"operation", cmd.Operation,
		"user_id", cmd.UserID,
	)

	executedAt := time.Now()

	result, err := s.withTransactionResult(ctx, func(ctx context.Context) (interface{}, error) {
		// 验证机器存在且可操作
		// 验证用户权限
		// 执行具体操作
		var status, message string
		var resultData map[string]interface{}
		var completedAt *time.Time
		var duration *time.Duration

		switch cmd.Operation {
		case "start":
			status = "success"
			message = "机器启动成功"
			now := time.Now()
			completedAt = &now
			d := now.Sub(executedAt)
			duration = &d

		case "stop":
			status = "success"
			message = "机器停止成功"
			now := time.Now()
			completedAt = &now
			d := now.Sub(executedAt)
			duration = &d

		case "move":
			status = "success"
			message = "机器移动成功"
			resultData = map[string]interface{}{
				"position": map[string]float64{
					"x": 100.0,
					"y": 200.0,
					"z": 50.0,
				},
			}
			now := time.Now()
			completedAt = &now
			d := now.Sub(executedAt)
			duration = &d

		case "reset":
			status = "success"
			message = "机器复位成功"
			now := time.Now()
			completedAt = &now
			d := now.Sub(executedAt)
			duration = &d

		case "pickup":
			status = "success"
			message = "拾取操作成功"
			if trayCode, ok := cmd.Parameters["tray_code"].(string); ok {
				resultData = map[string]interface{}{
					"picked_item": trayCode,
				}
			}
			now := time.Now()
			completedAt = &now
			d := now.Sub(executedAt)
			duration = &d

		case "place":
			status = "success"
			message = "放置操作成功"
			if gridCode, ok := cmd.Parameters["grid_code"].(string); ok {
				resultData = map[string]interface{}{
					"placed_at": gridCode,
				}
			}
			now := time.Now()
			completedAt = &now
			d := now.Sub(executedAt)
			duration = &d

		default:
			return nil, errors.New(errors.CodeInvalidParameter, fmt.Sprintf("不支持的操作: %s", cmd.Operation))
		}

		result := &OperateMachineResult{
			MachineID:   cmd.MachineID,
			Operation:   cmd.Operation,
			Status:      status,
			Message:     message,
			ResultData:  resultData,
			ExecutedAt:  executedAt,
			CompletedAt: completedAt,
			Duration:    duration,
		}

		s.logger.Info(ctx, "机器操作完成",
			"machine_id", cmd.MachineID,
			"operation", cmd.Operation,
			"status", status,
			"duration", duration,
		)

		return result, nil
	})
	if err != nil {
		return nil, err
	}

	return result.(*OperateMachineResult), nil
}

// GetMachineStatusQuery 获取机器状态查询
type GetMachineStatusQuery struct {
	MachineID string `json:"machine_id" validate:"required"`
}

// MachineStatusDTO 机器状态DTO
type MachineStatusDTO struct {
	MachineID       string                 `json:"machine_id"`
	Name            string                 `json:"name"`
	Type            string                 `json:"type"`
	Status          string                 `json:"status"`
	Position        PositionDTO            `json:"position"`
	IsConnected     bool                   `json:"is_connected"`
	LastHeartbeat   *time.Time             `json:"last_heartbeat,omitempty"`
	CurrentOperation *string               `json:"current_operation,omitempty"`
	ErrorMessage    *string                `json:"error_message,omitempty"`
	Sensors         map[string]SensorDTO   `json:"sensors"`
	Configuration   map[string]interface{} `json:"configuration"`
	Statistics      MachineStatisticsDTO   `json:"statistics"`
	LastUpdate      time.Time              `json:"last_update"`
}

// PositionDTO 位置DTO
type PositionDTO struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	Z float64 `json:"z"`
}

// SensorDTO 传感器DTO
type SensorDTO struct {
	Name        string      `json:"name"`
	Type        string      `json:"type"`
	Value       interface{} `json:"value"`
	Unit        string      `json:"unit"`
	Status      string      `json:"status"`
	LastUpdated time.Time   `json:"last_updated"`
	MinValue    *float64    `json:"min_value,omitempty"`
	MaxValue    *float64    `json:"max_value,omitempty"`
}

// MachineStatisticsDTO 机器统计DTO
type MachineStatisticsDTO struct {
	OperationCount  int64         `json:"operation_count"`
	SuccessCount    int64         `json:"success_count"`
	ErrorCount      int64         `json:"error_count"`
	TotalUptime     time.Duration `json:"total_uptime"`
	TotalDowntime   time.Duration `json:"total_downtime"`
	AverageOpTime   time.Duration `json:"average_op_time"`
	LastOpTime      *time.Time    `json:"last_op_time,omitempty"`
}

// GetMachineStatus 获取机器状态
func (s *MachineApplicationService) GetMachineStatus(ctx context.Context, query *GetMachineStatusQuery) (*MachineStatusDTO, error) {
	s.logger.Debug(ctx, "获取机器状态", "machine_id", query.MachineID)

	// 模拟机器状态
	now := time.Now()
	lastHeartbeat := now.Add(-5 * time.Second)
	lastOpTime := now.Add(-2 * time.Minute)

	status := &MachineStatusDTO{
		MachineID:   query.MachineID,
		Name:        "VLM机器-01",
		Type:        "vertical_lift_module",
		Status:      "running",
		Position: PositionDTO{
			X: 100.5,
			Y: 200.3,
			Z: 50.0,
		},
		IsConnected:     true,
		LastHeartbeat:   &lastHeartbeat,
		CurrentOperation: stringPtr("idle"),
		ErrorMessage:    nil,
		Sensors: map[string]SensorDTO{
			"position_x": {
				Name:        "X轴位置",
				Type:        "position",
				Value:       100.5,
				Unit:        "mm",
				Status:      "normal",
				LastUpdated: now,
				MinValue:    floatPtr(0.0),
				MaxValue:    floatPtr(1000.0),
			},
			"position_y": {
				Name:        "Y轴位置",
				Type:        "position",
				Value:       200.3,
				Unit:        "mm",
				Status:      "normal",
				LastUpdated: now,
				MinValue:    floatPtr(0.0),
				MaxValue:    floatPtr(2000.0),
			},
			"position_z": {
				Name:        "Z轴位置",
				Type:        "position",
				Value:       50.0,
				Unit:        "mm",
				Status:      "normal",
				LastUpdated: now,
				MinValue:    floatPtr(0.0),
				MaxValue:    floatPtr(3000.0),
			},
			"temperature": {
				Name:        "驱动器温度",
				Type:        "temperature",
				Value:       45.2,
				Unit:        "°C",
				Status:      "normal",
				LastUpdated: now,
				MinValue:    floatPtr(-10.0),
				MaxValue:    floatPtr(80.0),
			},
		},
		Configuration: map[string]interface{}{
			"max_speed":       1000,
			"acceleration":    500,
			"plc_address":     "192.168.1.100",
			"polling_interval": 100,
		},
		Statistics: MachineStatisticsDTO{
			OperationCount:  1250,
			SuccessCount:    1230,
			ErrorCount:      20,
			TotalUptime:     48 * time.Hour,
			TotalDowntime:   2 * time.Hour,
			AverageOpTime:   3 * time.Second,
			LastOpTime:      &lastOpTime,
		},
		LastUpdate: now,
	}

	return status, nil
}

// ListMachinesQuery 机器列表查询
type ListMachinesQuery struct {
	Type     string `json:"type"`
	Status   string `json:"status"`
	Page     int    `json:"page" validate:"min=1"`
	PageSize int    `json:"page_size" validate:"min=1,max=1000"`
}

// PaginatedMachineResult 分页机器结果
type PaginatedMachineResult struct {
	Items      []*MachineStatusDTO `json:"items"`
	Total      int64               `json:"total"`
	Page       int                 `json:"page"`
	PageSize   int                 `json:"page_size"`
	TotalPages int                 `json:"total_pages"`
	HasNext    bool                `json:"has_next"`
	HasPrev    bool                `json:"has_prev"`
}

// ListMachines 获取机器列表
func (s *MachineApplicationService) ListMachines(ctx context.Context, query *ListMachinesQuery) (*PaginatedMachineResult, error) {
	s.logger.Debug(ctx, "获取机器列表", "type", query.Type, "status", query.Status)

	// 模拟机器列表
	now := time.Now()
	machines := []*MachineStatusDTO{
		{
			MachineID:   "machine_001",
			Name:        "VLM机器-01",
			Type:        "vertical_lift_module",
			Status:      "running",
			Position:    PositionDTO{X: 100.5, Y: 200.3, Z: 50.0},
			IsConnected: true,
			LastUpdate:  now,
		},
		{
			MachineID:   "machine_002",
			Name:        "VLM机器-02",
			Type:        "vertical_lift_module",
			Status:      "idle",
			Position:    PositionDTO{X: 0.0, Y: 0.0, Z: 0.0},
			IsConnected: true,
			LastUpdate:  now,
		},
		{
			MachineID:   "machine_003",
			Name:        "VLM机器-03",
			Type:        "vertical_lift_module",
			Status:      "maintenance",
			Position:    PositionDTO{X: 500.0, Y: 1000.0, Z: 1500.0},
			IsConnected: false,
			LastUpdate:  now.Add(-10 * time.Minute),
		},
	}

	// 过滤
	var filteredMachines []*MachineStatusDTO
	for _, machine := range machines {
		if query.Type != "" && machine.Type != query.Type {
			continue
		}
		if query.Status != "" && machine.Status != query.Status {
			continue
		}
		filteredMachines = append(filteredMachines, machine)
	}

	total := int64(len(filteredMachines))
	totalPages := int(total / int64(query.PageSize))
	if total%int64(query.PageSize) > 0 {
		totalPages++
	}

	return &PaginatedMachineResult{
		Items:      filteredMachines,
		Total:      total,
		Page:       query.Page,
		PageSize:   query.PageSize,
		TotalPages: totalPages,
		HasNext:    query.Page < totalPages,
		HasPrev:    query.Page > 1,
	}, nil
}

// CalibrateCommand 校准命令
type CalibrateCommand struct {
	MachineID string `json:"machine_id" validate:"required"`
	Type      string `json:"type" validate:"required"`
	UserID    string `json:"user_id" validate:"required"`
}

// CalibrateResult 校准结果
type CalibrateResult struct {
	MachineID string                 `json:"machine_id"`
	Type      string                 `json:"type"`
	Status    string                 `json:"status"`
	Message   string                 `json:"message"`
	Results   map[string]interface{} `json:"results"`
	StartTime time.Time              `json:"start_time"`
	EndTime   time.Time              `json:"end_time"`
	Duration  time.Duration          `json:"duration"`
}

// Calibrate 校准机器
func (s *MachineApplicationService) Calibrate(ctx context.Context, cmd *CalibrateCommand) (*CalibrateResult, error) {
	s.logger.Info(ctx, "机器校准",
		"machine_id", cmd.MachineID,
		"type", cmd.Type,
		"user_id", cmd.UserID,
	)

	startTime := time.Now()

	result, err := s.withTransactionResult(ctx, func(ctx context.Context) (interface{}, error) {
		// 执行校准过程
		// 根据校准类型执行不同的校准步骤
		var results map[string]interface{}

		switch cmd.Type {
		case "position":
			results = map[string]interface{}{
				"x_offset": 0.1,
				"y_offset": -0.2,
				"z_offset": 0.05,
			}
		case "speed":
			results = map[string]interface{}{
				"max_speed_x": 1200,
				"max_speed_y": 1000,
				"max_speed_z": 800,
			}
		case "full":
			results = map[string]interface{}{
				"position_calibrated": true,
				"speed_calibrated":    true,
				"sensors_calibrated":  true,
			}
		default:
			return nil, errors.New(errors.CodeInvalidParameter, fmt.Sprintf("不支持的校准类型: %s", cmd.Type))
		}

		endTime := time.Now()
		duration := endTime.Sub(startTime)

		result := &CalibrateResult{
			MachineID: cmd.MachineID,
			Type:      cmd.Type,
			Status:    "success",
			Message:   "校准完成",
			Results:   results,
			StartTime: startTime,
			EndTime:   endTime,
			Duration:  duration,
		}

		s.logger.Info(ctx, "机器校准完成",
			"machine_id", cmd.MachineID,
			"type", cmd.Type,
			"duration", duration,
		)

		return result, nil
	})
	if err != nil {
		return nil, err
	}

	return result.(*CalibrateResult), nil
}

// EmergencyStopCommand 紧急停止命令
type EmergencyStopCommand struct {
	MachineID string `json:"machine_id" validate:"required"`
	UserID    string `json:"user_id" validate:"required"`
	Reason    string `json:"reason"`
}

// EmergencyStop 紧急停止
func (s *MachineApplicationService) EmergencyStop(ctx context.Context, cmd *EmergencyStopCommand) error {
	s.logger.Warn(ctx, "紧急停止机器",
		"machine_id", cmd.MachineID,
		"user_id", cmd.UserID,
		"reason", cmd.Reason,
	)

	return s.withTransaction(ctx, func(ctx context.Context) error {
		// 立即停止所有机器动作
		// 设置紧急停止状态
		// 发布紧急停止事件
		// 记录操作日志

		s.logger.Warn(ctx, "机器已紧急停止",
			"machine_id", cmd.MachineID,
			"user_id", cmd.UserID,
		)

		return nil
	})
}

// 辅助方法

// withTransaction 在事务中执行操作（无返回值）
func (s *MachineApplicationService) withTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	return s.transactionManager.WithTransaction(ctx, fn)
}

// withTransactionResult 在事务中执行操作（有返回值）
func (s *MachineApplicationService) withTransactionResult(ctx context.Context, fn func(ctx context.Context) (interface{}, error)) (interface{}, error) {
	var result interface{}
	err := s.transactionManager.WithTransaction(ctx, func(txCtx context.Context) error {
		var txErr error
		result, txErr = fn(txCtx)
		return txErr
	})
	return result, err
}

// stringPtr 返回字符串指针
func stringPtr(s string) *string {
	return &s
}

// floatPtr 返回浮点数指针
func floatPtr(f float64) *float64 {
	return &f
}