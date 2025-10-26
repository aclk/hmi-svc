package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	warehouseentity "go-backend/internal/domain/warehouse/entity"
	warehouserepository "go-backend/internal/domain/warehouse/repository"
	wmsentity "go-backend/internal/domain/wms/entity"
	wmsrepository "go-backend/internal/domain/wms/repository"
	"go-backend/internal/shared/types"
	"go-backend/pkg/response"
)

// WMSIntegrationHandler WMS集成处理器
type WMSIntegrationHandler struct {
	logger            types.Logger
	gridRepo          warehouserepository.GridRepository
	inventoryRepo     warehouserepository.InventoryRepository
	wmsItemRepository wmsrepository.WMSItemRepository
}

// NewWMSIntegrationHandler 创建WMS集成处理器
func NewWMSIntegrationHandler(
	logger types.Logger,
	gridRepo warehouserepository.GridRepository,
	inventoryRepo warehouserepository.InventoryRepository,
	wmsItemRepo wmsrepository.WMSItemRepository,
) *WMSIntegrationHandler {
	return &WMSIntegrationHandler{
		logger:            logger,
		gridRepo:          gridRepo,
		inventoryRepo:     inventoryRepo,
		wmsItemRepository: wmsItemRepo,
	}
}

const defaultPageSize = 500

func (h *WMSIntegrationHandler) listAllWMSItems(ctx context.Context) ([]*wmsentity.WMSItem, error) {
	var result []*wmsentity.WMSItem
	offset := 0

	for {
		items, total, err := h.wmsItemRepository.List(ctx, offset, defaultPageSize)
		if err != nil {
			return nil, err
		}
		if len(items) == 0 {
			break
		}

		result = append(result, items...)
		offset += len(items)

		if offset >= int(total) {
			break
		}
	}

	return result, nil
}

func (h *WMSIntegrationHandler) listAllInventory(ctx context.Context) ([]*warehouseentity.Inventory, error) {
	var result []*warehouseentity.Inventory
	offset := 0

	for {
		records, total, err := h.inventoryRepo.List(ctx, offset, defaultPageSize)
		if err != nil {
			return nil, err
		}
		if len(records) == 0 {
			break
		}

		result = append(result, records...)
		offset += len(records)

		if offset >= int(total) {
			break
		}
	}

	return result, nil
}

func (h *WMSIntegrationHandler) lookupItemName(ctx context.Context, itemCode, fallback string) string {
	if fallback != "" {
		return fallback
	}
	if itemCode == "" || h.wmsItemRepository == nil {
		return fallback
	}

	item, err := h.wmsItemRepository.FindByItemCode(ctx, itemCode)
	if err != nil || item == nil {
		return fallback
	}
	return item.ItemName
}

func chooseShelfCode(grid *warehouseentity.Grid) string {
	if grid == nil {
		return ""
	}
	if grid.Location != "" {
		return grid.Location
	}
	if grid.Zone != "" {
		return grid.Zone
	}
	return ""
}

func chooseGridType(grid *warehouseentity.Grid) string {
	if grid == nil {
		return ""
	}
	if grid.Status != "" {
		return grid.Status
	}
	return "storage"
}

func formatTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

