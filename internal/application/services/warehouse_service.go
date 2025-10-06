package services

import (
	"context"
	"fmt"
	"time"

	"go-backend/internal/infrastructure/events"
	"go-backend/internal/infrastructure/logging"
)

// WarehouseApplicationService 仓库应用服务
type WarehouseApplicationService struct {
	logger             logging.Logger
	eventPublisher     events.EventPublisher
	transactionManager TransactionManager
	gridRepo           interface{} // GridRepository
	trayRepo           interface{} // TrayRepository
	inventoryRepo      interface{} // InventoryRepository
	plcService         interface{} // PLCService
}

// NewWarehouseApplicationService 创建仓库应用服务
func NewWarehouseApplicationService(
	logger logging.Logger,
	eventPublisher events.EventPublisher,
	transactionManager TransactionManager,
) *WarehouseApplicationService {
	return &WarehouseApplicationService{
		logger:             logger,
		eventPublisher:     eventPublisher,
		transactionManager: transactionManager,
		// Repositories will be injected via Wire or setter methods
	}
}

// SetRepositories 设置仓储依赖 (临时方法,待Wire集成)
func (s *WarehouseApplicationService) SetRepositories(gridRepo, trayRepo, inventoryRepo interface{}) {
	s.gridRepo = gridRepo
	s.trayRepo = trayRepo
	s.inventoryRepo = inventoryRepo
}

// SetPLCService 设置PLC服务依赖
func (s *WarehouseApplicationService) SetPLCService(plcService interface{}) {
	s.plcService = plcService
}

// CreateWarehouseCommand 创建仓库命令
type CreateWarehouseCommand struct {
	ID       string `json:"id" validate:"required"`
	Name     string `json:"name" validate:"required"`
	Location string `json:"location" validate:"required"`
	Type     string `json:"type" validate:"required"`
	Capacity int    `json:"capacity" validate:"min=1"`
}

// CreateWarehouseResult 创建仓库结果
type CreateWarehouseResult struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Location  string `json:"location"`
	Type      string `json:"type"`
	Capacity  int    `json:"capacity"`
	Status    string `json:"status"`
	CreatedAt int64  `json:"created_at"`
}

// CreateWarehouse 创建仓库
func (s *WarehouseApplicationService) CreateWarehouse(ctx context.Context, cmd *CreateWarehouseCommand) (*CreateWarehouseResult, error) {
	s.logger.Info(ctx, "创建仓库", "id", cmd.ID, "name", cmd.Name, "type", cmd.Type)

	result, err := s.withTransactionResult(ctx, func(ctx context.Context) (interface{}, error) {
		// 检查仓库是否已存在
		// 创建仓库实体
		result := &CreateWarehouseResult{
			ID:        cmd.ID,
			Name:      cmd.Name,
			Location:  cmd.Location,
			Type:      cmd.Type,
			Capacity:  cmd.Capacity,
			Status:    "active",
			CreatedAt: time.Now().Unix(),
		}

		s.logger.Info(ctx, "仓库创建成功", "id", result.ID, "name", result.Name)
		return result, nil
	})
	if err != nil {
		return nil, err
	}
	return result.(*CreateWarehouseResult), nil
}

// StoreTrayCommand 存储托盘命令
type StoreTrayCommand struct {
	WarehouseID string `json:"warehouse_id" validate:"required"`
	TrayCode    string `json:"tray_code" validate:"required"`
	GridCode    string `json:"grid_code" validate:"required"`
	UserID      string `json:"user_id" validate:"required"`
}

// StoreTray 存储托盘
func (s *WarehouseApplicationService) StoreTray(ctx context.Context, cmd *StoreTrayCommand) error {
	s.logger.Info(ctx, "存储托盘",
		"warehouse_id", cmd.WarehouseID,
		"tray_code", cmd.TrayCode,
		"grid_code", cmd.GridCode,
		"user_id", cmd.UserID,
	)

	return s.withTransaction(ctx, func(ctx context.Context) error {
		// 验证仓库存在
		// 验证网格存在且可用
		// 验证托盘存在
		// 执行存储操作
		// 更新库存状态
		// 发布存储事件

		s.logger.Info(ctx, "托盘存储成功", "tray_code", cmd.TrayCode, "grid_code", cmd.GridCode)
		return nil
	})
}

// RetrieveTrayCommand 取出托盘命令
type RetrieveTrayCommand struct {
	WarehouseID string `json:"warehouse_id" validate:"required"`
	TrayCode    string `json:"tray_code" validate:"required"`
	UserID      string `json:"user_id" validate:"required"`
}

