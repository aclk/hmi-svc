package services

import (
	"context"
	"fmt"
	"sync"
	"time"

	"go-backend/internal/domain/vlm/entity"
	"go-backend/internal/infrastructure/external/plc"
)

// VLMService VLM智能仓库系统服务
type VLMService struct {
	plcClient           *plc.VLMPLCClient
	vlmSystemRepo       VLMSystemRepository
	trayRepo            TrayRepository
	materialBoxRepo     MaterialBoxRepository
	hardwareRepo        HardwareRepository
	assemblyRequestRepo AssemblyRequestRepository
	mutex               sync.RWMutex
	cache               map[string]interface{}
}

// VLMSystemRepository VLM系统仓储接口
type VLMSystemRepository interface {
	FindByID(id string) (*entity.VLMSystem, error)
	Save(system *entity.VLMSystem) error
	Update(system *entity.VLMSystem) error
	FindAll() ([]*entity.VLMSystem, error)
}

// TrayRepository 托盘仓储接口
type TrayRepository interface {
	FindByID(id string) (*entity.Tray, error)
	FindByCode(code string) (*entity.Tray, error)
	FindByStatus(status entity.TrayStatus) ([]*entity.Tray, error)
	FindByType(trayType entity.TrayType) ([]*entity.Tray, error)
	Save(tray *entity.Tray) error
	Update(tray *entity.Tray) error
	Delete(id string) error
	FindAll() ([]*entity.Tray, error)
}

// MaterialBoxRepository 料盒仓储接口
type MaterialBoxRepository interface {
	FindByID(id string) (*entity.MaterialBox, error)
	FindByCode(code string) (*entity.MaterialBox, error)
	FindByStatus(status entity.MaterialBoxStatus) ([]*entity.MaterialBox, error)
	FindByTrayID(trayID string) ([]*entity.MaterialBox, error)
	Save(materialBox *entity.MaterialBox) error
	Update(materialBox *entity.MaterialBox) error
	Delete(id string) error
	FindAll() ([]*entity.MaterialBox, error)
}

// HardwareRepository 硬件仓储接口
type HardwareRepository interface {
	FindByVLMSystemID(vlmSystemID string) (*entity.HardwareSystem, error)
	Save(hardware *entity.HardwareSystem) error
	Update(hardware *entity.HardwareSystem) error
}

// AssemblyRequestRepository 组装请求仓储接口
type AssemblyRequestRepository interface {
	FindByID(id string) (*entity.AssemblyRequest, error)
	FindByStatus(status entity.AssemblyRequestStatus) ([]*entity.AssemblyRequest, error)
	Save(request *entity.AssemblyRequest) error
	Update(request *entity.AssemblyRequest) error
	Delete(id string) error
}

// NewVLMService 创建VLM服务
func NewVLMService(
	plcClient *plc.VLMPLCClient,
	vlmSystemRepo VLMSystemRepository,
	trayRepo TrayRepository,
	materialBoxRepo MaterialBoxRepository,
	hardwareRepo HardwareRepository,
	assemblyRequestRepo AssemblyRequestRepository,
) *VLMService {
	return &VLMService{
		plcClient:           plcClient,
		vlmSystemRepo:       vlmSystemRepo,
		trayRepo:            trayRepo,
		materialBoxRepo:     materialBoxRepo,
		hardwareRepo:        hardwareRepo,
		assemblyRequestRepo: assemblyRequestRepo,
		cache:               make(map[string]interface{}),
	}
}

// VLM系统控制接口

