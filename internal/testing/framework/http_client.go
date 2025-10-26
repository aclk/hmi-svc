package framework

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"

	"go-backend/internal/infrastructure/logging"
)

// TestHTTPClient 测试HTTP客户端
type TestHTTPClient struct {
	router   *gin.Engine
	server   *httptest.Server
	client   *http.Client
	logger   logging.Logger
	baseURL  string
	headers  map[string]string
	cookies  []*http.Cookie
}

// NewTestHTTPClient 创建测试HTTP客户端
func NewTestHTTPClient(router *gin.Engine, logger logging.Logger) *TestHTTPClient {
	server := httptest.NewServer(router)

	return &TestHTTPClient{
		router:  router,
		server:  server,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
		logger:  logger,
		baseURL: server.URL,
		headers: make(map[string]string),
		cookies: make([]*http.Cookie, 0),
	}
}

// Close 关闭测试客户端
func (c *TestHTTPClient) Close() {
	if c.server != nil {
		c.server.Close()
	}
}

// SetHeader 设置请求头
func (c *TestHTTPClient) SetHeader(key, value string) {
	c.headers[key] = value
}

// SetHeaders 批量设置请求头
func (c *TestHTTPClient) SetHeaders(headers map[string]string) {
	for k, v := range headers {
		c.headers[k] = v
	}
}

// SetCookie 设置Cookie
func (c *TestHTTPClient) SetCookie(cookie *http.Cookie) {
	c.cookies = append(c.cookies, cookie)
}

// ClearHeaders 清除所有请求头
func (c *TestHTTPClient) ClearHeaders() {
	c.headers = make(map[string]string)
}

// ClearCookies 清除所有Cookie
func (c *TestHTTPClient) ClearCookies() {
	c.cookies = make([]*http.Cookie, 0)
}

// Get 执行GET请求
func (c *TestHTTPClient) Get(path string) *TestResponse {
	return c.Do("GET", path, nil, nil)
}

// Post 执行POST请求
func (c *TestHTTPClient) Post(path string, body interface{}) *TestResponse {
	return c.Do("POST", path, body, nil)
}

// Put 执行PUT请求
func (c *TestHTTPClient) Put(path string, body interface{}) *TestResponse {
	return c.Do("PUT", path, body, nil)
}

// Delete 执行DELETE请求
func (c *TestHTTPClient) Delete(path string) *TestResponse {
	return c.Do("DELETE", path, nil, nil)
}

// Patch 执行PATCH请求
func (c *TestHTTPClient) Patch(path string, body interface{}) *TestResponse {
	return c.Do("PATCH", path, body, nil)
}

// Do 执行自定义HTTP请求
func (c *TestHTTPClient) Do(method, path string, body interface{}, queryParams map[string]string) *TestResponse {
	// 构建URL
	requestURL := c.baseURL + path
	if len(queryParams) > 0 {
		values := url.Values{}
		for k, v := range queryParams {
			values.Add(k, v)
		}
		requestURL += "?" + values.Encode()
	}

	// 准备请求体
	var bodyReader io.Reader
	if body != nil {
		switch v := body.(type) {
		case string:
			bodyReader = strings.NewReader(v)
		case []byte:
			bodyReader = bytes.NewReader(v)
		default:
			jsonBody, err := json.Marshal(v)
			if err != nil {
				return &TestResponse{
					Error: fmt.Errorf("failed to marshal request body: %w", err),
				}
			}
			bodyReader = bytes.NewReader(jsonBody)
		}
	}

	// 创建请求
	req, err := http.NewRequest(method, requestURL, bodyReader)
	if err != nil {
		return &TestResponse{
			Error: fmt.Errorf("failed to create request: %w", err),
		}
	}

	// 设置请求头
	for k, v := range c.headers {
		req.Header.Set(k, v)
	}

	// 设置Content-Type（如果未设置且有请求体）
	if body != nil && req.Header.Get("Content-Type") == "" {
		req.Header.Set("Content-Type", "application/json")
	}

	// 设置Cookie
	for _, cookie := range c.cookies {
		req.AddCookie(cookie)
	}

	// 执行请求
	resp, err := c.client.Do(req)
	if err != nil {
		return &TestResponse{
			Error: fmt.Errorf("failed to execute request: %w", err),
		}
	}

	return &TestResponse{
		Response: resp,
		Error:    nil,
	}
}

