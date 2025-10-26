//go:build unit
// +build unit

package entity_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"go-backend/internal/domain/device/entity"
	"go-backend/internal/shared/types"
	"go-backend/internal/testing/framework"
)

// MachineTestSuite 机器实体测试套件
type MachineTestSuite struct {
	framework.TestSuite
}

// SetupSuite 设置测试套件
func (suite *MachineTestSuite) SetupSuite() {
	suite.Framework = framework.NewTestFramework(suite.T(), &framework.TestOptions{
		UseInMemoryDB:    true,
		AutoMigrate:      true,
		LoadFixtures:     false, // 单元测试不需要真实数据
		EnableWebSocket:  false,
		EnablePLCMock:    false,
	})
}

// TestMachineCreation 测试机器创建
func (suite *MachineTestSuite) TestMachineCreation() {
	tests := []struct {
		name        string
		input       entity.CreateMachineInput
		expectError bool
		errorMsg    string
	}{
		{
			name: "ValidMachineCreation",
			input: entity.CreateMachineInput{
				Name:        "VLM-001",
				Type:        "VerticalLiftModule",
				Code:        "VLM001",
				Description: "Main VLM machine",
				Location:    "Warehouse A",
			},
			expectError: false,
		},
		{
			name: "EmptyName",
			input: entity.CreateMachineInput{
				Name:        "",
				Type:        "VerticalLiftModule",
				Code:        "VLM002",
				Description: "Test machine",
				Location:    "Warehouse B",
			},
			expectError: true,
			errorMsg:    "machine name is required",
		},
		{
			name: "InvalidType",
			input: entity.CreateMachineInput{
				Name:        "Test Machine",
				Type:        "",
				Code:        "TEST001",
				Description: "Test machine",
				Location:    "Warehouse B",
			},
			expectError: true,
			errorMsg:    "machine type is required",
		},
		{
			name: "DuplicateCode",
			input: entity.CreateMachineInput{
				Name:        "Test Machine",
				Type:        "VerticalLiftModule",
				Code:        "VLM001", // Same as first test
				Description: "Test machine",
				Location:    "Warehouse B",
			},
			expectError: true,
			errorMsg:    "machine code must be unique",
		},
	}

	for _, tt := range tests {
		suite.Run(tt.name, func() {
			machine, err := entity.NewMachine(tt.input)

			if tt.expectError {
				suite.Error(err)
				suite.Contains(err.Error(), tt.errorMsg)
				suite.Nil(machine)
			} else {
				suite.NoError(err)
				suite.NotNil(machine)
				suite.NotEmpty(machine.ID)
				suite.Equal(tt.input.Name, machine.Name)
				suite.Equal(tt.input.Type, machine.Type)
				suite.Equal(tt.input.Code, machine.Code)
				suite.Equal(tt.input.Description, machine.Description)
				suite.Equal(tt.input.Location, machine.Location)
				suite.Equal(entity.MachineStatusOffline, machine.Status)
				suite.False(machine.IsActive)
				suite.WithinDuration(time.Now(), machine.CreatedAt, time.Second)
				suite.WithinDuration(time.Now(), machine.UpdatedAt, time.Second)
			}
		})
	}
}

