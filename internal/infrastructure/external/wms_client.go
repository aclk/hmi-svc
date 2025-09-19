package external

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"go-backend/internal/infrastructure/config"
	"go-backend/internal/infrastructure/logging"
)

// WMSClient WMS客户端接口
type WMSClient interface {
	SyncAllItems(ctx context.Context) (*WMSSyncResult, error)
	SyncItem(ctx context.Context, itemCode string) (*WMSItem, error)
	UpdateInventory(ctx context.Context, request *InventoryUpdateRequest) error
	GetTask(ctx context.Context, taskID string) (*WMSTask, error)
	CreateTask(ctx context.Context, request *CreateTaskRequest) (*WMSTask, error)
	UpdateTaskStatus(ctx context.Context, taskID string, status string) error
	GetInventory(ctx context.Context, itemCode string) (*InventoryInfo, error)
	Ping(ctx context.Context) error
	GetStatus() WMSStatus
}

// WMSStatus WMS状态
type WMSStatus struct {
	Connected      bool          `json:"connected"`
	LastError      string        `json:"last_error,omitempty"`
	LastRequest    time.Time     `json:"last_request"`
	BaseURL        string        `json:"base_url"`
	RequestCount   int64         `json:"request_count"`
	ErrorCount     int64         `json:"error_count"`
	AverageLatency time.Duration `json:"average_latency"`
}

// WMSSyncResult WMS同步结果
type WMSSyncResult struct {
	TotalItems    int         `json:"total_items"`
	UpdatedItems  int         `json:"updated_items"`
	NewItems      int         `json:"new_items"`
	DeletedItems  int         `json:"deleted_items"`
	ErrorItems    int         `json:"error_items"`
	Items         []WMSItem   `json:"items"`
	SyncTime      time.Time   `json:"sync_time"`
	Duration      time.Duration `json:"duration"`
}

// WMSItem WMS物品信息
type WMSItem struct {
	ItemCode     string                 `json:"item_code"`
	Name         string                 `json:"name"`
	Description  string                 `json:"description"`
	Category     string                 `json:"category"`
	Unit         string                 `json:"unit"`
	Weight       float64                `json:"weight"`
	Length       float64                `json:"length"`
	Width        float64                `json:"width"`
	Height       float64                `json:"height"`
	Price        float64                `json:"price"`
	Currency     string                 `json:"currency"`
	Barcode      string                 `json:"barcode"`
	SKU          string                 `json:"sku"`
	Status       string                 `json:"status"`
	Properties   map[string]interface{} `json:"properties,omitempty"`
	CreatedAt    time.Time              `json:"created_at"`
	UpdatedAt    time.Time              `json:"updated_at"`
}

// WMSTask WMS任务
type WMSTask struct {
	TaskID        string                 `json:"task_id"`
	Type          string                 `json:"type"`
	Priority      int                    `json:"priority"`
	Status        string                 `json:"status"`
	AssignedTo    string                 `json:"assigned_to,omitempty"`
	ItemCode      string                 `json:"item_code"`
	Quantity      int                    `json:"quantity"`
	SourceGrid    string                 `json:"source_grid,omitempty"`
	TargetGrid    string                 `json:"target_grid,omitempty"`
	Instructions  string                 `json:"instructions,omitempty"`
	CreatedAt     time.Time              `json:"created_at"`
	UpdatedAt     time.Time              `json:"updated_at"`
	CompletedAt   *time.Time             `json:"completed_at,omitempty"`
	EstimatedTime time.Duration          `json:"estimated_time"`
	ActualTime    time.Duration          `json:"actual_time"`
	Properties    map[string]interface{} `json:"properties,omitempty"`
}

// CreateTaskRequest 创建任务请求
type CreateTaskRequest struct {
	Type          string                 `json:"type" validate:"required"`
	Priority      int                    `json:"priority"`
	ItemCode      string                 `json:"item_code" validate:"required"`
	Quantity      int                    `json:"quantity" validate:"min=1"`
	SourceGrid    string                 `json:"source_grid,omitempty"`
	TargetGrid    string                 `json:"target_grid,omitempty"`
	Instructions  string                 `json:"instructions,omitempty"`
	RequestedBy   string                 `json:"requested_by"`
	EstimatedTime time.Duration          `json:"estimated_time"`
	Properties    map[string]interface{} `json:"properties,omitempty"`
}

// InventoryUpdateRequest 库存更新请求
type InventoryUpdateRequest struct {
	ItemCode    string                 `json:"item_code" validate:"required"`
	Quantity    int                    `json:"quantity"`
	Operation   string                 `json:"operation"` // add, remove, set
	GridCode    string                 `json:"grid_code,omitempty"`
	TrayCode    string                 `json:"tray_code,omitempty"`
	Reason      string                 `json:"reason"`
	UpdatedBy   string                 `json:"updated_by"`
	Properties  map[string]interface{} `json:"properties,omitempty"`
}