func timeOrEmpty(t *time.Time) string {
	if t == nil || t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

func gridSafeCode(grid *warehouseentity.Grid) string {
	if grid == nil {
		return ""
	}
	return grid.GridCode
}

func gridStatus(grid *warehouseentity.Grid, fallback string) string {
	if grid != nil && grid.Status != "" {
		return grid.Status
	}
	return fallback
}

func gridLocation(grid *warehouseentity.Grid) string {
	if grid == nil {
		return ""
	}
	if grid.Location != "" {
		return grid.Location
	}
	return grid.Zone
}

func gridLevel(grid *warehouseentity.Grid) int {
	if grid == nil {
		return 0
	}
	return grid.Level
}

func gridPosition(grid *warehouseentity.Grid) int {
	if grid == nil {
		return 0
	}
	return grid.Position
}

// RegisterRoutes 注册路由
func (h *WMSIntegrationHandler) RegisterRoutes(router types.RouteGroup) {
	// WMS第三方集成路由（兼容原Java系统）
	third := router.Group("/third")
	{
		third.POST("/getGridByHMI", h.GetGridByHMI)
		third.POST("/syncAllItem", h.SyncAllItem)     // 同步所有物料（已存在）
		third.POST("/syncItem", h.SyncItem)           // 同步单个物料（已存在）
		third.POST("/syncInventory", h.SyncInventory) // 同步库存（已存在）
	}
}

// GetGridByHMIRequest 获取库位请求
type GetGridByHMIRequest struct {
	TrayCode   string `json:"tray_code" binding:"required"` // 托盘编码
	ItemCode   string `json:"item_code"`                    // 物料编码（可选）
	GridType   string `json:"grid_type"`                    // 库位类型（可选）
	Status     string `json:"status"`                       // 状态（可选）
	IncludeAll bool   `json:"include_all"`                  // 是否包含所有信息
}

// GetGridByHMIResponse 获取库位响应
type GetGridByHMIResponse struct {
	GridID       int     `json:"grid_id"`
	GridCode     string  `json:"grid_code"`
	TrayCode     string  `json:"tray_code"`
	ShelfCode    string  `json:"shelf_code"`
	Layer        int     `json:"layer"`
	Column       int     `json:"column"`
	ItemCode     string  `json:"item_code"`
	ItemName     string  `json:"item_name"`
	Quantity     float64 `json:"quantity"`
	Status       string  `json:"status"`    // available, occupied, locked, maintenance
	GridType     string  `json:"grid_type"` // storage, buffer, temp
	LastUpdateAt string  `json:"last_update_at"`
}

// GetGridByHMI 根据托盘获取库位信息
// @Summary 根据托盘获取库位信息
// @Description 根据托盘编码获取对应的库位信息（WMS第三方接口）
// @Tags WMS集成
// @Accept json
// @Produce json
// @Param X-WMS-Timestamp header string true "时间戳"
// @Param X-WMS-Nonce header string true "随机数"
// @Param X-WMS-Signature header string true "签名"
// @Param X-WMS-AppID header string false "应用ID"
// @Param request body GetGridByHMIRequest true "获取库位请求"
// @Success 200 {object} response.Response{data=[]GetGridByHMIResponse}
// @Failure 400 {object} response.Response
// @Router /api/third/getGridByHMI [post]
func (h *WMSIntegrationHandler) GetGridByHMI(c *gin.Context) {
	var req GetGridByHMIRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid request parameters").
			WithError(err).
			Build()
		return
	}

	ctx := c.Request.Context()

	h.logger.Info("GetGridByHMI request received",
		"tray_code", req.TrayCode,
		"item_code", req.ItemCode,
		"app_id", c.GetString("wms_app_id"))

	grid, err := h.gridRepo.FindByTrayCode(ctx, req.TrayCode)
	if err != nil {
		h.logger.Error("Failed to query grid by tray code", "tray_code", req.TrayCode, "error", err)
		response.InternalError(c, "Failed to query grid information")
		return
	}

	if grid == nil {
		response.NewBuilder(c).
			WithData([]GetGridByHMIResponse{}).
			WithMessage("No matching grid found").
			Build()
		return
	}

	inventories, err := h.inventoryRepo.FindByTrayCode(ctx, req.TrayCode)
	if err != nil {
		h.logger.Error("Failed to query inventory by tray code", "tray_code", req.TrayCode, "error", err)
		response.InternalError(c, "Failed to query inventory")
		return
	}

	var filtered []*warehouseentity.Inventory
	if req.ItemCode != "" {
		for _, inv := range inventories {
			if inv.ItemCode == req.ItemCode {
				filtered = append(filtered, inv)
			}
		}
	} else {
		filtered = inventories
	}

	if len(filtered) == 0 {
		resp := []GetGridByHMIResponse{
			{
				GridID:       int(grid.ID),
				GridCode:     grid.GridCode,
				TrayCode:     req.TrayCode,
				ShelfCode:    chooseShelfCode(grid),
				Layer:        grid.Level,
				Column:       grid.Position,
				ItemCode:     req.ItemCode,
				ItemName:     "",
				Quantity:     0,
				Status:       grid.Status,
				GridType:     chooseGridType(grid),
				LastUpdateAt: formatTime(grid.UpdatedAt),
			},
		}

		response.NewBuilder(c).
			WithData(resp).
			WithMessage("Grid information retrieved successfully").
			Build()
		return
	}

	responses := make([]GetGridByHMIResponse, 0, len(filtered))
	for _, inv := range filtered {
		itemName := h.lookupItemName(ctx, inv.ItemCode, inv.ItemName)
		status := inv.Status
		if status == "" {
			status = grid.Status
		}

		responses = append(responses, GetGridByHMIResponse{
			GridID:       int(grid.ID),
			GridCode:     grid.GridCode,
			TrayCode:     req.TrayCode,
			ShelfCode:    chooseShelfCode(grid),
			Layer:        grid.Level,
			Column:       grid.Position,
			ItemCode:     inv.ItemCode,
			ItemName:     itemName,
			Quantity:     float64(inv.Quantity),
			Status:       status,
			GridType:     chooseGridType(grid),
			LastUpdateAt: formatTime(inv.UpdatedAt),
		})
	}

	response.NewBuilder(c).
		WithData(responses).
		WithMessage("Grid information retrieved successfully").
		Build()
}