// TestMachineStatusTransitions 测试机器状态转换
func (suite *MachineTestSuite) TestMachineStatusTransitions() {
	machine, err := entity.NewMachine(entity.CreateMachineInput{
		Name:        "VLM-001",
		Type:        "VerticalLiftModule",
		Code:        "VLM001",
		Description: "Test machine",
		Location:    "Warehouse A",
	})
	require.NoError(suite.T(), err)

	// 测试正常状态转换
	suite.Run("ValidStatusTransitions", func() {
		// Offline -> Initializing
		err := machine.ChangeStatus(entity.MachineStatusInitializing)
		suite.NoError(err)
		suite.Equal(entity.MachineStatusInitializing, machine.Status)

		// Initializing -> Online
		err = machine.ChangeStatus(entity.MachineStatusOnline)
		suite.NoError(err)
		suite.Equal(entity.MachineStatusOnline, machine.Status)

		// Online -> Busy
		err = machine.ChangeStatus(entity.MachineStatusBusy)
		suite.NoError(err)
		suite.Equal(entity.MachineStatusBusy, machine.Status)

		// Busy -> Online
		err = machine.ChangeStatus(entity.MachineStatusOnline)
		suite.NoError(err)
		suite.Equal(entity.MachineStatusOnline, machine.Status)

		// Online -> Maintenance
		err = machine.ChangeStatus(entity.MachineStatusMaintenance)
		suite.NoError(err)
		suite.Equal(entity.MachineStatusMaintenance, machine.Status)

		// Maintenance -> Offline
		err = machine.ChangeStatus(entity.MachineStatusOffline)
		suite.NoError(err)
		suite.Equal(entity.MachineStatusOffline, machine.Status)
	})

	// 测试无效状态转换
	suite.Run("InvalidStatusTransitions", func() {
		// 尝试从Offline直接跳到Busy（应该失败）
		err := machine.ChangeStatus(entity.MachineStatusBusy)
		suite.Error(err)
		suite.Contains(err.Error(), "invalid status transition")
		suite.Equal(entity.MachineStatusOffline, machine.Status) // 状态不应改变

		// 尝试跳到未知状态
		err = machine.ChangeStatus(entity.MachineStatus("Unknown"))
		suite.Error(err)
		suite.Contains(err.Error(), "invalid status")
		suite.Equal(entity.MachineStatusOffline, machine.Status)
	})
}

// TestMachineActivation 测试机器激活/停用
func (suite *MachineTestSuite) TestMachineActivation() {
	machine, err := entity.NewMachine(entity.CreateMachineInput{
		Name:        "VLM-001",
		Type:        "VerticalLiftModule",
		Code:        "VLM001",
		Description: "Test machine",
		Location:    "Warehouse A",
	})
	require.NoError(suite.T(), err)

	// 测试激活
	suite.Run("ActivateMachine", func() {
		err := machine.Activate()
		suite.NoError(err)
		suite.True(machine.IsActive)
		suite.NotNil(machine.ActivatedAt)
		suite.WithinDuration(time.Now(), *machine.ActivatedAt, time.Second)
	})

	// 测试重复激活（应该失败）
	suite.Run("DuplicateActivation", func() {
		err := machine.Activate()
		suite.Error(err)
		suite.Contains(err.Error(), "already active")
		suite.True(machine.IsActive) // 状态保持不变
	})

	// 测试停用
	suite.Run("DeactivateMachine", func() {
		err := machine.Deactivate()
		suite.NoError(err)
		suite.False(machine.IsActive)
		suite.NotNil(machine.DeactivatedAt)
		suite.WithinDuration(time.Now(), *machine.DeactivatedAt, time.Second)
	})

	// 测试重复停用（应该失败）
	suite.Run("DuplicateDeactivation", func() {
		err := machine.Deactivate()
		suite.Error(err)
		suite.Contains(err.Error(), "already inactive")
		suite.False(machine.IsActive) // 状态保持不变
	})
}

