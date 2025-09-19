package services

import (
	"fmt"
	"time"

	"go-backend/examples/domain/machine/entities"
	"go-backend/examples/domain/machine/values"
)

// MachineDomainService 机器领域服务
// 负责处理复杂的业务逻辑，涉及多个聚合或需要外部服务的操作
type MachineDomainService struct {
	positionValidator PositionValidator
	configValidator   ConfigValidator
}

// PositionValidator 位置验证器接口
type PositionValidator interface {
	ValidatePosition(machineType values.MachineType, position values.Position) error
	IsPositionSafe(machineType values.MachineType, position values.Position) bool
	GetSafetyConstraints(machineType values.MachineType) SafetyConstraints
}

// ConfigValidator 配置验证器接口
type ConfigValidator interface {
	ValidateConfig(machineType values.MachineType, config *entities.MachineConfig) error
	GetDefaultConfig(machineType values.MachineType) *entities.MachineConfig
}

// SafetyConstraints 安全约束
type SafetyConstraints struct {
	MinX, MaxX float64
	MinY, MaxY float64
	MinZ, MaxZ float64
}

// NewMachineDomainService 创建机器领域服务
func NewMachineDomainService(
	positionValidator PositionValidator,
	configValidator ConfigValidator,
) *MachineDomainService {
	return &MachineDomainService{
		positionValidator: positionValidator,
		configValidator:   configValidator,
	}
}

// CanMachinesOperate 检查多台机器是否可以同时操作
func (s *MachineDomainService) CanMachinesOperate(machines []*entities.Machine) error {
	runningMachines := make([]*entities.Machine, 0)

	for _, machine := range machines {
		if machine.GetStatus() == values.MachineStatusRunning {
			runningMachines = append(runningMachines, machine)
		}
	}

	// 检查运行机器之间是否有位置冲突
	if err := s.checkPositionConflicts(runningMachines); err != nil {
		return err
	}

	// 检查是否有资源竞争
	if err := s.checkResourceConflicts(runningMachines); err != nil {
		return err
	}

	return nil
}

// ValidateMachineConfiguration 验证机器配置
func (s *MachineDomainService) ValidateMachineConfiguration(
	machineType values.MachineType,
	config *entities.MachineConfig,
) error {
	return s.configValidator.ValidateConfig(machineType, config)
}

// CalculateOptimalPath 计算最优路径
func (s *MachineDomainService) CalculateOptimalPath(
	machine *entities.Machine,
	targetPosition values.Position,
) ([]values.Position, error) {
	if !machine.CanOperate() {
		return nil, fmt.Errorf("machine cannot operate")
	}

	// 验证目标位置
	if err := s.positionValidator.ValidatePosition(machine.GetType(), targetPosition); err != nil {
		return nil, err
	}

	currentPosition := machine.GetPosition()

	// 根据机器类型计算路径
	switch machine.GetType() {
	case values.MachineTypeVerticalLift:
		return s.calculateVerticalLiftPath(currentPosition, targetPosition), nil
	case values.MachineTypeHorizontalCarousel:
		return s.calculateCarouselPath(currentPosition, targetPosition), nil
	case values.MachineTypeConveyor:
		return s.calculateConveyorPath(currentPosition, targetPosition), nil
	case values.MachineTypeRobot:
		return s.calculateRobotPath(currentPosition, targetPosition), nil
	default:
		return nil, fmt.Errorf("unsupported machine type: %s", machine.GetType().String())
	}
}

// EstimateOperationTime 估算操作时间
func (s *MachineDomainService) EstimateOperationTime(
	machine *entities.Machine,
	operation string,
	targetPosition values.Position,
) (time.Duration, error) {
	if !machine.CanOperate() {
		return 0, fmt.Errorf("machine cannot operate")
	}

	currentPosition := machine.GetPosition()
	distance := currentPosition.DistanceTo(targetPosition)

	// 根据机器类型和操作计算时间
	switch machine.GetType() {
	case values.MachineTypeVerticalLift:
		return s.estimateVerticalLiftTime(distance, operation), nil
	case values.MachineTypeHorizontalCarousel:
		return s.estimateCarouselTime(distance, operation), nil
	case values.MachineTypeConveyor:
		return s.estimateConveyorTime(distance, operation), nil
	case values.MachineTypeRobot:
		return s.estimateRobotTime(distance, operation), nil
	default:
		return 0, fmt.Errorf("unsupported machine type: %s", machine.GetType().String())
	}
}

// checkPositionConflicts 检查位置冲突
func (s *MachineDomainService) checkPositionConflicts(machines []*entities.Machine) error {
	for i, machine1 := range machines {
		for j, machine2 := range machines {
			if i >= j {
				continue
			}

			distance := machine1.GetPosition().DistanceTo(machine2.GetPosition())
			minDistance := s.getMinSafeDistance(machine1.GetType(), machine2.GetType())

			if distance < minDistance {
				return fmt.Errorf("position conflict between machines %s and %s",
					machine1.GetID().String(), machine2.GetID().String())
			}
		}
	}
	return nil
}

