package middleware

import (
	"context"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	"go-backend/internal/shared/types"
	"go-backend/pkg/response"
	"go-backend/pkg/errors"
)

// AuthConfig 认证配置
type AuthConfig struct {
	JWTSecret     string
	TokenLookup   string // "header:Authorization,query:token,cookie:jwt"
	TokenPrefix   string // "Bearer "
	SkipPaths     []string
	Realm         string
	Timeout       time.Duration
	MaxRefresh    time.Duration
	IdentityKey   string
	IdentityHandler func(*gin.Context) interface{}
	Authenticator func(string, string, *gin.Context) (interface{}, error)
	Authorizator  func(interface{}, *gin.Context) bool
	PayloadFunc   func(interface{}) jwt.MapClaims
	Unauthorized  func(*gin.Context, int, string)
}

// DefaultAuthConfig 默认认证配置
func DefaultAuthConfig() AuthConfig {
	return AuthConfig{
		JWTSecret:   "your-secret-key",
		TokenLookup: "header:Authorization",
		TokenPrefix: "Bearer ",
		SkipPaths:   []string{"/health", "/api/v1/auth/login", "/swagger"},
		Realm:       "VLM HMI",
		Timeout:     time.Hour,
		MaxRefresh:  time.Hour * 24,
		IdentityKey: "user_id",
	}
}

// Claims JWT声明
type Claims struct {
	UserID      uint     `json:"user_id"`
	Username    string   `json:"username"`
	Email       string   `json:"email"`
	Role        string   `json:"role"`
	Permissions []string `json:"permissions"`
	jwt.RegisteredClaims
}

// JWTAuth JWT认证中间件
func JWTAuth(config ...AuthConfig) gin.HandlerFunc {
	cfg := DefaultAuthConfig()
	if len(config) > 0 {
		cfg = config[0]
	}

	return func(c *gin.Context) {
		// 检查是否跳过认证
		if shouldSkipAuth(c.Request.URL.Path, cfg.SkipPaths) {
			c.Next()
			return
		}

		// 提取token
		token := extractToken(c, cfg)
		if token == "" {
			response.Unauthorized(c, "Missing or invalid authentication token")
			c.Abort()
			return
		}

		// 验证token
		claims, err := validateToken(token, cfg.JWTSecret)
		if err != nil {
			response.Unauthorized(c, "Invalid authentication token")
			c.Abort()
			return
		}

		// 设置用户信息到上下文
		setUserContext(c, claims)

		c.Next()
	}
}

// RequireAuth 要求认证中间件
func RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get("user_id")
		if !exists || userID == nil {
			response.Unauthorized(c, "Authentication required")
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequireRole 要求指定角色中间件
func RequireRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole, exists := c.Get("user_role")
		if !exists {
			response.Unauthorized(c, "Authentication required")
			c.Abort()
			return
		}

		role, ok := userRole.(string)
		if !ok {
			response.Forbidden(c, "Invalid user role")
			c.Abort()
			return
		}

		// 检查角色
		for _, requiredRole := range roles {
			if role == requiredRole {
				c.Next()
				return
			}
		}

		response.Forbidden(c, "Insufficient permissions")
		c.Abort()
	}
}

// RequirePermission 要求指定权限中间件
func RequirePermission(permissions ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userPermissions, exists := c.Get("user_permissions")
		if !exists {
			response.Unauthorized(c, "Authentication required")
			c.Abort()
			return
		}

		perms, ok := userPermissions.([]string)
		if !ok {
			response.Forbidden(c, "Invalid user permissions")
			c.Abort()
			return
		}

		// 检查是否有超级权限
		for _, perm := range perms {
			if perm == "*" {
				c.Next()
				return
			}
		}

		// 检查具体权限
		permMap := make(map[string]bool)
		for _, perm := range perms {
			permMap[perm] = true
		}

		for _, requiredPerm := range permissions {
			if !permMap[requiredPerm] {
				response.Forbidden(c, "Insufficient permissions")
				c.Abort()
				return
			}
		}

		c.Next()
	}
}

