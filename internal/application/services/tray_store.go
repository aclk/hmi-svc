package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"sync"
	"time"

	"gorm.io/gorm"
)

// TraySeed bootstraps tray data for stores.
type TraySeed struct {
	ID        string
	Name      string
	Spec      TraySpec
	Status    string
	LastSeen  string
	Weight    float64
	Position  string
	Positions []TrayPosition
}

// --- In-memory implementation ---

type inMemoryTray struct {
	ID        string
	Name      string
	Spec      TraySpec
	Status    string
	LastSeen  string
	Weight    float64
	Position  string
	Positions []TrayPosition
}

type InMemoryTrayStore struct {
	mu    sync.RWMutex
	trays map[string]*inMemoryTray
}

func NewInMemoryTrayStore(seeds []TraySeed) TrayDataStore {
	store := &InMemoryTrayStore{trays: make(map[string]*inMemoryTray)}
	if len(seeds) == 0 {
		seeds = defaultTraySeeds()
	}
	for _, seed := range seeds {
		store.trays[seed.ID] = &inMemoryTray{
			ID:        seed.ID,
			Name:      seed.Name,
			Spec:      seed.Spec,
			Status:    seed.Status,
			LastSeen:  seed.LastSeen,
			Weight:    seed.Weight,
			Position:  seed.Position,
			Positions: clonePositions(seed.Positions),
		}
	}
	return store
}

func (s *InMemoryTrayStore) ListTrays(ctx context.Context, page, size int) (*TrayListPage, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ids := make([]string, 0, len(s.trays))
	for id := range s.trays {
		ids = append(ids, id)
	}
	sort.Strings(ids)

	if size <= 0 {
		size = 20
	}
	if page <= 0 {
		page = 1
	}
	start := (page - 1) * size
	if start > len(ids) {
		start = len(ids)
	}
	end := start + size
	if end > len(ids) {
		end = len(ids)
	}

	items := make([]TraySummary, 0, end-start)
	for _, id := range ids[start:end] {
		tray := s.trays[id]
		total, occupied := computeOccupancy(tray.Positions)
		items = append(items, TraySummary{
			ID:                tray.ID,
			Name:              tray.Name,
			Spec:              tray.Spec,
			TotalPositions:    total,
			OccupiedPositions: occupied,
			OccupancyRate:     occupancyRate(total, occupied),
			Status:            tray.Status,
			LastUpdated:       tray.LastSeen,
		})
	}

	return &TrayListPage{
		Items: items,
		Total: len(s.trays),
		Page:  page,
		Size:  size,
	}, nil
}

func (s *InMemoryTrayStore) GetTray(ctx context.Context, trayID string) (*TrayInfo, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	tray, ok := s.trays[trayID]
	if !ok {
		return nil, ErrNotFound
	}
	total, occupied := computeOccupancy(tray.Positions)
	info := &TrayInfo{
		ID:                tray.ID,
		Name:              tray.Name,
		Spec:              tray.Spec,
		Positions:         clonePositions(tray.Positions),
		TotalPositions:    total,
		OccupiedPositions: occupied,
		OccupancyRate:     occupancyRate(total, occupied),
		LastUpdated:       tray.LastSeen,
	}
	return info, nil
}

func (s *InMemoryTrayStore) GetTrayPositions(ctx context.Context, trayID string, page, size int) (*TrayPositionsPage, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	tray, ok := s.trays[trayID]
	if !ok {
		return nil, ErrNotFound
	}
	positions := clonePositions(tray.Positions)

	if size <= 0 {
		size = 50
	}
	if page <= 0 {
		page = 1
	}
	start := (page - 1) * size
	if start > len(positions) {
		start = len(positions)
	}
	end := start + size
	if end > len(positions) {
		end = len(positions)
	}

	return &TrayPositionsPage{
		Items: positions[start:end],
		Total: len(positions),
		Page:  page,
		Size:  size,
	}, nil
}

func (s *InMemoryTrayStore) GetTrayStats(ctx context.Context) (*TrayStats, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	totalTrays := len(s.trays)
	totalPositions := 0
	occupied := 0
	maintenance := 0
	active := 0
	for _, tray := range s.trays {
		t, o := computeOccupancy(tray.Positions)
		totalPositions += t
		occupied += o
		if tray.Status == "maintenance" {
			maintenance++
		}
		if tray.Status == "active" {
			active++
		}
	}
	stats := &TrayStats{
		TotalTrays:        totalTrays,
		TotalPositions:    totalPositions,
		OccupiedPositions: occupied,
		OccupancyRate:     occupancyRate(totalPositions, occupied),
		ActiveTrays:       active,
		MaintenanceTrays:  maintenance,
	}
	return stats, nil
}

