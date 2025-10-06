package fixtures

import (
	"time"

	"golang.org/x/crypto/bcrypt"

	"go-backend/internal/domain/core/entity"
)

// TestUser creates a test user
func TestUser() *entity.User {
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	now := time.Now()

	return &entity.User{
		ID:                1,
		Username:          "testuser",
		Password:          string(hashedPassword),
		DisplayName:       "Test User",
		Email:             "test@example.com",
		Phone:             "13800138000",
		Role:              entity.UserRoleOperator,
		Status:            entity.UserStatusActive,
		Language:          "zh-CN",
		AutoLogoutMinutes: 30,
		CanExtractTray:    true,
		ShowWarnings:      true,
		LastLoginAt:       &now,
		CreatedAt:         now,
		UpdatedAt:         now,
	}
}

// AdminUser creates an admin test user
func AdminUser() *entity.User {
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	now := time.Now()

	return &entity.User{
		ID:                2,
		Username:          "admin",
		Password:          string(hashedPassword),
		DisplayName:       "Admin User",
		Email:             "admin@example.com",
		Phone:             "13900139000",
		Role:              entity.UserRoleAdmin,
		Status:            entity.UserStatusActive,
		Language:          "zh-CN",
		AutoLogoutMinutes: 60,
		CanExtractTray:    true,
		ShowWarnings:      true,
		LastLoginAt:       &now,
		CreatedAt:         now,
		UpdatedAt:         now,
	}
}

// InactiveUser creates an inactive test user
func InactiveUser() *entity.User {
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("inactive123"), bcrypt.DefaultCost)
	now := time.Now()

	return &entity.User{
		ID:                3,
		Username:          "inactive",
		Password:          string(hashedPassword),
		DisplayName:       "Inactive User",
		Email:             "inactive@example.com",
		Role:              entity.UserRoleOperator,
		Status:            entity.UserStatusInactive,
		Language:          "zh-CN",
		AutoLogoutMinutes: 30,
		CreatedAt:         now,
		UpdatedAt:         now,
	}
}
