package services

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"go-backend/internal/testing/helpers"
	"go-backend/internal/testing/mocks"
)

func setupUserApplicationService(t *testing.T) (*UserApplicationService, *mocks.MockTransactionManager) {
	t.Helper()

	mockLogger := new(mocks.MockLogger)
	mockEventBus := new(mocks.MockEventPublisher)
	mockTxManager := new(mocks.MockTransactionManager)

	// Setup logger to accept any calls
	mockLogger.On("Info", mock.Anything, mock.Anything, mock.Anything).Return()
	mockLogger.On("Warn", mock.Anything, mock.Anything, mock.Anything).Return()
	mockLogger.On("Error", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return()
	mockLogger.On("Debug", mock.Anything, mock.Anything, mock.Anything).Return()

	service := NewUserApplicationService(
		mockLogger,
		mockEventBus,
		mockTxManager,
	)

	return service, mockTxManager
}

func TestUserApplicationService_AuthenticateUser_Success(t *testing.T) {
	service, _ := setupUserApplicationService(t)
	ctx := helpers.TestContext(t)

	// Given
	cmd := &AuthenticateUserCommand{
		Username: "testuser",
		Password: "password123",
		ClientIP: "127.0.0.1",
	}

	// When
	result, err := service.AuthenticateUser(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, "testuser", result.Username)
	assert.NotEmpty(t, result.Token)
	assert.NotEmpty(t, result.RefreshToken)
	assert.NotEmpty(t, result.Permissions)
}

func TestUserApplicationService_AuthenticateUser_EmptyUsername(t *testing.T) {
	service, _ := setupUserApplicationService(t)
	ctx := helpers.TestContext(t)

	// Given
	cmd := &AuthenticateUserCommand{
		Username: "",
		Password: "password123",
		ClientIP: "127.0.0.1",
	}

	// When
	result, err := service.AuthenticateUser(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)
	helpers.AssertContains(t, err.Error(), "不能为空")
}

func TestUserApplicationService_AuthenticateUser_EmptyPassword(t *testing.T) {
	service, _ := setupUserApplicationService(t)
	ctx := helpers.TestContext(t)

	// Given
	cmd := &AuthenticateUserCommand{
		Username: "testuser",
		Password: "",
		ClientIP: "127.0.0.1",
	}

	// When
	result, err := service.AuthenticateUser(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)
	helpers.AssertContains(t, err.Error(), "不能为空")
}

func TestUserApplicationService_CreateUser_Success(t *testing.T) {
	service, mockTxManager := setupUserApplicationService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockTxManager.On("WithTransaction", ctx, mock.AnythingOfType("func(context.Context) error")).Return(nil)

	cmd := &LegacyCreateUserCommand{
		Username: "newuser",
		Password: "password123",
		Email:    "newuser@example.com",
		Role:     "operator",
		RealName: "New User",
	}

	// When
	result, err := service.CreateUser(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, "newuser", result.Username)
	assert.Equal(t, "newuser@example.com", result.Email)
	assert.Equal(t, "operator", result.Role)
	assert.Equal(t, "active", result.Status)

	mockTxManager.AssertExpectations(t)
}

func TestUserApplicationService_UpdateUserPassword_Success(t *testing.T) {
	service, mockTxManager := setupUserApplicationService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockTxManager.On("WithTransaction", ctx, mock.AnythingOfType("func(context.Context) error")).Return(nil)

	cmd := &UpdateUserPasswordCommand{
		UserID:      "user_123",
		OldPassword: "oldpassword",
		NewPassword: "newpassword123",
	}

	// When
	err := service.UpdateUserPassword(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)

	mockTxManager.AssertExpectations(t)
}

func TestUserApplicationService_GetUser_Success(t *testing.T) {
	service, _ := setupUserApplicationService(t)
	ctx := helpers.TestContext(t)

	// Given
	query := &GetUserQuery{
		UserID: "user_123",
	}

	// When
	result, err := service.GetUser(ctx, query)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, "user_123", result.UserID)
}

func TestUserApplicationService_ValidateToken_Success(t *testing.T) {
	service, _ := setupUserApplicationService(t)
	ctx := helpers.TestContext(t)

	// Given
	query := &ValidateTokenQuery{
		Token: "test_token",
	}

	// When
	result, err := service.ValidateToken(ctx, query)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
}

// Helper function to create string pointer
func ptrString(s string) *string {
	return &s
}

func TestUserApplicationService_ListUsers_Success(t *testing.T) {
	service, _ := setupUserApplicationService(t)
	ctx := helpers.TestContext(t)

	// Given
	query := &LegacyListUsersQuery{
		Page:     1,
		PageSize: 10,
	}

	// When
	result, err := service.ListUsers(ctx, query)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.True(t, len(result.Items) > 0)
	assert.True(t, result.Total > 0)
}

func TestUserApplicationService_RefreshToken_Success(t *testing.T) {
	service, _ := setupUserApplicationService(t)
	ctx := helpers.TestContext(t)

	// Given
	cmd := &RefreshTokenCommand{
		RefreshToken: "valid_refresh_token_12345",
	}

	// When
	result, err := service.RefreshToken(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.NotEmpty(t, result.Token)
	assert.NotEmpty(t, result.RefreshToken)
}
