package services

import (
	"context"
	"errors"
	"sort"
)

// TrayDataStore abstracts tray persistence so the capability service can serve
// both REST and legacy handlers using real data (DB, adapters, etc.).
type TrayDataStore interface {
    ListTrays(ctx context.Context, page, size int) (*TrayListPage, error)
    GetTray(ctx context.Context, trayID string) (*TrayInfo, error)
    GetTrayPositions(ctx context.Context, trayID string, page, size int) (*TrayPositionsPage, error)
    GetTrayStats(ctx context.Context) (*TrayStats, error)
    GetTrayStatsByID(ctx context.Context, trayID string) (*TrayStats, error)

    LegacyList(ctx context.Context) (LegacyTrayList, error)
    UpdateTray(ctx context.Context, req LegacyTrayUpdateRequest) (LegacyTrayActionResult, error)
    DeleteTray(ctx context.Context, req LegacyTrayDeleteRequest) (LegacyTrayActionResult, error)
    BatchSetType(ctx context.Context, req LegacyTrayBatchSetTypeRequest) (LegacyTrayActionResult, error)
    BatchMove(ctx context.Context, req LegacyTrayBatchMoveRequest) (LegacyTrayActionResult, error)
    BatchDelete(ctx context.Context, req LegacyTrayBatchDeleteRequest) (LegacyTrayActionResult, error)
    SimpleAction(ctx context.Context, message string) (LegacyTrayActionResult, error)
    UpdateTrayPosition(ctx context.Context, trayID, positionID string, req UpdatePositionRequest) (TrayPosition, error)
    BatchUpdatePositions(ctx context.Context, trayID string, updates []UpdatePositionRequestItem) ([]TrayPosition, error)
}

// TrayCapabilityService orchestrates tray responses based on capability state.
type TrayCapabilityService struct {
	config   *ConfigService
	store    TrayDataStore
	fallback TrayDataStore
}

// NewTrayCapabilityService wires a capability-aware tray service. When store is
// nil we fall back to an in-memory store seeded with demo data.
func NewTrayCapabilityService(config *ConfigService, store TrayDataStore) *TrayCapabilityService {
	fallback := NewInMemoryTrayStore(nil)
	if store == nil {
		store = fallback
	}
	return &TrayCapabilityService{config: config, store: store, fallback: fallback}
}

func (s *TrayCapabilityService) trayCapabilityState(ctx context.Context, customerID string) CapabilityState {
	if s == nil || s.config == nil {
		return CapabilityState{Enabled: true}
	}
	return s.config.CapabilityState(ctx, CapabilityTrayQueue, customerID)
}