// SyncAllItemRequest 同步所有物料请求
type SyncAllItemRequest struct {
	ForceUpdate bool `json:"force_update"` // 是否强制更新
}

// SyncAllItem 同步所有物料
// @Summary 同步所有物料
// @Description 从WMS同步所有物料信息到本地数据库
// @Tags WMS集成
// @Accept json
// @Produce json
// @Param X-WMS-Timestamp header string true "时间戳"
// @Param X-WMS-Nonce header string true "随机数"
// @Param X-WMS-Signature header string true "签名"
// @Param request body SyncAllItemRequest false "同步请求"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Router /api/third/syncAllItem [post]
func (h *WMSIntegrationHandler) SyncAllItem(c *gin.Context) {
	var req SyncAllItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		req.ForceUpdate = false
	}

	ctx := c.Request.Context()

	h.logger.Info("SyncAllItem request received",
		"force_update", req.ForceUpdate,
		"app_id", c.GetString("wms_app_id"))

	items, err := h.listAllWMSItems(ctx)
	if err != nil {
		h.logger.Error("Failed to list WMS items", "error", err)
		response.InternalError(c, "Failed to load WMS items")
		return
	}

	var (
		syncedCount   int
		pendingCount  int
		errorCount    int
		updatedCount  int
		itemSummaries = make([]map[string]interface{}, 0, len(items))
	)

	for _, item := range items {
		switch item.SyncStatus {
		case wmsentity.SyncStatusSynced:
			syncedCount++
		case wmsentity.SyncStatusPending:
			pendingCount++
		case wmsentity.SyncStatusError:
			errorCount++
		}

		if req.ForceUpdate && item.SyncStatus != wmsentity.SyncStatusSynced {
			item.MarkAsSynced()
			if err := h.wmsItemRepository.Update(ctx, item); err != nil {
				h.logger.Warn("Failed to mark item as synced",
					"item_code", item.ItemCode,
					"error", err)
			} else {
				updatedCount++
			}
		}

		itemSummaries = append(itemSummaries, map[string]interface{}{
			"item_code":   item.ItemCode,
			"item_name":   item.ItemName,
			"sync_status": item.SyncStatus,
			"updated_at":  formatTime(item.UpdatedAt),
		})
	}

	response.NewBuilder(c).
		WithData(map[string]interface{}{
			"summary": map[string]interface{}{
				"total_items":          len(items),
				"synced":               syncedCount,
				"pending":              pendingCount,
				"errors":               errorCount,
				"force_update_applied": req.ForceUpdate,
				"updated":              updatedCount,
			},
			"items": itemSummaries,
		}).
		WithMessage("Item synchronization completed").
		Build()
}

// SyncItemRequest 同步单个物料请求
type SyncItemRequest struct {
	ItemCode    string `json:"item_code" binding:"required"`
	ForceUpdate bool   `json:"force_update"`
}

// SyncItem 同步单个物料
// @Summary 同步单个物料
// @Description 从WMS同步指定物料信息到本地数据库
// @Tags WMS集成
// @Accept json
// @Produce json
// @Param X-WMS-Timestamp header string true "时间戳"
// @Param X-WMS-Nonce header string true "随机数"
// @Param X-WMS-Signature header string true "签名"
// @Param request body SyncItemRequest true "同步物料请求"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Router /api/third/syncItem [post]
func (h *WMSIntegrationHandler) SyncItem(c *gin.Context) {
	var req SyncItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid request parameters").
			WithError(err).
			Build()
		return
	}

	ctx := c.Request.Context()

	h.logger.Info("SyncItem request received",
		"item_code", req.ItemCode,
		"force_update", req.ForceUpdate,
		"app_id", c.GetString("wms_app_id"))

	item, err := h.wmsItemRepository.FindByItemCode(ctx, req.ItemCode)
	if err != nil {
		h.logger.Error("Failed to query WMS item", "item_code", req.ItemCode, "error", err)
		response.InternalError(c, "Failed to query WMS item")
		return
	}
	if item == nil {
		response.NewBuilder(c).
			WithCode(http.StatusNotFound).
			WithMessage("Item not found").
			Build()
		return
	}

	updated := false
	if req.ForceUpdate && !item.IsSynced() {
		item.MarkAsSynced()
		if err := h.wmsItemRepository.Update(ctx, item); err != nil {
			h.logger.Warn("Failed to update WMS item status",
				"item_code", item.ItemCode,
				"error", err)
		} else {
			updated = true
		}
	}

	response.NewBuilder(c).
		WithData(map[string]interface{}{
			"item": map[string]interface{}{
				"item_code":   item.ItemCode,
				"item_name":   item.ItemName,
				"sync_status": item.SyncStatus,
				"category":    item.Category,
				"unit":        item.Unit,
				"updated_at":  formatTime(item.UpdatedAt),
			},
			"updated": updated,
		}).
		WithMessage("Item synchronized successfully").
		Build()
}