// GetSystemStatus 获取VLM系统状态
func (s *VLMService) GetSystemStatus(ctx context.Context, systemID string) (*VLMSystemStatusResponse, error) {
	// 获取系统信息
	vlmSystem, err := s.vlmSystemRepo.FindByID(systemID)
	if err != nil {
		return nil, fmt.Errorf("failed to find VLM system: %w", err)
	}

	// 获取硬件状态
	hardware, err := s.hardwareRepo.FindByVLMSystemID(systemID)
	if err != nil {
		return nil, fmt.Errorf("failed to find hardware system: %w", err)
	}

	// 从PLC获取实时状态
	plcResponse, err := s.plcClient.GetSystemStatus(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get PLC status: %w", err)
	}

	// 组装响应
	response := &VLMSystemStatusResponse{
		SystemID:         systemID,
		Status:           vlmSystem.Status,
		Mode:             vlmSystem.Mode,
		CurrentPosition:  vlmSystem.CurrentPosition,
		ActiveTrays:      len(vlmSystem.ActiveTrays),
		QueuedOperations: len(vlmSystem.QueuedOperations),
		HardwareHealth:   hardware.GetSystemHealth(),
		PLCConnected:     plcResponse.Success,
		LastUpdate:       time.Now(),
	}

	return response, nil
}

// SetOperationMode 设置操作模式
func (s *VLMService) SetOperationMode(ctx context.Context, systemID string, mode entity.VLMOperationMode) error {
	vlmSystem, err := s.vlmSystemRepo.FindByID(systemID)
	if err != nil {
		return fmt.Errorf("failed to find VLM system: %w", err)
	}

	vlmSystem.Mode = mode
	vlmSystem.UpdatedAt = time.Now()

	return s.vlmSystemRepo.Update(vlmSystem)
}

// EmergencyStop 紧急停止
func (s *VLMService) EmergencyStop(ctx context.Context, systemID string) error {
	// 更新系统状态
	vlmSystem, err := s.vlmSystemRepo.FindByID(systemID)
	if err != nil {
		return fmt.Errorf("failed to find VLM system: %w", err)
	}

	vlmSystem.UpdateSystemStatus(entity.VLMStatusEmergency)
	err = s.vlmSystemRepo.Update(vlmSystem)
	if err != nil {
		return fmt.Errorf("failed to update system status: %w", err)
	}

	// 发送PLC紧急停止命令
	_, err = s.plcClient.EmergencyStop(ctx)
	if err != nil {
		return fmt.Errorf("failed to send emergency stop to PLC: %w", err)
	}

	return nil
}

// 托盘控制接口

// GetTrayList 获取托盘列表
func (s *VLMService) GetTrayList(ctx context.Context, filter TrayFilter) (*TrayListResponse, error) {
	var trays []*entity.Tray
	var err error

	// 根据过滤条件获取托盘
	if filter.Status != "" {
		trays, err = s.trayRepo.FindByStatus(entity.TrayStatus(filter.Status))
	} else if filter.Type != "" {
		trays, err = s.trayRepo.FindByType(entity.TrayType(filter.Type))
	} else {
		trays, err = s.trayRepo.FindAll()
	}

	if err != nil {
		return nil, fmt.Errorf("failed to get trays: %w", err)
	}

	// 转换为响应格式
	trayItems := make([]TrayListItem, len(trays))
	for i, tray := range trays {
		trayItems[i] = TrayListItem{
			ID:            tray.ID,
			Code:          tray.Code,
			Name:          tray.Name,
			Type:          string(tray.Type),
			Status:        string(tray.Status),
			Specification: tray.Specification,
			OccupiedUnits: len(tray.GetOccupiedUnits()),
			TotalUnits:    len(tray.StorageUnits),
			OccupancyRate: tray.CalculateOccupancyRate(),
			CurrentSlotID: tray.CurrentSlotID,
			LastPosition:  tray.LastPosition,
			UpdatedAt:     tray.UpdatedAt,
		}
	}

	return &TrayListResponse{
		Items: trayItems,
		Total: len(trayItems),
	}, nil
}

