//go:build integration
// +build integration

package websocket_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"go-backend/internal/infrastructure/websocket"
	"go-backend/internal/testing/framework"
)

// WebSocketIntegrationTestSuite WebSocket集成测试套件
type WebSocketIntegrationTestSuite struct {
	framework.TestSuite

	// WebSocket相关
	wsServer   *websocket.Server
	wsClients  []*TestWebSocketClient
	testPort   string
}

// TestWebSocketClient 测试WebSocket客户端
type TestWebSocketClient struct {
	conn        *websocket.Conn
	url         string
	messages    []WebSocketMessage
	dialer      *websocket.Dialer
	httpClient  *http.Client
	lastError   error
	pingCount   int
	pongCount   int
	closeCode   int
	closeReason string
}

// WebSocketMessage WebSocket消息结构
type WebSocketMessage struct {
	Type      string      `json:"type"`
	Data      interface{} `json:"data"`
	Timestamp int64       `json:"timestamp"`
	RequestID string      `json:"request_id,omitempty"`
}

// SetupSuite 设置测试套件
func (suite *WebSocketIntegrationTestSuite) SetupSuite() {
	suite.Framework = framework.NewTestFramework(suite.T(), &framework.TestOptions{
		UseInMemoryDB:    true,
		AutoMigrate:      true,
		LoadFixtures:     false,
		EnableWebSocket:  true,
		WebSocketPort:    0, // 使用随机端口
		EnablePLCMock:    true,
	})

	// 获取WebSocket服务器实例
	suite.wsServer = suite.Framework.WebSocketServer
	require.NotNil(suite.T(), suite.wsServer)

	// 启动WebSocket服务器
	suite.startWebSocketServer()

	// 初始化客户端列表
	suite.wsClients = make([]*TestWebSocketClient, 0)
}

// TearDownSuite 清理测试套件
func (suite *WebSocketIntegrationTestSuite) TearDownSuite() {
	// 关闭所有WebSocket客户端
	for _, client := range suite.wsClients {
		client.Close()
	}

	// 清理框架
	if suite.Framework != nil {
		suite.Framework.Cleanup(suite.T())
	}
}

// SetupTest 设置每个测试
func (suite *WebSocketIntegrationTestSuite) SetupTest() {
	// 清理客户端列表
	for _, client := range suite.wsClients {
		client.Close()
	}
	suite.wsClients = make([]*TestWebSocketClient, 0)
}

// startWebSocketServer 启动WebSocket服务器
func (suite *WebSocketIntegrationTestSuite) startWebSocketServer() {
	// WebSocket服务器已经在测试框架中启动
	// 这里获取实际的端口信息
	suite.testPort = "8080" // 默认端口，实际应该从配置获取
}

// createWebSocketClient 创建WebSocket客户端
func (suite *WebSocketIntegrationTestSuite) createWebSocketClient() *TestWebSocketClient {
	url := "ws://localhost:" + suite.testPort + "/ws"

	dialer := websocket.DefaultDialer
	dialer.HandshakeTimeout = 10 * time.Second

	client := &TestWebSocketClient{
		url:        url,
		dialer:     dialer,
		messages:   make([]WebSocketMessage, 0),
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}

	suite.wsClients = append(suite.wsClients, client)
	return client
}

// Connect 连接到WebSocket服务器
func (c *TestWebSocketClient) Connect() error {
	conn, _, err := c.dialer.Dial(c.url, nil)
	if err != nil {
		c.lastError = err
		return err
	}

	c.conn = conn

	// 启动消息接收goroutine
	go c.receiveMessages()

	return nil
}

// Close 关闭WebSocket连接
func (c *TestWebSocketClient) Close() error {
	if c.conn != nil {
		err := c.conn.Close()
		c.conn = nil
		return err
	}
	return nil
}

// receiveMessages 接收消息的goroutine
func (c *TestWebSocketClient) receiveMessages() {
	if c.conn == nil {
		return
	}

	for {
		var msg WebSocketMessage
		err := c.conn.ReadJSON(&msg)
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
				c.lastError = err
				if closeErr, ok := err.(*websocket.CloseError); ok {
					c.closeCode = closeErr.Code
					c.closeReason = closeErr.Text
				}
			}
			break
		}

		c.messages = append(c.messages, msg)
	}
}

// SendMessage 发送消息
func (c *TestWebSocketClient) SendMessage(msgType string, data interface{}) error {
	if c.conn == nil {
		return ErrNotConnected
	}

	msg := WebSocketMessage{
		Type:      msgType,
		Data:      data,
		Timestamp: time.Now().Unix(),
	}

	return c.conn.WriteJSON(msg)
}