// checkResourceConflicts 检查资源冲突
func (s *MachineDomainService) checkResourceConflicts(machines []*entities.Machine) error {
	// 检查PLC地址冲突
	plcAddresses := make(map[string]string)
	for _, machine := range machines {
		if config := machine.GetConfig(); config != nil {
			if existingMachine, exists := plcAddresses[config.PLCAddress]; exists {
				return fmt.Errorf("PLC address conflict: %s used by both %s and %s",
					config.PLCAddress, existingMachine, machine.GetID().String())
			}
			plcAddresses[config.PLCAddress] = machine.GetID().String()
		}
	}
	return nil
}

// calculateVerticalLiftPath 计算垂直升降机路径
func (s *MachineDomainService) calculateVerticalLiftPath(current, target values.Position) []values.Position {
	path := make([]values.Position, 0)

	// 垂直升降机只在Z轴移动
	path = append(path, current)
	path = append(path, values.NewPosition(current.X(), current.Y(), target.Z()))

	return path
}

// calculateCarouselPath 计算旋转架路径
func (s *MachineDomainService) calculateCarouselPath(current, target values.Position) []values.Position {
	path := make([]values.Position, 0)

	// 水平旋转架在X-Y平面移动
	path = append(path, current)
	path = append(path, values.NewPosition(target.X(), target.Y(), current.Z()))

	return path
}

// calculateConveyorPath 计算传送带路径
func (s *MachineDomainService) calculateConveyorPath(current, target values.Position) []values.Position {
	path := make([]values.Position, 0)

	// 传送带通常是直线移动
	path = append(path, current)
	path = append(path, target)

	return path
}

// calculateRobotPath 计算机器人路径
func (s *MachineDomainService) calculateRobotPath(current, target values.Position) []values.Position {
	path := make([]values.Position, 0)

	// 机器人可以任意移动，使用简单的三步路径
	path = append(path, current)
	path = append(path, values.NewPosition(target.X(), current.Y(), current.Z()))
	path = append(path, values.NewPosition(target.X(), target.Y(), current.Z()))
	path = append(path, target)

	return path
}

// estimateVerticalLiftTime 估算垂直升降机操作时间
func (s *MachineDomainService) estimateVerticalLiftTime(distance float64, operation string) time.Duration {
	baseTime := time.Duration(distance/10) * time.Second // 10单位/秒

	switch operation {
	case "move":
		return baseTime
	case "pick":
		return baseTime + 5*time.Second
	case "place":
		return baseTime + 3*time.Second
	default:
		return baseTime
	}
}

// estimateCarouselTime 估算旋转架操作时间
func (s *MachineDomainService) estimateCarouselTime(distance float64, operation string) time.Duration {
	baseTime := time.Duration(distance/15) * time.Second // 15单位/秒

	switch operation {
	case "rotate":
		return baseTime
	case "pick":
		return baseTime + 4*time.Second
	case "place":
		return baseTime + 2*time.Second
	default:
		return baseTime
	}
}

// estimateConveyorTime 估算传送带操作时间
func (s *MachineDomainService) estimateConveyorTime(distance float64, operation string) time.Duration {
	baseTime := time.Duration(distance/20) * time.Second // 20单位/秒

	switch operation {
	case "transport":
		return baseTime
	case "load":
		return baseTime + 2*time.Second
	case "unload":
		return baseTime + 1*time.Second
	default:
		return baseTime
	}
}

// estimateRobotTime 估算机器人操作时间
func (s *MachineDomainService) estimateRobotTime(distance float64, operation string) time.Duration {
	baseTime := time.Duration(distance/8) * time.Second // 8单位/秒

	switch operation {
	case "move":
		return baseTime
	case "pick":
		return baseTime + 6*time.Second
	case "place":
		return baseTime + 4*time.Second
	default:
		return baseTime
	}
}

// getMinSafeDistance 获取最小安全距离
func (s *MachineDomainService) getMinSafeDistance(type1, type2 values.MachineType) float64 {
	// 根据机器类型组合返回最小安全距离
	distances := map[string]float64{
		"vertical_lift:vertical_lift":         50.0,
		"vertical_lift:horizontal_carousel":   30.0,
		"vertical_lift:conveyor":              20.0,
		"vertical_lift:robot":                 40.0,
		"horizontal_carousel:horizontal_carousel": 60.0,
		"horizontal_carousel:conveyor":        25.0,
		"horizontal_carousel:robot":           35.0,
		"conveyor:conveyor":                   15.0,
		"conveyor:robot":                      30.0,
		"robot:robot":                         45.0,
	}

	key1 := fmt.Sprintf("%s:%s", type1.String(), type2.String())
	key2 := fmt.Sprintf("%s:%s", type2.String(), type1.String())

	if distance, exists := distances[key1]; exists {
		return distance
	}
	if distance, exists := distances[key2]; exists {
		return distance
	}

	return 50.0 // 默认安全距离
}