// RequireAnyPermission 要求任一权限中间件
func RequireAnyPermission(permissions ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userPermissions, exists := c.Get("user_permissions")
		if !exists {
			response.Unauthorized(c, "Authentication required")
			c.Abort()
			return
		}

		perms, ok := userPermissions.([]string)
		if !ok {
			response.Forbidden(c, "Invalid user permissions")
			c.Abort()
			return
		}

		// 检查是否有超级权限
		for _, perm := range perms {
			if perm == "*" {
				c.Next()
				return
			}
		}

		// 检查是否有任一权限
		permMap := make(map[string]bool)
		for _, perm := range perms {
			permMap[perm] = true
		}

		for _, requiredPerm := range permissions {
			if permMap[requiredPerm] {
				c.Next()
				return
			}
		}

		response.Forbidden(c, "Insufficient permissions")
		c.Abort()
	}
}

// ResourceOwner 资源所有者检查中间件
func ResourceOwner(getOwnerID func(*gin.Context) (uint, error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get("user_id")
		if !exists {
			response.Unauthorized(c, "Authentication required")
			c.Abort()
			return
		}

		uid, ok := userID.(uint)
		if !ok {
			response.Forbidden(c, "Invalid user ID")
			c.Abort()
			return
		}

		// 检查是否是超级管理员
		userRole, _ := c.Get("user_role")
		if role, ok := userRole.(string); ok && role == "admin" {
			c.Next()
			return
		}

		// 获取资源所有者ID
		ownerID, err := getOwnerID(c)
		if err != nil {
			response.BadRequest(c, "Invalid resource", err.Error())
			c.Abort()
			return
		}

		// 检查是否是资源所有者
		if uid != ownerID {
			response.Forbidden(c, "Access denied: not resource owner")
			c.Abort()
			return
		}

		c.Next()
	}
}

// AdminOnly 仅管理员中间件
func AdminOnly() gin.HandlerFunc {
	return RequireRole("admin")
}

// OperatorOrAdmin 操作员或管理员中间件
func OperatorOrAdmin() gin.HandlerFunc {
	return RequireRole("admin", "operator")
}

// APIKeyAuth API密钥认证中间件
func APIKeyAuth(validKeys map[string]string) gin.HandlerFunc {
	return func(c *gin.Context) {
		apiKey := c.GetHeader("X-API-Key")
		if apiKey == "" {
			apiKey = c.Query("api_key")
		}

		if apiKey == "" {
			response.Unauthorized(c, "API key required")
			c.Abort()
			return
		}

		if clientName, exists := validKeys[apiKey]; exists {
			c.Set("api_client", clientName)
			c.Next()
			return
		}

		response.Unauthorized(c, "Invalid API key")
		c.Abort()
	}
}

// BasicAuth HTTP基本认证中间件
func BasicAuth(users map[string]string) gin.HandlerFunc {
	return gin.BasicAuth(users)
}

// SessionAuth 会话认证中间件
func SessionAuth(sessionStore SessionStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		sessionID, err := c.Cookie("session_id")
		if err != nil {
			response.Unauthorized(c, "Session required")
			c.Abort()
			return
		}

		session, err := sessionStore.Get(sessionID)
		if err != nil {
			response.Unauthorized(c, "Invalid session")
			c.Abort()
			return
		}

		if session.IsExpired() {
			sessionStore.Delete(sessionID)
			response.Unauthorized(c, "Session expired")
			c.Abort()
			return
		}

		// 设置用户信息到上下文
		c.Set("user_id", session.UserID)
		c.Set("username", session.Username)
		c.Set("session_id", sessionID)

		c.Next()
	}
}

// OptionalAuth 可选认证中间件
func OptionalAuth(config ...AuthConfig) gin.HandlerFunc {
	cfg := DefaultAuthConfig()
	if len(config) > 0 {
		cfg = config[0]
	}

	return func(c *gin.Context) {
		// 尝试提取token
		token := extractToken(c, cfg)
		if token == "" {
			c.Next()
			return
		}

		// 验证token
		claims, err := validateToken(token, cfg.JWTSecret)
		if err != nil {
			c.Next()
			return
		}

		// 设置用户信息到上下文
		setUserContext(c, claims)

		c.Next()
	}
}

// 辅助函数

// shouldSkipAuth 检查是否应该跳过认证
func shouldSkipAuth(path string, skipPaths []string) bool {
	for _, skipPath := range skipPaths {
		if strings.HasPrefix(path, skipPath) {
			return true
		}
	}
	return false
}

