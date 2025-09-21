package handlers

import (
	"go-backend/internal/infrastructure/websocket"
	"go-backend/internal/shared/types"
	"go-backend/pkg/response"

	"github.com/gin-gonic/gin"
)

// WebSocketHandler WebSocket处理器
type WebSocketHandler struct {
	hub    *websocket.Hub
	logger types.Logger
}

// NewWebSocketHandler 创建WebSocket处理器
func NewWebSocketHandler(hub *websocket.Hub, logger types.Logger) *WebSocketHandler {
	return &WebSocketHandler{
		hub:    hub,
		logger: logger,
	}
}

// RegisterRoutes 注册WebSocket路由
func (h *WebSocketHandler) RegisterRoutes(group types.RouteGroup) {
	// WebSocket连接端点
	group.GET("/ws", h.HandleWebSocket)

	// WebSocket状态查询端点
	wsStatus := group.Group("/ws")
	wsStatus.GET("/status", h.GetWebSocketStatus)
	wsStatus.GET("/clients", h.GetConnectedClients)
}

// HandleWebSocket 处理WebSocket连接
// @Summary WebSocket连接端点
// @Description 建立WebSocket连接以接收实时状态更新
// @Tags WebSocket
// @Param type query string false "客户端类型" Enums(dashboard,operator,monitor)
// @Success 101 {string} string "Switching Protocols"
// @Router /ws [get]
func (h *WebSocketHandler) HandleWebSocket(c *gin.Context) {
	h.logger.Info("WebSocket连接请求", map[string]interface{}{
		"client_ip":   c.ClientIP(),
		"user_agent":  c.GetHeader("User-Agent"),
		"client_type": c.Query("type"),
	})

	// 处理WebSocket升级和连接
	h.hub.HandleWebSocket(c)
}

// GetWebSocketStatus 获取WebSocket状态
// @Summary 获取WebSocket状态
// @Description 获取WebSocket服务的状态信息
// @Tags WebSocket
// @Produce json
// @Success 200 {object} response.Response{data=WebSocketStatusResponse} "获取成功"
// @Router /api/v1/ws/status [get]
func (h *WebSocketHandler) GetWebSocketStatus(c *gin.Context) {
	status := WebSocketStatusResponse{
		ServiceStatus:    "running",
		ConnectedClients: h.hub.GetClientCount(),
		LastUpdate:       "2023-01-01T00:00:00Z",
		SupportedTypes: []string{
			websocket.MessageTypeOperateMode,
			websocket.MessageTypeDeviceStatus,
			websocket.MessageTypeRunStatus,
			websocket.MessageTypeSystemAlert,
			websocket.MessageTypePlcStatus,
			websocket.MessageTypeTrayData,
		},
	}

	response.Success(c, status)
}

// GetConnectedClients 获取已连接的客户端信息
// @Summary 获取连接的客户端
// @Description 获取当前已连接的WebSocket客户端列表
// @Tags WebSocket
// @Produce json
// @Success 200 {object} response.Response{data=ConnectedClientsResponse} "获取成功"
// @Router /api/v1/ws/clients [get]
func (h *WebSocketHandler) GetConnectedClients(c *gin.Context) {
	clientsInfo := ConnectedClientsResponse{
		Total:   h.hub.GetClientCount(),
		Clients: []ClientInfo{
			// 在实际实现中，这里应该从hub获取客户端详细信息
		},
	}

	response.Success(c, clientsInfo)
}

// WebSocketStatusResponse WebSocket状态响应
type WebSocketStatusResponse struct {
	ServiceStatus    string   `json:"service_status" example:"running"`
	ConnectedClients int      `json:"connected_clients" example:"3"`
	LastUpdate       string   `json:"last_update" example:"2023-01-01T00:00:00Z"`
	SupportedTypes   []string `json:"supported_types"`
}

// ConnectedClientsResponse 已连接客户端响应
type ConnectedClientsResponse struct {
	Total   int          `json:"total" example:"3"`
	Clients []ClientInfo `json:"clients"`
}

// ClientInfo 客户端信息
type ClientInfo struct {
	ID           string `json:"id" example:"20230101120000_abc123"`
	ClientType   string `json:"client_type" example:"dashboard"`
	ConnectedAt  string `json:"connected_at" example:"2023-01-01T00:00:00Z"`
	LastActivity string `json:"last_activity" example:"2023-01-01T00:00:30Z"`
}

// GetHub 获取WebSocket Hub实例（用于其他handler调用）
func (h *WebSocketHandler) GetHub() *websocket.Hub {
	return h.hub
}