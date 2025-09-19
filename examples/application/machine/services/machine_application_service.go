package services

import (
	"context"
	"fmt"
	"time"

	"go-backend/examples/domain/machine/entities"
	"go-backend/examples/domain/machine/repositories"
	"go-backend/examples/domain/machine/services"
	"go-backend/examples/domain/machine/values"
	"go-backend/internal/shared/types"
	"go-backend/pkg/errors"
)

// MachineApplicationService 机器应用服务
// 负责协调领域对象和外部服务，实现具体的业务用例
type MachineApplicationService struct {
	machineRepo       repositories.MachineRepository
	configRepo        repositories.MachineConfigRepository
	sensorRepo        repositories.MachineSensorRepository
	eventRepo         repositories.MachineEventRepository
	domainService     *services.MachineDomainService
	eventPublisher    EventPublisher
	logger            Logger
	transactionManager TransactionManager
}

// EventPublisher 事件发布器接口
type EventPublisher interface {
	PublishEvent(ctx context.Context, event types.DomainEvent) error
	PublishEvents(ctx context.Context, events []types.DomainEvent) error
}

// Logger 日志记录器接口
type Logger interface {
	Info(ctx context.Context, msg string, fields ...interface{})
	Error(ctx context.Context, msg string, err error, fields ...interface{})
	Debug(ctx context.Context, msg string, fields ...interface{})
}

// TransactionManager 事务管理器接口
type TransactionManager interface {
	WithTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}

// NewMachineApplicationService 创建机器应用服务
func NewMachineApplicationService(
	machineRepo repositories.MachineRepository,
	configRepo repositories.MachineConfigRepository,
	sensorRepo repositories.MachineSensorRepository,
	eventRepo repositories.MachineEventRepository,
	domainService *services.MachineDomainService,
	eventPublisher EventPublisher,
	logger Logger,
	transactionManager TransactionManager,
) *MachineApplicationService {
	return &MachineApplicationService{
		machineRepo:        machineRepo,
		configRepo:         configRepo,
		sensorRepo:         sensorRepo,
		eventRepo:          eventRepo,
		domainService:      domainService,
		eventPublisher:     eventPublisher,
		logger:             logger,
		transactionManager: transactionManager,
	}
}

// CreateMachineCommand 创建机器命令
type CreateMachineCommand struct {
	ID          string `json:"id" validate:"required"`
	Name        string `json:"name" validate:"required"`
	Type        string `json:"type" validate:"required"`
	Location    string `json:"location" validate:"required"`
	Config      *CreateMachineConfigCommand `json:"config,omitempty"`
}

// CreateMachineConfigCommand 创建机器配置命令
type CreateMachineConfigCommand struct {
	PLCAddress      string            `json:"plc_address" validate:"required"`
	Port            int               `json:"port" validate:"required,min=1,max=65535"`
	Protocol        string            `json:"protocol" validate:"required"`
	Tags            map[string]string `json:"tags"`
	PollingInterval int               `json:"polling_interval" validate:"min=100"`
	Timeout         int               `json:"timeout" validate:"min=1000"`
	MaxRetries      int               `json:"max_retries" validate:"min=0,max=10"`
}

// CreateMachine 创建机器
func (s *MachineApplicationService) CreateMachine(ctx context.Context, cmd *CreateMachineCommand) (*MachineDTO, error) {
	s.logger.Info(ctx, "创建机器", "id", cmd.ID, "name", cmd.Name, "type", cmd.Type)

	// 创建值对象
	machineID, err := values.NewMachineID(cmd.ID)
	if err != nil {
		return nil, errors.NewValidationError("invalid machine ID", err)
	}

	machineName, err := values.NewMachineName(cmd.Name)
	if err != nil {
		return nil, errors.NewValidationError("invalid machine name", err)
	}

	machineType, err := values.NewMachineType(cmd.Type)
	if err != nil {
		return nil, errors.NewValidationError("invalid machine type", err)
	}

	location, err := values.NewLocation(cmd.Location)
	if err != nil {
		return nil, errors.NewValidationError("invalid location", err)
	}

	return s.withTransaction(ctx, func(ctx context.Context) (*MachineDTO, error) {
		// 检查机器是否已存在
		if existing, _ := s.machineRepo.FindByID(ctx, machineID); existing != nil {
			return nil, errors.NewBusinessError("MACHINE_ALREADY_EXISTS", "Machine already exists", nil)
		}

		// 创建机器实体
		machine, err := entities.NewMachine(machineID, machineName, machineType, location)
		if err != nil {
			return nil, errors.NewDomainError("failed to create machine", err)
		}

		// 保存机器
		if err := s.machineRepo.Save(ctx, machine); err != nil {
			return nil, errors.NewInfrastructureError("failed to save machine", err)
		}

		// 如果有配置，保存配置
		if cmd.Config != nil {
			config := &entities.MachineConfig{
				PLCAddress:      cmd.Config.PLCAddress,
				Port:            cmd.Config.Port,
				Protocol:        cmd.Config.Protocol,
				Tags:            cmd.Config.Tags,
				PollingInterval: time.Duration(cmd.Config.PollingInterval) * time.Millisecond,
				Timeout:         time.Duration(cmd.Config.Timeout) * time.Millisecond,
				MaxRetries:      cmd.Config.MaxRetries,
			}

			// 验证配置
			if err := s.domainService.ValidateMachineConfiguration(machineType, config); err != nil {
				return nil, errors.NewValidationError("invalid machine configuration", err)
			}

			// 更新机器配置
			if err := machine.UpdateConfig(config); err != nil {
				return nil, errors.NewDomainError("failed to update machine config", err)
			}

			// 保存配置
			if err := s.configRepo.SaveConfig(ctx, machineID, config); err != nil {
				return nil, errors.NewInfrastructureError("failed to save machine config", err)
			}

			// 更新机器
			if err := s.machineRepo.Update(ctx, machine); err != nil {
				return nil, errors.NewInfrastructureError("failed to update machine", err)
			}
		}

		// 发布领域事件
		if err := s.publishDomainEvents(ctx, machine); err != nil {
			s.logger.Error(ctx, "failed to publish domain events", err, "machineID", machineID.String())
		}

		s.logger.Info(ctx, "机器创建成功", "id", machineID.String())
		return s.machineToDTO(machine), nil
	})
}

