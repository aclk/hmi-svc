//go:build integration
// +build integration

package integration

import (
	"testing"
	"time"

	"go-backend/internal/application/services"
)

func TestUserService_AuthenticateUser(t *testing.T) {
	suite := SetupTestSuite(t)
	defer suite.TeardownTestSuite(t)

	ctx := suite.createTestContext("TestUserService_AuthenticateUser")

	tests := []struct {
		name    string
		command *services.AuthenticateUserCommand
		wantErr bool
	}{
		{
			name: "成功认证",
			command: &services.AuthenticateUserCommand{
				Username: "admin",
				Password: "password123",
				ClientIP: "192.168.1.100",
			},
			wantErr: false,
		},
		{
			name: "用户名为空",
			command: &services.AuthenticateUserCommand{
				Username: "",
				Password: "password123",
				ClientIP: "192.168.1.100",
			},
			wantErr: true,
		},
		{
			name: "密码为空",
			command: &services.AuthenticateUserCommand{
				Username: "admin",
				Password: "",
				ClientIP: "192.168.1.100",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := suite.UserService.AuthenticateUser(ctx, tt.command)

			if tt.wantErr {
				if err == nil {
					t.Errorf("AuthenticateUser() expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("AuthenticateUser() unexpected error: %v", err)
				return
			}

			if result == nil {
				t.Errorf("AuthenticateUser() result is nil")
				return
			}

			// 验证结果
			if result.Username != tt.command.Username {
				t.Errorf("AuthenticateUser() username = %v, want %v", result.Username, tt.command.Username)
			}

			if result.Token == "" {
				t.Errorf("AuthenticateUser() token is empty")
			}

			if result.RefreshToken == "" {
				t.Errorf("AuthenticateUser() refresh token is empty")
			}

			if result.ExpiresAt.Before(time.Now()) {
				t.Errorf("AuthenticateUser() token already expired")
			}

			if len(result.Permissions) == 0 {
				t.Errorf("AuthenticateUser() permissions are empty")
			}
		})
	}

	// 等待事件处理
	suite.waitForEvents(100 * time.Millisecond)
}

func TestUserService_CreateUser(t *testing.T) {
	suite := SetupTestSuite(t)
	defer suite.TeardownTestSuite(t)

	ctx := suite.createTestContext("TestUserService_CreateUser")

	tests := []struct {
		name    string
		command *services.CreateUserCommand
		wantErr bool
	}{
		{
			name: "成功创建用户",
			command: &services.CreateUserCommand{
				Username: "newuser",
				Password: "password123",
				Email:    "newuser@example.com",
				Role:     "operator",
				RealName: "新用户",
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := suite.UserService.CreateUser(ctx, tt.command)

			if tt.wantErr {
				if err == nil {
					t.Errorf("CreateUser() expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("CreateUser() unexpected error: %v", err)
				return
			}

			if result == nil {
				t.Errorf("CreateUser() result is nil")
				return
			}

			// 验证结果
			if result.Username != tt.command.Username {
				t.Errorf("CreateUser() username = %v, want %v", result.Username, tt.command.Username)
			}

			if result.Email != tt.command.Email {
				t.Errorf("CreateUser() email = %v, want %v", result.Email, tt.command.Email)
			}

			if result.Role != tt.command.Role {
				t.Errorf("CreateUser() role = %v, want %v", result.Role, tt.command.Role)
			}

			if result.UserID == "" {
				t.Errorf("CreateUser() user ID is empty")
			}

			if result.Status != "active" {
				t.Errorf("CreateUser() status = %v, want active", result.Status)
			}
		})
	}

	// 等待事件处理
	suite.waitForEvents(100 * time.Millisecond)
}

func TestUserService_GetUser(t *testing.T) {
	suite := SetupTestSuite(t)
	defer suite.TeardownTestSuite(t)

	ctx := suite.createTestContext("TestUserService_GetUser")

	query := &services.GetUserQuery{
		UserID: "user_123",
	}

	result, err := suite.UserService.GetUser(ctx, query)
	if err != nil {
		t.Errorf("GetUser() unexpected error: %v", err)
		return
	}

	if result == nil {
		t.Errorf("GetUser() result is nil")
		return
	}

	// 验证结果
	if result.UserID != query.UserID {
		t.Errorf("GetUser() user ID = %v, want %v", result.UserID, query.UserID)
	}

	if result.Username == "" {
		t.Errorf("GetUser() username is empty")
	}

	if result.Status == "" {
		t.Errorf("GetUser() status is empty")
	}
}

func TestUserService_ListUsers(t *testing.T) {
	suite := SetupTestSuite(t)
	defer suite.TeardownTestSuite(t)

	ctx := suite.createTestContext("TestUserService_ListUsers")

	query := &services.ListUsersQuery{
		Page:     1,
		PageSize: 10,
	}

	result, err := suite.UserService.ListUsers(ctx, query)
	if err != nil {
		t.Errorf("ListUsers() unexpected error: %v", err)
		return
	}

	if result == nil {
		t.Errorf("ListUsers() result is nil")
		return
	}

	// 验证分页
	if result.Page != query.Page {
		t.Errorf("ListUsers() page = %v, want %v", result.Page, query.Page)
	}

	if result.PageSize != query.PageSize {
		t.Errorf("ListUsers() page size = %v, want %v", result.PageSize, query.PageSize)
	}

	if result.Total < 0 {
		t.Errorf("ListUsers() total = %v, want >= 0", result.Total)
	}

	// 验证数据
	if len(result.Items) == 0 {
		t.Errorf("ListUsers() items is empty")
	}

	for _, user := range result.Items {
		if user.UserID == "" {
			t.Errorf("ListUsers() user ID is empty")
		}
		if user.Username == "" {
			t.Errorf("ListUsers() username is empty")
		}
	}
}

func TestUserService_ValidateToken(t *testing.T) {
	suite := SetupTestSuite(t)
	defer suite.TeardownTestSuite(t)

	ctx := suite.createTestContext("TestUserService_ValidateToken")

	tests := []struct {
		name        string
		query       *services.ValidateTokenQuery
		expectValid bool
	}{
		{
			name: "有效Token",
			query: &services.ValidateTokenQuery{
				Token: "valid_token_123",
			},
			expectValid: true,
		},
		{
			name: "空Token",
			query: &services.ValidateTokenQuery{
				Token: "",
			},
			expectValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := suite.UserService.ValidateToken(ctx, tt.query)
			if err != nil {
				t.Errorf("ValidateToken() unexpected error: %v", err)
				return
			}

			if result == nil {
				t.Errorf("ValidateToken() result is nil")
				return
			}

			if result.Valid != tt.expectValid {
				t.Errorf("ValidateToken() valid = %v, want %v", result.Valid, tt.expectValid)
			}

			if tt.expectValid {
				if result.UserID == "" {
					t.Errorf("ValidateToken() user ID is empty for valid token")
				}
				if result.Username == "" {
					t.Errorf("ValidateToken() username is empty for valid token")
				}
				if len(result.Permissions) == 0 {
					t.Errorf("ValidateToken() permissions are empty for valid token")
				}
			}
		})
	}
}

func TestUserService_RefreshToken(t *testing.T) {
	suite := SetupTestSuite(t)
	defer suite.TeardownTestSuite(t)

	ctx := suite.createTestContext("TestUserService_RefreshToken")

	command := &services.RefreshTokenCommand{
		RefreshToken: "valid_refresh_token_123",
	}

	result, err := suite.UserService.RefreshToken(ctx, command)
	if err != nil {
		t.Errorf("RefreshToken() unexpected error: %v", err)
		return
	}

	if result == nil {
		t.Errorf("RefreshToken() result is nil")
		return
	}

	// 验证结果
	if result.Token == "" {
		t.Errorf("RefreshToken() new token is empty")
	}

	if result.RefreshToken == "" {
		t.Errorf("RefreshToken() new refresh token is empty")
	}

	if result.ExpiresAt.Before(time.Now()) {
		t.Errorf("RefreshToken() new token already expired")
	}

	// 等待事件处理
	suite.waitForEvents(100 * time.Millisecond)
}