func (s *InMemoryTrayStore) LegacyList(ctx context.Context) (LegacyTrayList, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	configs := make([]LegacyTrayConfig, 0, len(s.trays))
	for _, tray := range s.trays {
		configs = append(configs, LegacyTrayConfig{
			TrayCode: tray.ID,
			TrayType: tray.Spec.Width, // placeholder mapping
			Weight:   tray.Weight,
			Position: tray.Position,
			Status:   tray.Status,
		})
	}
	sort.Slice(configs, func(i, j int) bool { return configs[i].TrayCode < configs[j].TrayCode })
	return LegacyTrayList{Trays: configs, Total: len(configs)}, nil
}

func (s *InMemoryTrayStore) UpdateTray(ctx context.Context, req LegacyTrayUpdateRequest) (LegacyTrayActionResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	tray, ok := s.trays[req.TrayCode]
	if !ok {
		return LegacyTrayActionResult{}, ErrNotFound
	}
	tray.Weight = req.Weight
	if req.Position != "" {
		tray.Position = req.Position
	}
	if req.Status != "" {
		tray.Status = req.Status
	}
	tray.LastSeen = time.Now().UTC().Format(time.RFC3339)
	return LegacyTrayActionResult{Status: "success", Message: "Tray updated", TrayCode: req.TrayCode}, nil
}

func (s *InMemoryTrayStore) DeleteTray(ctx context.Context, req LegacyTrayDeleteRequest) (LegacyTrayActionResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.trays[req.TrayCode]; !ok {
		return LegacyTrayActionResult{}, ErrNotFound
	}
	delete(s.trays, req.TrayCode)
	return LegacyTrayActionResult{Status: "success", Message: "Tray deleted", TrayCode: req.TrayCode}, nil
}

func (s *InMemoryTrayStore) BatchSetType(ctx context.Context, req LegacyTrayBatchSetTypeRequest) (LegacyTrayActionResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	affected := 0
	for _, code := range req.TrayCodes {
		if tray, ok := s.trays[code]; ok {
			tray.Weight = float64(req.TrayType)
			affected++
		}
	}
	return LegacyTrayActionResult{Status: "success", Message: "Tray type updated", TrayCodes: req.TrayCodes, TrayType: req.TrayType, AffectedCount: affected}, nil
}

func (s *InMemoryTrayStore) BatchMove(ctx context.Context, req LegacyTrayBatchMoveRequest) (LegacyTrayActionResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	affected := 0
	for _, code := range req.TrayCodes {
		if tray, ok := s.trays[code]; ok {
			tray.Position = req.Position
			affected++
		}
	}
	return LegacyTrayActionResult{Status: "success", Message: "Tray moved", TrayCodes: req.TrayCodes, Position: req.Position, AffectedCount: affected}, nil
}

func (s *InMemoryTrayStore) BatchDelete(ctx context.Context, req LegacyTrayBatchDeleteRequest) (LegacyTrayActionResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	affected := 0
	for _, code := range req.TrayCodes {
		if _, ok := s.trays[code]; ok {
			delete(s.trays, code)
			affected++
		}
	}
	return LegacyTrayActionResult{Status: "success", Message: "Tray deleted", TrayCodes: req.TrayCodes, AffectedCount: affected}, nil
}

func (s *InMemoryTrayStore) SimpleAction(ctx context.Context, message string) (LegacyTrayActionResult, error) {
	return LegacyTrayActionResult{Status: "success", Message: message}, nil
}

func (s *InMemoryTrayStore) UpdateTrayPosition(ctx context.Context, trayID, positionID string, req UpdatePositionRequest) (TrayPosition, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	tray, ok := s.trays[trayID]
	if !ok {
		return TrayPosition{}, ErrNotFound
	}
	for i := range tray.Positions {
		if tray.Positions[i].PositionId == positionID {
			if req.Status != "" {
				tray.Positions[i].Status = req.Status
			}
			if req.ItemCode != "" {
				tray.Positions[i].ItemCode = req.ItemCode
			}
			if req.ItemName != "" {
				tray.Positions[i].ItemName = req.ItemName
			}
			if req.Inventory != nil {
				tray.Positions[i].Inventory = *req.Inventory
			}
			if req.Capacity != nil {
				tray.Positions[i].Capacity = *req.Capacity
			}
			tray.Positions[i].LastUpdated = time.Now().UTC().Format(time.RFC3339)
			return tray.Positions[i], nil
		}
	}
	return TrayPosition{}, ErrNotFound
}