// MoveTrayToExit 移动托盘到出口
func (s *VLMService) MoveTrayToExit(ctx context.Context, request MoveTrayRequest) error {
	// 验证托盘
	tray, err := s.trayRepo.FindByID(request.TrayID)
	if err != nil {
		return fmt.Errorf("failed to find tray: %w", err)
	}

	if tray.Status != entity.TrayStatusActive {
		return fmt.Errorf("tray %s is not in active status", request.TrayID)
	}

	// 检查出口可用性
	vlmSystem, err := s.vlmSystemRepo.FindByID(request.SystemID)
	if err != nil {
		return fmt.Errorf("failed to find VLM system: %w", err)
	}

	if !vlmSystem.CanOperateExit(request.ExitLevel) {
		return fmt.Errorf("exit level %d is not available", request.ExitLevel)
	}

	// 更新托盘状态
	tray.Status = entity.TrayStatusInTransit
	tray.UpdatedAt = time.Now()
	err = s.trayRepo.Update(tray)
	if err != nil {
		return fmt.Errorf("failed to update tray status: %w", err)
	}

	// 发送PLC命令
	_, err = s.plcClient.MoveTrayToExit(ctx, request.TrayID, request.ExitLevel)
	if err != nil {
		// 回滚托盘状态
		tray.Status = entity.TrayStatusActive
		s.trayRepo.Update(tray)
		return fmt.Errorf("failed to move tray to exit: %w", err)
	}

	// 更新托盘位置
	tray.Status = entity.TrayStatusAtExit
	tray.UpdatedAt = time.Now()
	return s.trayRepo.Update(tray)
}

// 料盒组装接口

// CreateAssemblyRequest 创建组装请求
func (s *VLMService) CreateAssemblyRequest(ctx context.Context, request CreateAssemblyRequest) (*AssemblyRequestResponse, error) {
	// 验证料盒
	materialBoxes := make([]entity.MaterialBox, len(request.MaterialBoxIDs))
	for i, boxID := range request.MaterialBoxIDs {
		box, err := s.materialBoxRepo.FindByID(boxID)
		if err != nil {
			return nil, fmt.Errorf("failed to find material box %s: %w", boxID, err)
		}
		if !box.CanBeAssembled() {
			return nil, fmt.Errorf("material box %s cannot be assembled", boxID)
		}
		materialBoxes[i] = *box
	}

	// 验证目标托盘
	targetTray, err := s.trayRepo.FindByID(request.TargetTrayID)
	if err != nil {
		return nil, fmt.Errorf("failed to find target tray: %w", err)
	}

	if targetTray.Type != entity.TrayTypeEmpty {
		return nil, fmt.Errorf("target tray must be empty tray")
	}

	// 创建组装请求
	assemblyRequest := entity.CreateAssemblyRequest(
		request.MaterialBoxIDs,
		request.TargetTrayID,
		request.RequestedBy,
	)

	// 规划组装步骤
	err = assemblyRequest.PlanAssembly(materialBoxes, *targetTray)
	if err != nil {
		return nil, fmt.Errorf("failed to plan assembly: %w", err)
	}

	// 保存请求
	err = s.assemblyRequestRepo.Save(assemblyRequest)
	if err != nil {
		return nil, fmt.Errorf("failed to save assembly request: %w", err)
	}

	// 返回响应
	return &AssemblyRequestResponse{
		RequestID:         assemblyRequest.RequestID,
		Status:            string(assemblyRequest.Status),
		EstimatedDuration: assemblyRequest.EstimatedDuration,
		StepsCount:        len(assemblyRequest.AssemblySteps),
		CreatedAt:         assemblyRequest.RequestedAt,
	}, nil
}

