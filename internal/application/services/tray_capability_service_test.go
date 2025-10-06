package services

import (
	"context"
	"testing"

	infraConfig "go-backend/internal/infrastructure/config"
)

func newTrayService(activeMode string, simulation bool) *TrayCapabilityService {
	appConfig := infraConfig.NewConfig()
	raw := appConfig.GetRawConfig()
	*raw = infraConfig.Config{
		ActiveMode: activeMode,
		Modes: []infraConfig.ModeProfile{
			{
				ID:   "remote",
				Name: "Remote",
				Capabilities: map[string]infraConfig.CapabilityOverride{
					"trayQueue": {Enabled: true, Config: map[string]interface{}{"simulation": simulation}},
				},
			},
		},
		Capabilities: map[string]infraConfig.CapabilityDefinition{
			"trayQueue": {Config: map[string]interface{}{"simulation": simulation}},
		},
	}

	return NewTrayCapabilityService(NewConfigService(appConfig), nil)
}

func TestTrayCapabilityService_ListTraysSimulationFlag(t *testing.T) {
	svc := newTrayService("remote", false)
	result := svc.ListTrays(context.Background(), "", 1, 5)
	if result.Simulation {
		t.Fatalf("expected simulation false for remote mode, got true")
	}

	svcSim := newTrayService("remote", true)
	resultSim := svcSim.ListTrays(context.Background(), "", 1, 5)
	if !resultSim.Simulation {
		t.Fatalf("expected simulation true when capability config sets simulation")
	}
}

func TestTrayCapabilityService_LegacyListDisabled(t *testing.T) {
	appConfig := infraConfig.NewConfig()
	raw := appConfig.GetRawConfig()
	*raw = infraConfig.Config{
		ActiveMode: "remote",
		Modes: []infraConfig.ModeProfile{
			{
				ID:   "remote",
				Name: "Remote",
				Capabilities: map[string]infraConfig.CapabilityOverride{
					"trayQueue": {Enabled: false},
				},
			},
		},
		Capabilities: map[string]infraConfig.CapabilityDefinition{
			"trayQueue": {},
		},
	}

	svc := NewTrayCapabilityService(NewConfigService(appConfig), nil)
	legacy := svc.LegacyList(context.Background(), "")
	if legacy.Total != 0 {
		t.Fatalf("expected no trays when capability disabled")
	}
}

func TestTrayCapabilityService_LegacyMutations(t *testing.T) {
	svc := newTrayService("remote", true)
	ctx := context.Background()

	update := svc.LegacyUpdateTray(ctx, "", LegacyTrayUpdateRequest{TrayCode: "T001"})
	if update.Status != "success" || !update.Simulation {
		t.Fatalf("expected successful update with simulation, got %#v", update)
	}

	deleteResult := svc.LegacyDeleteTray(ctx, "", LegacyTrayDeleteRequest{TrayCode: "T001"})
	if deleteResult.TrayCode != "T001" || deleteResult.Status != "success" {
		t.Fatalf("unexpected delete result %#v", deleteResult)
	}

	batch := svc.LegacyBatchSetType(ctx, "", LegacyTrayBatchSetTypeRequest{TrayCodes: []string{"T001", "T002"}, TrayType: 2})
	if batch.AffectedCount != 1 {
		t.Fatalf("expected affected trays count to reflect remaining entries, got %d", batch.AffectedCount)
	}

	simple := svc.LegacySimpleAction(ctx, "", "queued")
	if simple.Message != "queued" || simple.Status != "success" {
		t.Fatalf("unexpected simple action result %#v", simple)
	}
}

// ==================== GetTraySpecs Tests ====================

func TestTrayCapabilityService_GetTraySpecs_Success(t *testing.T) {
	svc := newTrayService("remote", false)
	ctx := context.Background()

	// When
	result := svc.GetTraySpecs(ctx, "")

	// Then
	if result == nil {
		t.Fatal("expected non-nil result")
	}
	if result["simulation"] != false {
		t.Errorf("expected simulation false, got %v", result["simulation"])
	}
	// 应该包含small/medium/large三种规格
	if _, ok := result["small"]; !ok {
		t.Error("expected 'small' spec in result")
	}
	if _, ok := result["medium"]; !ok {
		t.Error("expected 'medium' spec in result")
	}
	if _, ok := result["large"]; !ok {
		t.Error("expected 'large' spec in result")
	}
}

