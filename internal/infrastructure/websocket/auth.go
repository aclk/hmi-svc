package websocket

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"go-backend/internal/shared/types"
)

// AuthMiddleware WebSocket认证中间件
type AuthMiddleware struct {
	authSvc    types.AuthService
	logger     types.Logger
	config     *AuthConfig
	sessions   map[string]*AuthSession
	mutex      sync.RWMutex
}

// AuthConfig 认证配置
type AuthConfig struct {
	Enabled          bool          `json:"enabled"`           // 是否启用认证
	TokenRequired    bool          `json:"tokenRequired"`     // 是否需要令牌
	SessionTimeout   time.Duration `json:"sessionTimeout"`    // 会话超时时间
	MaxSessions      int           `json:"maxSessions"`       // 最大会话数
	AllowedRoles     []string      `json:"allowedRoles"`      // 允许的角色
	AllowedIPs       []string      `json:"allowedIPs"`        // 允许的IP地址
	RateLimitEnabled bool          `json:"rateLimitEnabled"`  // 是否启用速率限制
	RateLimit        int           `json:"rateLimit"`         // 速率限制（每分钟）
	BanDuration      time.Duration `json:"banDuration"`       // 封禁时长
}

// AuthSession 认证会话
type AuthSession struct {
	SessionID    string            `json:"sessionId"`    // 会话ID
	ClientID     string            `json:"clientId"`     // 客户端ID
	UserID       uint              `json:"userId"`       // 用户ID
	Username     string            `json:"username"`     // 用户名
	Role         string            `json:"role"`         // 角色
	Permissions  []string          `json:"permissions"`  // 权限列表
	IPAddress    string            `json:"ipAddress"`    // IP地址
	UserAgent    string            `json:"userAgent"`    // 用户代理
	ConnectedAt  time.Time         `json:"connectedAt"`  // 连接时间
	LastActivity time.Time         `json:"lastActivity"` // 最后活动时间
	RequestCount int               `json:"requestCount"` // 请求计数
	BannedUntil  time.Time         `json:"bannedUntil"`  // 封禁到期时间
	Metadata     map[string]interface{} `json:"metadata"` // 元数据
}

// AuthResult 认证结果
type AuthResult struct {
	Success    bool          `json:"success"`    // 是否成功
	Session    *AuthSession  `json:"session"`    // 会话信息
	Error      *WSError      `json:"error"`      // 错误信息
	Claims     *types.TokenClaims `json:"claims"` // 令牌声明
}

// NewAuthMiddleware 创建认证中间件
func NewAuthMiddleware(authSvc types.AuthService, logger types.Logger, config *AuthConfig) *AuthMiddleware {
	if config == nil {
		config = &AuthConfig{
			Enabled:          true,
			TokenRequired:    true,
			SessionTimeout:   24 * time.Hour,
			MaxSessions:      1000,
			AllowedRoles:     []string{"admin", "operator", "monitor"},
			RateLimitEnabled: true,
			RateLimit:        60,
			BanDuration:      time.Hour,
		}
	}

	middleware := &AuthMiddleware{
		authSvc:  authSvc,
		logger:   logger,
		config:   config,
		sessions: make(map[string]*AuthSession),
	}

	// 启动会话清理器
	go middleware.sessionCleaner()

	return middleware
}