// InventoryInfo 库存信息
type InventoryInfo struct {
	ItemCode        string    `json:"item_code"`
	TotalQuantity   int       `json:"total_quantity"`
	AvailableQuantity int     `json:"available_quantity"`
	ReservedQuantity int      `json:"reserved_quantity"`
	LastUpdated     time.Time `json:"last_updated"`
	Locations       []LocationInfo `json:"locations"`
}

// LocationInfo 位置信息
type LocationInfo struct {
	GridCode  string `json:"grid_code"`
	TrayCode  string `json:"tray_code,omitempty"`
	Quantity  int    `json:"quantity"`
	Status    string `json:"status"`
}

// HTTPWMSClient HTTP WMS客户端实现
type HTTPWMSClient struct {
	config     *config.WMSConfig
	httpClient *http.Client
	logger     logging.Logger
	status     WMSStatus
	mu         sync.RWMutex
	latencies  []time.Duration
}

// NewHTTPWMSClient 创建HTTP WMS客户端
func NewHTTPWMSClient(cfg *config.WMSConfig, logger logging.Logger) *HTTPWMSClient {
	return &HTTPWMSClient{
		config: cfg,
		httpClient: &http.Client{
			Timeout: cfg.Timeout,
		},
		logger: logger,
		status: WMSStatus{
			BaseURL:     fmt.Sprintf("http://%s:%d", cfg.Host, cfg.Port),
			Connected:   false,
		},
		latencies: make([]time.Duration, 0, 100),
	}
}

// SyncAllItems 同步所有物品
func (c *HTTPWMSClient) SyncAllItems(ctx context.Context) (*WMSSyncResult, error) {
	startTime := time.Now()

	url := fmt.Sprintf("%s/api/items/sync", c.status.BaseURL)
	response, err := c.makeRequest(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}

	var result WMSSyncResult
	if err := json.Unmarshal(response, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal sync result: %w", err)
	}

	result.SyncTime = startTime
	result.Duration = time.Since(startTime)

	c.logger.Info(ctx, "WMS items synced successfully",
		"total_items", result.TotalItems,
		"updated_items", result.UpdatedItems,
		"new_items", result.NewItems,
		"duration", result.Duration,
	)

	return &result, nil
}

// SyncItem 同步单个物品
func (c *HTTPWMSClient) SyncItem(ctx context.Context, itemCode string) (*WMSItem, error) {
	url := fmt.Sprintf("%s/api/items/%s", c.status.BaseURL, itemCode)
	response, err := c.makeRequest(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}

	var item WMSItem
	if err := json.Unmarshal(response, &item); err != nil {
		return nil, fmt.Errorf("failed to unmarshal item: %w", err)
	}

	return &item, nil
}

// UpdateInventory 更新库存
func (c *HTTPWMSClient) UpdateInventory(ctx context.Context, request *InventoryUpdateRequest) error {
	url := fmt.Sprintf("%s/api/inventory/update", c.status.BaseURL)
	_, err := c.makeRequest(ctx, "POST", url, request)
	if err != nil {
		return err
	}

	c.logger.Info(ctx, "Inventory updated successfully",
		"item_code", request.ItemCode,
		"operation", request.Operation,
		"quantity", request.Quantity,
	)

	return nil
}

// GetTask 获取任务
func (c *HTTPWMSClient) GetTask(ctx context.Context, taskID string) (*WMSTask, error) {
	url := fmt.Sprintf("%s/api/tasks/%s", c.status.BaseURL, taskID)
	response, err := c.makeRequest(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}

	var task WMSTask
	if err := json.Unmarshal(response, &task); err != nil {
		return nil, fmt.Errorf("failed to unmarshal task: %w", err)
	}

	return &task, nil
}

// CreateTask 创建任务
func (c *HTTPWMSClient) CreateTask(ctx context.Context, request *CreateTaskRequest) (*WMSTask, error) {
	url := fmt.Sprintf("%s/api/tasks", c.status.BaseURL)
	response, err := c.makeRequest(ctx, "POST", url, request)
	if err != nil {
		return nil, err
	}

	var task WMSTask
	if err := json.Unmarshal(response, &task); err != nil {
		return nil, fmt.Errorf("failed to unmarshal created task: %w", err)
	}

	c.logger.Info(ctx, "Task created successfully",
		"task_id", task.TaskID,
		"type", task.Type,
		"item_code", task.ItemCode,
	)

	return &task, nil
}