// TestResponse 测试响应包装器
type TestResponse struct {
	*http.Response
	Error error
}

// BodyBytes 获取响应体字节数组
func (r *TestResponse) BodyBytes() ([]byte, error) {
	if r.Error != nil {
		return nil, r.Error
	}
	defer r.Response.Body.Close()
	return io.ReadAll(r.Response.Body)
}

// BodyString 获取响应体字符串
func (r *TestResponse) BodyString() (string, error) {
	bodyBytes, err := r.BodyBytes()
	if err != nil {
		return "", err
	}
	return string(bodyBytes), nil
}

// BodyJSON 解析响应体为JSON
func (r *TestResponse) BodyJSON(v interface{}) error {
	if r.Error != nil {
		return r.Error
	}
	defer r.Response.Body.Close()
	return json.NewDecoder(r.Response.Body).Decode(v)
}

// AssertStatus 断言HTTP状态码
func (r *TestResponse) AssertStatus(t assert.TestingT, expectedStatus int) bool {
	if r.Error != nil {
		assert.Fail(t, "Request failed", r.Error)
		return false
	}
	return assert.Equal(t, expectedStatus, r.Response.StatusCode)
}

// AssertOK 断言响应成功 (200)
func (r *TestResponse) AssertOK(t assert.TestingT) bool {
	return r.AssertStatus(t, http.StatusOK)
}

// AssertCreated 断言资源创建成功 (201)
func (r *TestResponse) AssertCreated(t assert.TestingT) bool {
	return r.AssertStatus(t, http.StatusCreated)
}

// AssertNoContent 断言无内容 (204)
func (r *TestResponse) AssertNoContent(t assert.TestingT) bool {
	return r.AssertStatus(t, http.StatusNoContent)
}

// AssertBadRequest 断言请求错误 (400)
func (r *TestResponse) AssertBadRequest(t assert.TestingT) bool {
	return r.AssertStatus(t, http.StatusBadRequest)
}

// AssertUnauthorized 断言未授权 (401)
func (r *TestResponse) AssertUnauthorized(t assert.TestingT) bool {
	return r.AssertStatus(t, http.StatusUnauthorized)
}

// AssertForbidden 断言禁止访问 (403)
func (r *TestResponse) AssertForbidden(t assert.TestingT) bool {
	return r.AssertStatus(t, http.StatusForbidden)
}

// AssertNotFound 断言资源未找到 (404)
func (r *TestResponse) AssertNotFound(t assert.TestingT) bool {
	return r.AssertStatus(t, http.StatusNotFound)
}

// AssertInternalServerError 断言服务器错误 (500)
func (r *TestResponse) AssertInternalServerError(t assert.TestingT) bool {
	return r.AssertStatus(t, http.StatusInternalServerError)
}

// AssertHeader 断言响应头
func (r *TestResponse) AssertHeader(t assert.TestingT, key, expectedValue string) bool {
	if r.Error != nil {
		assert.Fail(t, "Request failed", r.Error)
		return false
	}
	actualValue := r.Response.Header.Get(key)
	return assert.Equal(t, expectedValue, actualValue)
}

// AssertContentType 断言Content-Type
func (r *TestResponse) AssertContentType(t assert.TestingT, expectedContentType string) bool {
	return r.AssertHeader(t, "Content-Type", expectedContentType)
}

// AssertJSON 断言响应为JSON格式
func (r *TestResponse) AssertJSON(t assert.TestingT) bool {
	return r.AssertContentType(t, "application/json")
}

// AssertBodyContains 断言响应体包含指定字符串
func (r *TestResponse) AssertBodyContains(t assert.TestingT, expectedSubstr string) bool {
	body, err := r.BodyString()
	if err != nil {
		assert.Fail(t, "Failed to read response body", err)
		return false
	}
	return assert.Contains(t, body, expectedSubstr)
}