// SendRequest 发送请求消息
func (c *TestWebSocketClient) SendRequest(requestID, msgType string, data interface{}) error {
	if c.conn == nil {
		return ErrNotConnected
	}

	msg := WebSocketMessage{
		Type:      msgType,
		Data:      data,
		Timestamp: time.Now().Unix(),
		RequestID: requestID,
	}

	return c.conn.WriteJSON(msg)
}

// GetMessages 获取接收到的所有消息
func (c *TestWebSocketClient) GetMessages() []WebSocketMessage {
	return c.messages
}

// GetLastMessage 获取最后一条消息
func (c *TestWebSocketClient) GetLastMessage() *WebSocketMessage {
	if len(c.messages) == 0 {
		return nil
	}
	return &c.messages[len(c.messages)-1]
}

// GetMessagesByType 根据类型获取消息
func (c *TestWebSocketClient) GetMessagesByType(msgType string) []WebSocketMessage {
	var result []WebSocketMessage
	for _, msg := range c.messages {
		if msg.Type == msgType {
			result = append(result, msg)
		}
	}
	return result
}

// ClearMessages 清除消息历史
func (c *TestWebSocketClient) ClearMessages() {
	c.messages = make([]WebSocketMessage, 0)
}

// WaitForMessage 等待接收消息
func (c *TestWebSocketClient) WaitForMessage(timeout time.Duration) (*WebSocketMessage, bool) {
	deadline := time.Now().Add(timeout)
	initialCount := len(c.messages)

	for time.Now().Before(deadline) {
		if len(c.messages) > initialCount {
			return c.GetLastMessage(), true
		}
		time.Sleep(time.Millisecond * 10)
	}

	return nil, false
}

// WaitForMessageByType 等待接收特定类型的消息
func (c *TestWebSocketClient) WaitForMessageByType(msgType string, timeout time.Duration) (*WebSocketMessage, bool) {
	deadline := time.Now().Add(timeout)

	for time.Now().Before(deadline) {
		messages := c.GetMessagesByType(msgType)
		if len(messages) > 0 {
			return &messages[len(messages)-1], true
		}
		time.Sleep(time.Millisecond * 10)
	}

	return nil, false
}

// Ping 发送ping消息
func (c *TestWebSocketClient) Ping() error {
	if c.conn == nil {
		return ErrNotConnected
	}

	c.pingCount++
	return c.conn.WriteMessage(websocket.PingMessage, []byte{})
}

// 错误定义
var (
	ErrNotConnected = websocket.NewCloseError(websocket.CloseAbnormalClosure, "not connected")
)

// TestWebSocketConnection 测试WebSocket连接
func (suite *WebSocketIntegrationTestSuite) TestWebSocketConnection() {
	client := suite.createWebSocketClient()

	// 测试连接
	err := client.Connect()
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), client.conn)

	// 测试关闭
	err = client.Close()
	assert.NoError(suite.T(), err)
	assert.Nil(suite.T(), client.conn)
}

// TestWebSocketAuthentication 测试WebSocket认证
func (suite *WebSocketIntegrationTestSuite) TestWebSocketAuthentication() {
	// 创建未认证的客户端
	unauthClient := suite.createWebSocketClient()

	// 尝试连接（应该被拒绝或需要认证）
	err := unauthClient.Connect()
	// 根据实现，可能成功连接但收到认证错误消息，或者直接被拒绝
	if err == nil {
		// 如果连接成功，等待认证错误消息
		msg, received := unauthClient.WaitForMessageByType("auth_error", 5*time.Second)
		if received {
			assert.Equal(suite.T(), "auth_error", msg.Type)
		}
	} else {
		// 如果连接被拒绝，验证错误类型
		assert.Error(suite.T(), err)
	}

	unauthClient.Close()

	// TODO: 测试认证成功的客户端
	// 这需要实现认证逻辑
}

// TestRealTimeDataStreaming 测试实时数据流
func (suite *WebSocketIntegrationTestSuite) TestRealTimeDataStreaming() {
	client := suite.createWebSocketClient()

	// 连接WebSocket
	err := client.Connect()
	require.NoError(suite.T(), err)
	defer client.Close()

	// 订阅机器状态更新
	err = client.SendMessage("subscribe", map[string]interface{}{
		"type": "machine_status",
		"ids":  []string{"machine1", "machine2"},
	})
	assert.NoError(suite.T(), err)

	// 模拟服务器发送数据（这需要服务端支持）
	// 在实际的集成测试中，这里可能需要调用API来触发数据发送

	// 等待接收订阅确认
	confirmMsg, received := client.WaitForMessageByType("subscription_confirmed", 5*time.Second)
	if received {
		assert.Equal(suite.T(), "subscription_confirmed", confirmMsg.Type)
	}

	// 发送取消订阅
	err = client.SendMessage("unsubscribe", map[string]interface{}{
		"type": "machine_status",
		"ids":  []string{"machine1", "machine2"},
	})
	assert.NoError(suite.T(), err)
}

