package services

import (
	"context"
	"testing"

	infraConfig "go-backend/internal/infrastructure/config"
)

func newTestConfigService() *ConfigService {
	appConfig := infraConfig.NewConfig()
	raw := appConfig.GetRawConfig()
	*raw = infraConfig.Config{
		ActiveMode: "remote",
		Modes: []infraConfig.ModeProfile{
			{
				ID:          "remote",
				Name:        "Remote Production",
				Description: "Full integration",
				Capabilities: map[string]infraConfig.CapabilityOverride{
					"trayQueue":   {Enabled: true},
					"diagnostics": {Enabled: false},
				},
			},
			{
				ID:          "debug",
				Name:        "Local Debug",
				Description: "Use simulators",
				Capabilities: map[string]infraConfig.CapabilityOverride{
					"trayQueue": {
						Enabled: true,
						Config:  map[string]interface{}{"simulation": true},
					},
					"diagnostics": {
						Enabled: true,
						Config:  map[string]interface{}{"simulation": true, "heartbeatIntervalMs": 2000.0},
					},
				},
			},
		},
		Capabilities: map[string]infraConfig.CapabilityDefinition{
			"trayQueue": {
				Description:    "Tray queue capability",
				SupportedModes: []string{"remote", "debug"},
				Config:         map[string]interface{}{"simulation": false},
			},
			"diagnostics": {
				Description:    "Diagnostics capability",
				SupportedModes: []string{"remote", "debug"},
				Config:         map[string]interface{}{"heartbeatIntervalMs": 5000.0},
			},
		},
		CustomerCapabilities: map[string]map[string]infraConfig.CapabilityOverride{
			"customerA": {
				"diagnostics": {
					Enabled: true,
					Config:  map[string]interface{}{"heartbeatIntervalMs": 1000.0},
				},
			},
		},
	}

	return NewConfigService(appConfig)
}

func TestConfigService_ListModes(t *testing.T) {
	svc := newTestConfigService()
	ctx := context.Background()

	modes := svc.ListModes(ctx)
	if len(modes) != 2 {
		t.Fatalf("expected 2 modes, got %d", len(modes))
	}

	remote := findMode(t, modes, "remote")
	if !remote.Active {
		t.Fatalf("expected remote mode to be active")
	}
	trayState, ok := remote.Capabilities[CapabilityTrayQueue]
	if !ok {
		t.Fatalf("expected trayQueue capability in remote mode")
	}
	if !trayState.Enabled {
		t.Fatalf("expected trayQueue enabled in remote mode")
	}

	debugMode := findMode(t, modes, "debug")
	if debugMode.Active {
		t.Fatalf("expected debug mode to be inactive")
	}
	debugTray, ok := debugMode.Capabilities[CapabilityTrayQueue]
	if !ok {
		t.Fatalf("expected trayQueue capability in debug mode")
	}
	if !debugTray.Enabled {
		t.Fatalf("expected trayQueue enabled in debug mode")
	}
	if sim, ok := debugTray.Config["simulation"].(bool); !ok || !sim {
		t.Fatalf("expected simulation=true for debug trayQueue, got %#v", debugTray.Config["simulation"])
	}
}

func TestConfigService_ListCapabilities(t *testing.T) {
	svc := newTestConfigService()
	ctx := context.Background()

	caps := svc.ListCapabilities(ctx, "customerA")
	if len(caps) != 2 {
		t.Fatalf("expected 2 capabilities, got %d", len(caps))
	}
	capsMap := mapCapabilities(caps)

	tray := capsMap[CapabilityTrayQueue]
	if !tray.Enabled {
		t.Fatalf("expected trayQueue enabled for customerA")
	}
	if val, ok := tray.Config["simulation"].(bool); !ok || val {
		t.Fatalf("expected trayQueue simulation=false, got %#v", tray.Config["simulation"])
	}

	diag := capsMap[CapabilityDiagnostics]
	if !diag.Enabled {
		t.Fatalf("expected diagnostics enabled for customerA due to override")
	}
	if hb, ok := diag.Config["heartbeatIntervalMs"].(float64); !ok || hb != 1000.0 {
		t.Fatalf("expected diagnostics heartbeatIntervalMs=1000, got %#v", diag.Config["heartbeatIntervalMs"])
	}
}