// AssertBodyEquals 断言响应体等于指定字符串
func (r *TestResponse) AssertBodyEquals(t assert.TestingT, expectedBody string) bool {
	body, err := r.BodyString()
	if err != nil {
		assert.Fail(t, "Failed to read response body", err)
		return false
	}
	return assert.Equal(t, expectedBody, body)
}

// AssertJSONEquals 断言JSON响应等于指定对象
func (r *TestResponse) AssertJSONEquals(t assert.TestingT, expected interface{}) bool {
	var actual interface{}
	if err := r.BodyJSON(&actual); err != nil {
		assert.Fail(t, "Failed to parse JSON response", err)
		return false
	}
	return assert.Equal(t, expected, actual)
}

// TestWebSocketClient 测试WebSocket客户端
type TestWebSocketClient struct {
	conn     *websocket.Conn
	url      string
	headers  http.Header
	logger   logging.Logger
	messages []string
}

// NewTestWebSocketClient 创建测试WebSocket客户端
func NewTestWebSocketClient(baseURL, wsPath string, logger logging.Logger) *TestWebSocketClient {
	// 将HTTP URL转换为WebSocket URL
	wsURL := strings.Replace(baseURL, "http://", "ws://", 1)
	wsURL = strings.Replace(wsURL, "https://", "wss://", 1)
	wsURL += wsPath

	return &TestWebSocketClient{
		url:      wsURL,
		headers:  make(http.Header),
		logger:   logger,
		messages: make([]string, 0),
	}
}

// SetHeader 设置WebSocket握手头
func (c *TestWebSocketClient) SetHeader(key, value string) {
	c.headers.Set(key, value)
}

// Connect 连接WebSocket服务器
func (c *TestWebSocketClient) Connect() error {
	dialer := websocket.DefaultDialer
	dialer.HandshakeTimeout = 10 * time.Second

	conn, _, err := dialer.Dial(c.url, c.headers)
	if err != nil {
		return fmt.Errorf("failed to connect to websocket: %w", err)
	}

	c.conn = conn
	go c.readMessages()
	return nil
}

// Close 关闭WebSocket连接
func (c *TestWebSocketClient) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

// SendMessage 发送消息
func (c *TestWebSocketClient) SendMessage(message interface{}) error {
	if c.conn == nil {
		return fmt.Errorf("websocket connection not established")
	}

	data, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
	return c.conn.WriteMessage(websocket.TextMessage, data)
}

// readMessages 读取消息（在单独的goroutine中运行）
func (c *TestWebSocketClient) readMessages() {
	if c.conn == nil {
		return
	}

	for {
		messageType, data, err := c.conn.ReadMessage()
		if err != nil {
			if !websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway) {
				c.logger.Error(context.Background(), "WebSocket read error", err)
			}
			break
		}

		if messageType == websocket.TextMessage {
			c.messages = append(c.messages, string(data))
		}
	}
}

// GetMessages 获取接收到的所有消息
func (c *TestWebSocketClient) GetMessages() []string {
	return c.messages
}

// ClearMessages 清除消息历史
func (c *TestWebSocketClient) ClearMessages() {
	c.messages = make([]string, 0)
}

// WaitForMessage 等待接收到消息
func (c *TestWebSocketClient) WaitForMessage(timeout time.Duration) (string, bool) {
	deadline := time.Now().Add(timeout)
	initialCount := len(c.messages)

	for time.Now().Before(deadline) {
		if len(c.messages) > initialCount {
			return c.messages[len(c.messages)-1], true
		}
		time.Sleep(10 * time.Millisecond)
	}

	return "", false
}

// AssertMessageReceived 断言接收到指定消息
func (c *TestWebSocketClient) AssertMessageReceived(t assert.TestingT, expectedMessage string, timeout time.Duration) bool {
	message, received := c.WaitForMessage(timeout)
	if !received {
		assert.Fail(t, "No message received within timeout")
		return false
	}
	return assert.Equal(t, expectedMessage, message)
}

// AssertMessageCount 断言接收到指定数量的消息
func (c *TestWebSocketClient) AssertMessageCount(t assert.TestingT, expectedCount int) bool {
	return assert.Equal(t, expectedCount, len(c.messages))
}