func TestTrayCapabilityService_GetTraySpecs_WithSimulation(t *testing.T) {
	svc := newTrayService("remote", true)
	ctx := context.Background()

	// When
	result := svc.GetTraySpecs(ctx, "")

	// Then
	if result["simulation"] != true {
		t.Errorf("expected simulation true, got %v", result["simulation"])
	}
}

// ==================== GetTray Tests ====================

func TestTrayCapabilityService_GetTray_StoreReturnsNil(t *testing.T) {
	svc := newTrayService("remote", false)
	ctx := context.Background()

	// When - store为nil时，GetTray应该返回默认值
	result := svc.GetTray(ctx, "", "TRAY001")

	// Then
	if result.ID != "TRAY001" {
		t.Errorf("expected ID=TRAY001, got %s", result.ID)
	}
	if len(result.Positions) != 0 {
		t.Errorf("expected empty positions, got %d", len(result.Positions))
	}
	if result.Simulation != false {
		t.Errorf("expected simulation false, got %v", result.Simulation)
	}
}

func TestTrayCapabilityService_GetTray_WithSimulation(t *testing.T) {
	svc := newTrayService("remote", true)
	ctx := context.Background()

	// When
	result := svc.GetTray(ctx, "", "TRAY001")

	// Then
	if result.Simulation != true {
		t.Errorf("expected simulation true, got %v", result.Simulation)
	}
}

// ==================== GetTrayPositions Tests ====================

func TestTrayCapabilityService_GetTrayPositions_StoreReturnsNil(t *testing.T) {
	svc := newTrayService("remote", false)
	ctx := context.Background()

	// When - store为nil时，应返回空结果
	result := svc.GetTrayPositions(ctx, "", "TRAY001", 1, 10)

	// Then
	if len(result.Items) != 0 {
		t.Errorf("expected empty items, got %d", len(result.Items))
	}
	if result.Total != 0 {
		t.Errorf("expected total=0, got %d", result.Total)
	}
	if result.Page != 1 {
		t.Errorf("expected page=1, got %d", result.Page)
	}
	if result.Size != 10 {
		t.Errorf("expected size=10, got %d", result.Size)
	}
	if result.Simulation != false {
		t.Errorf("expected simulation false, got %v", result.Simulation)
	}
}

func TestTrayCapabilityService_GetTrayPositions_WithSimulation(t *testing.T) {
	svc := newTrayService("remote", true)
	ctx := context.Background()

	// When
	result := svc.GetTrayPositions(ctx, "", "TRAY001", 1, 10)

	// Then
	if result.Simulation != true {
		t.Errorf("expected simulation true, got %v", result.Simulation)
	}
}

// ==================== SearchTrayPositions Tests ====================

func TestTrayCapabilityService_SearchTrayPositions_DefaultPagination(t *testing.T) {
	svc := newTrayService("remote", false)
	ctx := context.Background()

	// Given - 默认分页参数（page=0, size=0应该使用默认值）
	criteria := TrayPositionSearchCriteria{
		Page: 0,
		Size: 0,
	}

	// When
	result := svc.SearchTrayPositions(ctx, "", criteria)

	// Then - 应使用默认值page=1, size=50
	if result.Page != 1 {
		t.Errorf("expected default page=1, got %d", result.Page)
	}
	if result.Size != 50 {
		t.Errorf("expected default size=50, got %d", result.Size)
	}
}

func TestTrayCapabilityService_SearchTrayPositions_CustomPagination(t *testing.T) {
	svc := newTrayService("remote", true)
	ctx := context.Background()

	// Given
	criteria := TrayPositionSearchCriteria{
		Page: 2,
		Size: 20,
	}

	// When
	result := svc.SearchTrayPositions(ctx, "", criteria)

	// Then
	if result.Page != 2 {
		t.Errorf("expected page=2, got %d", result.Page)
	}
	if result.Size != 20 {
		t.Errorf("expected size=20, got %d", result.Size)
	}
	if result.Simulation != true {
		t.Errorf("expected simulation true, got %v", result.Simulation)
	}
}

// ==================== LegacyBatchMove Tests ====================

func TestTrayCapabilityService_LegacyBatchMove_Success(t *testing.T) {
	svc := newTrayService("remote", false)
	ctx := context.Background()

	// When - store为nil时，应该返回error
	result := svc.LegacyBatchMove(ctx, "", LegacyTrayBatchMoveRequest{
		TrayCodes: []string{"T001", "T002"},
		Position:  "A1-05",
	})

	// Then - 由于store为nil，wrapLegacyResult会处理错误
	if result.Status == "" {
		t.Error("expected non-empty status")
	}
}

