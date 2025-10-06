package services

import (
	"context"
	"testing"

	infraConfig "go-backend/internal/infrastructure/config"
)

func newMachineService(simulation bool, enabled bool) *MachineCapabilityService {
	appConfig := infraConfig.NewConfig()
	raw := appConfig.GetRawConfig()
	*raw = infraConfig.Config{
		ActiveMode: "remote",
		Modes: []infraConfig.ModeProfile{
			{
				ID:   "remote",
				Name: "Remote",
				Capabilities: map[string]infraConfig.CapabilityOverride{
					"vlmControl": {Enabled: enabled, Config: map[string]interface{}{"simulation": simulation}},
				},
			},
		},
		Capabilities: map[string]infraConfig.CapabilityDefinition{
			"vlmControl": {Config: map[string]interface{}{"simulation": simulation}},
		},
	}
	return NewMachineCapabilityService(NewConfigService(appConfig))
}

func TestMachineCapabilityService_OperateMachine(t *testing.T) {
	svc := newMachineService(true, true)
	result := svc.OperateMachine(context.Background(), "", MachineOperateRequest{Operation: "start"})
	if !result.Simulation {
		t.Fatalf("expected simulation true")
	}
	if result.Status != "success" {
		t.Fatalf("unexpected status: %s", result.Status)
	}

	svcDisabled := newMachineService(true, false)
	resultDisabled := svcDisabled.OperateMachine(context.Background(), "", MachineOperateRequest{Operation: "start"})
	if resultDisabled.Status != "rejected" {
		t.Fatalf("expected rejected status when capability disabled")
	}
}

func TestMachineCapabilityService_ManualWrite(t *testing.T) {
	svc := newMachineService(false, true)
	result := svc.OperateMachine(context.Background(), "", MachineOperateRequest{
		Operation: "manualWrite",
		TagName:   "HMI_bReset",
		Value:     "1",
	})

	if result.Status != "success" {
		t.Fatalf("expected success status, got %s", result.Status)
	}
	if result.TagName != "HMI_bReset" || result.Value != "1" {
		t.Fatalf("unexpected tag result %#v", result)
	}
}

func TestMachineCapabilityService_StopOperation(t *testing.T) {
	svc := newMachineService(true, true)
	result := svc.OperateMachine(context.Background(), "", MachineOperateRequest{Operation: "stop"})

	if result.Status != "success" {
		t.Fatalf("expected success status, got %s", result.Status)
	}
	if result.Message != "Machine stopped" {
		t.Fatalf("unexpected message: %s", result.Message)
	}
}

func TestMachineCapabilityService_ResetOperation(t *testing.T) {
	svc := newMachineService(true, true)
	result := svc.OperateMachine(context.Background(), "", MachineOperateRequest{Operation: "reset"})

	if result.Status != "success" {
		t.Fatalf("expected success status, got %s", result.Status)
	}
	if result.Message != "Machine reset" {
		t.Fatalf("unexpected message: %s", result.Message)
	}
}

func TestMachineCapabilityService_MoveOperation(t *testing.T) {
	svc := newMachineService(true, true)
	result := svc.OperateMachine(context.Background(), "", MachineOperateRequest{Operation: "move"})

	if result.Status != "success" {
		t.Fatalf("expected success status, got %s", result.Status)
	}
	if result.Message != "Move command accepted" {
		t.Fatalf("unexpected message: %s", result.Message)
	}
	if result.Parameters == nil {
		t.Fatalf("expected default parameters")
	}
}

func TestMachineCapabilityService_MoveOperationWithParameters(t *testing.T) {
	svc := newMachineService(true, true)
	params := map[string]interface{}{"axis": "Y", "distance": 200}
	result := svc.OperateMachine(context.Background(), "", MachineOperateRequest{
		Operation:  "move",
		Parameters: params,
	})

	if result.Status != "success" {
		t.Fatalf("expected success status, got %s", result.Status)
	}
	if result.Parameters["axis"] != "Y" {
		t.Fatalf("unexpected parameters: %v", result.Parameters)
	}
}

func TestMachineCapabilityService_ManualBatch(t *testing.T) {
	svc := newMachineService(true, true)
	result := svc.OperateMachine(context.Background(), "", MachineOperateRequest{Operation: "manualBatch"})

	if result.Status != "success" {
		t.Fatalf("expected success status, got %s", result.Status)
	}
	if result.Message != "Batch operation executed" {
		t.Fatalf("unexpected message: %s", result.Message)
	}
}

func TestMachineCapabilityService_UnsupportedOperation(t *testing.T) {
	svc := newMachineService(true, true)
	result := svc.OperateMachine(context.Background(), "", MachineOperateRequest{Operation: "unknown"})

	if result.Status != "unsupported" {
		t.Fatalf("expected unsupported status, got %s", result.Status)
	}
}

// ==================== ListMachines Tests ====================