// ExecuteAssemblyRequest 执行组装请求
func (s *VLMService) ExecuteAssemblyRequest(ctx context.Context, requestID string) error {
	// 获取组装请求
	assemblyRequest, err := s.assemblyRequestRepo.FindByID(requestID)
	if err != nil {
		return fmt.Errorf("failed to find assembly request: %w", err)
	}

	if assemblyRequest.Status != entity.AssemblyStatusQueued {
		return fmt.Errorf("assembly request %s is not in queued status", requestID)
	}

	// 开始执行
	assemblyRequest.Status = entity.AssemblyStatusExecuting
	now := time.Now()
	assemblyRequest.StartedAt = &now
	err = s.assemblyRequestRepo.Update(assemblyRequest)
	if err != nil {
		return fmt.Errorf("failed to update assembly request: %w", err)
	}

	// 转换为PLC命令参数
	plcParams := map[string]interface{}{
		"request_id":       requestID,
		"target_tray_id":   assemblyRequest.TargetTrayID,
		"material_box_ids": assemblyRequest.MaterialBoxIDs,
		"assembly_steps":   assemblyRequest.AssemblySteps,
	}

	// 发送组装命令到PLC
	_, err = s.plcClient.AssembleMaterialBoxes(ctx, plcParams)
	if err != nil {
		// 标记失败
		assemblyRequest.Status = entity.AssemblyStatusFailed
		s.assemblyRequestRepo.Update(assemblyRequest)
		return fmt.Errorf("failed to execute assembly on PLC: %w", err)
	}

	return nil
}

// 光栅控制接口（新功能）

// MeasureContentHeight 测量货物高度
func (s *VLMService) MeasureContentHeight(ctx context.Context, request HeightMeasureRequest) (*HeightMeasureResponse, error) {
	// 获取硬件系统
	_, err := s.hardwareRepo.FindByVLMSystemID(request.SystemID)
	if err != nil {
		return nil, fmt.Errorf("failed to find hardware system: %w", err)
	}

	// 准备光栅测量参数
	params := plc.GratingMeasureParams{
		GratingID:       request.GratingID,
		ReferenceTrayID: request.ReferenceTrayID,
		MeasureCount:    request.MeasureCount,
		AveragingWindow: request.AveragingWindow,
	}

	// 发送测量命令到PLC
	response, err := s.plcClient.MeasureHeight(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("failed to measure height: %w", err)
	}

	if !response.Success {
		return nil, fmt.Errorf("height measurement failed: %s", response.Error)
	}

	// 解析测量结果
	var measurementResult HeightMeasureResponse
	if data, ok := response.Data["height"].(float64); ok {
		measurementResult.Height = data
	}
	if data, ok := response.Data["tray_height"].(float64); ok {
		measurementResult.TrayHeight = data
	}
	if data, ok := response.Data["content_height"].(float64); ok {
		measurementResult.ContentHeight = data
	}
	if data, ok := response.Data["confidence"].(float64); ok {
		measurementResult.Confidence = data
	}

	measurementResult.GratingID = request.GratingID
	measurementResult.ReferenceTrayID = request.ReferenceTrayID
	measurementResult.Timestamp = time.Now()
	measurementResult.Success = true

	return &measurementResult, nil
}

// LED显示控制接口

// DisplayMessage 在LED上显示消息
func (s *VLMService) DisplayMessage(ctx context.Context, request LEDDisplayRequest) error {
	// 验证显示内容长度（单行100字符限制）
	if len(request.Content) > 100 && request.Mode == "fixed" {
		return fmt.Errorf("content too long for fixed display mode (max 100 characters)")
	}

	// 准备LED显示参数
	params := plc.LEDDisplayParams{
		DisplayID:   request.DisplayID,
		Content:     request.Content,
		Mode:        plc.LEDDisplayMode(request.Mode),
		Color:       plc.RGBColor{R: request.Color.R, G: request.Color.G, B: request.Color.B},
		Brightness:  request.Brightness,
		Duration:    request.Duration,
		ScrollSpeed: request.ScrollSpeed,
	}

	// 发送显示命令到PLC
	_, err := s.plcClient.DisplayOnLED(ctx, params)
	if err != nil {
		return fmt.Errorf("failed to display message on LED: %w", err)
	}

	// 更新硬件系统状态
	hardware, err := s.hardwareRepo.FindByVLMSystemID(request.SystemID)
	if err == nil {
		content := entity.DisplayContent{
			Type:     entity.ContentTypeText,
			Text:     request.Content,
			Color:    entity.RGBColor{R: request.Color.R, G: request.Color.G, B: request.Color.B},
			Pattern:  entity.DisplayPattern(request.Mode),
			Priority: request.Priority,
			Duration: request.Duration,
		}
		hardware.UpdateLEDDisplay(request.DisplayID, content)
		s.hardwareRepo.Update(hardware)
	}

	return nil
}