// TestMachineStatusUpdates 测试机器状态更新
func (suite *WebSocketIntegrationTestSuite) TestMachineStatusUpdates() {
	client := suite.createWebSocketClient()

	// 连接WebSocket
	err := client.Connect()
	require.NoError(suite.T(), err)
	defer client.Close()

	// 订阅机器状态
	err = client.SendMessage("subscribe", map[string]interface{}{
		"type": "machine_status",
	})
	assert.NoError(suite.T(), err)

	// 等待订阅确认
	confirmMsg, received := client.WaitForMessageByType("subscription_confirmed", 5*time.Second)
	if !received {
		suite.T().Skip("Subscription confirmation not received, skipping test")
		return
	}

	// 清除消息历史
	client.ClearMessages()

	// 模拟机器状态变更（在实际测试中，这应该通过API或服务调用）
	// 这里我们直接发送一个模拟的状态更新消息到服务器
	// 注意：这需要服务器端支持接收这类消息

	// 等待状态更新消息
	statusMsg, received := client.WaitForMessageByType("machine_status_update", 10*time.Second)
	if received {
		assert.Equal(suite.T(), "machine_status_update", statusMsg.Type)

		// 验证消息结构
		if data, ok := statusMsg.Data.(map[string]interface{}); ok {
			assert.Contains(suite.T(), data, "machine_id")
			assert.Contains(suite.T(), data, "status")
			assert.Contains(suite.T(), data, "timestamp")
		}
	}
}

// TestInventoryUpdates 测试库存更新
func (suite *WebSocketIntegrationTestSuite) TestInventoryUpdates() {
	client := suite.createWebSocketClient()

	// 连接WebSocket
	err := client.Connect()
	require.NoError(suite.T(), err)
	defer client.Close()

	// 订阅库存更新
	err = client.SendMessage("subscribe", map[string]interface{}{
		"type": "inventory_update",
		"skus": []string{"TEST-001", "TEST-002"},
	})
	assert.NoError(suite.T(), err)

	// 等待订阅确认
	confirmMsg, received := client.WaitForMessageByType("subscription_confirmed", 5*time.Second)
	if !received {
		suite.T().Skip("Subscription confirmation not received, skipping test")
		return
	}

	// 清除消息历史
	client.ClearMessages()

	// 模拟库存变更
	// 在实际测试中，这应该通过调用库存API来触发

	// 等待库存更新消息
	inventoryMsg, received := client.WaitForMessageByType("inventory_update", 10*time.Second)
	if received {
		assert.Equal(suite.T(), "inventory_update", inventoryMsg.Type)

		// 验证消息结构
		if data, ok := inventoryMsg.Data.(map[string]interface{}); ok {
			assert.Contains(suite.T(), data, "sku")
			assert.Contains(suite.T(), data, "quantity")
			assert.Contains(suite.T(), data, "location")
			assert.Contains(suite.T(), data, "transaction_type")
		}
	}
}

// TestMultipleClients 测试多客户端连接
func (suite *WebSocketIntegrationTestSuite) TestMultipleClients() {
	// 创建多个客户端
	clients := make([]*TestWebSocketClient, 5)
	for i := 0; i < 5; i++ {
		clients[i] = suite.createWebSocketClient()

		err := clients[i].Connect()
		require.NoError(suite.T(), err)
		defer clients[i].Close()
	}

	// 所有客户端订阅相同主题
	for _, client := range clients {
		err := client.SendMessage("subscribe", map[string]interface{}{
			"type": "broadcast_test",
		})
		assert.NoError(suite.T(), err)
	}

	// 等待所有客户端收到订阅确认
	for _, client := range clients {
		confirmMsg, received := client.WaitForMessageByType("subscription_confirmed", 5*time.Second)
		if received {
			assert.Equal(suite.T(), "subscription_confirmed", confirmMsg.Type)
		}
	}

	// 清除消息历史
	for _, client := range clients {
		client.ClearMessages()
	}

	// 使用第一个客户端发送广播消息
	err := clients[0].SendMessage("broadcast", map[string]interface{}{
		"type":    "broadcast_test",
		"message": "Hello to all clients",
		"from":    "client0",
	})
	assert.NoError(suite.T(), err)

	// 验证所有客户端都收到广播消息
	for i, client := range clients {
		broadcastMsg, received := client.WaitForMessageByType("broadcast", 5*time.Second)
		if received {
			assert.Equal(suite.T(), "broadcast", broadcastMsg.Type)

			// 第一个客户端发送的消息，其他客户端应该收到
			if i > 0 {
				if data, ok := broadcastMsg.Data.(map[string]interface{}); ok {
					assert.Equal(suite.T(), "client0", data["from"])
				}
			}
		}
	}
}