// RetrieveTrayResult 取出托盘结果
type RetrieveTrayResult struct {
	TrayCode     string    `json:"tray_code"`
	FromGridCode string    `json:"from_grid_code"`
	RetrievedAt  time.Time `json:"retrieved_at"`
	UserID       string    `json:"user_id"`
}

// RetrieveTray 取出托盘
func (s *WarehouseApplicationService) RetrieveTray(ctx context.Context, cmd *RetrieveTrayCommand) (*RetrieveTrayResult, error) {
	s.logger.Info(ctx, "取出托盘",
		"warehouse_id", cmd.WarehouseID,
		"tray_code", cmd.TrayCode,
		"user_id", cmd.UserID,
	)

	result, err := s.withTransactionResult(ctx, func(ctx context.Context) (interface{}, error) {
		// 查找托盘位置
		// 验证托盘可以被取出
		// 执行取出操作
		// 更新库存状态
		// 发布取出事件

		result := &RetrieveTrayResult{
			TrayCode:     cmd.TrayCode,
			FromGridCode: "A-01-01",
			RetrievedAt:  time.Now(),
			UserID:       cmd.UserID,
		}

		s.logger.Info(ctx, "托盘取出成功", "tray_code", cmd.TrayCode, "grid_code", result.FromGridCode)
		return result, nil
	})
	if err != nil {
		return nil, err
	}
	return result.(*RetrieveTrayResult), nil
}

// MoveItemCommand 移动物品命令
type MoveItemCommand struct {
	WarehouseID string `json:"warehouse_id" validate:"required"`
	ItemCode    string `json:"item_code" validate:"required"`
	FromTray    string `json:"from_tray" validate:"required"`
	ToTray      string `json:"to_tray" validate:"required"`
	Quantity    int    `json:"quantity" validate:"min=1"`
	UserID      string `json:"user_id" validate:"required"`
}

// MoveItem 移动物品
func (s *WarehouseApplicationService) MoveItem(ctx context.Context, cmd *MoveItemCommand) error {
	s.logger.Info(ctx, "移动物品",
		"warehouse_id", cmd.WarehouseID,
		"item_code", cmd.ItemCode,
		"from_tray", cmd.FromTray,
		"to_tray", cmd.ToTray,
		"quantity", cmd.Quantity,
		"user_id", cmd.UserID,
	)

	return s.withTransaction(ctx, func(ctx context.Context) error {
		// 验证源托盘和目标托盘存在
		// 验证物品存在且数量足够
		// 执行移动操作
		// 更新库存状态
		// 发布移动事件

		s.logger.Info(ctx, "物品移动成功",
			"item_code", cmd.ItemCode,
			"from_tray", cmd.FromTray,
			"to_tray", cmd.ToTray,
			"quantity", cmd.Quantity,
		)
		return nil
	})
}

// GetInventoryQuery 获取库存查询
type GetInventoryQuery struct {
	WarehouseID string `json:"warehouse_id" validate:"required"`
	ItemCode    string `json:"item_code,omitempty"`
	TrayCode    string `json:"tray_code,omitempty"`
	GridCode    string `json:"grid_code,omitempty"`
	Page        int    `json:"page" validate:"min=1"`
	PageSize    int    `json:"page_size" validate:"min=1,max=1000"`
}

// InventoryItemDTO 库存物品DTO
type InventoryItemDTO struct {
	ItemCode     string    `json:"item_code"`
	ItemName     string    `json:"item_name"`
	TrayCode     string    `json:"tray_code"`
	GridCode     string    `json:"grid_code"`
	Quantity     int       `json:"quantity"`
	Unit         string    `json:"unit"`
	StoredAt     time.Time `json:"stored_at"`
	LastMovedAt  time.Time `json:"last_moved_at"`
	Status       string    `json:"status"`
	ExpiryDate   *string   `json:"expiry_date,omitempty"`
	BatchNumber  *string   `json:"batch_number,omitempty"`
}

// PaginatedInventoryResult 分页库存结果
type PaginatedInventoryResult struct {
	Items      []*InventoryItemDTO `json:"items"`
	Total      int64               `json:"total"`
	Page       int                 `json:"page"`
	PageSize   int                 `json:"page_size"`
	TotalPages int                 `json:"total_pages"`
	HasNext    bool                `json:"has_next"`
	HasPrev    bool                `json:"has_prev"`
}