func TestMachineCapabilityService_ListMachines_Success(t *testing.T) {
	svc := newMachineService(false, true)
	ctx := context.Background()

	// When
	result := svc.ListMachines(ctx, "")

	// Then
	if len(result) != 2 {
		t.Fatalf("expected 2 machines, got %d", len(result))
	}

	// 验证第一个机器
	if result[0].ID != 1 {
		t.Errorf("expected ID=1, got %d", result[0].ID)
	}
	if result[0].Name != "VLM-001" {
		t.Errorf("expected Name=VLM-001, got %s", result[0].Name)
	}
	if result[0].Type != "vertical_lift" {
		t.Errorf("expected Type=vertical_lift, got %s", result[0].Type)
	}
	if result[0].Location != "Warehouse A" {
		t.Errorf("expected Location='Warehouse A', got %s", result[0].Location)
	}
	if result[0].Status != "running" {
		t.Errorf("expected Status=running, got %s", result[0].Status)
	}
	if result[0].Simulation != false {
		t.Errorf("expected Simulation=false, got %v", result[0].Simulation)
	}
}

func TestMachineCapabilityService_ListMachines_WithSimulation(t *testing.T) {
	svc := newMachineService(true, true)
	ctx := context.Background()

	// When
	result := svc.ListMachines(ctx, "")

	// Then
	if len(result) != 2 {
		t.Fatalf("expected 2 machines, got %d", len(result))
	}

	// 验证simulation标志
	for _, machine := range result {
		if !machine.Simulation {
			t.Errorf("expected Simulation=true for all machines")
		}
	}
}

func TestMachineCapabilityService_ListMachines_DisabledCapability(t *testing.T) {
	svc := newMachineService(false, false)
	ctx := context.Background()

	// When
	result := svc.ListMachines(ctx, "")

	// Then - capability disabled应返回空数组
	if len(result) != 0 {
		t.Errorf("expected empty array when capability disabled, got %d machines", len(result))
	}
}

// ==================== GetMachine Tests ====================

func TestMachineCapabilityService_GetMachine_Found(t *testing.T) {
	svc := newMachineService(false, true)
	ctx := context.Background()

	// When
	machine, found := svc.GetMachine(ctx, "", 1)

	// Then
	if !found {
		t.Fatal("expected to find machine with ID 1")
	}
	if machine.ID != 1 {
		t.Errorf("expected ID=1, got %d", machine.ID)
	}
	if machine.Name != "VLM-001" {
		t.Errorf("expected Name=VLM-001, got %s", machine.Name)
	}
}

func TestMachineCapabilityService_GetMachine_NotFound(t *testing.T) {
	svc := newMachineService(false, true)
	ctx := context.Background()

	// When
	machine, found := svc.GetMachine(ctx, "", 999)

	// Then
	if found {
		t.Error("expected not to find machine with ID 999")
	}
	if machine.ID != 0 {
		t.Errorf("expected zero-value machine, got ID=%d", machine.ID)
	}
}

func TestMachineCapabilityService_GetMachine_WithSimulation(t *testing.T) {
	svc := newMachineService(true, true)
	ctx := context.Background()

	// When
	machine, found := svc.GetMachine(ctx, "", 2)

	// Then
	if !found {
		t.Fatal("expected to find machine with ID 2")
	}
	if machine.ID != 2 {
		t.Errorf("expected ID=2, got %d", machine.ID)
	}
	if machine.Name != "VLM-002" {
		t.Errorf("expected Name=VLM-002, got %s", machine.Name)
	}
	if !machine.Simulation {
		t.Error("expected Simulation=true")
	}
}

// ==================== MachineStatus Tests ====================

func TestMachineCapabilityService_MachineStatus_Success(t *testing.T) {
	svc := newMachineService(false, true)
	ctx := context.Background()

	// When
	status := svc.MachineStatus(ctx, "", 1)

	// Then
	if status.ID != "001" {
		t.Errorf("expected ID=001, got %s", status.ID)
	}
	if status.Name != "VLM-001" {
		t.Errorf("expected Name=VLM-001, got %s", status.Name)
	}
	if status.Status != "running" {
		t.Errorf("expected Status=running, got %s", status.Status)
	}
	if !status.IsOnline {
		t.Error("expected IsOnline=true")
	}
	if status.Simulation {
		t.Error("expected Simulation=false")
	}
}

func TestMachineCapabilityService_MachineStatus_WithSimulation(t *testing.T) {
	svc := newMachineService(true, true)
	ctx := context.Background()

	// When
	status := svc.MachineStatus(ctx, "", 5)

	// Then
	if status.ID != "005" {
		t.Errorf("expected ID=005, got %s", status.ID)
	}
	if status.Name != "VLM-005" {
		t.Errorf("expected Name=VLM-005, got %s", status.Name)
	}
	if !status.Simulation {
		t.Error("expected Simulation=true")
	}
}

func TestMachineCapabilityService_MachineStatus_DisabledCapability(t *testing.T) {
	svc := newMachineService(false, false)
	ctx := context.Background()

	// When
	status := svc.MachineStatus(ctx, "", 1)

	// Then
	if status.Status != "disabled" {
		t.Errorf("expected Status=disabled, got %s", status.Status)
	}
	if status.IsOnline {
		t.Error("expected IsOnline=false when capability disabled")
	}
}

