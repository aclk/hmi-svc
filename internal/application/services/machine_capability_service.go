package services

import (
	"context"
	"fmt"
	"time"
)

type MachineCapabilityService struct {
	config *ConfigService
}

func NewMachineCapabilityService(config *ConfigService) *MachineCapabilityService {
	return &MachineCapabilityService{config: config}
}

func (s *MachineCapabilityService) machineCapabilityState(ctx context.Context, customerID string) CapabilityState {
	if s == nil || s.config == nil {
		return CapabilityState{Enabled: true}
	}
	return s.config.CapabilityState(ctx, CapabilityVLMControl, customerID)
}

func (s *MachineCapabilityService) ListMachines(ctx context.Context, customerID string) []Machine {
	state := s.machineCapabilityState(ctx, customerID)
	simulation := simulationEnabled(state)
	if !state.Enabled {
		return []Machine{}
	}

	machines := []Machine{
		{
			ID:          1,
			Name:        "VLM-001",
			Type:        "vertical_lift",
			Location:    "Warehouse A",
			Status:      "running",
			IP:          "192.168.1.100",
			Port:        502,
			Description: "Primary VLM unit",
			CreatedAt:   "2023-01-01T00:00:00Z",
			UpdatedAt:   time.Now().UTC().Format(time.RFC3339),
		},
		{
			ID:          2,
			Name:        "VLM-002",
			Type:        "vertical_lift",
			Location:    "Warehouse B",
			Status:      "stopped",
			IP:          "192.168.1.101",
			Port:        502,
			Description: "Secondary VLM unit",
			CreatedAt:   "2023-01-05T00:00:00Z",
			UpdatedAt:   time.Now().UTC().Add(-5 * time.Minute).Format(time.RFC3339),
		},
	}
	for i := range machines {
		machines[i].Simulation = simulation
	}
	return machines
}

func (s *MachineCapabilityService) GetMachine(ctx context.Context, customerID string, id int) (Machine, bool) {
	machines := s.ListMachines(ctx, customerID)
	for _, m := range machines {
		if m.ID == id {
			return m, true
		}
	}
	return Machine{}, false
}

func (s *MachineCapabilityService) MachineStatus(ctx context.Context, customerID string, machineID int) MachineStatus {
	state := s.machineCapabilityState(ctx, customerID)
	simulation := simulationEnabled(state)
	status := MachineStatus{
		ID:         fmt.Sprintf("%03d", machineID),
		Name:       fmt.Sprintf("VLM-%03d", machineID),
		Status:     "running",
		IsOnline:   true,
		Position:   Position{X: 0, Y: 0, Z: 0},
		LastUpdate: time.Now().UTC(),
		Simulation: simulation,
	}
	if !state.Enabled {
		status.Status = "disabled"
		status.IsOnline = false
	}
	return status
}

func (s *MachineCapabilityService) OperateMachine(ctx context.Context, customerID string, req MachineOperateRequest) MachineOperationResult {
	state := s.machineCapabilityState(ctx, customerID)
	simulation := simulationEnabled(state)
	result := MachineOperationResult{
		Operation:  req.Operation,
		Status:     "success",
		Message:    "Operation completed",
		Timestamp:  time.Now().UTC().Format(time.RFC3339),
		Simulation: simulation,
	}

	if req.TagName != "" {
		result.TagName = req.TagName
	}
	if req.Value != "" {
		result.Value = req.Value
	}
	if req.Parameters != nil {
		result.Parameters = req.Parameters
	}

	if !state.Enabled {
		result.Status = "rejected"
		result.Message = "Machine capability disabled for current mode"
		return result
	}

	switch req.Operation {
	case "start":
		result.Message = "Machine started"
	case "stop":
		result.Message = "Machine stopped"
	case "reset":
		result.Message = "Machine reset"
	case "move":
		result.Message = "Move command accepted"
		if result.Parameters == nil {
			result.Parameters = map[string]interface{}{"axis": "X", "distance": 100}
		}
	case "manualWrite":
		if result.Message == "Operation completed" {
			result.Message = "Tag write completed"
		}
	case "manualBatch":
		if result.Message == "Operation completed" {
			result.Message = "Batch operation executed"
		}
	default:
		result.Status = "unsupported"
		result.Message = fmt.Sprintf("Operation %s is not supported", req.Operation)
	}

	return result
}

func (s *MachineCapabilityService) TagValues(ctx context.Context, customerID string, tags []string) []MachineTagValue {
	state := s.machineCapabilityState(ctx, customerID)
	simulation := simulationEnabled(state)
	values := make([]MachineTagValue, 0, len(tags))
	for _, tag := range tags {
		values = append(values, MachineTagValue{
			TagName:    tag,
			PlcValue:   "0",
			Simulation: simulation,
		})
	}
	return values
}

func (s *MachineCapabilityService) TagDefinitions(ctx context.Context, customerID string, page string, size int) []MachineTagDefinition {
	state := s.machineCapabilityState(ctx, customerID)
	simulation := simulationEnabled(state)
	definitions := []MachineTagDefinition{
		{
			TagName:     "HMI_bReset",
			Description: "Reset command",
			PlcAddress:  "0001",
			PlcDataType: "BOOL",
			Simulation:  simulation,
		},
		{
			TagName:     "HMI_bStart",
			Description: "Start command",
			PlcAddress:  "0002",
			PlcDataType: "BOOL",
			Simulation:  simulation,
		},
		{
			TagName:     "PLC_Position",
			Description: "Current position",
			PlcAddress:  "1000",
			PlcDataType: "FLOAT",
			Simulation:  simulation,
		},
	}
	if !state.Enabled {
		return []MachineTagDefinition{}
	}
	return definitions
}

// Shared machine types

type Machine struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Type        string `json:"type"`
	Location    string `json:"location"`
	Status      string `json:"status"`
	IP          string `json:"ip"`
	Port        int    `json:"port"`
	Description string `json:"description"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
	Simulation  bool   `json:"simulation"`
}

type Position struct {
	X int `json:"x"`
	Y int `json:"y"`
	Z int `json:"z"`
}

type MachineStatus struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Status     string    `json:"status"`
	IsOnline   bool      `json:"isOnline"`
	Position   Position  `json:"position"`
	LastUpdate time.Time `json:"lastUpdate"`
	Simulation bool      `json:"simulation"`
}

type MachineOperateRequest struct {
	Operation  string                 `json:"operation" binding:"required"`
	TagName    string                 `json:"tagName,omitempty"`
	Value      string                 `json:"value,omitempty"`
	Parameters map[string]interface{} `json:"parameters,omitempty"`
}

type MachineOperationResult struct {
	Operation  string                 `json:"operation"`
	Status     string                 `json:"status"`
	Message    string                 `json:"message"`
	Timestamp  string                 `json:"timestamp"`
	Simulation bool                   `json:"simulation"`
	TagName    string                 `json:"tagName,omitempty"`
	Value      string                 `json:"value,omitempty"`
	Parameters map[string]interface{} `json:"parameters,omitempty"`
}

type MachineTagValue struct {
	TagName    string `json:"tagName"`
	PlcValue   string `json:"plcValue"`
	Simulation bool   `json:"simulation"`
}

type MachineTagDefinition struct {
	TagName     string `json:"tagName"`
	Description string `json:"description,omitempty"`
	PlcAddress  string `json:"plcAddress,omitempty"`
	PlcDataType string `json:"plcDataType,omitempty"`
	Simulation  bool   `json:"simulation"`
}