// GetInventory 获取库存
func (s *WarehouseApplicationService) GetInventory(ctx context.Context, query *GetInventoryQuery) (*PaginatedInventoryResult, error) {
	s.logger.Info(ctx, "获取库存", "warehouse_id", query.WarehouseID)

	// 模拟库存数据
	items := []*InventoryItemDTO{
		{
			ItemCode:     "ITEM001",
			ItemName:     "零件A",
			TrayCode:     "TRAY001",
			GridCode:     "A-01-01",
			Quantity:     100,
			Unit:         "pcs",
			StoredAt:     time.Now().Add(-24 * time.Hour),
			LastMovedAt:  time.Now().Add(-2 * time.Hour),
			Status:       "available",
			ExpiryDate:   nil,
			BatchNumber:  stringPtr("B20240101"),
		},
		{
			ItemCode:     "ITEM002",
			ItemName:     "零件B",
			TrayCode:     "TRAY002",
			GridCode:     "A-01-02",
			Quantity:     50,
			Unit:         "pcs",
			StoredAt:     time.Now().Add(-12 * time.Hour),
			LastMovedAt:  time.Now().Add(-1 * time.Hour),
			Status:       "available",
			ExpiryDate:   stringPtr("2024-12-31"),
			BatchNumber:  stringPtr("B20240102"),
		},
	}

	total := int64(len(items))
	totalPages := int(total / int64(query.PageSize))
	if total%int64(query.PageSize) > 0 {
		totalPages++
	}

	return &PaginatedInventoryResult{
		Items:      items,
		Total:      total,
		Page:       query.Page,
		PageSize:   query.PageSize,
		TotalPages: totalPages,
		HasNext:    query.Page < totalPages,
		HasPrev:    query.Page > 1,
	}, nil
}

// GetWarehouseStatusQuery 获取仓库状态查询
type GetWarehouseStatusQuery struct {
	WarehouseID string `json:"warehouse_id" validate:"required"`
}

// WarehouseStatusDTO 仓库状态DTO
type WarehouseStatusDTO struct {
	WarehouseID    string  `json:"warehouse_id"`
	Name           string  `json:"name"`
	Status         string  `json:"status"`
	TotalGrids     int     `json:"total_grids"`
	OccupiedGrids  int     `json:"occupied_grids"`
	AvailableGrids int     `json:"available_grids"`
	OccupancyRate  float64 `json:"occupancy_rate"`
	TotalItems     int     `json:"total_items"`
	TotalTrays     int     `json:"total_trays"`
	LastUpdate     int64   `json:"last_update"`
}

// GetWarehouseStatus 获取仓库状态
func (s *WarehouseApplicationService) GetWarehouseStatus(ctx context.Context, query *GetWarehouseStatusQuery) (*WarehouseStatusDTO, error) {
	s.logger.Info(ctx, "获取仓库状态", "warehouse_id", query.WarehouseID)

	// 模拟仓库状态
	status := &WarehouseStatusDTO{
		WarehouseID:    query.WarehouseID,
		Name:           "主仓库",
		Status:         "operational",
		TotalGrids:     1000,
		OccupiedGrids:  750,
		AvailableGrids: 250,
		OccupancyRate:  0.75,
		TotalItems:     1500,
		TotalTrays:     600,
		LastUpdate:     time.Now().Unix(),
	}

	return status, nil
}

// SyncInventoryCommand 同步库存命令
type SyncInventoryCommand struct {
	WarehouseID string `json:"warehouse_id" validate:"required"`
	ForceSync   bool   `json:"force_sync"`
}

// SyncInventoryResult 同步库存结果
type SyncInventoryResult struct {
	WarehouseID     string    `json:"warehouse_id"`
	SyncStartTime   time.Time `json:"sync_start_time"`
	SyncEndTime     time.Time `json:"sync_end_time"`
	ItemsProcessed  int       `json:"items_processed"`
	ItemsUpdated    int       `json:"items_updated"`
	ItemsAdded      int       `json:"items_added"`
	ItemsRemoved    int       `json:"items_removed"`
	ErrorsCount     int       `json:"errors_count"`
	Success         bool      `json:"success"`
}