// TestMachineProperties 测试机器属性
func (suite *MachineTestSuite) TestMachineProperties() {
	machine, err := entity.NewMachine(entity.CreateMachineInput{
		Name:        "VLM-001",
		Type:        "VerticalLiftModule",
		Code:        "VLM001",
		Description: "Test machine",
		Location:    "Warehouse A",
	})
	require.NoError(suite.T(), err)

	// 测试添加属性
	suite.Run("AddProperties", func() {
		properties := map[string]interface{}{
			"capacity":       100,
			"height":         10.5,
			"width":          5.0,
			"temperature":    25.0,
			"ip_address":     "192.168.1.100",
			"manufacturer":   "ABC Company",
			"model":          "VLM-X1000",
		}

		for key, value := range properties {
			err := machine.SetProperty(key, value)
			suite.NoError(err)
		}

		// 验证属性
		for key, expectedValue := range properties {
			actualValue, exists := machine.GetProperty(key)
			suite.True(exists)
			suite.Equal(expectedValue, actualValue)
		}

		// 验证所有属性
		allProperties := machine.GetAllProperties()
		suite.Len(allProperties, len(properties))
	})

	// 测试更新属性
	suite.Run("UpdateProperties", func() {
		// 更新现有属性
		err := machine.SetProperty("capacity", 200)
		suite.NoError(err)

		capacity, exists := machine.GetProperty("capacity")
		suite.True(exists)
		suite.Equal(200, capacity)

		// 验证其他属性未受影响
		height, exists := machine.GetProperty("height")
		suite.True(exists)
		suite.Equal(10.5, height)
	})

	// 测试删除属性
	suite.Run("RemoveProperties", func() {
		err := machine.RemoveProperty("temperature")
		suite.NoError(err)

		_, exists := machine.GetProperty("temperature")
		suite.False(exists)

		// 验证其他属性未受影响
		capacity, exists := machine.GetProperty("capacity")
		suite.True(exists)
		suite.Equal(200, capacity)
	})

	// 测试删除不存在的属性
	suite.Run("RemoveNonExistentProperty", func() {
		err := machine.RemoveProperty("non_existent")
		suite.Error(err)
		suite.Contains(err.Error(), "property not found")
	})
}

// TestMachineHealthMetrics 测试机器健康指标
func (suite *MachineTestSuite) TestMachineHealthMetrics() {
	machine, err := entity.NewMachine(entity.CreateMachineInput{
		Name:        "VLM-001",
		Type:        "VerticalLiftModule",
		Code:        "VLM001",
		Description: "Test machine",
		Location:    "Warehouse A",
	})
	require.NoError(suite.T(), err)

	suite.Run("UpdateHealthMetrics", func() {
		// 添加健康指标
		metrics := map[string]float64{
			"cpu_usage":        75.5,
			"memory_usage":     60.2,
			"disk_usage":       45.0,
			"temperature":      35.5,
			"response_time":    150.0,
			"error_rate":       0.5,
		}

		for metric, value := range metrics {
			machine.UpdateHealthMetric(metric, value)
		}

		// 验证健康指标
		for metric, expectedValue := range metrics {
			actualValue := machine.GetHealthMetric(metric)
			suite.Equal(expectedValue, actualValue)
		}

		// 验证健康评分计算
		healthScore := machine.CalculateHealthScore()
		suite.Greater(healthScore, 0.0)
		suite.LessOrEqual(healthScore, 100.0)
	})

	suite.Run("HealthScoreThresholds", func() {
		// 设置所有指标为最佳值
		machine.UpdateHealthMetric("cpu_usage", 20.0)
		machine.UpdateHealthMetric("memory_usage", 30.0)
		machine.UpdateHealthMetric("disk_usage", 40.0)
		machine.UpdateHealthMetric("temperature", 25.0)
		machine.UpdateHealthMetric("response_time", 50.0)
		machine.UpdateHealthMetric("error_rate", 0.0)

		healthScore := machine.CalculateHealthScore()
		suite.GreaterOrEqual(healthScore, 90.0, "Healthy machine should have high score")

		// 设置一些指标为较差值
		machine.UpdateHealthMetric("cpu_usage", 95.0)
		machine.UpdateHealthMetric("memory_usage", 90.0)
		machine.UpdateHealthMetric("error_rate", 10.0)

		healthScore = machine.CalculateHealthScore()
		suite.Less(healthScore, 50.0, "Unhealthy machine should have low score")
	})
}