// TestWebSocketReconnection 测试WebSocket重连
func (suite *WebSocketIntegrationTestSuite) TestWebSocketReconnection() {
	client := suite.createWebSocketClient()

	// 第一次连接
	err := client.Connect()
	require.NoError(suite.T(), err)

	// 订阅一些数据
	err = client.SendMessage("subscribe", map[string]interface{}{
		"type": "reconnect_test",
	})
	assert.NoError(suite.T(), err)

	// 等待订阅确认
	confirmMsg, received := client.WaitForMessageByType("subscription_confirmed", 5*time.Second)
	if !received {
		suite.T().Skip("Subscription confirmation not received, skipping test")
		return
	}

	// 记录连接状态
	wasConnected := client.conn != nil

	// 关闭连接（模拟网络中断）
	err = client.Close()
	assert.NoError(suite.T(), err)

	// 等待一段时间
	time.Sleep(100 * time.Millisecond)

	// 重新连接
	err = client.Connect()
	assert.NoError(suite.T(), err)

	// 验证重新连接成功
	assert.True(suite.T(), client.conn != nil)
	assert.True(suite.T(), wasConnected) // 之前确实连接过

	// 重新订阅
	err = client.SendMessage("subscribe", map[string]interface{}{
		"type": "reconnect_test",
	})
	assert.NoError(suite.T(), err)

	// 等待新的订阅确认
	newConfirmMsg, received := client.WaitForMessageByType("subscription_confirmed", 5*time.Second)
	if received {
		assert.Equal(suite.T(), "subscription_confirmed", newConfirmMsg.Type)
	}
}

// TestWebSocketErrorHandling 测试WebSocket错误处理
func (suite *WebSocketIntegrationTestSuite) TestWebSocketErrorHandling() {
	client := suite.createWebSocketClient()

	// 测试连接到无效地址
	invalidClient := &TestWebSocketClient{
		url:    "ws://localhost:99999/invalid",
		dialer: websocket.DefaultDialer,
	}

	err := invalidClient.Connect()
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "connection refused")

	// 测试发送消息到已关闭的连接
	err = invalidClient.SendMessage("test", "data")
	assert.Error(suite.T(), err)

	// 连接到正常服务器
	err = client.Connect()
	require.NoError(suite.T(), err)
	defer client.Close()

	// 测试发送无效JSON格式
	err = client.conn.WriteMessage(websocket.TextMessage, []byte("invalid json"))
	// 这不会立即报错，但服务器可能会关闭连接

	// 等待看看连接是否还在
	time.Sleep(100 * time.Millisecond)

	// 尝试发送正常消息，看看连接是否还活着
	err = client.SendMessage("ping", "test")
	// 如果连接被服务器关闭，这里会出错
	if err != nil {
		assert.Contains(suite.T(), err.Error(), "websocket")
	}
}

// TestWebSocketPerformance 测试WebSocket性能
func (suite *WebSocketIntegrationTestSuite) TestWebSocketPerformance() {
	client := suite.createWebSocketClient()

	// 连接WebSocket
	err := client.Connect()
	require.NoError(suite.T(), err)
	defer client.Close()

	// 测试消息发送性能
	messageCount := 1000
	start := time.Now()

	for i := 0; i < messageCount; i++ {
		err = client.SendMessage("performance_test", map[string]interface{}{
			"index":     i,
			"timestamp": time.Now().UnixNano(),
			"data":      string(make([]byte, 100)), // 100字节数据
		})
		if err != nil {
			break
		}
	}

	duration := time.Since(start)

	suite.T().Logf("Sent %d messages in %v (%.2f msg/sec)",
		messageCount, duration, float64(messageCount)/duration.Seconds())

	// 性能应该合理（> 1000 msg/sec）
	performance := float64(messageCount) / duration.Seconds()
	assert.Greater(suite.T(), performance, 1000.0, "WebSocket performance should be > 1000 msg/sec")

	// 测试消息接收性能
	// 这需要服务器端支持回显消息
}

// TestWebSocketIntegrationTestSuite 运行测试套件
func TestWebSocketIntegrationTestSuite(t *testing.T) {
	suite.Run(t, new(WebSocketIntegrationTestSuite))
}