// UpdateTaskStatus 更新任务状态
func (c *HTTPWMSClient) UpdateTaskStatus(ctx context.Context, taskID string, status string) error {
	url := fmt.Sprintf("%s/api/tasks/%s/status", c.status.BaseURL, taskID)
	request := map[string]string{"status": status}
	_, err := c.makeRequest(ctx, "PUT", url, request)
	if err != nil {
		return err
	}

	c.logger.Info(ctx, "Task status updated",
		"task_id", taskID,
		"status", status,
	)

	return nil
}

// GetInventory 获取库存信息
func (c *HTTPWMSClient) GetInventory(ctx context.Context, itemCode string) (*InventoryInfo, error) {
	url := fmt.Sprintf("%s/api/inventory/%s", c.status.BaseURL, itemCode)
	response, err := c.makeRequest(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}

	var inventory InventoryInfo
	if err := json.Unmarshal(response, &inventory); err != nil {
		return nil, fmt.Errorf("failed to unmarshal inventory: %w", err)
	}

	return &inventory, nil
}

// Ping 检查WMS连接
func (c *HTTPWMSClient) Ping(ctx context.Context) error {
	url := fmt.Sprintf("%s/api/health", c.status.BaseURL)
	_, err := c.makeRequest(ctx, "GET", url, nil)
	if err != nil {
		c.mu.Lock()
		c.status.Connected = false
		c.status.LastError = err.Error()
		c.mu.Unlock()
		return err
	}

	c.mu.Lock()
	c.status.Connected = true
	c.status.LastError = ""
	c.mu.Unlock()

	return nil
}

// GetStatus 获取WMS状态
func (c *HTTPWMSClient) GetStatus() WMSStatus {
	c.mu.RLock()
	defer c.mu.RUnlock()

	status := c.status
	if len(c.latencies) > 0 {
		var total time.Duration
		for _, latency := range c.latencies {
			total += latency
		}
		status.AverageLatency = total / time.Duration(len(c.latencies))
	}

	return status
}

// makeRequest 发送HTTP请求
func (c *HTTPWMSClient) makeRequest(ctx context.Context, method, url string, body interface{}) ([]byte, error) {
	startTime := time.Now()

	var reqBody io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		reqBody = bytes.NewBuffer(jsonBody)
	}

	req, err := http.NewRequestWithContext(ctx, method, url, reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// 设置请求头
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if c.config.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.config.APIKey)
	}

	// 发送请求
	resp, err := c.httpClient.Do(req)
	if err != nil {
		c.updateStats(time.Since(startTime), true)
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		c.updateStats(time.Since(startTime), true)
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// 检查状态码
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		c.updateStats(time.Since(startTime), true)
		return nil, fmt.Errorf("HTTP error %d: %s", resp.StatusCode, string(responseBody))
	}

	c.updateStats(time.Since(startTime), false)
	return responseBody, nil
}

// updateStats 更新统计信息
func (c *HTTPWMSClient) updateStats(latency time.Duration, isError bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.status.RequestCount++
	c.status.LastRequest = time.Now()

	if isError {
		c.status.ErrorCount++
	}

	// 保持最近100次请求的延迟记录
	c.latencies = append(c.latencies, latency)
	if len(c.latencies) > 100 {
		c.latencies = c.latencies[1:]
	}
}

// WMSManager WMS管理器
type WMSManager struct {
	clients map[string]WMSClient
	mu      sync.RWMutex
	logger  logging.Logger
}

// NewWMSManager 创建WMS管理器
func NewWMSManager(logger logging.Logger) *WMSManager {
	return &WMSManager{
		clients: make(map[string]WMSClient),
		logger:  logger,
	}
}

// RegisterWMS 注册WMS客户端
func (wm *WMSManager) RegisterWMS(name string, client WMSClient) {
	wm.mu.Lock()
	defer wm.mu.Unlock()
	wm.clients[name] = client
}

// GetWMS 获取WMS客户端
func (wm *WMSManager) GetWMS(name string) (WMSClient, bool) {
	wm.mu.RLock()
	defer wm.mu.RUnlock()
	client, exists := wm.clients[name]
	return client, exists
}

// GetAllStatus 获取所有WMS状态
func (wm *WMSManager) GetAllStatus() map[string]WMSStatus {
	wm.mu.RLock()
	defer wm.mu.RUnlock()

	status := make(map[string]WMSStatus)
	for name, client := range wm.clients {
		status[name] = client.GetStatus()
	}

	return status
}

// HealthCheck 健康检查
func (wm *WMSManager) HealthCheck(ctx context.Context) map[string]error {
	wm.mu.RLock()
	defer wm.mu.RUnlock()

	results := make(map[string]error)
	for name, client := range wm.clients {
		results[name] = client.Ping(ctx)
	}

	return results
}

