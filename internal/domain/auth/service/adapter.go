package authservice

import (
	"context"
	"errors"
	"time"

	"go-backend/internal/shared/types"
)

// Adapter 实现 types.AuthService 接口
type Adapter struct {
	service *Service
}

func NewAuthServiceAdapter(service *Service) types.AuthService {
	return &Adapter{service: service}
}

func (a *Adapter) Health(ctx context.Context) error {
	return a.service.Health(ctx)
}

func (a *Adapter) Login(ctx context.Context, username, password string) (types.AuthResult, error) {
	req := &LoginRequest{
		Username: username,
		Password: password,
	}

	resp, err := a.service.Login(ctx, req)
	if err != nil {
		return types.AuthResult{}, err
	}

	if !resp.Success {
		return types.AuthResult{}, errors.New("login failed")
	}

	return types.AuthResult{
		AccessToken:  resp.Data.Token,
		RefreshToken: resp.Data.RefreshToken,
		ExpiresAt:    resp.Data.ExpiresAt,
		User: types.UserInfo{
			ID:       uint(resp.Data.User.ID),
			Username: resp.Data.User.Username,
			Role:     resp.Data.User.Role,
		},
	}, nil
}

func (a *Adapter) Logout(ctx context.Context, token string) error {
	_, err := a.service.Logout(ctx, token)
	return err
}

func (a *Adapter) ValidateToken(ctx context.Context, token string) (types.TokenClaims, error) {
	user, err := a.service.ValidateToken(ctx, token)
	if err != nil {
		return types.TokenClaims{}, err
	}

	return types.TokenClaims{
		UserID:    uint(user.ID),
		Username:  user.Username,
		Role:      user.Role,
		ExpiresAt: time.Now().Add(24 * time.Hour), // Mock expiration
	}, nil
}

func (a *Adapter) RefreshToken(ctx context.Context, refreshToken string) (types.AuthResult, error) {
	resp, err := a.service.RefreshToken(ctx, refreshToken)
	if err != nil {
		return types.AuthResult{}, err
	}

	if !resp.Success {
		return types.AuthResult{}, errors.New("refresh token failed")
	}

	return types.AuthResult{
		AccessToken:  resp.Data.Token,
		RefreshToken: resp.Data.RefreshToken,
		ExpiresAt:    resp.Data.ExpiresAt,
		User: types.UserInfo{
			ID:       uint(resp.Data.User.ID),
			Username: resp.Data.User.Username,
			Role:     resp.Data.User.Role,
		},
	}, nil
}