// StartMachineCommand 启动机器命令
type StartMachineCommand struct {
	MachineID string `json:"machine_id" validate:"required"`
}

// StartMachine 启动机器
func (s *MachineApplicationService) StartMachine(ctx context.Context, cmd *StartMachineCommand) error {
	s.logger.Info(ctx, "启动机器", "id", cmd.MachineID)

	machineID, err := values.NewMachineID(cmd.MachineID)
	if err != nil {
		return errors.NewValidationError("invalid machine ID", err)
	}

	return s.withTransaction(ctx, func(ctx context.Context) error {
		// 获取机器
		machine, err := s.machineRepo.FindByID(ctx, machineID)
		if err != nil {
			return errors.NewNotFoundError("machine not found", err)
		}

		// 启动机器
		if err := machine.Start(); err != nil {
			return errors.NewDomainError("failed to start machine", err)
		}

		// 保存机器状态
		if err := s.machineRepo.Update(ctx, machine); err != nil {
			return errors.NewInfrastructureError("failed to update machine", err)
		}

		// 发布领域事件
		if err := s.publishDomainEvents(ctx, machine); err != nil {
			s.logger.Error(ctx, "failed to publish domain events", err, "machineID", machineID.String())
		}

		s.logger.Info(ctx, "机器启动成功", "id", machineID.String())
		return nil
	})
}

// MoveMachineCommand 移动机器命令
type MoveMachineCommand struct {
	MachineID string  `json:"machine_id" validate:"required"`
	X         float64 `json:"x"`
	Y         float64 `json:"y"`
	Z         float64 `json:"z"`
}

// MoveMachine 移动机器
func (s *MachineApplicationService) MoveMachine(ctx context.Context, cmd *MoveMachineCommand) (*MoveResult, error) {
	s.logger.Info(ctx, "移动机器", "id", cmd.MachineID, "x", cmd.X, "y", cmd.Y, "z", cmd.Z)

	machineID, err := values.NewMachineID(cmd.MachineID)
	if err != nil {
		return nil, errors.NewValidationError("invalid machine ID", err)
	}

	targetPosition := values.NewPosition(cmd.X, cmd.Y, cmd.Z)

	return s.withTransaction(ctx, func(ctx context.Context) (*MoveResult, error) {
		// 获取机器
		machine, err := s.machineRepo.FindByID(ctx, machineID)
		if err != nil {
			return nil, errors.NewNotFoundError("machine not found", err)
		}

		// 计算最优路径
		path, err := s.domainService.CalculateOptimalPath(machine, targetPosition)
		if err != nil {
			return nil, errors.NewDomainError("failed to calculate path", err)
		}

		// 估算操作时间
		estimatedTime, err := s.domainService.EstimateOperationTime(machine, "move", targetPosition)
		if err != nil {
			return nil, errors.NewDomainError("failed to estimate operation time", err)
		}

		// 移动机器
		if err := machine.MoveTo(targetPosition); err != nil {
			return nil, errors.NewDomainError("failed to move machine", err)
		}

		// 保存机器状态
		if err := s.machineRepo.Update(ctx, machine); err != nil {
			return nil, errors.NewInfrastructureError("failed to update machine", err)
		}

		// 发布领域事件
		if err := s.publishDomainEvents(ctx, machine); err != nil {
			s.logger.Error(ctx, "failed to publish domain events", err, "machineID", machineID.String())
		}

		result := &MoveResult{
			Path:          path,
			EstimatedTime: estimatedTime,
			ActualTime:    0, // 实际时间需要在移动完成后更新
		}

		s.logger.Info(ctx, "机器移动成功", "id", machineID.String(), "estimatedTime", estimatedTime)
		return result, nil
	})
}