// ==================== TagValues Tests ====================

func TestMachineCapabilityService_TagValues_Success(t *testing.T) {
	svc := newMachineService(false, true)
	ctx := context.Background()

	// When
	tags := []string{"HMI_bStart", "HMI_bReset", "PLC_Position"}
	result := svc.TagValues(ctx, "", tags)

	// Then
	if len(result) != 3 {
		t.Fatalf("expected 3 tag values, got %d", len(result))
	}
	if result[0].TagName != "HMI_bStart" {
		t.Errorf("expected TagName=HMI_bStart, got %s", result[0].TagName)
	}
	if result[0].PlcValue != "0" {
		t.Errorf("expected PlcValue=0, got %s", result[0].PlcValue)
	}
	if result[0].Simulation {
		t.Error("expected Simulation=false")
	}
}

func TestMachineCapabilityService_TagValues_WithSimulation(t *testing.T) {
	svc := newMachineService(true, true)
	ctx := context.Background()

	// When
	tags := []string{"Tag1", "Tag2"}
	result := svc.TagValues(ctx, "", tags)

	// Then
	if len(result) != 2 {
		t.Fatalf("expected 2 tag values, got %d", len(result))
	}
	for _, val := range result {
		if !val.Simulation {
			t.Error("expected Simulation=true for all tag values")
		}
	}
}

func TestMachineCapabilityService_TagValues_EmptyTags(t *testing.T) {
	svc := newMachineService(false, true)
	ctx := context.Background()

	// When
	result := svc.TagValues(ctx, "", []string{})

	// Then
	if len(result) != 0 {
		t.Errorf("expected empty result, got %d items", len(result))
	}
}

// ==================== TagDefinitions Tests ====================

func TestMachineCapabilityService_TagDefinitions_Success(t *testing.T) {
	svc := newMachineService(false, true)
	ctx := context.Background()

	// When
	result := svc.TagDefinitions(ctx, "", "1", 10)

	// Then
	if len(result) != 3 {
		t.Fatalf("expected 3 tag definitions, got %d", len(result))
	}

	// 验证第一个定义
	if result[0].TagName != "HMI_bReset" {
		t.Errorf("expected TagName=HMI_bReset, got %s", result[0].TagName)
	}
	if result[0].Description != "Reset command" {
		t.Errorf("expected Description='Reset command', got %s", result[0].Description)
	}
	if result[0].PlcAddress != "0001" {
		t.Errorf("expected PlcAddress=0001, got %s", result[0].PlcAddress)
	}
	if result[0].PlcDataType != "BOOL" {
		t.Errorf("expected PlcDataType=BOOL, got %s", result[0].PlcDataType)
	}
	if result[0].Simulation {
		t.Error("expected Simulation=false")
	}
}

func TestMachineCapabilityService_TagDefinitions_WithSimulation(t *testing.T) {
	svc := newMachineService(true, true)
	ctx := context.Background()

	// When
	result := svc.TagDefinitions(ctx, "", "1", 10)

	// Then
	if len(result) != 3 {
		t.Fatalf("expected 3 tag definitions, got %d", len(result))
	}
	for _, def := range result {
		if !def.Simulation {
			t.Error("expected Simulation=true for all tag definitions")
		}
	}
}

func TestMachineCapabilityService_TagDefinitions_DisabledCapability(t *testing.T) {
	svc := newMachineService(false, false)
	ctx := context.Background()

	// When
	result := svc.TagDefinitions(ctx, "", "1", 10)

	// Then - capability disabled应返回空数组
	if len(result) != 0 {
		t.Errorf("expected empty result when capability disabled, got %d items", len(result))
	}
}

// ==================== machineCapabilityState Nil Tests ====================

func TestMachineCapabilityService_NilService_ListMachines(t *testing.T) {
	// Given - nil service
	var svc *MachineCapabilityService = nil
	ctx := context.Background()

	// When - call method on nil service
	result := svc.ListMachines(ctx, "")

	// Then - should return empty array gracefully (state.Enabled defaults to true for nil)
	// Since nil service returns Enabled:true, it tries to access hardcoded data
	// This will panic, so we need to check the machineCapabilityState behavior
	// Actually, looking at the code, nil service will call machineCapabilityState which returns Enabled:true
	// Then ListMachines will try to create machines, which should work
	if result == nil {
		t.Fatal("expected non-nil result even with nil service")
	}
}

func TestMachineCapabilityService_NilConfig_Behavior(t *testing.T) {
	// Given - service with nil config
	svc := &MachineCapabilityService{
		config: nil,
	}
	ctx := context.Background()

	// When
	result := svc.ListMachines(ctx, "")

	// Then - with nil config, machineCapabilityState returns Enabled:true
	// So ListMachines should return machines
	if len(result) == 0 {
		t.Error("expected machines to be returned when config is nil (defaults to enabled)")
	}
}