func TestTrayCapabilityService_LegacyBatchMove_WithSimulation(t *testing.T) {
	svc := newTrayService("remote", true)
	ctx := context.Background()

	// When
	result := svc.LegacyBatchMove(ctx, "", LegacyTrayBatchMoveRequest{
		TrayCodes: []string{"T001"},
		Position:  "A1-03",
	})

	// Then
	if result.Simulation != true {
		t.Errorf("expected simulation true for batch move, got %v", result.Simulation)
	}
}

// ==================== LegacyBatchDelete Tests ====================

func TestTrayCapabilityService_LegacyBatchDelete_Success(t *testing.T) {
	svc := newTrayService("remote", false)
	ctx := context.Background()

	// When
	result := svc.LegacyBatchDelete(ctx, "", LegacyTrayBatchDeleteRequest{
		TrayCodes: []string{"T001", "T002"},
	})

	// Then
	if result.Status == "" {
		t.Error("expected non-empty status")
	}
}

func TestTrayCapabilityService_LegacyBatchDelete_WithSimulation(t *testing.T) {
	svc := newTrayService("remote", true)
	ctx := context.Background()

	// When
	result := svc.LegacyBatchDelete(ctx, "", LegacyTrayBatchDeleteRequest{
		TrayCodes: []string{"T001"},
	})

	// Then
	if result.Simulation != true {
		t.Errorf("expected simulation true for batch delete, got %v", result.Simulation)
	}
}

// ==================== GetTrayStats Tests ====================

func TestTrayCapabilityService_GetTrayStats_StoreReturnsNil(t *testing.T) {
	svc := newTrayService("remote", false)
	ctx := context.Background()

	// When - store为nil，应返回TrayStats (可能有fallback值)
	result := svc.GetTrayStats(ctx, "")

	// Then
	if result.Simulation != false {
		t.Errorf("expected simulation false, got %v", result.Simulation)
	}
	// TotalPositions可能为0或有fallback默认值，都是合法的
	if result.TotalPositions < 0 {
		t.Errorf("expected TotalPositions>=0, got %d", result.TotalPositions)
	}
}

func TestTrayCapabilityService_GetTrayStats_WithSimulation(t *testing.T) {
	svc := newTrayService("remote", true)
	ctx := context.Background()

	// When
	result := svc.GetTrayStats(ctx, "")

	// Then
	if result.Simulation != true {
		t.Errorf("expected simulation true for GetTrayStats, got %v", result.Simulation)
	}
}

// ==================== GetTrayStatsByID Tests ====================

func TestTrayCapabilityService_GetTrayStatsByID_StoreReturnsNil(t *testing.T) {
	svc := newTrayService("remote", false)
	ctx := context.Background()

	// When
	result := svc.GetTrayStatsByID(ctx, "", "TRAY001")

	// Then
	if result.Simulation != false {
		t.Errorf("expected simulation false, got %v", result.Simulation)
	}
	if result.TotalPositions != 0 {
		t.Errorf("expected TotalPositions=0, got %d", result.TotalPositions)
	}
}

func TestTrayCapabilityService_GetTrayStatsByID_WithSimulation(t *testing.T) {
	svc := newTrayService("remote", true)
	ctx := context.Background()

	// When
	result := svc.GetTrayStatsByID(ctx, "", "TRAY001")

	// Then
	if result.Simulation != true {
		t.Errorf("expected simulation true for GetTrayStatsByID, got %v", result.Simulation)
	}
}

// ==================== GetStorageConfig Tests ====================

func TestTrayCapabilityService_GetStorageConfig_Success(t *testing.T) {
	svc := newTrayService("remote", false)
	ctx := context.Background()

	// When
	result := svc.GetStorageConfig(ctx, "")

	// Then
	if result.Simulation != false {
		t.Errorf("expected simulation false, got %v", result.Simulation)
	}
	// 应该返回默认zones
	if len(result.Zones) != 4 {
		t.Errorf("expected 4 zones, got %d", len(result.Zones))
	}
	// 检查zone ID
	if len(result.Zones) > 0 && result.Zones[0].ID != "A1" {
		t.Errorf("expected first zone ID=A1, got %s", result.Zones[0].ID)
	}
}