// extractToken 提取token
func extractToken(c *gin.Context, config AuthConfig) string {
	parts := strings.Split(config.TokenLookup, ",")

	for _, part := range parts {
		tokenParts := strings.Split(strings.TrimSpace(part), ":")
		if len(tokenParts) != 2 {
			continue
		}

		switch tokenParts[0] {
		case "header":
			token := c.GetHeader(tokenParts[1])
			if token != "" && strings.HasPrefix(token, config.TokenPrefix) {
				return strings.TrimPrefix(token, config.TokenPrefix)
			}
		case "query":
			token := c.Query(tokenParts[1])
			if token != "" {
				return token
			}
		case "cookie":
			token, err := c.Cookie(tokenParts[1])
			if err == nil && token != "" {
				return token
			}
		}
	}

	return ""
}

// validateToken 验证token
func validateToken(tokenString, secret string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, jwt.ErrTokenInvalid
}

// setUserContext 设置用户上下文
func setUserContext(c *gin.Context, claims *Claims) {
	c.Set("user_id", claims.UserID)
	c.Set("username", claims.Username)
	c.Set("email", claims.Email)
	c.Set("user_role", claims.Role)
	c.Set("user_permissions", claims.Permissions)
}

// GetCurrentUser 获取当前用户信息
func GetCurrentUser(c *gin.Context) *types.UserInfo {
	userID, _ := c.Get("user_id")
	username, _ := c.Get("username")
	email, _ := c.Get("email")
	role, _ := c.Get("user_role")
	permissions, _ := c.Get("user_permissions")

	if userID == nil {
		return nil
	}

	return &types.UserInfo{
		ID:          userID.(uint),
		Username:    username.(string),
		Email:       email.(string),
		Role:        role.(string),
		Permissions: permissions.([]string),
		Status:      "active",
	}
}

// IsAuthenticated 检查是否已认证
func IsAuthenticated(c *gin.Context) bool {
	userID, exists := c.Get("user_id")
	return exists && userID != nil
}

// HasRole 检查是否有指定角色
func HasRole(c *gin.Context, role string) bool {
	userRole, exists := c.Get("user_role")
	if !exists {
		return false
	}

	if r, ok := userRole.(string); ok {
		return r == role
	}

	return false
}

// HasPermission 检查是否有指定权限
func HasPermission(c *gin.Context, permission string) bool {
	userPermissions, exists := c.Get("user_permissions")
	if !exists {
		return false
	}

	perms, ok := userPermissions.([]string)
	if !ok {
		return false
	}

	// 检查超级权限
	for _, perm := range perms {
		if perm == "*" {
			return true
		}
	}

	// 检查具体权限
	for _, perm := range perms {
		if perm == permission {
			return true
		}
	}

	return false
}

// SessionStore 会话存储接口
type SessionStore interface {
	Get(sessionID string) (*Session, error)
	Set(sessionID string, session *Session) error
	Delete(sessionID string) error
}

// Session 会话信息
type Session struct {
	UserID    uint      `json:"user_id"`
	Username  string    `json:"username"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
}

// IsExpired 检查会话是否过期
func (s *Session) IsExpired() bool {
	return time.Now().After(s.ExpiresAt)
}

// GenerateJWT 生成JWT token
func GenerateJWT(userInfo *types.UserInfo, secret string, expiration time.Duration) (string, error) {
	claims := &Claims{
		UserID:      userInfo.ID,
		Username:    userInfo.Username,
		Email:       userInfo.Email,
		Role:        userInfo.Role,
		Permissions: userInfo.Permissions,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "vlm-hmi",
			Subject:   userInfo.Username,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

// RefreshToken 刷新token
func RefreshToken(tokenString, secret string, newExpiration time.Duration) (string, error) {
	claims, err := validateToken(tokenString, secret)
	if err != nil {
		return "", err
	}

	// 检查token是否在可刷新时间内
	if time.Until(claims.ExpiresAt.Time) > newExpiration/2 {
		return "", errors.New(errors.CodeUnauthorized, "Token refresh not required yet")
	}

	// 生成新token
	userInfo := &types.UserInfo{
		ID:          claims.UserID,
		Username:    claims.Username,
		Email:       claims.Email,
		Role:        claims.Role,
		Permissions: claims.Permissions,
	}

	return GenerateJWT(userInfo, secret, newExpiration)
}