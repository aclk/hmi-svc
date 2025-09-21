package websocket

import (
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"
)

// Manager WebSocket连接管理器
// 提供更高级的WebSocket管理功能，包括客户端分组、消息路由、连接监控等
type Manager struct {
	hub      *Hub
	groups   map[string]map[*Client]bool // 客户端分组
	sessions map[string]*Session         // 会话管理
	metrics  *Metrics                    // 连接指标
	mutex    sync.RWMutex                // 保护并发访问
	config   *Config                     // 配置
}

// Session 客户端会话信息
type Session struct {
	ClientID     string                 `json:"client_id"`
	UserID       string                 `json:"user_id,omitempty"`
	UserRole     string                 `json:"user_role,omitempty"`
	ClientType   string                 `json:"client_type"`
	ConnectedAt  time.Time              `json:"connected_at"`
	LastActivity time.Time              `json:"last_activity"`
	IPAddress    string                 `json:"ip_address"`
	UserAgent    string                 `json:"user_agent"`
	Groups       []string               `json:"groups"`
	Metadata     map[string]interface{} `json:"metadata"`
}

// Metrics 连接指标
type Metrics struct {
	TotalConnections    int64                    `json:"total_connections"`
	ActiveConnections   int                      `json:"active_connections"`
	MessagesSent        int64                    `json:"messages_sent"`
	MessagesReceived    int64                    `json:"messages_received"`
	ErrorCount          int64                    `json:"error_count"`
	ConnectionsByType   map[string]int           `json:"connections_by_type"`
	ConnectionsByGroup  map[string]int           `json:"connections_by_group"`
	AverageSessionTime  time.Duration            `json:"average_session_time"`
	LastUpdate          time.Time                `json:"last_update"`
	mutex               sync.RWMutex
}

// Config WebSocket管理器配置
type Config struct {
	MaxConnections      int           `json:"max_connections"`
	MaxGroupSize        int           `json:"max_group_size"`
	SessionTimeout      time.Duration `json:"session_timeout"`
	HeartbeatInterval   time.Duration `json:"heartbeat_interval"`
	MetricsUpdateInterval time.Duration `json:"metrics_update_interval"`
	EnableMetrics       bool          `json:"enable_metrics"`
	EnableHeartbeat     bool          `json:"enable_heartbeat"`
}

// NewManager 创建新的WebSocket管理器
func NewManager(hub *Hub, config *Config) *Manager {
	if config == nil {
		config = &Config{
			MaxConnections:        1000,
			MaxGroupSize:          100,
			SessionTimeout:        24 * time.Hour,
			HeartbeatInterval:     30 * time.Second,
			MetricsUpdateInterval: 60 * time.Second,
			EnableMetrics:         true,
			EnableHeartbeat:       true,
		}
	}

	manager := &Manager{
		hub:      hub,
		groups:   make(map[string]map[*Client]bool),
		sessions: make(map[string]*Session),
		metrics: &Metrics{
			ConnectionsByType:  make(map[string]int),
			ConnectionsByGroup: make(map[string]int),
			LastUpdate:         time.Now(),
		},
		config: config,
	}

	// 启动定期任务
	if config.EnableMetrics {
		go manager.metricsUpdater()
	}
	if config.EnableHeartbeat {
		go manager.heartbeatSender()
	}
	go manager.sessionCleaner()

	return manager
}

// RegisterClient 注册客户端到指定分组
func (m *Manager) RegisterClient(client *Client, session *Session) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	// 检查连接数限制
	if len(m.sessions) >= m.config.MaxConnections {
		return fmt.Errorf("maximum connections exceeded")
	}

	// 存储会话信息
	m.sessions[client.id] = session

	// 添加到分组
	for _, groupName := range session.Groups {
		if err := m.addToGroup(client, groupName); err != nil {
			log.Printf("Failed to add client to group %s: %v", groupName, err)
		}
	}

	// 更新指标
	m.updateMetricsOnConnect(session)

	log.Printf("Client registered: %s (type: %s, groups: %v)",
		client.id, session.ClientType, session.Groups)

	return nil
}

// UnregisterClient 注销客户端
func (m *Manager) UnregisterClient(client *Client) {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	session, exists := m.sessions[client.id]
	if !exists {
		return
	}

	// 从所有分组中移除
	for _, groupName := range session.Groups {
		m.removeFromGroup(client, groupName)
	}

	// 删除会话
	delete(m.sessions, client.id)

	// 更新指标
	m.updateMetricsOnDisconnect(session)

	log.Printf("Client unregistered: %s", client.id)
}

