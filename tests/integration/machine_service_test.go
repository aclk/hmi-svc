//go:build integration
// +build integration

package integration

import (
	"testing"
	"time"

	"go-backend/internal/application/services"
)

func TestMachineService_OperateMachine(t *testing.T) {
	suite := SetupTestSuite(t)
	defer suite.TeardownTestSuite(t)

	ctx := suite.createTestContext("TestMachineService_OperateMachine")

	tests := []struct {
		name    string
		command *services.OperateMachineCommand
		wantErr bool
	}{
		{
			name: "启动机器",
			command: &services.OperateMachineCommand{
				MachineID: "machine_001",
				Operation: "start",
				UserID:    "user_123",
			},
			wantErr: false,
		},
		{
			name: "停止机器",
			command: &services.OperateMachineCommand{
				MachineID: "machine_001",
				Operation: "stop",
				UserID:    "user_123",
			},
			wantErr: false,
		},
		{
			name: "移动机器",
			command: &services.OperateMachineCommand{
				MachineID: "machine_001",
				Operation: "move",
				UserID:    "user_123",
				Parameters: map[string]interface{}{
					"x": 100.0,
					"y": 200.0,
					"z": 50.0,
				},
			},
			wantErr: false,
		},
		{
			name: "复位机器",
			command: &services.OperateMachineCommand{
				MachineID: "machine_001",
				Operation: "reset",
				UserID:    "user_123",
			},
			wantErr: false,
		},
		{
			name: "拾取操作",
			command: &services.OperateMachineCommand{
				MachineID: "machine_001",
				Operation: "pickup",
				UserID:    "user_123",
				Parameters: map[string]interface{}{
					"tray_code": "TRAY001",
				},
			},
			wantErr: false,
		},
		{
			name: "放置操作",
			command: &services.OperateMachineCommand{
				MachineID: "machine_001",
				Operation: "place",
				UserID:    "user_123",
				Parameters: map[string]interface{}{
					"grid_code": "A-01-01",
				},
			},
			wantErr: false,
		},
		{
			name: "不支持的操作",
			command: &services.OperateMachineCommand{
				MachineID: "machine_001",
				Operation: "invalid_operation",
				UserID:    "user_123",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := suite.MachineService.OperateMachine(ctx, tt.command)

			if tt.wantErr {
				if err == nil {
					t.Errorf("OperateMachine() expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("OperateMachine() unexpected error: %v", err)
				return
			}

			if result == nil {
				t.Errorf("OperateMachine() result is nil")
				return
			}

			// 验证结果
			if result.MachineID != tt.command.MachineID {
				t.Errorf("OperateMachine() machine ID = %v, want %v", result.MachineID, tt.command.MachineID)
			}

			if result.Operation != tt.command.Operation {
				t.Errorf("OperateMachine() operation = %v, want %v", result.Operation, tt.command.Operation)
			}

			if result.Status != "success" {
				t.Errorf("OperateMachine() status = %v, want success", result.Status)
			}

			if result.Message == "" {
				t.Errorf("OperateMachine() message is empty")
			}

			if result.ExecutedAt.IsZero() {
				t.Errorf("OperateMachine() executed at is zero")
			}

			if result.CompletedAt == nil || result.CompletedAt.IsZero() {
				t.Errorf("OperateMachine() completed at is nil or zero")
			}

			if result.Duration == nil || *result.Duration < 0 {
				t.Errorf("OperateMachine() duration is nil or negative")
			}

			// 验证特定操作的结果数据
			switch tt.command.Operation {
			case "move":
				if result.ResultData == nil {
					t.Errorf("OperateMachine() move operation should have result data")
				} else if position, ok := result.ResultData["position"]; !ok {
					t.Errorf("OperateMachine() move operation should have position in result data")
				} else if posMap, ok := position.(map[string]float64); !ok {
					t.Errorf("OperateMachine() position should be map[string]float64")
				} else {
					if _, hasX := posMap["x"]; !hasX {
						t.Errorf("OperateMachine() position should have x coordinate")
					}
					if _, hasY := posMap["y"]; !hasY {
						t.Errorf("OperateMachine() position should have y coordinate")
					}
					if _, hasZ := posMap["z"]; !hasZ {
						t.Errorf("OperateMachine() position should have z coordinate")
					}
				}

			case "pickup":
				if result.ResultData == nil {
					t.Errorf("OperateMachine() pickup operation should have result data")
				}

			case "place":
				if result.ResultData == nil {
					t.Errorf("OperateMachine() place operation should have result data")
				}
			}
		})
	}

	// 等待事件处理
	suite.waitForEvents(100 * time.Millisecond)
}

func TestMachineService_GetMachineStatus(t *testing.T) {
	suite := SetupTestSuite(t)
	defer suite.TeardownTestSuite(t)

	ctx := suite.createTestContext("TestMachineService_GetMachineStatus")

	query := &services.GetMachineStatusQuery{
		MachineID: "machine_001",
	}

	result, err := suite.MachineService.GetMachineStatus(ctx, query)
	if err != nil {
		t.Errorf("GetMachineStatus() unexpected error: %v", err)
		return
	}

	if result == nil {
		t.Errorf("GetMachineStatus() result is nil")
		return
	}

	// 验证基本信息
	if result.MachineID != query.MachineID {
		t.Errorf("GetMachineStatus() machine ID = %v, want %v", result.MachineID, query.MachineID)
	}

	if result.Name == "" {
		t.Errorf("GetMachineStatus() name is empty")
	}

	if result.Type == "" {
		t.Errorf("GetMachineStatus() type is empty")
	}

	if result.Status == "" {
		t.Errorf("GetMachineStatus() status is empty")
	}

	// 验证位置
	if result.Position.X < 0 && result.Position.Y < 0 && result.Position.Z < 0 {
		t.Errorf("GetMachineStatus() invalid position: %+v", result.Position)
	}

	// 验证传感器
	if len(result.Sensors) == 0 {
		t.Errorf("GetMachineStatus() sensors is empty")
	}

	for name, sensor := range result.Sensors {
		if sensor.Name == "" {
			t.Errorf("GetMachineStatus() sensor %s name is empty", name)
		}
		if sensor.Type == "" {
			t.Errorf("GetMachineStatus() sensor %s type is empty", name)
		}
		if sensor.Status == "" {
			t.Errorf("GetMachineStatus() sensor %s status is empty", name)
		}
		if sensor.LastUpdated.IsZero() {
			t.Errorf("GetMachineStatus() sensor %s last updated is zero", name)
		}
	}

	// 验证配置
	if len(result.Configuration) == 0 {
		t.Errorf("GetMachineStatus() configuration is empty")
	}

	// 验证统计
	if result.Statistics.OperationCount < 0 {
		t.Errorf("GetMachineStatus() operation count = %v, want >= 0", result.Statistics.OperationCount)
	}

	if result.Statistics.SuccessCount < 0 {
		t.Errorf("GetMachineStatus() success count = %v, want >= 0", result.Statistics.SuccessCount)
	}

	if result.Statistics.ErrorCount < 0 {
		t.Errorf("GetMachineStatus() error count = %v, want >= 0", result.Statistics.ErrorCount)
	}

	if result.LastUpdate.IsZero() {
		t.Errorf("GetMachineStatus() last update is zero")
	}
}

func TestMachineService_ListMachines(t *testing.T) {
	suite := SetupTestSuite(t)
	defer suite.TeardownTestSuite(t)

	ctx := suite.createTestContext("TestMachineService_ListMachines")

	tests := []struct {
		name  string
		query *services.ListMachinesQuery
	}{
		{
			name: "列出所有机器",
			query: &services.ListMachinesQuery{
				Page:     1,
				PageSize: 10,
			},
		},
		{
			name: "按类型过滤",
			query: &services.ListMachinesQuery{
				Type:     "vertical_lift_module",
				Page:     1,
				PageSize: 10,
			},
		},
		{
			name: "按状态过滤",
			query: &services.ListMachinesQuery{
				Status:   "running",
				Page:     1,
				PageSize: 10,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := suite.MachineService.ListMachines(ctx, tt.query)
			if err != nil {
				t.Errorf("ListMachines() unexpected error: %v", err)
				return
			}

			if result == nil {
				t.Errorf("ListMachines() result is nil")
				return
			}

			// 验证分页
			if result.Page != tt.query.Page {
				t.Errorf("ListMachines() page = %v, want %v", result.Page, tt.query.Page)
			}

			if result.PageSize != tt.query.PageSize {
				t.Errorf("ListMachines() page size = %v, want %v", result.PageSize, tt.query.PageSize)
			}

			if result.Total < 0 {
				t.Errorf("ListMachines() total = %v, want >= 0", result.Total)
			}

			// 验证数据
			for _, machine := range result.Items {
				if machine.MachineID == "" {
					t.Errorf("ListMachines() machine ID is empty")
				}
				if machine.Name == "" {
					t.Errorf("ListMachines() name is empty")
				}
				if machine.Type == "" {
					t.Errorf("ListMachines() type is empty")
				}
				if machine.Status == "" {
					t.Errorf("ListMachines() status is empty")
				}

				// 验证过滤条件
				if tt.query.Type != "" && machine.Type != tt.query.Type {
					t.Errorf("ListMachines() machine type = %v, want %v", machine.Type, tt.query.Type)
				}
				if tt.query.Status != "" && machine.Status != tt.query.Status {
					t.Errorf("ListMachines() machine status = %v, want %v", machine.Status, tt.query.Status)
				}
			}
		})
	}
}

func TestMachineService_Calibrate(t *testing.T) {
	suite := SetupTestSuite(t)
	defer suite.TeardownTestSuite(t)

	ctx := suite.createTestContext("TestMachineService_Calibrate")

	tests := []struct {
		name    string
		command *services.CalibrateCommand
		wantErr bool
	}{
		{
			name: "位置校准",
			command: &services.CalibrateCommand{
				MachineID: "machine_001",
				Type:      "position",
				UserID:    "user_123",
			},
			wantErr: false,
		},
		{
			name: "速度校准",
			command: &services.CalibrateCommand{
				MachineID: "machine_001",
				Type:      "speed",
				UserID:    "user_123",
			},
			wantErr: false,
		},
		{
			name: "全面校准",
			command: &services.CalibrateCommand{
				MachineID: "machine_001",
				Type:      "full",
				UserID:    "user_123",
			},
			wantErr: false,
		},
		{
			name: "不支持的校准类型",
			command: &services.CalibrateCommand{
				MachineID: "machine_001",
				Type:      "invalid_type",
				UserID:    "user_123",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := suite.MachineService.Calibrate(ctx, tt.command)

			if tt.wantErr {
				if err == nil {
					t.Errorf("Calibrate() expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("Calibrate() unexpected error: %v", err)
				return
			}

			if result == nil {
				t.Errorf("Calibrate() result is nil")
				return
			}

			// 验证结果
			if result.MachineID != tt.command.MachineID {
				t.Errorf("Calibrate() machine ID = %v, want %v", result.MachineID, tt.command.MachineID)
			}

			if result.Type != tt.command.Type {
				t.Errorf("Calibrate() type = %v, want %v", result.Type, tt.command.Type)
			}

			if result.Status != "success" {
				t.Errorf("Calibrate() status = %v, want success", result.Status)
			}

			if result.Message == "" {
				t.Errorf("Calibrate() message is empty")
			}

			if result.StartTime.IsZero() {
				t.Errorf("Calibrate() start time is zero")
			}

			if result.EndTime.IsZero() {
				t.Errorf("Calibrate() end time is zero")
			}

			if result.EndTime.Before(result.StartTime) {
				t.Errorf("Calibrate() end time before start time")
			}

			if result.Duration < 0 {
				t.Errorf("Calibrate() duration = %v, want >= 0", result.Duration)
			}

			if len(result.Results) == 0 {
				t.Errorf("Calibrate() results is empty")
			}
		})
	}

	// 等待事件处理
	suite.waitForEvents(100 * time.Millisecond)
}

func TestMachineService_EmergencyStop(t *testing.T) {
	suite := SetupTestSuite(t)
	defer suite.TeardownTestSuite(t)

	ctx := suite.createTestContext("TestMachineService_EmergencyStop")

	command := &services.EmergencyStopCommand{
		MachineID: "machine_001",
		UserID:    "user_123",
		Reason:    "安全测试",
	}

	err := suite.MachineService.EmergencyStop(ctx, command)
	if err != nil {
		t.Errorf("EmergencyStop() unexpected error: %v", err)
		return
	}

	// 等待事件处理
	suite.waitForEvents(100 * time.Millisecond)
}