// SyncAllItems 从所有WMS同步物品
func (wm *WMSManager) SyncAllItems(ctx context.Context) (map[string]*WMSSyncResult, error) {
	wm.mu.RLock()
	defer wm.mu.RUnlock()

	results := make(map[string]*WMSSyncResult)
	var lastErr error

	for name, client := range wm.clients {
		result, err := client.SyncAllItems(ctx)
		if err != nil {
			wm.logger.Error(ctx, "Failed to sync items from WMS", err, "name", name)
			lastErr = err
			continue
		}
		results[name] = result
	}

	return results, lastErr
}

// MockWMSClient 模拟WMS客户端（用于测试）
type MockWMSClient struct {
	items     map[string]*WMSItem
	tasks     map[string]*WMSTask
	inventory map[string]*InventoryInfo
	status    WMSStatus
	mu        sync.RWMutex
}

// NewMockWMSClient 创建模拟WMS客户端
func NewMockWMSClient() *MockWMSClient {
	return &MockWMSClient{
		items:     make(map[string]*WMSItem),
		tasks:     make(map[string]*WMSTask),
		inventory: make(map[string]*InventoryInfo),
		status: WMSStatus{
			Connected: true,
			BaseURL:   "mock://wms",
		},
	}
}

// SyncAllItems 模拟同步所有物品
func (m *MockWMSClient) SyncAllItems(ctx context.Context) (*WMSSyncResult, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	items := make([]WMSItem, 0, len(m.items))
	for _, item := range m.items {
		items = append(items, *item)
	}

	return &WMSSyncResult{
		TotalItems:   len(items),
		UpdatedItems: 0,
		NewItems:     len(items),
		DeletedItems: 0,
		ErrorItems:   0,
		Items:        items,
		SyncTime:     time.Now(),
		Duration:     time.Millisecond * 100,
	}, nil
}

// SyncItem 模拟同步单个物品
func (m *MockWMSClient) SyncItem(ctx context.Context, itemCode string) (*WMSItem, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	item, exists := m.items[itemCode]
	if !exists {
		return nil, fmt.Errorf("item not found: %s", itemCode)
	}

	return item, nil
}

// UpdateInventory 模拟更新库存
func (m *MockWMSClient) UpdateInventory(ctx context.Context, request *InventoryUpdateRequest) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// 模拟更新操作
	return nil
}

// GetTask 模拟获取任务
func (m *MockWMSClient) GetTask(ctx context.Context, taskID string) (*WMSTask, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	task, exists := m.tasks[taskID]
	if !exists {
		return nil, fmt.Errorf("task not found: %s", taskID)
	}

	return task, nil
}

// CreateTask 模拟创建任务
func (m *MockWMSClient) CreateTask(ctx context.Context, request *CreateTaskRequest) (*WMSTask, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	taskID := fmt.Sprintf("TASK-%d", time.Now().Unix())
	task := &WMSTask{
		TaskID:        taskID,
		Type:          request.Type,
		Priority:      request.Priority,
		Status:        "pending",
		ItemCode:      request.ItemCode,
		Quantity:      request.Quantity,
		SourceGrid:    request.SourceGrid,
		TargetGrid:    request.TargetGrid,
		Instructions:  request.Instructions,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
		EstimatedTime: request.EstimatedTime,
		Properties:    request.Properties,
	}

	m.tasks[taskID] = task
	return task, nil
}

// UpdateTaskStatus 模拟更新任务状态
func (m *MockWMSClient) UpdateTaskStatus(ctx context.Context, taskID string, status string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	task, exists := m.tasks[taskID]
	if !exists {
		return fmt.Errorf("task not found: %s", taskID)
	}

	task.Status = status
	task.UpdatedAt = time.Now()

	if status == "completed" {
		now := time.Now()
		task.CompletedAt = &now
	}

	return nil
}

// GetInventory 模拟获取库存
func (m *MockWMSClient) GetInventory(ctx context.Context, itemCode string) (*InventoryInfo, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	inventory, exists := m.inventory[itemCode]
	if !exists {
		return &InventoryInfo{
			ItemCode:          itemCode,
			TotalQuantity:     0,
			AvailableQuantity: 0,
			ReservedQuantity:  0,
			LastUpdated:       time.Now(),
			Locations:         []LocationInfo{},
		}, nil
	}

	return inventory, nil
}

// Ping 模拟连接检查
func (m *MockWMSClient) Ping(ctx context.Context) error {
	return nil
}

// GetStatus 获取状态
func (m *MockWMSClient) GetStatus() WMSStatus {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.status
}

// AddMockItem 添加模拟物品
func (m *MockWMSClient) AddMockItem(item *WMSItem) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.items[item.ItemCode] = item
}