// JoinGroup 客户端加入分组
func (m *Manager) JoinGroup(clientID, groupName string) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	session, exists := m.sessions[clientID]
	if !exists {
		return fmt.Errorf("client not found: %s", clientID)
	}

	// 查找客户端实例
	var client *Client
	for c := range m.hub.clients {
		if c.id == clientID {
			client = c
			break
		}
	}

	if client == nil {
		return fmt.Errorf("client connection not found: %s", clientID)
	}

	// 添加到分组
	if err := m.addToGroup(client, groupName); err != nil {
		return err
	}

	// 更新会话信息
	session.Groups = append(session.Groups, groupName)

	return nil
}

// LeaveGroup 客户端离开分组
func (m *Manager) LeaveGroup(clientID, groupName string) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	session, exists := m.sessions[clientID]
	if !exists {
		return fmt.Errorf("client not found: %s", clientID)
	}

	// 查找客户端实例
	var client *Client
	for c := range m.hub.clients {
		if c.id == clientID {
			client = c
			break
		}
	}

	if client == nil {
		return fmt.Errorf("client connection not found: %s", clientID)
	}

	// 从分组中移除
	m.removeFromGroup(client, groupName)

	// 更新会话信息
	for i, group := range session.Groups {
		if group == groupName {
			session.Groups = append(session.Groups[:i], session.Groups[i+1:]...)
			break
		}
	}

	return nil
}

// BroadcastToGroup 向指定分组广播消息
func (m *Manager) BroadcastToGroup(groupName string, messageType string, data interface{}) error {
	m.mutex.RLock()
	group, exists := m.groups[groupName]
	if !exists {
		m.mutex.RUnlock()
		return fmt.Errorf("group not found: %s", groupName)
	}

	message := Message{
		Type:      messageType,
		Data:      data,
		Timestamp: time.Now().Unix(),
	}

	messageData, err := json.Marshal(message)
	if err != nil {
		m.mutex.RUnlock()
		return fmt.Errorf("failed to marshal message: %v", err)
	}

	// 向分组中的所有客户端发送消息
	var sentCount int
	for client := range group {
		select {
		case client.send <- messageData:
			sentCount++
		default:
			log.Printf("Failed to send message to client %s (buffer full)", client.id)
		}
	}
	m.mutex.RUnlock()

	// 更新指标
	m.metrics.mutex.Lock()
	m.metrics.MessagesSent += int64(sentCount)
	m.metrics.mutex.Unlock()

	log.Printf("Broadcast to group %s: %d clients", groupName, sentCount)
	return nil
}

// SendToClient 向指定客户端发送消息
func (m *Manager) SendToClient(clientID string, messageType string, data interface{}) error {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	// 查找客户端实例
	var client *Client
	for c := range m.hub.clients {
		if c.id == clientID {
			client = c
			break
		}
	}

	if client == nil {
		return fmt.Errorf("client not found: %s", clientID)
	}

	message := Message{
		Type:      messageType,
		Data:      data,
		Timestamp: time.Now().Unix(),
	}

	messageData, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %v", err)
	}

	select {
	case client.send <- messageData:
		// 更新指标
		m.metrics.mutex.Lock()
		m.metrics.MessagesSent++
		m.metrics.mutex.Unlock()
		return nil
	default:
		return fmt.Errorf("failed to send message (buffer full)")
	}
}

// GetSessions 获取所有会话信息
func (m *Manager) GetSessions() []*Session {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	sessions := make([]*Session, 0, len(m.sessions))
	for _, session := range m.sessions {
		sessions = append(sessions, session)
	}

	return sessions
}

// GetMetrics 获取连接指标
func (m *Manager) GetMetrics() *Metrics {
	m.metrics.mutex.RLock()
	defer m.metrics.mutex.RUnlock()

	// 深拷贝指标
	metrics := &Metrics{
		TotalConnections:    m.metrics.TotalConnections,
		ActiveConnections:   m.metrics.ActiveConnections,
		MessagesSent:        m.metrics.MessagesSent,
		MessagesReceived:    m.metrics.MessagesReceived,
		ErrorCount:          m.metrics.ErrorCount,
		ConnectionsByType:   make(map[string]int),
		ConnectionsByGroup:  make(map[string]int),
		AverageSessionTime:  m.metrics.AverageSessionTime,
		LastUpdate:          m.metrics.LastUpdate,
	}

	for k, v := range m.metrics.ConnectionsByType {
		metrics.ConnectionsByType[k] = v
	}
	for k, v := range m.metrics.ConnectionsByGroup {
		metrics.ConnectionsByGroup[k] = v
	}

	return metrics
}

// GetGroupMembers 获取分组成员
func (m *Manager) GetGroupMembers(groupName string) []string {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	group, exists := m.groups[groupName]
	if !exists {
		return nil
	}

	members := make([]string, 0, len(group))
	for client := range group {
		members = append(members, client.id)
	}

	return members
}