// 响应类型定义

type VLMSystemStatusResponse struct {
	SystemID         string                  `json:"system_id"`
	Status           entity.VLMSystemStatus  `json:"status"`
	Mode             entity.VLMOperationMode `json:"mode"`
	CurrentPosition  int                     `json:"current_position"`
	ActiveTrays      int                     `json:"active_trays"`
	QueuedOperations int                     `json:"queued_operations"`
	HardwareHealth   map[string]interface{}  `json:"hardware_health"`
	PLCConnected     bool                    `json:"plc_connected"`
	LastUpdate       time.Time               `json:"last_update"`
	Simulation       bool                    `json:"simulation"`
}

type TrayFilter struct {
	Status string `json:"status" form:"status"`
	Type   string `json:"type" form:"type"`
}

type TrayListItem struct {
	ID            string           `json:"id"`
	Code          string           `json:"code"`
	Name          string           `json:"name"`
	Type          string           `json:"type"`
	Status        string           `json:"status"`
	Specification entity.TraySpec  `json:"specification"`
	OccupiedUnits int              `json:"occupied_units"`
	TotalUnits    int              `json:"total_units"`
	OccupancyRate float64          `json:"occupancy_rate"`
	CurrentSlotID *string          `json:"current_slot_id,omitempty"`
	LastPosition  *entity.Position `json:"last_position,omitempty"`
	UpdatedAt     time.Time        `json:"updated_at"`
}

type TrayListResponse struct {
	Items      []TrayListItem `json:"items"`
	Total      int            `json:"total"`
	Simulation bool           `json:"simulation"`
}

type MoveTrayRequest struct {
	SystemID  string `json:"system_id"`
	TrayID    string `json:"tray_id"`
	ExitLevel int    `json:"exit_level"`
}

type CreateAssemblyRequest struct {
	MaterialBoxIDs []string `json:"material_box_ids"`
	TargetTrayID   string   `json:"target_tray_id"`
	RequestedBy    string   `json:"requested_by"`
}

type AssemblyRequestResponse struct {
	RequestID         string    `json:"request_id"`
	Status            string    `json:"status"`
	EstimatedDuration int       `json:"estimated_duration"`
	StepsCount        int       `json:"steps_count"`
	CreatedAt         time.Time `json:"created_at"`
	Simulation        bool      `json:"simulation"`
}

type HeightMeasureRequest struct {
	SystemID        string `json:"system_id"`
	GratingID       string `json:"grating_id"`
	ReferenceTrayID string `json:"reference_tray_id"`
	MeasureCount    int    `json:"measure_count"`
	AveragingWindow int    `json:"averaging_window"`
}

type HeightMeasureResponse struct {
	GratingID       string    `json:"grating_id"`
	ReferenceTrayID string    `json:"reference_tray_id"`
	Height          float64   `json:"height"`         // 总高度
	TrayHeight      float64   `json:"tray_height"`    // 托盘高度
	ContentHeight   float64   `json:"content_height"` // 内容高度
	Confidence      float64   `json:"confidence"`     // 置信度
	Success         bool      `json:"success"`
	Timestamp       time.Time `json:"timestamp"`
	Simulation      bool      `json:"simulation"`
}

type LEDDisplayRequest struct {
	SystemID    string   `json:"system_id"`
	DisplayID   string   `json:"display_id"`
	Content     string   `json:"content"`
	Mode        string   `json:"mode"` // "fixed" 或 "scroll"
	Color       RGBColor `json:"color"`
	Brightness  int      `json:"brightness"`
	Duration    int      `json:"duration"`
	ScrollSpeed int      `json:"scroll_speed,omitempty"`
	Priority    int      `json:"priority"`
}

type RGBColor struct {
	R int `json:"r"`
	G int `json:"g"`
	B int `json:"b"`
}