func (s *TrayCapabilityService) GetTraySpecs(ctx context.Context, customerID string) map[string]interface{} {
	state := s.trayCapabilityState(ctx, customerID)
	specs := map[string]TraySpec{
		"small":  {Width: 600, Height: 400, Thickness: 30},
		"medium": {Width: 800, Height: 600, Thickness: 35},
		"large":  {Width: 1000, Height: 800, Thickness: 40},
	}

	result := map[string]interface{}{"simulation": simulationEnabled(state)}
	keys := make([]string, 0, len(specs))
	for k := range specs {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, key := range keys {
		result[key] = specs[key]
	}
	return result
}

func (s *TrayCapabilityService) LegacyList(ctx context.Context, customerID string) LegacyTrayList {
	state := s.trayCapabilityState(ctx, customerID)
	simulation := simulationEnabled(state)
	if !state.Enabled {
		return LegacyTrayList{Trays: []LegacyTrayConfig{}, Total: 0, Simulation: simulation}
	}

	list, err := s.store.LegacyList(ctx)
	if err != nil && s.fallback != nil {
		list, _ = s.fallback.LegacyList(ctx)
	}
	list.Simulation = simulation
	return list
}

func (s *TrayCapabilityService) LegacyUpdateTray(ctx context.Context, customerID string, req LegacyTrayUpdateRequest) LegacyTrayActionResult {
	return s.wrapLegacyResult(ctx, customerID, func(store TrayDataStore) (LegacyTrayActionResult, error) {
		return store.UpdateTray(ctx, req)
	})
}

func (s *TrayCapabilityService) LegacyDeleteTray(ctx context.Context, customerID string, req LegacyTrayDeleteRequest) LegacyTrayActionResult {
	return s.wrapLegacyResult(ctx, customerID, func(store TrayDataStore) (LegacyTrayActionResult, error) {
		return store.DeleteTray(ctx, req)
	})
}

func (s *TrayCapabilityService) LegacyBatchSetType(ctx context.Context, customerID string, req LegacyTrayBatchSetTypeRequest) LegacyTrayActionResult {
	return s.wrapLegacyResult(ctx, customerID, func(store TrayDataStore) (LegacyTrayActionResult, error) {
		return store.BatchSetType(ctx, req)
	})
}

func (s *TrayCapabilityService) LegacyBatchMove(ctx context.Context, customerID string, req LegacyTrayBatchMoveRequest) LegacyTrayActionResult {
	return s.wrapLegacyResult(ctx, customerID, func(store TrayDataStore) (LegacyTrayActionResult, error) {
		return store.BatchMove(ctx, req)
	})
}

func (s *TrayCapabilityService) LegacyBatchDelete(ctx context.Context, customerID string, req LegacyTrayBatchDeleteRequest) LegacyTrayActionResult {
	return s.wrapLegacyResult(ctx, customerID, func(store TrayDataStore) (LegacyTrayActionResult, error) {
		return store.BatchDelete(ctx, req)
	})
}

func (s *TrayCapabilityService) LegacySimpleAction(ctx context.Context, customerID, message string) LegacyTrayActionResult {
	return s.wrapLegacyResult(ctx, customerID, func(store TrayDataStore) (LegacyTrayActionResult, error) {
		return store.SimpleAction(ctx, message)
	})
}

func (s *TrayCapabilityService) wrapLegacyResult(ctx context.Context, customerID string, fn func(TrayDataStore) (LegacyTrayActionResult, error)) LegacyTrayActionResult {
	state := s.trayCapabilityState(ctx, customerID)
	simulation := simulationEnabled(state)
	if !state.Enabled {
		return LegacyTrayActionResult{Status: "error", Message: "Tray capability disabled", Simulation: simulation}
	}

	res, err := fn(s.store)
	if err != nil && s.fallback != nil {
		if fallbackRes, fallbackErr := fn(s.fallback); fallbackErr == nil {
			fallbackRes.Simulation = simulation
			return fallbackRes
		}
	}

	if err != nil {
		return LegacyTrayActionResult{Status: "error", Message: err.Error(), Simulation: simulation}
	}
	res.Simulation = simulation
	return res
}

func (s *TrayCapabilityService) ListTrays(ctx context.Context, customerID string, page, size int) TrayListPage {
	state := s.trayCapabilityState(ctx, customerID)
	simulation := simulationEnabled(state)

	data, err := s.store.ListTrays(ctx, page, size)
	if err != nil && s.fallback != nil {
		data, _ = s.fallback.ListTrays(ctx, page, size)
	}
	if data == nil {
		return TrayListPage{Items: []TraySummary{}, Total: 0, Page: page, Size: size, Simulation: simulation}
	}

	for i := range data.Items {
		data.Items[i].Simulation = simulation
	}
	data.Simulation = simulation
	return *data
}

func (s *TrayCapabilityService) GetTray(ctx context.Context, customerID, trayID string) TrayInfo {
	state := s.trayCapabilityState(ctx, customerID)
	simulation := simulationEnabled(state)

	info, err := s.store.GetTray(ctx, trayID)
	if err != nil && s.fallback != nil {
		info, _ = s.fallback.GetTray(ctx, trayID)
	}
	if info == nil {
		return TrayInfo{ID: trayID, Positions: []TrayPosition{}, Simulation: simulation}
	}
	info.Simulation = simulation
	return *info
}

func (s *TrayCapabilityService) GetTrayPositions(ctx context.Context, customerID, trayID string, page, size int) TrayPositionsPage {
	state := s.trayCapabilityState(ctx, customerID)
	simulation := simulationEnabled(state)

	data, err := s.store.GetTrayPositions(ctx, trayID, page, size)
	if err != nil && s.fallback != nil {
		data, _ = s.fallback.GetTrayPositions(ctx, trayID, page, size)
	}
	if data == nil {
		return TrayPositionsPage{Items: []TrayPosition{}, Total: 0, Page: page, Size: size, Simulation: simulation}
	}
	for i := range data.Items {
		data.Items[i].Simulation = simulation
	}
	data.Simulation = simulation
	return *data
}

func (s *TrayCapabilityService) SearchTrayPositions(ctx context.Context, customerID string, criteria TrayPositionSearchCriteria) TrayPositionsPage {
	state := s.trayCapabilityState(ctx, customerID)
	simulation := simulationEnabled(state)

	page := criteria.Page
	if page <= 0 {
		page = 1
	}
	size := criteria.Size
	if size <= 0 {
		size = 50
	}

	collector := func(store TrayDataStore) []TrayPosition {
		result := make([]TrayPosition, 0)
		list, err := store.ListTrays(ctx, 1, 1000)
		if err != nil || list == nil {
			return result
		}
		for _, item := range list.Items {
			info, err := store.GetTray(ctx, item.ID)
			if err != nil || info == nil {
				continue
			}
			for _, pos := range info.Positions {
				if criteria.Match(pos) {
					pos.Simulation = simulation
					result = append(result, pos)
				}
			}
		}
		return result
	}

	matches := collector(s.store)
	if len(matches) == 0 && s.fallback != nil {
		matches = collector(s.fallback)
	}

	total := len(matches)
	start := (page - 1) * size
	if start > total {
		start = total
	}
	end := start + size
	if end > total {
		end = total
	}

	return TrayPositionsPage{
		Items:      matches[start:end],
		Total:      total,
		Page:       page,
		Size:       size,
		Simulation: simulation,
	}
}

func (s *TrayCapabilityService) GetTrayStats(ctx context.Context, customerID string) TrayStats {
    state := s.trayCapabilityState(ctx, customerID)
    simulation := simulationEnabled(state)

    stats, err := s.store.GetTrayStats(ctx)
	if err != nil && s.fallback != nil {
		stats, _ = s.fallback.GetTrayStats(ctx)
	}
	if stats == nil {
		return TrayStats{Simulation: simulation}
	}
	stats.Simulation = simulation
	return *stats
}

func (s *TrayCapabilityService) GetStorageConfig(ctx context.Context, customerID string) StorageConfig {
	stats := s.GetTrayStats(ctx, customerID)
	zones := []Zone{
		{ID: "A1", Name: "Zone A1", Capacity: max(stats.TotalPositions/4, 1), Status: "active"},
		{ID: "A2", Name: "Zone A2", Capacity: max(stats.TotalPositions/4, 1), Status: "active"},
		{ID: "B1", Name: "Zone B1", Capacity: max(stats.TotalPositions/4, 1), Status: "active"},
		{ID: "B2", Name: "Zone B2", Capacity: max(stats.TotalPositions/4, 1), Status: "maintenance"},
	}
	config := StorageConfig{
		MaxCapacity:     stats.TotalPositions,
		CurrentCapacity: stats.OccupiedPositions,
		Temperature:     22.5,
		Humidity:        45.0,
		Zones:           zones,
		Simulation:      stats.Simulation,
	}
	return config
}

func (s *TrayCapabilityService) SaveStorageConfig(ctx context.Context, customerID string, payload StorageConfig) StorageConfig {
    state := s.trayCapabilityState(ctx, customerID)
    payload.Simulation = simulationEnabled(state)
    return payload
}

func (s *TrayCapabilityService) UpdateTrayPosition(ctx context.Context, customerID, trayID, positionID string, req UpdatePositionRequest) TrayPosition {
    state := s.trayCapabilityState(ctx, customerID)
    simulation := simulationEnabled(state)
    if !state.Enabled {
        return TrayPosition{PositionId: positionID, Simulation: simulation}
    }

    pos, err := s.store.UpdateTrayPosition(ctx, trayID, positionID, req)
    if err != nil && s.fallback != nil {
        pos, err = s.fallback.UpdateTrayPosition(ctx, trayID, positionID, req)
    }
    if err != nil {
        return TrayPosition{PositionId: positionID, Simulation: simulation}
    }
    pos.Simulation = simulation
    return pos
}

func (s *TrayCapabilityService) BatchUpdateTrayPositions(ctx context.Context, customerID, trayID string, updates []UpdatePositionRequestItem) []TrayPosition {
    state := s.trayCapabilityState(ctx, customerID)
    simulation := simulationEnabled(state)
    if !state.Enabled {
        return []TrayPosition{}
    }

    results, err := s.store.BatchUpdatePositions(ctx, trayID, updates)
    if err != nil && s.fallback != nil {
        results, err = s.fallback.BatchUpdatePositions(ctx, trayID, updates)
    }
    if err != nil {
        return []TrayPosition{}
    }
    for i := range results {
        results[i].Simulation = simulation
    }
    return results
}

func (s *TrayCapabilityService) GetTrayStatsByID(ctx context.Context, customerID, trayID string) TrayStats {
    state := s.trayCapabilityState(ctx, customerID)
    simulation := simulationEnabled(state)

    stats, err := s.store.GetTrayStatsByID(ctx, trayID)
    if err != nil && s.fallback != nil {
        stats, err = s.fallback.GetTrayStatsByID(ctx, trayID)
    }
    if err != nil || stats == nil {
        return TrayStats{Simulation: simulation}
    }
    stats.Simulation = simulation
    return *stats
}

func simulationEnabled(state CapabilityState) bool {
	if state.Config == nil {
		return false
	}
	if v, ok := state.Config["simulation"].(bool); ok {
		return v
	}
	return false
}

// --- Shared tray DTOs (mirrors handler expectations) ---

type TraySpec struct {
	Width     int `json:"width"`
	Height    int `json:"height"`
	Thickness int `json:"thickness"`
}

type TraySummary struct {
	ID                string   `json:"id"`
	Name              string   `json:"name"`
	Spec              TraySpec `json:"spec"`
	TotalPositions    int      `json:"totalPositions"`
	OccupiedPositions int      `json:"occupiedPositions"`
	OccupancyRate     float64  `json:"occupancyRate"`
	Status            string   `json:"status"`
	LastUpdated       string   `json:"lastUpdated"`
	Simulation        bool     `json:"simulation"`
}

type TrayInfo struct {
	ID                string         `json:"id"`
	Name              string         `json:"name"`
	Spec              TraySpec       `json:"spec"`
	Positions         []TrayPosition `json:"positions"`
	TotalPositions    int            `json:"totalPositions"`
	OccupiedPositions int            `json:"occupiedPositions"`
	OccupancyRate     float64        `json:"occupancyRate"`
	LastUpdated       string         `json:"lastUpdated"`
	Simulation        bool           `json:"simulation"`
}

type TrayPosition struct {
	PositionId  string `json:"positionId"`
	X           int    `json:"x"`
	Y           int    `json:"y"`
	Width       int    `json:"width"`
	Height      int    `json:"height"`
	Status      string `json:"status"`
	ItemCode    string `json:"itemCode,omitempty"`
	ItemName    string `json:"itemName,omitempty"`
	Inventory   int    `json:"inventory"`
	Capacity    int    `json:"capacity"`
	LastUpdated string `json:"lastUpdated"`
	Simulation  bool   `json:"simulation"`
}

type TrayListPage struct {
	Items      []TraySummary `json:"items"`
	Total      int           `json:"total"`
	Page       int           `json:"page"`
	Size       int           `json:"size"`
	Simulation bool          `json:"simulation"`
}

type TrayPositionsPage struct {
	Items      []TrayPosition `json:"items"`
	Total      int            `json:"total"`
	Page       int            `json:"page"`
	Size       int            `json:"size"`
	Simulation bool           `json:"simulation"`
}

type TrayStats struct {
	TotalTrays        int     `json:"totalTrays"`
	TotalPositions    int     `json:"totalPositions"`
	OccupiedPositions int     `json:"occupiedPositions"`
	OccupancyRate     float64 `json:"occupancyRate"`
	ActiveTrays       int     `json:"activeTrays"`
	MaintenanceTrays  int     `json:"maintenanceTrays"`
	Simulation        bool    `json:"simulation"`
}

type LegacyTrayActionResult struct {
	Status        string   `json:"status"`
	Message       string   `json:"message"`
	Simulation    bool     `json:"simulation"`
	TrayCode      string   `json:"trayCode,omitempty"`
	TrayCodes     []string `json:"trayCodes,omitempty"`
	TrayType      int      `json:"trayType,omitempty"`
	Position      string   `json:"position,omitempty"`
	AffectedCount int      `json:"affectedCount,omitempty"`
}

type LegacyTrayConfig struct {
	TrayCode string  `json:"trayCode"`
	TrayType int     `json:"trayType"`
	Weight   float64 `json:"weight"`
	Position string  `json:"position"`
	Status   string  `json:"status"`
}

type LegacyTrayList struct {
	Trays      []LegacyTrayConfig `json:"trays"`
	Total      int                `json:"total"`
	Simulation bool               `json:"simulation"`
}

type LegacyTrayUpdateRequest struct {
	TrayCode string  `json:"trayCode" binding:"required"`
	TrayType int     `json:"trayType"`
	Weight   float64 `json:"weight"`
	Position string  `json:"position"`
	Status   string  `json:"status"`
}

type LegacyTrayDeleteRequest struct {
	TrayCode string `json:"trayCode" binding:"required"`
}

type LegacyTrayBatchSetTypeRequest struct {
	TrayCodes []string `json:"trayCodes" binding:"required"`
	TrayType  int      `json:"trayType" binding:"required"`
}

type LegacyTrayBatchMoveRequest struct {
	TrayCodes []string `json:"trayCodes" binding:"required"`
	Position  string   `json:"position" binding:"required"`
}

type LegacyTrayBatchDeleteRequest struct {
	TrayCodes []string `json:"trayCodes" binding:"required"`
}

type UpdatePositionRequest struct {
	Status    string `json:"status,omitempty"`
	ItemCode  string `json:"itemCode,omitempty"`
	ItemName  string `json:"itemName,omitempty"`
	Inventory *int   `json:"inventory,omitempty"`
	Capacity  *int   `json:"capacity,omitempty"`
}

type StorageConfig struct {
	MaxCapacity     int     `json:"maxCapacity"`
	CurrentCapacity int     `json:"currentCapacity"`
	Temperature     float64 `json:"temperature"`
	Humidity        float64 `json:"humidity"`
	Zones           []Zone  `json:"zones"`
	Simulation      bool    `json:"simulation"`
}

type Zone struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Capacity int    `json:"capacity"`
	Status   string `json:"status"`
}

type UpdatePositionRequestItem struct {
	PositionId string
	UpdatePositionRequest
}

type TrayPositionSearchCriteria struct {
	Status   string
	ItemCode string
	ItemName string
	Page     int
	Size     int
}

func (c TrayPositionSearchCriteria) Match(pos TrayPosition) bool {
	if c.Status != "" && pos.Status != c.Status {
		return false
	}
	if c.ItemCode != "" && pos.ItemCode != c.ItemCode {
		return false
	}
	if c.ItemName != "" && pos.ItemName != c.ItemName {
		return false
	}
	return true
}

var ErrNotFound = errors.New("tray not found")

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