// 内部方法

func (m *Manager) addToGroup(client *Client, groupName string) error {
	group, exists := m.groups[groupName]
	if !exists {
		group = make(map[*Client]bool)
		m.groups[groupName] = group
	}

	// 检查分组大小限制
	if len(group) >= m.config.MaxGroupSize {
		return fmt.Errorf("group size limit exceeded for group: %s", groupName)
	}

	group[client] = true
	return nil
}

func (m *Manager) removeFromGroup(client *Client, groupName string) {
	group, exists := m.groups[groupName]
	if !exists {
		return
	}

	delete(group, client)

	// 如果分组为空，删除分组
	if len(group) == 0 {
		delete(m.groups, groupName)
	}
}

func (m *Manager) updateMetricsOnConnect(session *Session) {
	m.metrics.mutex.Lock()
	defer m.metrics.mutex.Unlock()

	m.metrics.TotalConnections++
	m.metrics.ActiveConnections = len(m.sessions)
	m.metrics.ConnectionsByType[session.ClientType]++

	for _, group := range session.Groups {
		m.metrics.ConnectionsByGroup[group]++
	}

	m.metrics.LastUpdate = time.Now()
}

func (m *Manager) updateMetricsOnDisconnect(session *Session) {
	m.metrics.mutex.Lock()
	defer m.metrics.mutex.Unlock()

	m.metrics.ActiveConnections = len(m.sessions) - 1
	m.metrics.ConnectionsByType[session.ClientType]--

	for _, group := range session.Groups {
		m.metrics.ConnectionsByGroup[group]--
		if m.metrics.ConnectionsByGroup[group] <= 0 {
			delete(m.metrics.ConnectionsByGroup, group)
		}
	}

	m.metrics.LastUpdate = time.Now()
}

func (m *Manager) metricsUpdater() {
	ticker := time.NewTicker(m.config.MetricsUpdateInterval)
	defer ticker.Stop()

	for range ticker.C {
		m.updateSessionMetrics()
	}
}

func (m *Manager) updateSessionMetrics() {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	if len(m.sessions) == 0 {
		return
	}

	var totalSessionTime time.Duration
	now := time.Now()

	for _, session := range m.sessions {
		sessionDuration := now.Sub(session.ConnectedAt)
		totalSessionTime += sessionDuration
	}

	m.metrics.mutex.Lock()
	m.metrics.AverageSessionTime = totalSessionTime / time.Duration(len(m.sessions))
	m.metrics.ActiveConnections = len(m.sessions)
	m.metrics.LastUpdate = now
	m.metrics.mutex.Unlock()
}

func (m *Manager) heartbeatSender() {
	ticker := time.NewTicker(m.config.HeartbeatInterval)
	defer ticker.Stop()

	for range ticker.C {
		m.sendHeartbeat()
	}
}

func (m *Manager) sendHeartbeat() {
	heartbeatData := map[string]interface{}{
		"timestamp":   time.Now().Unix(),
		"server_time": time.Now().Format(time.RFC3339),
		"type":        "heartbeat",
	}

	m.hub.BroadcastSystemAlert(heartbeatData)
}

func (m *Manager) sessionCleaner() {
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()

	for range ticker.C {
		m.cleanExpiredSessions()
	}
}

func (m *Manager) cleanExpiredSessions() {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	now := time.Now()
	var expiredSessions []string

	for clientID, session := range m.sessions {
		if now.Sub(session.LastActivity) > m.config.SessionTimeout {
			expiredSessions = append(expiredSessions, clientID)
		}
	}

	// 清理过期会话
	for _, clientID := range expiredSessions {
		// 查找并断开连接
		for client := range m.hub.clients {
			if client.id == clientID {
				m.hub.unregister <- client
				break
			}
		}
	}

	if len(expiredSessions) > 0 {
		log.Printf("Cleaned %d expired sessions", len(expiredSessions))
	}
}

// UpdateSessionActivity 更新会话活动时间
func (m *Manager) UpdateSessionActivity(clientID string) {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	session, exists := m.sessions[clientID]
	if exists {
		session.LastActivity = time.Now()
	}
}

// GetConfig 获取配置
func (m *Manager) GetConfig() *Config {
	return m.config
}

// UpdateConfig 更新配置
func (m *Manager) UpdateConfig(config *Config) {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	m.config = config
}

// Close 关闭管理器
func (m *Manager) Close() {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	// 断开所有连接
	for client := range m.hub.clients {
		m.hub.unregister <- client
	}

	// 清理资源
	m.groups = make(map[string]map[*Client]bool)
	m.sessions = make(map[string]*Session)
}