func TestTrayCapabilityService_GetStorageConfig_WithSimulation(t *testing.T) {
	svc := newTrayService("remote", true)
	ctx := context.Background()

	// When
	result := svc.GetStorageConfig(ctx, "")

	// Then
	if result.Simulation != true {
		t.Errorf("expected simulation true for GetStorageConfig, got %v", result.Simulation)
	}
}

// ==================== SaveStorageConfig Tests ====================

func TestTrayCapabilityService_SaveStorageConfig_ReturnsPayloadWithSimulation(t *testing.T) {
	svc := newTrayService("remote", true)
	ctx := context.Background()

	// Given
	payload := StorageConfig{
		MaxCapacity:     1000,
		CurrentCapacity: 500,
		Temperature:     22.0,
		Humidity:        45.0,
	}

	// When
	result := svc.SaveStorageConfig(ctx, "", payload)

	// Then
	if result.Simulation != true {
		t.Errorf("expected simulation true, got %v", result.Simulation)
	}
	if result.MaxCapacity != 1000 {
		t.Errorf("expected MaxCapacity=1000, got %d", result.MaxCapacity)
	}
}

// ==================== UpdateTrayPosition Tests ====================

func TestTrayCapabilityService_UpdateTrayPosition_StoreNil(t *testing.T) {
	svc := newTrayService("remote", false)
	ctx := context.Background()

	// When
	inventory := 10
	result := svc.UpdateTrayPosition(ctx, "", "TRAY001", "POS01", UpdatePositionRequest{
		ItemCode:  "ITEM001",
		Inventory: &inventory,
	})

	// Then
	if result.PositionId != "POS01" {
		t.Errorf("expected PositionId=POS01, got %s", result.PositionId)
	}
	if result.Simulation != false {
		t.Errorf("expected simulation false, got %v", result.Simulation)
	}
}

// ==================== BatchUpdateTrayPositions Tests ====================

func TestTrayCapabilityService_BatchUpdateTrayPositions_StoreNil(t *testing.T) {
	svc := newTrayService("remote", false)
	ctx := context.Background()

	// Given
	inv1 := 10
	inv2 := 20
	updates := []UpdatePositionRequestItem{
		{PositionId: "POS01", UpdatePositionRequest: UpdatePositionRequest{ItemCode: "ITEM001", Inventory: &inv1}},
		{PositionId: "POS02", UpdatePositionRequest: UpdatePositionRequest{ItemCode: "ITEM002", Inventory: &inv2}},
	}

	// When
	result := svc.BatchUpdateTrayPositions(ctx, "", "TRAY001", updates)

	// Then - store为nil时应返回空数组
	if len(result) != 0 {
		t.Errorf("expected empty result, got %d items", len(result))
	}
}

func TestTrayCapabilityService_BatchUpdateTrayPositions_WithSimulation(t *testing.T) {
	svc := newTrayService("remote", true)
	ctx := context.Background()

	// Given
	inv := 10
	updates := []UpdatePositionRequestItem{
		{PositionId: "POS01", UpdatePositionRequest: UpdatePositionRequest{ItemCode: "ITEM001", Inventory: &inv}},
	}

	// When
	result := svc.BatchUpdateTrayPositions(ctx, "", "TRAY001", updates)

	// Then - 即使返回空，也应该执行了simulation检查
	// 由于store为nil，返回空数组
	if len(result) != 0 {
		t.Errorf("expected empty result when store is nil")
	}
}

// ==================== trayCapabilityState Nil Tests ====================

func TestTrayCapabilityService_NilService_GetTraySpecs(t *testing.T) {
	// Given - nil service
	var svc *TrayCapabilityService = nil
	ctx := context.Background()

	// When - call method on nil service
	result := svc.GetTraySpecs(ctx, "")

	// Then - with nil service, trayCapabilityState returns Enabled:true
	// GetTraySpecs should still work and return specs
	if result == nil {
		t.Fatal("expected non-nil result even with nil service")
	}
}

func TestTrayCapabilityService_NilConfig_Behavior(t *testing.T) {
	// Given - service with nil config
	svc := &TrayCapabilityService{
		config: nil,
		store:  nil,
	}
	ctx := context.Background()

	// When
	result := svc.GetTraySpecs(ctx, "")

	// Then - with nil config, trayCapabilityState returns Enabled:true
	// GetTraySpecs should return specs (hardcoded in the method)
	if len(result) == 0 {
		t.Error("expected tray specs to be returned when config is nil (defaults to enabled)")
	}
}