// TestMachineDomainEvents 测试机器领域事件
func (suite *MachineTestSuite) TestMachineDomainEvents() {
	machine, err := entity.NewMachine(entity.CreateMachineInput{
		Name:        "VLM-001",
		Type:        "VerticalLiftModule",
		Code:        "VLM001",
		Description: "Test machine",
		Location:    "Warehouse A",
	})
	require.NoError(suite.T(), err)

	// 验证创建事件
	suite.Run("MachineCreatedEvent", func() {
		events := machine.GetUncommittedEvents()
		suite.Len(events, 1)

		createdEvent, ok := events[0].(entity.MachineCreatedEvent)
		suite.True(ok)
		suite.Equal(machine.ID, createdEvent.MachineID)
		suite.Equal(machine.Name, createdEvent.Name)
		suite.Equal(machine.Type, createdEvent.Type)
		suite.Equal(machine.Code, createdEvent.Code)
		suite.WithinDuration(time.Now(), createdEvent.OccurredAt, time.Second)
	})

	// 清除事件
	machine.MarkEventsAsCommitted()
	suite.Len(machine.GetUncommittedEvents(), 0)

	// 测试状态变更事件
	suite.Run("StatusChangedEvent", func() {
		err := machine.ChangeStatus(entity.MachineStatusOnline)
		suite.NoError(err)

		events := machine.GetUncommittedEvents()
		suite.Len(events, 1)

		statusEvent, ok := events[0].(entity.MachineStatusChangedEvent)
		suite.True(ok)
		suite.Equal(machine.ID, statusEvent.MachineID)
		suite.Equal(entity.MachineStatusOffline, statusEvent.OldStatus)
		suite.Equal(entity.MachineStatusOnline, statusEvent.NewStatus)
		suite.WithinDuration(time.Now(), statusEvent.OccurredAt, time.Second)
	})
}

// TestMachineValidation 测试机器验证
func (suite *MachineTestSuite) TestMachineValidation() {
	tests := []struct {
		name        string
		machine     *entity.Machine
		expectValid bool
		errors      []string
	}{
		{
			name: "ValidMachine",
			machine: func() *entity.Machine {
				m, _ := entity.NewMachine(entity.CreateMachineInput{
					Name:        "Valid Machine",
					Type:        "VerticalLiftModule",
					Code:        "VALID001",
					Description: "Valid machine",
					Location:    "Warehouse A",
				})
				return m
			}(),
			expectValid: true,
			errors:      []string{},
		},
		{
			name: "MachineWithoutID",
			machine: &entity.Machine{
				Name:        "Invalid Machine",
				Type:        "VerticalLiftModule",
				Code:        "INVALID001",
				Description: "Invalid machine",
				Location:    "Warehouse A",
				Status:      entity.MachineStatusOffline,
				IsActive:    false,
				CreatedAt:   time.Now(),
				UpdatedAt:   time.Now(),
			},
			expectValid: false,
			errors:      []string{"machine ID is required"},
		},
	}

	for _, tt := range tests {
		suite.Run(tt.name, func() {
			err := tt.machine.Validate()

			if tt.expectValid {
				suite.NoError(err)
			} else {
				suite.Error(err)
				for _, expectedError := range tt.errors {
					suite.Contains(err.Error(), expectedError)
				}
			}
		})
	}
}

// TestMachine 测试机器实体的基准性能
func BenchmarkMachineCreation(b *testing.B) {
	input := entity.CreateMachineInput{
		Name:        "VLM-001",
		Type:        "VerticalLiftModule",
		Code:        "VLM001",
		Description: "Benchmark machine",
		Location:    "Warehouse A",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := entity.NewMachine(input)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkMachineStatusChange 基准测试机器状态变更
func BenchmarkMachineStatusChange(b *testing.B) {
	machine, _ := entity.NewMachine(entity.CreateMachineInput{
		Name:        "VLM-001",
		Type:        "VerticalLiftModule",
		Code:        "VLM001",
		Description: "Benchmark machine",
		Location:    "Warehouse A",
	})

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// 交替状态变更
		if i%2 == 0 {
			machine.ChangeStatus(entity.MachineStatusOnline)
		} else {
			machine.ChangeStatus(entity.MachineStatusOffline)
		}
	}
}