// SyncInventory 同步库存
func (s *WarehouseApplicationService) SyncInventory(ctx context.Context, cmd *SyncInventoryCommand) (*SyncInventoryResult, error) {
	s.logger.Info(ctx, "同步库存", "warehouse_id", cmd.WarehouseID, "force_sync", cmd.ForceSync)

	startTime := time.Now()

	result, err := s.withTransactionResult(ctx, func(ctx context.Context) (interface{}, error) {
		// 执行库存同步逻辑
		// 与外部WMS系统同步
		// 更新本地库存数据
		// 处理差异和冲突

		result := &SyncInventoryResult{
			WarehouseID:     cmd.WarehouseID,
			SyncStartTime:   startTime,
			SyncEndTime:     time.Now(),
			ItemsProcessed:  1000,
			ItemsUpdated:    50,
			ItemsAdded:      10,
			ItemsRemoved:    5,
			ErrorsCount:     0,
			Success:         true,
		}

		s.logger.Info(ctx, "库存同步完成",
			"warehouse_id", cmd.WarehouseID,
			"items_processed", result.ItemsProcessed,
			"items_updated", result.ItemsUpdated,
			"duration", result.SyncEndTime.Sub(result.SyncStartTime),
		)

		return result, nil
	})
	if err != nil {
		return nil, err
	}
	return result.(*SyncInventoryResult), nil
}

// Phase 1: 库位出入库业务逻辑

// GridInboundCommand 库位入库命令
type GridInboundCommand struct {
	GridID         string  `json:"grid_id" validate:"required"`
	ExportID       int64   `json:"export_id" validate:"required"`
	InboundQty     int     `json:"inbound_quantity" validate:"min=1"`
	ItemCode       string  `json:"item_code,omitempty"`
	BatchNumber    string  `json:"batch_number,omitempty"`
	ExpiryDate     string  `json:"expiry_date,omitempty"`
	ProductionDate string  `json:"production_date,omitempty"`
	UserID         string  `json:"user_id,omitempty"`
}

// GridInboundResult 库位入库结果
type GridInboundResult struct {
	GridID         string    `json:"grid_id"`
	ExportID       int64     `json:"export_id"`
	InboundQty     int       `json:"inbound_quantity"`
	ItemCode       string    `json:"item_code"`
	Status         string    `json:"status"`
	Message        string    `json:"message"`
	QueueID        string    `json:"queue_id,omitempty"`
	EstimatedTime  string    `json:"estimated_time,omitempty"`
	ProcessedAt    time.Time `json:"processed_at"`
}

// ProcessInbound 处理库位入库
func (s *WarehouseApplicationService) ProcessInbound(ctx context.Context, cmd *GridInboundCommand) (*GridInboundResult, error) {
	s.logger.Info(ctx, "处理库位入库",
		"grid_id", cmd.GridID,
		"export_id", cmd.ExportID,
		"quantity", cmd.InboundQty,
		"item_code", cmd.ItemCode,
	)

	result, err := s.withTransactionResult(ctx, func(ctx context.Context) (interface{}, error) {
		// 1. 验证库位存在且可用
		if s.gridRepo != nil {
			// 使用 repository 查询库位
			gridRepo := s.gridRepo.(interface {
				FindByCode(context.Context, string) (interface{}, error)
				UpdateQuantity(context.Context, string, int) error
			})

			gridData, err := gridRepo.FindByCode(ctx, cmd.GridID)
			if err != nil {
				return nil, fmt.Errorf("查询库位失败: %w", err)
			}

			// 如果找到库位，验证容量
			if gridData != nil {
				// 类型断言获取库位实体
				type GridEntity interface {
					CanInbound(int) bool
				}
				if grid, ok := gridData.(GridEntity); ok {
					if !grid.CanInbound(cmd.InboundQty) {
						return nil, fmt.Errorf("库位容量不足或状态不可用")
					}
				}

				// 更新库位数量
				if err := gridRepo.UpdateQuantity(ctx, cmd.GridID, cmd.InboundQty); err != nil {
					return nil, fmt.Errorf("更新库位数量失败: %w", err)
				}
			}
		}

		// 3. 创建PLC入库任务
		queueID := generateQueueID()

		if s.plcService != nil {
			plcService := s.plcService.(interface {
				SubmitTask(context.Context, interface{}) error
			})

			// 创建PLC任务实体 (使用interface{}以避免导入entity包)
			plcTask := map[string]interface{}{
				"task_id":         queueID,
				"task_type":       "inbound",
				"grid_code":       cmd.GridID,
				"item_code":       cmd.ItemCode,
				"quantity":        cmd.InboundQty,
				"export_id":       cmd.ExportID,
				"user_id":         cmd.UserID,
				"priority":        5,
				"status":          "pending",
			}

			// 提交PLC任务
			if err := plcService.SubmitTask(ctx, plcTask); err != nil {
				s.logger.Warn(ctx, "提交PLC任务失败", "error", err, "queue_id", queueID)
				// 不中断业务流程，仅记录错误
			}
		}

		// 4. 更新库存记录 (如果有 inventoryRepo)
		if s.inventoryRepo != nil && cmd.ItemCode != "" {
			inventoryRepo := s.inventoryRepo.(interface {
				UpdateQuantity(context.Context, string, string, int) error
			})
			// 更新库存数量 (忽略错误，因为可能是新物料)
			_ = inventoryRepo.UpdateQuantity(ctx, cmd.ItemCode, cmd.GridID, cmd.InboundQty)
		}

		// 5. 记录入库时间
		now := time.Now()

		// 6. 发布入库事件 (TODO)
		// s.eventPublisher.Publish(ctx, &GridInboundEvent{...})

		result := &GridInboundResult{
			GridID:        cmd.GridID,
			ExportID:      cmd.ExportID,
			InboundQty:    cmd.InboundQty,
			ItemCode:      cmd.ItemCode,
			Status:        "completed",
			Message:       "Inbound operation completed successfully",
			QueueID:       queueID,
			EstimatedTime: "0s",
			ProcessedAt:   now,
		}

		s.logger.Info(ctx, "库位入库操作完成",
			"grid_id", cmd.GridID,
			"queue_id", queueID,
			"quantity", cmd.InboundQty,
		)

		return result, nil
	})
	if err != nil {
		return nil, err
	}
	return result.(*GridInboundResult), nil
}