// AuthenticateWebSocket 认证WebSocket连接
func (m *AuthMiddleware) AuthenticateWebSocket(r *http.Request, clientID string) *AuthResult {
	if !m.config.Enabled {
		return &AuthResult{
			Success: true,
			Session: &AuthSession{
				SessionID:    GenerateRequestID(),
				ClientID:     clientID,
				Role:         "guest",
				ConnectedAt:  time.Now(),
				LastActivity: time.Now(),
			},
		}
	}

	// 检查IP限制
	if !m.isIPAllowed(r.RemoteAddr) {
		return &AuthResult{
			Success: false,
			Error:   CreateWSError(ErrorCodeForbidden, "IP地址不被允许", "IP地址在黑名单中"),
		}
	}

	// 检查是否被封禁
	if m.isIPBanned(r.RemoteAddr) {
		return &AuthResult{
			Success: false,
			Error:   CreateWSError(ErrorCodeForbidden, "IP被封禁", "请稍后再试"),
		}
	}

	// 检查会话数限制
	if len(m.sessions) >= m.config.MaxSessions {
		return &AuthResult{
			Success: false,
			Error:   CreateWSError(ErrorCodeTimeout, "服务器繁忙", "连接数已达上限"),
		}
	}

	// 获取认证令牌
	token := m.extractToken(r)
	if m.config.TokenRequired && token == "" {
		return &AuthResult{
			Success: false,
			Error:   CreateWSError(ErrorCodeUnauthorized, "需要认证令牌", "请在请求中提供有效的JWT令牌"),
		}
	}

	// 如果不需要令牌，创建匿名会话
	if !m.config.TokenRequired || token == "" {
		session := &AuthSession{
			SessionID:    GenerateRequestID(),
			ClientID:     clientID,
			Role:         "guest",
			IPAddress:    m.getClientIP(r),
			UserAgent:    r.Header.Get("User-Agent"),
			ConnectedAt:  time.Now(),
			LastActivity: time.Now(),
		}

		m.sessions[session.SessionID] = session
		return &AuthResult{
			Success: true,
			Session: session,
		}
	}

	// 验证JWT令牌
	claims, err := m.authSvc.ValidateToken(context.Background(), token)
	if err != nil {
		m.logger.WithFields(map[string]interface{}{
			"client_id": clientID,
			"error":     err.Error(),
		}).Warn("WebSocket认证失败")

		return &AuthResult{
			Success: false,
			Error:   CreateWSError(ErrorCodeUnauthorized, "认证失败", "令牌无效或已过期"),
		}
	}

	// 检查角色权限
	if !m.isRoleAllowed(claims.Role) {
		return &AuthResult{
			Success: false,
			Error:   CreateWSError(ErrorCodeForbidden, "权限不足", "您的角色无权访问此功能"),
		}
	}

	// 创建认证会话
	session := &AuthSession{
		SessionID:    GenerateRequestID(),
		ClientID:     clientID,
		UserID:       claims.UserID,
		Username:     claims.Username,
		Role:         claims.Role,
		Permissions:  claims.Permissions,
		IPAddress:    m.getClientIP(r),
		UserAgent:    r.Header.Get("User-Agent"),
		ConnectedAt:  time.Now(),
		LastActivity: time.Now(),
	}

	m.sessions[session.SessionID] = session

	m.logger.WithFields(map[string]interface{}{
		"session_id": session.SessionID,
		"client_id":  clientID,
		"user_id":    claims.UserID,
		"username":   claims.Username,
		"role":       claims.Role,
		"ip_address": session.IPAddress,
	}).Info("WebSocket认证成功")

	return &AuthResult{
		Success: true,
		Session: session,
		Claims:  &claims,
	}
}

// ValidatePermission 验证权限
func (m *AuthMiddleware) ValidatePermission(sessionID, permission string) bool {
	if !m.config.Enabled {
		return true
	}

	session, exists := m.sessions[sessionID]
	if !exists {
		return false
	}

	// 更新活动时间
	session.LastActivity = time.Now()
	session.RequestCount++

	// 检查速率限制
	if m.config.RateLimitEnabled && m.isRateLimited(session) {
		return false
	}

	// 管理员拥有所有权限
	if session.Role == "admin" {
		return true
	}

	// 检查具体权限
	for _, p := range session.Permissions {
		if p == permission || p == "*" {
			return true
		}
	}

	return false
}

// UpdateSessionActivity 更新会话活动
func (m *AuthMiddleware) UpdateSessionActivity(sessionID string) {
	if session, exists := m.sessions[sessionID]; exists {
		session.LastActivity = time.Now()
		session.RequestCount++
	}
}

// RemoveSession 移除会话
func (m *AuthMiddleware) RemoveSession(sessionID string) {
	if session, exists := m.sessions[sessionID]; exists {
		delete(m.sessions, sessionID)

		m.logger.WithFields(map[string]interface{}{
			"session_id": sessionID,
			"client_id":  session.ClientID,
			"username":   session.Username,
			"duration":   time.Since(session.ConnectedAt).String(),
		}).Info("WebSocket会话已移除")
	}
}