// UpdateSensorCommand 更新传感器命令
type UpdateSensorCommand struct {
	MachineID  string      `json:"machine_id" validate:"required"`
	SensorName string      `json:"sensor_name" validate:"required"`
	Value      interface{} `json:"value" validate:"required"`
	Unit       string      `json:"unit"`
}

// UpdateSensor 更新传感器数据
func (s *MachineApplicationService) UpdateSensor(ctx context.Context, cmd *UpdateSensorCommand) error {
	machineID, err := values.NewMachineID(cmd.MachineID)
	if err != nil {
		return errors.NewValidationError("invalid machine ID", err)
	}

	return s.withTransaction(ctx, func(ctx context.Context) error {
		// 获取机器
		machine, err := s.machineRepo.FindByID(ctx, machineID)
		if err != nil {
			return errors.NewNotFoundError("machine not found", err)
		}

		// 更新传感器数据
		if err := machine.UpdateSensor(cmd.SensorName, cmd.Value, cmd.Unit); err != nil {
			return errors.NewDomainError("failed to update sensor", err)
		}

		// 保存传感器数据
		if err := s.sensorRepo.UpdateSensorData(ctx, machineID, cmd.SensorName, cmd.Value, cmd.Unit); err != nil {
			return errors.NewInfrastructureError("failed to save sensor data", err)
		}

		// 发布领域事件
		if err := s.publishDomainEvents(ctx, machine); err != nil {
			s.logger.Error(ctx, "failed to publish domain events", err, "machineID", machineID.String())
		}

		return nil
	})
}

// GetMachineQuery 获取机器查询
type GetMachineQuery struct {
	MachineID string `json:"machine_id" validate:"required"`
}

// GetMachine 获取机器
func (s *MachineApplicationService) GetMachine(ctx context.Context, query *GetMachineQuery) (*MachineDTO, error) {
	machineID, err := values.NewMachineID(query.MachineID)
	if err != nil {
		return nil, errors.NewValidationError("invalid machine ID", err)
	}

	machine, err := s.machineRepo.FindByID(ctx, machineID)
	if err != nil {
		return nil, errors.NewNotFoundError("machine not found", err)
	}

	return s.machineToDTO(machine), nil
}

// ListMachinesQuery 机器列表查询
type ListMachinesQuery struct {
	Types     []string `json:"types"`
	Statuses  []string `json:"statuses"`
	Locations []string `json:"locations"`
	Page      int      `json:"page" validate:"min=1"`
	PageSize  int      `json:"page_size" validate:"min=1,max=1000"`
}

// ListMachines 获取机器列表
func (s *MachineApplicationService) ListMachines(ctx context.Context, query *ListMachinesQuery) (*PaginatedMachineResult, error) {
	criteria := &repositories.MachineSearchCriteria{}

	// 转换查询条件
	if len(query.Types) > 0 {
		for _, typeStr := range query.Types {
			if machineType, err := values.NewMachineType(typeStr); err == nil {
				criteria.Types = append(criteria.Types, machineType)
			}
		}
	}

	if len(query.Statuses) > 0 {
		for _, statusStr := range query.Statuses {
			if status, err := values.NewMachineStatus(statusStr); err == nil {
				criteria.Statuses = append(criteria.Statuses, status)
			}
		}
	}

	if len(query.Locations) > 0 {
		for _, locationStr := range query.Locations {
			if location, err := values.NewLocation(locationStr); err == nil {
				criteria.Locations = append(criteria.Locations, location)
			}
		}
	}

	pagination := &repositories.PaginationParams{
		Page:     query.Page,
		PageSize: query.PageSize,
	}

	result, err := s.machineRepo.FindWithPagination(ctx, criteria, pagination)
	if err != nil {
		return nil, errors.NewInfrastructureError("failed to query machines", err)
	}

	// 转换为DTO
	dtos := make([]*MachineDTO, len(result.Items))
	for i, machine := range result.Items {
		dtos[i] = s.machineToDTO(machine)
	}

	return &PaginatedMachineResult{
		Items:      dtos,
		Total:      result.Total,
		Page:       result.Page,
		PageSize:   result.PageSize,
		TotalPages: result.TotalPages,
		HasNext:    result.HasNext,
		HasPrev:    result.HasPrev,
	}, nil
}

// 辅助方法