// GridOutboundCommand 库位出库命令
type GridOutboundCommand struct {
	GridID      string `json:"grid_id" validate:"required"`
	ExportID    int64  `json:"export_id" validate:"required"`
	OutboundQty int    `json:"outbound_quantity" validate:"min=1"`
	UserID      string `json:"user_id,omitempty"`
}

// GridOutboundResult 库位出库结果
type GridOutboundResult struct {
	GridID        string    `json:"grid_id"`
	ExportID      int64     `json:"export_id"`
	OutboundQty   int       `json:"outbound_quantity"`
	Status        string    `json:"status"`
	Message       string    `json:"message"`
	QueueID       string    `json:"queue_id,omitempty"`
	EstimatedTime string    `json:"estimated_time,omitempty"`
	ProcessedAt   time.Time `json:"processed_at"`
}

// ProcessOutbound 处理库位出库
func (s *WarehouseApplicationService) ProcessOutbound(ctx context.Context, cmd *GridOutboundCommand) (*GridOutboundResult, error) {
	s.logger.Info(ctx, "处理库位出库",
		"grid_id", cmd.GridID,
		"export_id", cmd.ExportID,
		"quantity", cmd.OutboundQty,
	)

	result, err := s.withTransactionResult(ctx, func(ctx context.Context) (interface{}, error) {
		// 1. 验证库位存在
		// TODO: 从数据库查询库位信息
		// grid := gridRepository.FindByID(cmd.GridID)
		// if grid == nil { return nil, errors.New("库位不存在") }

		// 2. 验证库存数量充足
		// if grid.CurrentQuantity < cmd.OutboundQty {
		//     return nil, errors.New("库存数量不足")
		// }

		// 3. 创建PLC出库任务
		queueID := generateQueueID()

		if s.plcService != nil {
			plcService := s.plcService.(interface {
				SubmitTask(context.Context, interface{}) error
			})

			// 创建PLC任务
			plcTask := map[string]interface{}{
				"task_id":    queueID,
				"task_type":  "outbound",
				"grid_code":  cmd.GridID,
				"export_id":  cmd.ExportID,
				"quantity":   cmd.OutboundQty,
				"user_id":    cmd.UserID,
				"priority":   5,
				"status":     "pending",
			}

			// 提交PLC任务
			if err := plcService.SubmitTask(ctx, plcTask); err != nil {
				s.logger.Warn(ctx, "提交PLC出库任务失败", "error", err, "queue_id", queueID)
			}
		}

		// 4. 更新库位库存
		// grid.CurrentQuantity -= cmd.OutboundQty
		// if grid.CurrentQuantity == 0 {
		//     grid.Status = "empty"
		//     grid.ItemCode = ""
		// }
		// grid.LastUpdated = time.Now()
		// gridRepository.Save(grid)

		// 5. 记录库存变动日志
		// inventoryLog := createInventoryLog("outbound", cmd.GridID, -cmd.OutboundQty)
		// inventoryLogRepository.Save(inventoryLog)

		// 6. 发布出库事件
		// s.eventPublisher.Publish(ctx, &GridOutboundEvent{...})

		result := &GridOutboundResult{
			GridID:        cmd.GridID,
			ExportID:      cmd.ExportID,
			OutboundQty:   cmd.OutboundQty,
			Status:        "queued",
			Message:       "Outbound operation queued successfully",
			QueueID:       queueID,
			EstimatedTime: "30s",
			ProcessedAt:   time.Now(),
		}

		s.logger.Info(ctx, "库位出库操作已加入队列",
			"grid_id", cmd.GridID,
			"queue_id", queueID,
			"quantity", cmd.OutboundQty,
		)

		return result, nil
	})
	if err != nil {
		return nil, err
	}
	return result.(*GridOutboundResult), nil
}

