package services

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"go-backend/internal/domain/core/entity"
	"go-backend/internal/shared/types"
	appErrors "go-backend/pkg/errors"
)

// JWTAuthService 提供符合 types.AuthService 的JWT实现
type JWTAuthService struct {
	authService  *AuthenticationService
	config       types.Config
	logger       types.Logger
	accessSecret []byte
	refreshSecret []byte
	accessTTL    time.Duration
	refreshTTL   time.Duration
	issuer       string
}

// NewJWTAuthService 创建 JWTAuthService
// 业务背景:
// - 旧 Java 服务通过 Spring Security 颁发 JWT, 并在数据库里保留会话, 以便黑名单 & 审计。
// - 新 Go 版沿用这一策略: AuthenticationService 负责持久化会话, 适配层负责签发访问令牌。
// - 这样既兼容前端参数结构, 又能保留原系统的安全/追踪语义, 便于后续接入 SSO。
func NewJWTAuthService(
	authService *AuthenticationService,
	config types.Config,
	logger types.Logger,
) *JWTAuthService {
	service := &JWTAuthService{
		authService: authService,
		config:      config,
		logger:      logger,
	}
	service.loadConfig()
	return service
}

// loadConfig 将配置读取到本地缓存
// 说明:
// - secret/refresh_secret 支持配置文件或环境变量, 方便部署脚本按环境注入。
// - TTL 直接复用 jwt.expiration/jwt.refresh_expiration, 与 config.yaml 的默认值一致。
// - 刷新过期时间同步写回底层会话服务, 确保数据库记录与 JWT 生命周期匹配。
func (s *JWTAuthService) loadConfig() {
	secret := s.config.GetString("jwt.secret")
	if secret == "" {
		secret = os.Getenv("VLM_JWT_SECRET")
	}
	refreshSecret := s.config.GetString("jwt.refresh_secret")
	if refreshSecret == "" {
		refreshSecret = os.Getenv("VLM_JWT_REFRESH_SECRET")
	}

	s.accessSecret = []byte(secret)
	s.refreshSecret = []byte(refreshSecret)

	if ttl := s.config.GetDuration("jwt.expiration"); ttl > 0 {
		s.accessTTL = ttl
	} else {
		s.accessTTL = 24 * time.Hour
	}

	if ttl := s.config.GetDuration("jwt.refresh_expiration"); ttl > 0 {
		s.refreshTTL = ttl
	} else {
		s.refreshTTL = 7 * 24 * time.Hour
	}

	if issuer := s.config.GetString("jwt.issuer"); issuer != "" {
		s.issuer = issuer
	} else {
		s.issuer = "vlm-hmi"
	}

	// 将刷新过期时间同步给底层会话服务，确保数据库记录一致
	s.authService.SetSessionTimeout(s.refreshTTL)
}

// Health 实现 types.Service 接口
func (s *JWTAuthService) Health(ctx context.Context) error {
	if err := s.ensureSecrets(); err != nil {
		return err
	}
	return s.authService.CleanupExpiredSessions(ctx)
}

// Login 实现用户登录
// 流程:
// 1. 先调用领域服务校验账号与密码, 并写入 user_sessions 表。
// 2. 会话记录的主 token 作为 RefreshToken 返回, 保留原系统“长效票据在 DB” 的设计。
// 3. 本适配层额外签发短期 AccessToken 给前端, 兼容现代前后端分离的 Bearer 认证。
func (s *JWTAuthService) Login(ctx context.Context, username, password string) (types.AuthResult, error) {
	if err := s.ensureSecrets(); err != nil {
		return types.AuthResult{}, err
	}

	result, err := s.authService.Login(ctx, &LoginCommand{
		Username: username,
		Password: password,
	})
	if err != nil {
		return types.AuthResult{}, mapLoginError(err)
	}

	accessToken, expiresAt, err := s.generateAccessToken(result.User, result.SessionToken)
	if err != nil {
		s.logger.Error("generate access token failed", err)
		return types.AuthResult{}, appErrors.Wrap(err, appErrors.CodeInternalError, "生成访问令牌失败")
	}

	return types.AuthResult{
		AccessToken:  accessToken,
		RefreshToken: result.SessionToken,
		ExpiresAt:    expiresAt,
		User:         mapUserToUserInfo(result.User),
	}, nil
}

// Logout 实现登出
func (s *JWTAuthService) Logout(ctx context.Context, token string) error {
	if err := s.ensureSecrets(); err != nil {
		return err
	}

	claims, err := s.parseAccessToken(token)
	if err != nil {
		return err
	}

	return s.authService.Logout(ctx, &LogoutCommand{
		SessionToken: claims.SessionID,
		Username:     claims.Username,
	})
}

// ValidateToken 验证访问令牌
// 要点:
// - 先验签/检查过期时间, 再回源 sessionRepo 校验会话是否被踢出或过期。
// - PermissionClaim 目前直接使用角色集合, 未来可与权限表打通填充更细粒度权限。
func (s *JWTAuthService) ValidateToken(ctx context.Context, token string) (types.TokenClaims, error) {
	if err := s.ensureSecrets(); err != nil {
		return types.TokenClaims{}, err
	}

	claims, err := s.parseAccessToken(token)
	if err != nil {
		return types.TokenClaims{}, err
	}

	sessionResult, err := s.authService.ValidateSession(ctx, &ValidateSessionCommand{
		SessionToken: claims.SessionID,
	})
	if err != nil {
		return types.TokenClaims{}, appErrors.Wrap(err, appErrors.CodeInternalError, "验证会话失败")
	}
	if sessionResult == nil || !sessionResult.Valid {
		return types.TokenClaims{}, appErrors.New(appErrors.CodeTokenInvalid, "会话已失效")
	}

	return types.TokenClaims{
		UserID:      sessionResult.User.ID,
		Username:    sessionResult.User.Username,
		Role:        string(sessionResult.User.Role),
		Permissions: claims.Permissions,
		ExpiresAt:   claims.ExpiresAt.Time,
	}, nil
}

