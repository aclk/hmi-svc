package machineservice

import (
	"context"
	"fmt"
	"time"

	"go-backend/internal/shared/types"
	"go-backend/pkg/response"
)

type Service struct {
	db     types.Database
	logger types.Logger
	config types.Config
}

type MachineStatus struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Status     string    `json:"status"`     // running, stopped, error, maintenance
	IsOnline   bool      `json:"isOnline"`
	Position   Position  `json:"position"`
	LastUpdate time.Time `json:"lastUpdate"`
}

type Position struct {
	X int `json:"x"`
	Y int `json:"y"`
	Z int `json:"z"`
}

type MachineCommand struct {
	MachineID string      `json:"machineId" binding:"required"`
	Command   string      `json:"command" binding:"required"`
	Parameters interface{} `json:"parameters,omitempty"`
}

func NewMachineService(db types.Database, logger types.Logger, config types.Config) *Service {
	return &Service{
		db:     db,
		logger: logger,
		config: config,
	}
}

func (s *Service) GetMachineStatus(ctx context.Context, machineID string) (*response.Response[MachineStatus], error) {
	// 模拟机器状态
	machine := MachineStatus{
		ID:       machineID,
		Name:     fmt.Sprintf("VLM-%s", machineID),
		Status:   "running",
		IsOnline: true,
		Position: Position{X: 0, Y: 0, Z: 0},
		LastUpdate: time.Now(),
	}

	s.logger.Info(fmt.Sprintf("获取机器状态: %s", machineID))
	return response.SuccessWithData(machine, "获取机器状态成功"), nil
}

func (s *Service) GetAllMachines(ctx context.Context) (*response.Response[[]MachineStatus], error) {
	machines := []MachineStatus{
		{
			ID:       "001",
			Name:     "VLM-001",
			Status:   "running",
			IsOnline: true,
			Position: Position{X: 0, Y: 0, Z: 0},
			LastUpdate: time.Now(),
		},
		{
			ID:       "002",
			Name:     "VLM-002",
			Status:   "stopped",
			IsOnline: true,
			Position: Position{X: 0, Y: 1, Z: 0},
			LastUpdate: time.Now().Add(-5 * time.Minute),
		},
	}

	s.logger.Info("获取所有机器状态")
	return response.SuccessWithData(machines, "获取机器列表成功"), nil
}

func (s *Service) SendCommand(ctx context.Context, cmd *MachineCommand) (*response.Response[string], error) {
	if cmd.MachineID == "" || cmd.Command == "" {
		return response.ErrorWithMessage[string]("机器ID和命令不能为空", "INVALID_COMMAND"), nil
	}

	// 模拟命令执行
	switch cmd.Command {
	case "start":
		s.logger.Info(fmt.Sprintf("启动机器: %s", cmd.MachineID))
		return response.SuccessWithData("OK", "机器启动成功"), nil
	case "stop":
		s.logger.Info(fmt.Sprintf("停止机器: %s", cmd.MachineID))
		return response.SuccessWithData("OK", "机器停止成功"), nil
	case "reset":
		s.logger.Info(fmt.Sprintf("重置机器: %s", cmd.MachineID))
		return response.SuccessWithData("OK", "机器重置成功"), nil
	case "move":
		s.logger.Info(fmt.Sprintf("移动机器: %s", cmd.MachineID))
		return response.SuccessWithData("OK", "机器移动命令已发送"), nil
	default:
		s.logger.Warn(fmt.Sprintf("未知命令: %s for 机器: %s", cmd.Command, cmd.MachineID))
		return response.ErrorWithMessage[string]("未知命令", "UNKNOWN_COMMAND"), nil
	}
}

func (s *Service) GetMachineConfig(ctx context.Context, machineID string) (*response.Response[map[string]interface{}], error) {
	config := map[string]interface{}{
		"machineId":    machineID,
		"maxSpeed":     100,
		"acceleration": 50,
		"precision":    0.1,
		"workingArea": map[string]int{
			"width":  1000,
			"height": 2000,
			"depth":  500,
		},
	}

	s.logger.Info(fmt.Sprintf("获取机器配置: %s", machineID))
	return response.SuccessWithData(config, "获取机器配置成功"), nil
}

func (s *Service) UpdateMachineConfig(ctx context.Context, machineID string, config map[string]interface{}) (*response.Response[string], error) {
	if machineID == "" {
		return response.ErrorWithMessage[string]("机器ID不能为空", "INVALID_MACHINE_ID"), nil
	}

	s.logger.Info(fmt.Sprintf("更新机器配置: %s", machineID))
	return response.SuccessWithData("OK", "机器配置更新成功"), nil
}