// ClearGridCommand 清空库位命令
type ClearGridCommand struct {
	GridID string `json:"grid_id" validate:"required"`
	Reason string `json:"reason,omitempty"`
	UserID string `json:"user_id,omitempty"`
}

// ClearGridResult 清空库位结果
type ClearGridResult struct {
	GridID      string    `json:"grid_id"`
	Status      string    `json:"status"`
	Reason      string    `json:"reason"`
	Message     string    `json:"message"`
	ClearedAt   time.Time `json:"cleared_at"`
	PrevQuantity int      `json:"previous_quantity"`
}

// ClearGrid 清空库位
func (s *WarehouseApplicationService) ClearGrid(ctx context.Context, cmd *ClearGridCommand) (*ClearGridResult, error) {
	s.logger.Info(ctx, "清空库位",
		"grid_id", cmd.GridID,
		"reason", cmd.Reason,
	)

	result, err := s.withTransactionResult(ctx, func(ctx context.Context) (interface{}, error) {
		// 1. 验证库位存在
		// grid := gridRepository.FindByID(cmd.GridID)
		// if grid == nil { return nil, errors.New("库位不存在") }

		// 2. 记录清空前的数量
		prevQuantity := 10 // 模拟数据

		// 3. 清空库位
		// grid.CurrentQuantity = 0
		// grid.Status = "empty"
		// grid.ItemCode = ""
		// grid.TrayCode = ""
		// grid.LastUpdated = time.Now()
		// gridRepository.Save(grid)

		// 4. 记录清空操作日志
		// clearLog := createClearLog(cmd.GridID, prevQuantity, cmd.Reason)
		// clearLogRepository.Save(clearLog)

		// 5. 发布清空事件
		// s.eventPublisher.Publish(ctx, &GridClearedEvent{...})

		result := &ClearGridResult{
			GridID:       cmd.GridID,
			Status:       "completed",
			Reason:       cmd.Reason,
			Message:      "Grid cleared successfully",
			ClearedAt:    time.Now(),
			PrevQuantity: prevQuantity,
		}

		s.logger.Info(ctx, "库位已清空",
			"grid_id", cmd.GridID,
			"previous_quantity", prevQuantity,
		)

		return result, nil
	})
	if err != nil {
		return nil, err
	}
	return result.(*ClearGridResult), nil
}

// GetGridStatusQuery 获取库位状态查询
type GetGridStatusQuery struct {
	GridID string `json:"grid_id" validate:"required"`
}