func TestConfigService_CapabilityState(t *testing.T) {
	svc := newTestConfigService()
	ctx := context.Background()

	tray := svc.CapabilityState(ctx, CapabilityTrayQueue, "")
	if !tray.Enabled {
		t.Fatalf("expected trayQueue enabled for active mode")
	}
	if sim, ok := tray.Config["simulation"].(bool); !ok || sim {
		t.Fatalf("expected trayQueue simulation=false by default, got %#v", tray.Config["simulation"])
	}

	diagCustomer := svc.CapabilityState(ctx, CapabilityDiagnostics, "customerA")
	if !diagCustomer.Enabled {
		t.Fatalf("expected diagnostics enabled for customerA")
	}
	if hb, ok := diagCustomer.Config["heartbeatIntervalMs"].(float64); !ok || hb != 1000.0 {
		t.Fatalf("expected diagnostics heartbeat override to 1000, got %#v", diagCustomer.Config["heartbeatIntervalMs"])
	}

	diagDefault := svc.CapabilityState(ctx, CapabilityDiagnostics, "")
	if diagDefault.Enabled {
		t.Fatalf("expected diagnostics disabled for default customer")
	}
	if hb, ok := diagDefault.Config["heartbeatIntervalMs"].(float64); !ok || hb != 5000.0 {
		t.Fatalf("expected diagnostics base heartbeat 5000, got %#v", diagDefault.Config["heartbeatIntervalMs"])
	}
}

func findMode(t *testing.T, modes []ModeSummary, id string) ModeSummary {
	t.Helper()
	for _, m := range modes {
		if m.ID == id {
			return m
		}
	}
	t.Fatalf("mode %s not found", id)
	return ModeSummary{}
}

func mapCapabilities(list []CapabilitySummary) map[string]CapabilitySummary {
	result := make(map[string]CapabilitySummary, len(list))
	for _, c := range list {
		result[c.ID] = c
	}
	return result
}

func TestConfigService_ActivateMode(t *testing.T) {
	svc := newTestConfigService()
	err := svc.ActivateMode(context.Background(), "debug")
	if err != nil {
		t.Fatalf("unexpected error activating mode: %v", err)
	}

	modes := svc.ListModes(context.Background())
	debug := findMode(t, modes, "debug")
	if !debug.Active {
		t.Fatalf("expected debug mode to be active after activation")
	}

	if err := svc.ActivateMode(context.Background(), "missing"); err == nil {
		t.Fatalf("expected error when activating missing mode")
	}
}

func TestConfigService_UpsertCustomerCapability(t *testing.T) {
	svc := newTestConfigService()
	ctx := context.Background()

	summary, err := svc.UpsertCustomerCapability(ctx, CapabilityTrayQueue, CapabilityOverrideRequest{
		CustomerID: "customerB",
		Enabled:    true,
		Config:     map[string]interface{}{"simulation": true},
	})
	if err != nil {
		t.Fatalf("unexpected error upserting override: %v", err)
	}
	if !summary.Enabled {
		t.Fatalf("expected capability enabled after override")
	}
	if sim, ok := summary.Config["simulation"].(bool); !ok || !sim {
		t.Fatalf("expected simulation flag true after override, got %#v", summary.Config["simulation"])
	}

	summary, err = svc.UpsertCustomerCapability(ctx, CapabilityDiagnostics, CapabilityOverrideRequest{
		CustomerID: "customerB",
		Remove:     true,
	})
	if err != nil {
		t.Fatalf("unexpected error removing override: %v", err)
	}
	if summary.Enabled {
		t.Fatalf("expected diagnostics disabled after removing override")
	}
}