// SyncInventoryRequest 同步库存请求
type SyncInventoryRequest struct {
	TrayCode    string `json:"tray_code"`    // 托盘编码（可选，为空则同步所有）
	ItemCode    string `json:"item_code"`    // 物料编码（可选）
	ForceUpdate bool   `json:"force_update"` // 是否强制更新
}

// SyncInventory 同步库存
// @Summary 同步库存
// @Description 从WMS同步库存信息到本地数据库
// @Tags WMS集成
// @Accept json
// @Produce json
// @Param X-WMS-Timestamp header string true "时间戳"
// @Param X-WMS-Nonce header string true "随机数"
// @Param X-WMS-Signature header string true "签名"
// @Param request body SyncInventoryRequest false "同步库存请求"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Router /api/third/syncInventory [post]
func (h *WMSIntegrationHandler) SyncInventory(c *gin.Context) {
	var req SyncInventoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		req.ForceUpdate = false
	}

	ctx := c.Request.Context()

	h.logger.Info("SyncInventory request received",
		"tray_code", req.TrayCode,
		"item_code", req.ItemCode,
		"force_update", req.ForceUpdate,
		"app_id", c.GetString("wms_app_id"))

	var (
		inventories []*warehouseentity.Inventory
		err         error
	)

	gridCache := make(map[string]*warehouseentity.Grid)
	loadGrid := func(code string) (*warehouseentity.Grid, error) {
		if code == "" {
			return nil, nil
		}
		if grid, ok := gridCache[code]; ok {
			return grid, nil
		}
		grid, gridErr := h.gridRepo.FindByCode(ctx, code)
		if gridErr != nil {
			return nil, gridErr
		}
		gridCache[code] = grid
		return grid, nil
	}

	switch {
	case req.TrayCode != "":
		inventories, err = h.inventoryRepo.FindByTrayCode(ctx, req.TrayCode)
	case req.ItemCode != "":
		inventory, findErr := h.inventoryRepo.FindByItemCode(ctx, req.ItemCode)
		if findErr != nil {
			err = findErr
		} else if inventory != nil {
			inventories = []*warehouseentity.Inventory{inventory}
		} else {
			inventories = []*warehouseentity.Inventory{}
		}
	default:
		inventories, err = h.listAllInventory(ctx)
	}

	if err != nil {
		h.logger.Error("Failed to query inventory",
			"tray_code", req.TrayCode,
			"item_code", req.ItemCode,
			"error", err)
		response.InternalError(c, "Failed to query inventory")
		return
	}

	inventorySummaries := make([]map[string]interface{}, 0, len(inventories))
	for _, inv := range inventories {
		grid, gridErr := loadGrid(inv.GridCode)
		if gridErr != nil {
			h.logger.Warn("Failed to load grid metadata",
				"grid_code", inv.GridCode,
				"error", gridErr)
		}
		inventorySummaries = append(inventorySummaries, map[string]interface{}{
			"item_code":        inv.ItemCode,
			"item_name":        inv.ItemName,
			"tray_code":        inv.TrayCode,
			"grid_code":        inv.GridCode,
			"quantity":         inv.Quantity,
			"available_qty":    inv.AvailableQty,
			"reserved_qty":     inv.ReservedQty,
			"status":           inv.Status,
			"batch_number":     inv.BatchNumber,
			"expiry_date":      inv.ExpiryDate,
			"updated_at":       formatTime(inv.UpdatedAt),
			"last_inbound_at":  timeOrEmpty(inv.LastInboundAt),
			"last_outbound_at": timeOrEmpty(inv.LastOutboundAt),
			"grid": map[string]interface{}{
				"grid_code": gridSafeCode(grid),
				"status":    gridStatus(grid, inv.Status),
				"tray_code": inv.TrayCode,
				"location":  gridLocation(grid),
				"level":     gridLevel(grid),
				"position":  gridPosition(grid),
				"updated_at": func() string {
					if grid == nil {
						return ""
					}
					return formatTime(grid.UpdatedAt)
				}(),
			},
		})
	}

	response.NewBuilder(c).
		WithData(map[string]interface{}{
			"summary": map[string]interface{}{
				"total_records":        len(inventories),
				"tray_code":            req.TrayCode,
				"item_code":            req.ItemCode,
				"force_update_applied": req.ForceUpdate,
				"synced_at":            time.Now().UTC().Format(time.RFC3339),
			},
			"inventory": inventorySummaries,
		}).
		WithMessage("Inventory synchronized successfully").
		Build()
}
