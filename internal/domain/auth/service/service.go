package authservice

import (
	"context"
	"errors"
	"time"

	"go-backend/internal/shared/types"
	"go-backend/pkg/response"
)

type Service struct {
	db       types.Database
	logger   types.Logger
	config   types.Config
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
	Token        string    `json:"token"`
	RefreshToken string    `json:"refreshToken"`
	ExpiresAt    time.Time `json:"expiresAt"`
	User         UserInfo  `json:"user"`
}

type UserInfo struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Role     string `json:"role"`
}

func NewAuthService(db types.Database, logger types.Logger, config types.Config) *Service {
	return &Service{
		db:     db,
		logger: logger,
		config: config,
	}
}

func (s *Service) Login(ctx context.Context, req *LoginRequest) (*response.Response[LoginResponse], error) {
	if req.Username == "" || req.Password == "" {
		return response.ErrorWithMessage[LoginResponse]("用户名和密码不能为空", "INVALID_CREDENTIALS"), nil
	}

	// 简单的用户验证逻辑
	if req.Username == "admin" && req.Password == "admin123" {
		token := "mock-jwt-token-" + time.Now().Format("20060102150405")
		refreshToken := "mock-refresh-token-" + time.Now().Format("20060102150405")
		expiresAt := time.Now().Add(24 * time.Hour)

		loginResp := LoginResponse{
			Token:        token,
			RefreshToken: refreshToken,
			ExpiresAt:    expiresAt,
			User: UserInfo{
				ID:       1,
				Username: req.Username,
				Role:     "admin",
			},
		}

		s.logger.Info("用户登录成功: " + req.Username)
		return response.SuccessWithData(loginResp, "登录成功"), nil
	}

	s.logger.Warn("用户登录失败: " + req.Username)
	return response.ErrorWithMessage[LoginResponse]("用户名或密码错误", "INVALID_CREDENTIALS"), nil
}

func (s *Service) Logout(ctx context.Context, token string) (*response.Response[interface{}], error) {
	if token == "" {
		return response.ErrorWithMessage[interface{}]("无效的令牌", "INVALID_TOKEN"), nil
	}

	s.logger.Info("用户登出")
	return response.SuccessWithData[interface{}](nil, "登出成功"), nil
}

func (s *Service) ValidateToken(ctx context.Context, token string) (*UserInfo, error) {
	if token == "" {
		return nil, errors.New("token is empty")
	}

	// 简单的token验证
	if token[:16] == "mock-jwt-token-" {
		return &UserInfo{
			ID:       1,
			Username: "admin",
			Role:     "admin",
		}, nil
	}

	return nil, errors.New("invalid token")
}

func (s *Service) RefreshToken(ctx context.Context, refreshToken string) (*response.Response[LoginResponse], error) {
	if refreshToken == "" {
		return response.ErrorWithMessage[LoginResponse]("无效的刷新令牌", "INVALID_REFRESH_TOKEN"), nil
	}

	// 简单的刷新令牌验证
	if refreshToken[:19] == "mock-refresh-token-" {
		token := "mock-jwt-token-" + time.Now().Format("20060102150405")
		newRefreshToken := "mock-refresh-token-" + time.Now().Format("20060102150405")
		expiresAt := time.Now().Add(24 * time.Hour)

		loginResp := LoginResponse{
			Token:        token,
			RefreshToken: newRefreshToken,
			ExpiresAt:    expiresAt,
			User: UserInfo{
				ID:       1,
				Username: "admin",
				Role:     "admin",
			},
		}

		s.logger.Info("令牌刷新成功")
		return response.SuccessWithData(loginResp, "令牌刷新成功"), nil
	}

	return response.ErrorWithMessage[LoginResponse]("无效的刷新令牌", "INVALID_REFRESH_TOKEN"), nil
}

func (s *Service) Health(ctx context.Context) error {
	return nil
}