// RefreshToken 刷新访问令牌
// 旧系统兼容说明:
// - 旧 Java 版 refresh 接口会生成新的 token + 更新 DB, 我们沿用该行为。
// - refreshToken 入参即数据库里的 session_token, 轮换后老会话被标记登出。
// - 返回值依然保持 AuthResult 结构, 便于前端直接覆盖本地缓存。
func (s *JWTAuthService) RefreshToken(ctx context.Context, refreshToken string) (types.AuthResult, error) {
	if err := s.ensureSecrets(); err != nil {
		return types.AuthResult{}, err
	}

	result, err := s.authService.RefreshSession(ctx, &RefreshSessionCommand{
		SessionToken: refreshToken,
	})
	if err != nil {
		return types.AuthResult{}, mapRefreshError(err)
	}

	accessToken, expiresAt, err := s.generateAccessToken(result.User, result.SessionToken)
	if err != nil {
		s.logger.Error("generate access token failed", err)
		return types.AuthResult{}, appErrors.Wrap(err, appErrors.CodeInternalError, "生成访问令牌失败")
	}

	return types.AuthResult{
		AccessToken:  accessToken,
		RefreshToken: result.SessionToken,
		ExpiresAt:    expiresAt,
		User:         mapUserToUserInfo(result.User),
	}, nil
}

// ensureSecrets 确保密钥已配置
func (s *JWTAuthService) ensureSecrets() error {
	if len(s.accessSecret) == 0 {
		return appErrors.New(appErrors.CodeConfigurationError, "缺少JWT访问密钥配置")
	}
	if len(s.refreshSecret) == 0 {
		return appErrors.New(appErrors.CodeConfigurationError, "缺少JWT刷新密钥配置")
	}
	return nil
}

// mapUserToUserInfo 转换用户信息
func mapUserToUserInfo(user *entity.User) types.UserInfo {
	if user == nil {
		return types.UserInfo{}
	}

	permissions := []string{string(user.Role)}
	return types.UserInfo{
		ID:          user.ID,
		Username:    user.Username,
		Email:       user.Email,
		Role:        string(user.Role),
		Permissions: permissions,
		Status:      string(user.Status),
	}
}

type accessTokenClaims struct {
	SessionID   string   `json:"sid"`
	Username    string   `json:"username"`
	Role        string   `json:"role"`
	Permissions []string `json:"permissions,omitempty"`
	jwt.RegisteredClaims
}

// generateAccessToken 生成访问令牌
func (s *JWTAuthService) generateAccessToken(user *entity.User, sessionToken string) (string, time.Time, error) {
	now := time.Now()
	expiresAt := now.Add(s.accessTTL)

	claims := accessTokenClaims{
		SessionID:   sessionToken,
		Username:    user.Username,
		Role:        string(user.Role),
		Permissions: []string{string(user.Role)},
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   fmt.Sprintf("%d", user.ID),
			Issuer:    s.issuer,
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(s.accessSecret)
	if err != nil {
		return "", time.Time{}, err
	}

	return signed, expiresAt, nil
}

// parseAccessToken 解析访问令牌
func (s *JWTAuthService) parseAccessToken(token string) (*accessTokenClaims, error) {
	if token == "" {
		return nil, appErrors.Unauthorized("缺少访问令牌")
	}

	parsed, err := jwt.ParseWithClaims(token, &accessTokenClaims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return s.accessSecret, nil
	})
	if err != nil {
		return nil, appErrors.NewWithCause(appErrors.CodeTokenInvalid, "访问令牌无效", err)
	}
	if !parsed.Valid {
		return nil, appErrors.New(appErrors.CodeTokenInvalid, "访问令牌无效")
	}

	claims, ok := parsed.Claims.(*accessTokenClaims)
	if !ok {
		return nil, appErrors.New(appErrors.CodeTokenInvalid, "无法解析访问令牌")
	}

	if claims.ExpiresAt != nil && time.Now().After(claims.ExpiresAt.Time) {
		return nil, appErrors.New(appErrors.CodeTokenExpired, "访问令牌已过期")
	}

	return claims, nil
}

func mapLoginError(err error) error {
	if err == nil {
		return nil
	}
	message := err.Error()
	switch {
	case strings.Contains(message, "用户名或密码错误"):
		return appErrors.NewWithCause(appErrors.CodeInvalidCredentials, "用户名或密码错误", err)
	case strings.Contains(message, "锁定"):
		return appErrors.NewWithCause(appErrors.CodeAccountLocked, "账户已锁定", err)
	default:
		return appErrors.NewWithCause(appErrors.CodeInternalError, "登录失败", err)
	}
}

func mapRefreshError(err error) error {
	if err == nil {
		return nil
	}
	message := err.Error()
	switch {
	case strings.Contains(message, "刷新令牌不能为空"):
		return appErrors.New(appErrors.CodeMissingParameter, message)
	case strings.Contains(message, "刷新令牌已过期"):
		return appErrors.NewWithCause(appErrors.CodeTokenExpired, "刷新令牌已过期", err)
	case strings.Contains(message, "刷新令牌无效"):
		return appErrors.NewWithCause(appErrors.CodeTokenInvalid, "刷新令牌无效", err)
	default:
		return appErrors.NewWithCause(appErrors.CodeInternalError, "刷新会话失败", err)
	}
}