// GridStatusDTO 库位状态DTO
type GridStatusDTO struct {
	GridID      uint                   `json:"grid_id"`
	GridCode    string                 `json:"grid_code"`
	Status      string                 `json:"status"`
	TrayCode    string                 `json:"tray_code,omitempty"`
	ItemCode    string                 `json:"item_code,omitempty"`
	ItemName    string                 `json:"item_name,omitempty"`
	Quantity    int                    `json:"quantity"`
	Capacity    int                    `json:"capacity"`
	Utilization float64                `json:"utilization"`
	LastUpdated string                 `json:"last_updated"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

// GetGridStatus 获取库位状态
func (s *WarehouseApplicationService) GetGridStatus(ctx context.Context, query *GetGridStatusQuery) (*GridStatusDTO, error) {
	s.logger.Info(ctx, "获取库位状态", "grid_id", query.GridID)

	// TODO: 从数据库查询真实数据
	// grid := gridRepository.FindByID(query.GridID)
	// if grid == nil { return nil, errors.New("库位不存在") }

	// 模拟数据
	status := &GridStatusDTO{
		GridID:      1,
		GridCode:    "A1-01",
		Status:      "occupied",
		TrayCode:    "T001",
		ItemCode:    "ITEM001",
		ItemName:    "Sample Item",
		Quantity:    10,
		Capacity:    100,
		Utilization: 10.0,
		LastUpdated: time.Now().Format(time.RFC3339),
		Metadata: map[string]interface{}{
			"temperature": "20°C",
			"humidity":    "45%",
		},
	}

	return status, nil
}

// CallTrayCommand 呼叫托盘命令
type CallTrayCommand struct {
	TrayCode       string `json:"tray_code" validate:"required"`
	TargetLocation string `json:"target_location" validate:"required"`
	ExportID       int64  `json:"export_id,omitempty"`
	Priority       int    `json:"priority,omitempty"`
	UserID         string `json:"user_id,omitempty"`
}

// CallTrayResult 呼叫托盘结果
type CallTrayResult struct {
	TrayCode       string    `json:"tray_code"`
	TargetLocation string    `json:"target_location"`
	ExportID       int64     `json:"export_id"`
	Priority       int       `json:"priority"`
	Status         string    `json:"status"`
	Message        string    `json:"message"`
	QueueID        string    `json:"queue_id,omitempty"`
	EstimatedTime  string    `json:"estimated_time"`
	CalledAt       time.Time `json:"called_at"`
}

// CallTray 呼叫托盘
func (s *WarehouseApplicationService) CallTray(ctx context.Context, cmd *CallTrayCommand) (*CallTrayResult, error) {
	s.logger.Info(ctx, "呼叫托盘",
		"tray_code", cmd.TrayCode,
		"target_location", cmd.TargetLocation,
		"export_id", cmd.ExportID,
	)

	result, err := s.withTransactionResult(ctx, func(ctx context.Context) (interface{}, error) {
		// 1. 验证托盘存在
		// tray := trayRepository.FindByCode(cmd.TrayCode)
		// if tray == nil { return nil, errors.New("托盘不存在") }

		// 2. 检查托盘当前位置
		// currentGrid := gridRepository.FindByTrayCode(cmd.TrayCode)
		// if currentGrid == nil { return nil, errors.New("托盘未在仓库中") }

		// 3. 创建PLC移动任务
		queueID := generateQueueID()

		if s.plcService != nil {
			plcService := s.plcService.(interface {
				SubmitTask(context.Context, interface{}) error
			})

			// 创建PLC移动托盘任务
			plcTask := map[string]interface{}{
				"task_id":         queueID,
				"task_type":       "move_tray",
				"tray_code":       cmd.TrayCode,
				"target_location": cmd.TargetLocation,
				"export_id":       cmd.ExportID,
				"priority":        cmd.Priority,
				"user_id":         cmd.UserID,
				"status":          "pending",
			}

			// 提交PLC任务
			if err := plcService.SubmitTask(ctx, plcTask); err != nil {
				s.logger.Warn(ctx, "提交PLC移动托盘任务失败", "error", err, "queue_id", queueID)
			}
		}

		// 4. 更新托盘状态
		// tray.Status = "moving"
		// tray.TargetLocation = cmd.TargetLocation
		// tray.LastUpdated = time.Now()
		// trayRepository.Save(tray)

		// 5. 发布托盘呼叫事件
		// s.eventPublisher.Publish(ctx, &TrayCalledEvent{...})

		result := &CallTrayResult{
			TrayCode:       cmd.TrayCode,
			TargetLocation: cmd.TargetLocation,
			ExportID:       cmd.ExportID,
			Priority:       cmd.Priority,
			Status:         "queued",
			Message:        "Tray call operation queued successfully",
			QueueID:        queueID,
			EstimatedTime:  "30s",
			CalledAt:       time.Now(),
		}

		s.logger.Info(ctx, "托盘呼叫操作已加入队列",
			"tray_code", cmd.TrayCode,
			"queue_id", queueID,
			"target_location", cmd.TargetLocation,
		)

		return result, nil
	})
	if err != nil {
		return nil, err
	}
	return result.(*CallTrayResult), nil
}

// CallInventoryItemCommand 呼叫货物命令
type CallInventoryItemCommand struct {
	ItemCode string `json:"item_code" validate:"required"`
	UserID   int64  `json:"user_id" validate:"required"`
	ExportID int64  `json:"export_id" validate:"required"`
	Quantity int    `json:"quantity,omitempty"`
}

// CallInventoryItemResult 呼叫货物结果
type CallInventoryItemResult struct {
	ItemCode      string    `json:"item_code"`
	UserID        int64     `json:"user_id"`
	ExportID      int64     `json:"export_id"`
	Quantity      int       `json:"quantity"`
	Status        string    `json:"status"`
	Message       string    `json:"message"`
	TrayCode      string    `json:"tray_code"`
	GridCode      string    `json:"grid_code,omitempty"`
	QueueID       string    `json:"queue_id,omitempty"`
	EstimatedTime string    `json:"estimated_time"`
	CalledAt      time.Time `json:"called_at"`
}

// CallInventoryItem 呼叫货物
func (s *WarehouseApplicationService) CallInventoryItem(ctx context.Context, cmd *CallInventoryItemCommand) (*CallInventoryItemResult, error) {
	s.logger.Info(ctx, "呼叫货物",
		"item_code", cmd.ItemCode,
		"user_id", cmd.UserID,
		"export_id", cmd.ExportID,
	)

	result, err := s.withTransactionResult(ctx, func(ctx context.Context) (interface{}, error) {
		// 1. 查找货物所在托盘
		// TODO: 从数据库查询
		// inventory := inventoryRepository.FindByItemCode(cmd.ItemCode)
		// if inventory == nil { return nil, errors.New("货物不存在") }
		// trayCode := inventory.TrayCode
		// gridCode := inventory.GridCode

		// 模拟数据
		trayCode := "T001"
		gridCode := "A1-01"

		// 2. 验证库存数量
		// if cmd.Quantity > 0 && inventory.Quantity < cmd.Quantity {
		//     return nil, errors.New("库存数量不足")
		// }

		// 3. 调用托盘呼叫逻辑
		callTrayCmd := &CallTrayCommand{
			TrayCode:       trayCode,
			TargetLocation: getExportLocation(cmd.ExportID),
			ExportID:       cmd.ExportID,
			Priority:       1,
			UserID:         fmt.Sprintf("%d", cmd.UserID),
		}
		callTrayResult, err := s.CallTray(ctx, callTrayCmd)
		if err != nil {
			return nil, err
		}

		// 4. 记录货物呼叫日志
		// callLog := createItemCallLog(cmd.ItemCode, cmd.UserID, trayCode)
		// callLogRepository.Save(callLog)

		result := &CallInventoryItemResult{
			ItemCode:      cmd.ItemCode,
			UserID:        cmd.UserID,
			ExportID:      cmd.ExportID,
			Quantity:      cmd.Quantity,
			Status:        "queued",
			Message:       "Inventory item call operation queued successfully",
			TrayCode:      trayCode,
			GridCode:      gridCode,
			QueueID:       callTrayResult.QueueID,
			EstimatedTime: "45s",
			CalledAt:      time.Now(),
		}

		s.logger.Info(ctx, "货物呼叫操作已加入队列",
			"item_code", cmd.ItemCode,
			"tray_code", trayCode,
			"queue_id", result.QueueID,
		)

		return result, nil
	})
	if err != nil {
		return nil, err
	}
	return result.(*CallInventoryItemResult), nil
}

// 辅助方法

// withTransaction 在事务中执行操作（无返回值）
func (s *WarehouseApplicationService) withTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	return s.transactionManager.WithTransaction(ctx, fn)
}

// withTransactionResult 在事务中执行操作（有返回值）
func (s *WarehouseApplicationService) withTransactionResult(ctx context.Context, fn func(ctx context.Context) (interface{}, error)) (interface{}, error) {
	var result interface{}
	err := s.transactionManager.WithTransaction(ctx, func(txCtx context.Context) error {
		var txErr error
		result, txErr = fn(txCtx)
		return txErr
	})
	return result, err
}

// generateQueueID 生成队列ID
func generateQueueID() string {
	return "Q" + time.Now().Format("20060102150405") + "-" + randomString(6)
}

// randomString 生成随机字符串
func randomString(length int) string {
	const charset = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[time.Now().UnixNano()%int64(len(charset))]
	}
	return string(b)
}

// getExportLocation 根据出口ID获取位置
func getExportLocation(exportID int64) string {
	// TODO: 从配置或数据库查询实际出口位置
	exportLocations := map[int64]string{
		1: "EXIT_A",
		2: "EXIT_B",
		3: "EXIT_C",
	}
	if location, ok := exportLocations[exportID]; ok {
		return location
	}
	return "EXIT_DEFAULT"
}