func (s *InMemoryTrayStore) BatchUpdatePositions(ctx context.Context, trayID string, updates []UpdatePositionRequestItem) ([]TrayPosition, error) {
	results := make([]TrayPosition, 0, len(updates))
	for _, upd := range updates {
		pos, err := s.UpdateTrayPosition(ctx, trayID, upd.PositionId, upd.UpdatePositionRequest)
		if err != nil {
			return results, err
		}
		results = append(results, pos)
	}
	return results, nil
}

func (s *InMemoryTrayStore) GetTrayStatsByID(ctx context.Context, trayID string) (*TrayStats, error) {
	info, err := s.GetTray(ctx, trayID)
	if err != nil {
		return nil, err
	}
	stats := &TrayStats{
		TotalTrays:        1,
		TotalPositions:    info.TotalPositions,
		OccupiedPositions: info.OccupiedPositions,
		OccupancyRate:     info.OccupancyRate,
		ActiveTrays:       1,
	}
	return stats, nil
}

// --- GORM implementation ---

type TrayRecord struct {
	ID            string `gorm:"primaryKey"`
	Name          string
	Status        string
	Weight        float64
	Position      string
	SpecJSON      string
	PositionsJSON string
	LastSeen      string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// NewGormTrayStore builds a persistent tray store backed by GORM.
func NewGormTrayStore(db *gorm.DB) (TrayDataStore, error) {
	if db == nil {
		return nil, errors.New("nil gorm db")
	}
	if err := db.AutoMigrate(&TrayRecord{}); err != nil {
		return nil, err
	}

	store := &GormTrayStore{db: db}
	if err := store.seedIfEmpty(defaultTraySeeds()); err != nil {
		return nil, err
	}
	return store, nil
}

type GormTrayStore struct {
	db *gorm.DB
}

func (s *GormTrayStore) seedIfEmpty(seeds []TraySeed) error {
	var count int64
	if err := s.db.Model(&TrayRecord{}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	for _, seed := range seeds {
		specBytes, _ := json.Marshal(seed.Spec)
		positionsBytes, _ := json.Marshal(seed.Positions)
		rec := TrayRecord{
			ID:            seed.ID,
			Name:          seed.Name,
			Status:        seed.Status,
			Weight:        seed.Weight,
			Position:      seed.Position,
			SpecJSON:      string(specBytes),
			PositionsJSON: string(positionsBytes),
			LastSeen:      seed.LastSeen,
			CreatedAt:     time.Now(),
			UpdatedAt:     time.Now(),
		}
		if err := s.db.Create(&rec).Error; err != nil {
			return err
		}
	}
	return nil
}

func (s *GormTrayStore) ListTrays(ctx context.Context, page, size int) (*TrayListPage, error) {
	if size <= 0 {
		size = 20
	}
	if page <= 0 {
		page = 1
	}
	offset := (page - 1) * size

	var records []TrayRecord
	if err := s.db.WithContext(ctx).Order("id ASC").Offset(offset).Limit(size).Find(&records).Error; err != nil {
		return nil, err
	}

	var total int64
	if err := s.db.WithContext(ctx).Model(&TrayRecord{}).Count(&total).Error; err != nil {
		return nil, err
	}

	items := make([]TraySummary, 0, len(records))
	for _, rec := range records {
		var spec TraySpec
		_ = json.Unmarshal([]byte(rec.SpecJSON), &spec)
		positions := decodePositions(rec.PositionsJSON)
		t, o := computeOccupancy(positions)
		items = append(items, TraySummary{
			ID:                rec.ID,
			Name:              rec.Name,
			Spec:              spec,
			TotalPositions:    t,
			OccupiedPositions: o,
			OccupancyRate:     occupancyRate(t, o),
			Status:            rec.Status,
			LastUpdated:       rec.LastSeen,
		})
	}

	return &TrayListPage{Items: items, Total: int(total), Page: page, Size: size}, nil
}

func (s *GormTrayStore) GetTray(ctx context.Context, trayID string) (*TrayInfo, error) {
	var rec TrayRecord
	if err := s.db.WithContext(ctx).First(&rec, "id = ?", trayID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	var spec TraySpec
	_ = json.Unmarshal([]byte(rec.SpecJSON), &spec)
	positions := decodePositions(rec.PositionsJSON)
	total, occupied := computeOccupancy(positions)
	info := &TrayInfo{
		ID:                rec.ID,
		Name:              rec.Name,
		Spec:              spec,
		Positions:         positions,
		TotalPositions:    total,
		OccupiedPositions: occupied,
		OccupancyRate:     occupancyRate(total, occupied),
		LastUpdated:       rec.LastSeen,
	}
	return info, nil
}

func (s *GormTrayStore) GetTrayPositions(ctx context.Context, trayID string, page, size int) (*TrayPositionsPage, error) {
	info, err := s.GetTray(ctx, trayID)
	if err != nil {
		return nil, err
	}
	positions := info.Positions
	if size <= 0 {
		size = 50
	}
	if page <= 0 {
		page = 1
	}
	start := (page - 1) * size
	if start > len(positions) {
		start = len(positions)
	}
	end := start + size
	if end > len(positions) {
		end = len(positions)
	}
	return &TrayPositionsPage{Items: positions[start:end], Total: len(positions), Page: page, Size: size}, nil
}

func (s *GormTrayStore) GetTrayStats(ctx context.Context) (*TrayStats, error) {
	var records []TrayRecord
	if err := s.db.WithContext(ctx).Find(&records).Error; err != nil {
		return nil, err
	}
	totalTrays := len(records)
	totalPositions := 0
	occupied := 0
	maintenance := 0
	active := 0
	for _, rec := range records {
		positions := decodePositions(rec.PositionsJSON)
		t, o := computeOccupancy(positions)
		totalPositions += t
		occupied += o
		if rec.Status == "maintenance" {
			maintenance++
		}
		if rec.Status == "active" {
			active++
		}
	}
	stats := &TrayStats{
		TotalTrays:        totalTrays,
		TotalPositions:    totalPositions,
		OccupiedPositions: occupied,
		OccupancyRate:     occupancyRate(totalPositions, occupied),
		ActiveTrays:       active,
		MaintenanceTrays:  maintenance,
	}
	return stats, nil
}

func (s *GormTrayStore) LegacyList(ctx context.Context) (LegacyTrayList, error) {
	var records []TrayRecord
	if err := s.db.WithContext(ctx).Order("id ASC").Find(&records).Error; err != nil {
		return LegacyTrayList{}, err
	}
	configs := make([]LegacyTrayConfig, 0, len(records))
	for _, rec := range records {
		configs = append(configs, LegacyTrayConfig{
			TrayCode: rec.ID,
			TrayType: int(rec.Weight),
			Weight:   rec.Weight,
			Position: rec.Position,
			Status:   rec.Status,
		})
	}
	return LegacyTrayList{Trays: configs, Total: len(configs)}, nil
}

func (s *GormTrayStore) UpdateTray(ctx context.Context, req LegacyTrayUpdateRequest) (LegacyTrayActionResult, error) {
	var rec TrayRecord
	if err := s.db.WithContext(ctx).First(&rec, "id = ?", req.TrayCode).Error; err != nil {
		return LegacyTrayActionResult{}, err
	}
	rec.Weight = req.Weight
	if req.Position != "" {
		rec.Position = req.Position
	}
	if req.Status != "" {
		rec.Status = req.Status
	}
	rec.LastSeen = time.Now().UTC().Format(time.RFC3339)
	if err := s.db.WithContext(ctx).Save(&rec).Error; err != nil {
		return LegacyTrayActionResult{}, err
	}
	return LegacyTrayActionResult{Status: "success", Message: "Tray updated", TrayCode: req.TrayCode}, nil
}

func (s *GormTrayStore) DeleteTray(ctx context.Context, req LegacyTrayDeleteRequest) (LegacyTrayActionResult, error) {
	if err := s.db.WithContext(ctx).Delete(&TrayRecord{}, "id = ?", req.TrayCode).Error; err != nil {
		return LegacyTrayActionResult{}, err
	}
	return LegacyTrayActionResult{Status: "success", Message: "Tray deleted", TrayCode: req.TrayCode}, nil
}

func (s *GormTrayStore) BatchSetType(ctx context.Context, req LegacyTrayBatchSetTypeRequest) (LegacyTrayActionResult, error) {
	if len(req.TrayCodes) == 0 {
		return LegacyTrayActionResult{}, nil
	}
	if err := s.db.WithContext(ctx).Model(&TrayRecord{}).Where("id IN ?", req.TrayCodes).Update("weight", req.TrayType).Error; err != nil {
		return LegacyTrayActionResult{}, err
	}
	return LegacyTrayActionResult{Status: "success", Message: "Tray type updated", TrayCodes: req.TrayCodes, TrayType: req.TrayType, AffectedCount: len(req.TrayCodes)}, nil
}

func (s *GormTrayStore) BatchMove(ctx context.Context, req LegacyTrayBatchMoveRequest) (LegacyTrayActionResult, error) {
	if len(req.TrayCodes) == 0 {
		return LegacyTrayActionResult{}, nil
	}
	if err := s.db.WithContext(ctx).Model(&TrayRecord{}).Where("id IN ?", req.TrayCodes).Updates(map[string]interface{}{"position": req.Position, "last_seen": time.Now().UTC().Format(time.RFC3339)}).Error; err != nil {
		return LegacyTrayActionResult{}, err
	}
	return LegacyTrayActionResult{Status: "success", Message: "Tray moved", TrayCodes: req.TrayCodes, Position: req.Position, AffectedCount: len(req.TrayCodes)}, nil
}

func (s *GormTrayStore) BatchDelete(ctx context.Context, req LegacyTrayBatchDeleteRequest) (LegacyTrayActionResult, error) {
	if len(req.TrayCodes) == 0 {
		return LegacyTrayActionResult{}, nil
	}
	if err := s.db.WithContext(ctx).Delete(&TrayRecord{}, "id IN ?", req.TrayCodes).Error; err != nil {
		return LegacyTrayActionResult{}, err
	}
	return LegacyTrayActionResult{Status: "success", Message: "Tray deleted", TrayCodes: req.TrayCodes, AffectedCount: len(req.TrayCodes)}, nil
}

func (s *GormTrayStore) SimpleAction(ctx context.Context, message string) (LegacyTrayActionResult, error) {
	return LegacyTrayActionResult{Status: "success", Message: message}, nil
}

func (s *GormTrayStore) UpdateTrayPosition(ctx context.Context, trayID, positionID string, req UpdatePositionRequest) (TrayPosition, error) {
	var rec TrayRecord
	if err := s.db.WithContext(ctx).First(&rec, "id = ?", trayID).Error; err != nil {
		return TrayPosition{}, err
	}
	positions := decodePositions(rec.PositionsJSON)
	updated := false
	for i := range positions {
		if positions[i].PositionId == positionID {
			if req.Status != "" {
				positions[i].Status = req.Status
			}
			if req.ItemCode != "" {
				positions[i].ItemCode = req.ItemCode
			}
			if req.ItemName != "" {
				positions[i].ItemName = req.ItemName
			}
			if req.Inventory != nil {
				positions[i].Inventory = *req.Inventory
			}
			if req.Capacity != nil {
				positions[i].Capacity = *req.Capacity
			}
			positions[i].LastUpdated = time.Now().UTC().Format(time.RFC3339)
			updated = true
			break
		}
	}
	if !updated {
		return TrayPosition{}, ErrNotFound
	}

	serialized, _ := json.Marshal(positions)
	rec.PositionsJSON = string(serialized)
	rec.LastSeen = time.Now().UTC().Format(time.RFC3339)
	if err := s.db.WithContext(ctx).Save(&rec).Error; err != nil {
		return TrayPosition{}, err
	}

	for _, pos := range positions {
		if pos.PositionId == positionID {
			return pos, nil
		}
	}
	return TrayPosition{}, ErrNotFound
}

func (s *GormTrayStore) BatchUpdatePositions(ctx context.Context, trayID string, updates []UpdatePositionRequestItem) ([]TrayPosition, error) {
	var rec TrayRecord
	if err := s.db.WithContext(ctx).First(&rec, "id = ?", trayID).Error; err != nil {
		return nil, err
	}
	positions := decodePositions(rec.PositionsJSON)
	result := make([]TrayPosition, 0, len(updates))

	for _, upd := range updates {
		updated := false
		for i := range positions {
			if positions[i].PositionId == upd.PositionId {
				if upd.Status != "" {
					positions[i].Status = upd.Status
				}
				if upd.ItemCode != "" {
					positions[i].ItemCode = upd.ItemCode
				}
				if upd.ItemName != "" {
					positions[i].ItemName = upd.ItemName
				}
				if upd.Inventory != nil {
					positions[i].Inventory = *upd.Inventory
				}
				if upd.Capacity != nil {
					positions[i].Capacity = *upd.Capacity
				}
				positions[i].LastUpdated = time.Now().UTC().Format(time.RFC3339)
				result = append(result, positions[i])
				updated = true
				break
			}
		}
		if !updated {
			return result, ErrNotFound
		}
	}

	serialized, _ := json.Marshal(positions)
	rec.PositionsJSON = string(serialized)
	rec.LastSeen = time.Now().UTC().Format(time.RFC3339)
	if err := s.db.WithContext(ctx).Save(&rec).Error; err != nil {
		return nil, err
	}

	return result, nil
}

func (s *GormTrayStore) GetTrayStatsByID(ctx context.Context, trayID string) (*TrayStats, error) {
	info, err := s.GetTray(ctx, trayID)
	if err != nil {
		return nil, err
	}
	stats := &TrayStats{
		TotalTrays:        1,
		TotalPositions:    info.TotalPositions,
		OccupiedPositions: info.OccupiedPositions,
		OccupancyRate:     info.OccupancyRate,
		ActiveTrays:       1,
	}
	return stats, nil
}

// --- helpers ---

func computeOccupancy(positions []TrayPosition) (total, occupied int) {
	total = len(positions)
	for _, pos := range positions {
		if pos.Status == "occupied" {
			occupied++
		}
	}
	return
}

func occupancyRate(total, occupied int) float64 {
	if total == 0 {
		return 0
	}
	return math.Round((float64(occupied)/float64(total))*1000) / 10
}

func clonePositions(src []TrayPosition) []TrayPosition {
	dst := make([]TrayPosition, len(src))
	copy(dst, src)
	return dst
}

func decodePositions(data string) []TrayPosition {
	var positions []TrayPosition
	_ = json.Unmarshal([]byte(data), &positions)
	return positions
}

func defaultTraySeeds() []TraySeed {
	now := time.Now().UTC().Format(time.RFC3339)
	return []TraySeed{
		{
			ID:        "T001",
			Name:      "托盘01",
			Spec:      TraySpec{Width: 800, Height: 600, Thickness: 35},
			Status:    "active",
			LastSeen:  now,
			Weight:    25.5,
			Position:  "A1-01",
			Positions: samplePositions("T001", 24, 6),
		},
		{
			ID:        "T002",
			Name:      "托盘02",
			Spec:      TraySpec{Width: 800, Height: 600, Thickness: 35},
			Status:    "active",
			LastSeen:  now,
			Weight:    30.0,
			Position:  "A1-02",
			Positions: samplePositions("T002", 24, 6),
		},
		{
			ID:        "T003",
			Name:      "托盘03",
			Spec:      TraySpec{Width: 1000, Height: 800, Thickness: 40},
			Status:    "active",
			LastSeen:  now,
			Weight:    40.0,
			Position:  "B1-01",
			Positions: samplePositions("T003", 40, 8),
		},
		{
			ID:        "T004",
			Name:      "托盘04",
			Spec:      TraySpec{Width: 600, Height: 400, Thickness: 30},
			Status:    "maintenance",
			LastSeen:  now,
			Weight:    20.0,
			Position:  "B1-02",
			Positions: samplePositions("T004", 16, 4),
		},
		{
			ID:        "T005",
			Name:      "托盘05",
			Spec:      TraySpec{Width: 800, Height: 600, Thickness: 35},
			Status:    "active",
			LastSeen:  now,
			Weight:    28.0,
			Position:  "B1-03",
			Positions: samplePositions("T005", 24, 6),
		},
	}
}

func samplePositions(trayID string, total, cols int) []TrayPosition {
	positions := make([]TrayPosition, 0, total)
	for i := 0; i < total; i++ {
		pos := TrayPosition{
			PositionId:  fmt.Sprintf("%s_%02d", trayID, i+1),
			X:           (i % cols) * 100,
			Y:           (i / cols) * 100,
			Width:       80,
			Height:      80,
			Inventory:   0,
			Capacity:    10,
			LastUpdated: time.Now().UTC().Format(time.RFC3339),
		}
		if i%3 == 0 {
			pos.Status = "occupied"
			pos.ItemCode = fmt.Sprintf("SKU%03d", i+1)
			pos.ItemName = fmt.Sprintf("物料%d", i+1)
			pos.Inventory = 5 + (i % 8)
		} else if i%7 == 0 {
			pos.Status = "reserved"
		} else {
			pos.Status = "empty"
		}
		positions = append(positions, pos)
	}
	return positions
}