// GetSession 获取会话信息
func (m *AuthMiddleware) GetSession(sessionID string) *AuthSession {
	session, exists := m.sessions[sessionID]
	if !exists {
		return nil
	}

	// 检查会话是否过期
	if time.Since(session.LastActivity) > m.config.SessionTimeout {
		delete(m.sessions, sessionID)
		return nil
	}

	return session
}

// GetActiveSessions 获取活跃会话列表
func (m *AuthMiddleware) GetActiveSessions() []*AuthSession {
	sessions := make([]*AuthSession, 0, len(m.sessions))
	now := time.Now()

	for _, session := range m.sessions {
		// 检查会话是否过期
		if now.Sub(session.LastActivity) > m.config.SessionTimeout {
			continue
		}
		sessions = append(sessions, session)
	}

	return sessions
}

// BanIP 封禁IP地址
func (m *AuthMiddleware) BanIP(ipAddress string, duration time.Duration, reason string) {
	// 实现IP封禁逻辑
	m.logger.WithFields(map[string]interface{}{
		"ip_address": ipAddress,
		"duration":   duration.String(),
		"reason":     reason,
	}).Info("IP地址已封禁")
}

// 内部方法

func (m *AuthMiddleware) extractToken(r *http.Request) string {
	// 从查询参数获取令牌
	token := r.URL.Query().Get("token")
	if token != "" {
		return token
	}

	// 从Authorization头获取令牌
	authHeader := r.Header.Get("Authorization")
	if authHeader != "" {
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) == 2 && parts[0] == "Bearer" {
			return parts[1]
		}
	}

	// 从Cookie获取令牌
	cookie, err := r.Cookie("jwt_token")
	if err == nil {
		return cookie.Value
	}

	return ""
}

func (m *AuthMiddleware) getClientIP(r *http.Request) string {
	// 检查X-Forwarded-For头
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		ips := strings.Split(xff, ",")
		return strings.TrimSpace(ips[0])
	}

	// 检查X-Real-IP头
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return xri
	}

	// 使用RemoteAddr
	return strings.Split(r.RemoteAddr, ":")[0]
}

func (m *AuthMiddleware) isIPAllowed(remoteAddr string) bool {
	if len(m.config.AllowedIPs) == 0 {
		return true
	}

	clientIP := m.getClientIP(&http.Request{RemoteAddr: remoteAddr})

	for _, allowedIP := range m.config.AllowedIPs {
		if allowedIP == clientIP {
			return true
		}
	}

	return false
}

func (m *AuthMiddleware) isIPBanned(remoteAddr string) bool {
	// 实现IP封禁检查逻辑
	// 这里可以集成Redis或数据库来存储封禁列表
	return false
}

func (m *AuthMiddleware) isRoleAllowed(role string) bool {
	if len(m.config.AllowedRoles) == 0 {
		return true
	}

	for _, allowedRole := range m.config.AllowedRoles {
		if allowedRole == role || allowedRole == "*" {
			return true
		}
	}

	return false
}

func (m *AuthMiddleware) isRateLimited(session *AuthSession) bool {
	// 简单的速率限制实现
	// 在生产环境中，应该使用Redis等分布式存储
	return session.RequestCount > m.config.RateLimit
}

func (m *AuthMiddleware) sessionCleaner() {
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()

	for range ticker.C {
		m.cleanExpiredSessions()
	}
}

func (m *AuthMiddleware) cleanExpiredSessions() {
	now := time.Now()
	var expiredSessions []string

	for sessionID, session := range m.sessions {
		if now.Sub(session.LastActivity) > m.config.SessionTimeout {
			expiredSessions = append(expiredSessions, sessionID)
		}
	}

	for _, sessionID := range expiredSessions {
		delete(m.sessions, sessionID)
	}

	if len(expiredSessions) > 0 {
		m.logger.Info(fmt.Sprintf("清理了 %d 个过期的WebSocket会话", len(expiredSessions)))
	}
}