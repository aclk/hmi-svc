package websocket

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

// Hub 管理WebSocket连接和消息广播
type Hub struct {
	// 注册的客户端
	clients map[*Client]bool

	// 客户端注册请求
	register chan *Client

	// 客户端注销请求
	unregister chan *Client

	// 广播消息到所有客户端
	broadcast chan []byte

	// 保护clients map的互斥锁
	mutex sync.RWMutex
}

// Client WebSocket客户端
type Client struct {
	// WebSocket连接
	conn *websocket.Conn

	// 发送消息的缓冲通道
	send chan []byte

	// 客户端ID
	id string

	// 客户端类型（可选，用于消息过滤）
	clientType string
}

// Message WebSocket消息结构
type Message struct {
	Type      string      `json:"type"`
	Data      interface{} `json:"data"`
	Timestamp int64       `json:"timestamp"`
}

// 预定义消息类型
const (
	MessageTypeOperateMode  = "operate_mode_change"
	MessageTypeDeviceStatus = "device_status_change"
	MessageTypeRunStatus    = "run_status_change"
	MessageTypeSystemAlert  = "system_alert"
	MessageTypePlcStatus    = "plc_status_change"
	MessageTypeTrayData     = "tray_data_change"
)

// WebSocket升级器配置
var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		// 允许所有来源（生产环境中应该限制）
		return true
	},
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
}

// NewHub 创建新的WebSocket Hub
func NewHub() *Hub {
	return &Hub{
		clients:    make(map[*Client]bool),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		broadcast:  make(chan []byte, 256),
	}
}

// Run 启动Hub的主循环
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mutex.Lock()
			h.clients[client] = true
			h.mutex.Unlock()
			log.Printf("WebSocket客户端已连接: %s", client.id)

		case client := <-h.unregister:
			h.mutex.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.send)
				log.Printf("WebSocket客户端已断开: %s", client.id)
			}
			h.mutex.Unlock()

		case message := <-h.broadcast:
			h.mutex.RLock()
			for client := range h.clients {
				select {
				case client.send <- message:
				default:
					// 客户端发送缓冲区已满，断开连接
					close(client.send)
					delete(h.clients, client)
				}
			}
			h.mutex.RUnlock()
		}
	}
}

// HandleWebSocket 处理WebSocket连接
func (h *Hub) HandleWebSocket(c *gin.Context) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("WebSocket升级失败: %v", err)
		return
	}

	// 生成客户端ID
	clientID := generateClientID()

	client := &Client{
		conn:       conn,
		send:       make(chan []byte, 256),
		id:         clientID,
		clientType: c.Query("type"), // 可选的客户端类型
	}

	// 注册客户端
	h.register <- client

	// 启动客户端的读写goroutine
	go client.writePump(h)
	go client.readPump(h)
}

// BroadcastOperateModeChange 广播操作模式变化
func (h *Hub) BroadcastOperateModeChange(mode string) {
	message := Message{
		Type: MessageTypeOperateMode,
		Data: map[string]interface{}{
			"mode":       mode,
			"updated_at": time.Now().Format(time.RFC3339),
			"source":     "plc",
		},
		Timestamp: time.Now().Unix(),
	}

	h.broadcastMessage(message)
}

// BroadcastDeviceStatusChange 广播设备状态变化
func (h *Hub) BroadcastDeviceStatusChange(status map[string]interface{}) {
	message := Message{
		Type:      MessageTypeDeviceStatus,
		Data:      status,
		Timestamp: time.Now().Unix(),
	}

	h.broadcastMessage(message)
}

// BroadcastRunStatusChange 广播运行状态变化
func (h *Hub) BroadcastRunStatusChange(status string) {
	message := Message{
		Type: MessageTypeRunStatus,
		Data: map[string]interface{}{
			"status":     status,
			"updated_at": time.Now().Format(time.RFC3339),
		},
		Timestamp: time.Now().Unix(),
	}

	h.broadcastMessage(message)
}

// BroadcastSystemAlert 广播系统告警
func (h *Hub) BroadcastSystemAlert(alert map[string]interface{}) {
	message := Message{
		Type:      MessageTypeSystemAlert,
		Data:      alert,
		Timestamp: time.Now().Unix(),
	}

	h.broadcastMessage(message)
}

// BroadcastPLCStatusChange 广播PLC状态变化
func (h *Hub) BroadcastPLCStatusChange(status map[string]interface{}) {
	message := Message{
		Type:      MessageTypePlcStatus,
		Data:      status,
		Timestamp: time.Now().Unix(),
	}

	h.broadcastMessage(message)
}

// BroadcastTrayDataChange 广播托盘数据变化
func (h *Hub) BroadcastTrayDataChange(data map[string]interface{}) {
	message := Message{
		Type:      MessageTypeTrayData,
		Data:      data,
		Timestamp: time.Now().Unix(),
	}

	h.broadcastMessage(message)
}

// broadcastMessage 内部广播消息方法
func (h *Hub) broadcastMessage(message Message) {
	data, err := json.Marshal(message)
	if err != nil {
		log.Printf("JSON序列化失败: %v", err)
		return
	}

	select {
	case h.broadcast <- data:
	default:
		log.Println("广播通道已满，消息被丢弃")
	}
}

// GetClientCount 获取当前连接的客户端数量
func (h *Hub) GetClientCount() int {
	h.mutex.RLock()
	defer h.mutex.RUnlock()
	return len(h.clients)
}

// generateClientID 生成客户端ID
func generateClientID() string {
	return time.Now().Format("20060102150405") + "_" + randomString(6)
}

// randomString 生成随机字符串
func randomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[time.Now().UnixNano()%int64(len(charset))]
	}
	return string(b)
}