// withTransaction 在事务中执行操作
func (s *MachineApplicationService) withTransaction(ctx context.Context, fn func(ctx context.Context) (*MachineDTO, error)) (*MachineDTO, error) {
	var result *MachineDTO
	err := s.transactionManager.WithTransaction(ctx, func(txCtx context.Context) error {
		var txErr error
		result, txErr = fn(txCtx)
		return txErr
	})
	return result, err
}

// publishDomainEvents 发布领域事件
func (s *MachineApplicationService) publishDomainEvents(ctx context.Context, machine *entities.Machine) error {
	events := machine.DomainEvents()
	if len(events) == 0 {
		return nil
	}

	// 保存事件到事件存储
	if err := s.eventRepo.SaveEvents(ctx, events); err != nil {
		return fmt.Errorf("failed to save events: %w", err)
	}

	// 发布事件到消息队列
	if err := s.eventPublisher.PublishEvents(ctx, events); err != nil {
		return fmt.Errorf("failed to publish events: %w", err)
	}

	// 清除已发布的事件
	machine.ClearDomainEvents()

	return nil
}

// machineToDTO 转换机器实体为DTO
func (s *MachineApplicationService) machineToDTO(machine *entities.Machine) *MachineDTO {
	dto := &MachineDTO{
		ID          machine.GetID().String(),
		Name        machine.GetName().String(),
		Type        machine.GetType().String(),
		Location    machine.GetLocation().String(),
		Status      machine.GetStatus().String(),
		Position:    PositionDTO{
			X: machine.GetPosition().X(),
			Y: machine.GetPosition().Y(),
			Z: machine.GetPosition().Z(),
		},
		Version:   machine.Version(),
		CreatedAt: machine.GetCreatedAt().Unix(),
		UpdatedAt: machine.GetUpdatedAt().Unix(),
	}

	if config := machine.GetConfig(); config != nil {
		dto.Config = &MachineConfigDTO{
			PLCAddress:      config.PLCAddress,
			Port:            config.Port,
			Protocol:        config.Protocol,
			Tags:            config.Tags,
			PollingInterval: int(config.PollingInterval.Milliseconds()),
			Timeout:         int(config.Timeout.Milliseconds()),
			MaxRetries:      config.MaxRetries,
		}
	}

	sensors := machine.GetSensors()
	if len(sensors) > 0 {
		dto.Sensors = make(map[string]*SensorDTO)
		for name, sensor := range sensors {
			dto.Sensors[name] = &SensorDTO{
				Name:        sensor.Name,
				Type:        sensor.Type,
				Value:       sensor.Value,
				Unit:        sensor.Unit,
				LastUpdated: sensor.LastUpdated.Unix(),
				Status:      sensor.Status,
			}
		}
	}

	return dto
}

// DTO定义

// MachineDTO 机器数据传输对象
type MachineDTO struct {
	ID        string                 `json:"id"`
	Name      string                 `json:"name"`
	Type      string                 `json:"type"`
	Location  string                 `json:"location"`
	Status    string                 `json:"status"`
	Position  PositionDTO            `json:"position"`
	Config    *MachineConfigDTO      `json:"config,omitempty"`
	Sensors   map[string]*SensorDTO  `json:"sensors,omitempty"`
	Version   int                    `json:"version"`
	CreatedAt int64                  `json:"created_at"`
	UpdatedAt int64                  `json:"updated_at"`
}

// PositionDTO 位置数据传输对象
type PositionDTO struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	Z float64 `json:"z"`
}

// MachineConfigDTO 机器配置数据传输对象
type MachineConfigDTO struct {
	PLCAddress      string            `json:"plc_address"`
	Port            int               `json:"port"`
	Protocol        string            `json:"protocol"`
	Tags            map[string]string `json:"tags"`
	PollingInterval int               `json:"polling_interval"`
	Timeout         int               `json:"timeout"`
	MaxRetries      int               `json:"max_retries"`
}

// SensorDTO 传感器数据传输对象
type SensorDTO struct {
	Name        string      `json:"name"`
	Type        string      `json:"type"`
	Value       interface{} `json:"value"`
	Unit        string      `json:"unit"`
	LastUpdated int64       `json:"last_updated"`
	Status      string      `json:"status"`
}

// MoveResult 移动结果
type MoveResult struct {
	Path          []values.Position `json:"path"`
	EstimatedTime time.Duration     `json:"estimated_time"`
	ActualTime    time.Duration     `json:"actual_time"`
}

// PaginatedMachineResult 分页机器结果
type PaginatedMachineResult struct {
	Items      []*MachineDTO `json:"items"`
	Total      int64         `json:"total"`
	Page       int           `json:"page"`
	PageSize   int           `json:"page_size"`
	TotalPages int           `json:"total_pages"`
	HasNext    bool          `json:"has_next"`
	HasPrev    bool          `json:"has_prev"`
}