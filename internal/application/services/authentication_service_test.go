package services

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"go-backend/internal/testing/fixtures"
	"go-backend/internal/testing/helpers"
	"go-backend/internal/testing/mocks"
)

func setupAuthenticationService(t *testing.T) (*AuthenticationService, *mocks.MockUserRepository, *mocks.MockSessionRepository, *mocks.MockOperationLogRepository) {
	t.Helper()

	mockUserRepo := new(mocks.MockUserRepository)
	mockSessionRepo := new(mocks.MockSessionRepository)
	mockLogRepo := new(mocks.MockOperationLogRepository)
	mockLogger := new(mocks.MockLogger)
	mockEventBus := new(mocks.MockEventPublisher)

	// Setup logger to accept any calls
	mockLogger.On("Info", mock.Anything, mock.Anything, mock.Anything).Return()
	mockLogger.On("Warn", mock.Anything, mock.Anything, mock.Anything).Return()
	mockLogger.On("Error", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return()
	mockLogger.On("Debug", mock.Anything, mock.Anything, mock.Anything).Return()

	service := NewAuthenticationService(
		mockLogger,
		mockEventBus,
		mockUserRepo,
		mockSessionRepo,
		mockLogRepo,
	)

	return service, mockUserRepo, mockSessionRepo, mockLogRepo
}

func TestAuthenticationService_Login_Success(t *testing.T) {
	service, mockUserRepo, mockSessionRepo, mockLogRepo := setupAuthenticationService(t)
	ctx := helpers.TestContext(t)

	// Given - 准备测试用户
	testUser := fixtures.TestUser()

	// Mock expectations
	mockUserRepo.On("FindByUsername", ctx, "testuser").Return(testUser, nil)
	mockUserRepo.On("UpdateLastLogin", ctx, testUser.ID).Return(nil)
	mockSessionRepo.On("Save", ctx, mock.AnythingOfType("*entity.UserSession")).Return(nil)
	mockLogRepo.On("Save", ctx, mock.AnythingOfType("*entity.OperationLog")).Return(nil)

	cmd := &LoginCommand{
		Username:  "testuser",
		Password:  "password123",
		IPAddress: "127.0.0.1",
		UserAgent: "test-agent",
	}

	// When
	result, err := service.Login(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.NotEmpty(t, result.SessionToken, "Session token should not be empty")
	assert.Equal(t, testUser.ID, result.User.ID, "User ID should match")
	assert.Equal(t, testUser.Username, result.User.Username, "Username should match")
	assert.True(t, result.ExpiresAt.After(time.Now()), "ExpiresAt should be in the future")

	// Verify all mock expectations
	mockUserRepo.AssertExpectations(t)
	mockSessionRepo.AssertExpectations(t)
	mockLogRepo.AssertExpectations(t)
}

func TestAuthenticationService_Login_InvalidPassword(t *testing.T) {
	service, mockUserRepo, mockSessionRepo, mockLogRepo := setupAuthenticationService(t)
	ctx := helpers.TestContext(t)

	// Given
	testUser := fixtures.TestUser()

	mockUserRepo.On("FindByUsername", ctx, "testuser").Return(testUser, nil)
	mockLogRepo.On("Save", ctx, mock.AnythingOfType("*entity.OperationLog")).Return(nil)

	cmd := &LoginCommand{
		Username:  "testuser",
		Password:  "wrongpassword", // Wrong password
		IPAddress: "127.0.0.1",
		UserAgent: "test-agent",
	}

	// When
	result, err := service.Login(ctx, cmd)

	// Then
	helpers.AssertError(t, err, "Should return error for invalid password")
	helpers.AssertNil(t, result)
	helpers.AssertContains(t, err.Error(), "密码错误", "Error message should mention invalid credentials")

	// Session should not be created
	mockSessionRepo.AssertNotCalled(t, "Create")
}

func TestAuthenticationService_Login_UserNotFound(t *testing.T) {
	service, mockUserRepo, _, mockLogRepo := setupAuthenticationService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockUserRepo.On("FindByUsername", ctx, "nonexistent").Return(nil, nil)
	mockLogRepo.On("Save", ctx, mock.AnythingOfType("*entity.OperationLog")).Return(nil)

	cmd := &LoginCommand{
		Username:  "nonexistent",
		Password:  "password123",
		IPAddress: "127.0.0.1",
		UserAgent: "test-agent",
	}

	// When
	result, err := service.Login(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)
	helpers.AssertContains(t, err.Error(), "密码错误", "Error should mention user not found")
}

func TestAuthenticationService_Login_InactiveUser(t *testing.T) {
	service, mockUserRepo, _, mockLogRepo := setupAuthenticationService(t)
	ctx := helpers.TestContext(t)

	// Given
	inactiveUser := fixtures.InactiveUser()

	mockUserRepo.On("FindByUsername", ctx, "inactive").Return(inactiveUser, nil)
	mockLogRepo.On("Save", ctx, mock.AnythingOfType("*entity.OperationLog")).Return(nil)

	cmd := &LoginCommand{
		Username:  "inactive",
		Password:  "inactive123",
		IPAddress: "127.0.0.1",
		UserAgent: "test-agent",
	}

	// When
	result, err := service.Login(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)
	helpers.AssertContains(t, err.Error(), "锁定", "Error should mention inactive status")
}

func TestAuthenticationService_Login_DatabaseError(t *testing.T) {
	service, mockUserRepo, _, mockLogRepo := setupAuthenticationService(t)
	ctx := helpers.TestContext(t)

	// Given - database error
	dbError := fmt.Errorf("database connection failed")
	mockUserRepo.On("FindByUsername", ctx, "testuser").Return(nil, dbError)
	mockLogRepo.On("Save", ctx, mock.AnythingOfType("*entity.OperationLog")).Return(nil)

	cmd := &LoginCommand{
		Username:  "testuser",
		Password:  "password123",
		IPAddress: "127.0.0.1",
		UserAgent: "test-agent",
	}

	// When
	result, err := service.Login(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)
	helpers.AssertContains(t, err.Error(), "查询用户失败", "Error should mention DB query failure")
}

func TestAuthenticationService_Login_SessionSaveError(t *testing.T) {
	service, mockUserRepo, mockSessionRepo, mockLogRepo := setupAuthenticationService(t)
	ctx := helpers.TestContext(t)

	// Given
	testUser := fixtures.TestUser()
	sessionError := fmt.Errorf("session save failed")

	mockUserRepo.On("FindByUsername", ctx, "testuser").Return(testUser, nil)
	mockSessionRepo.On("Save", ctx, mock.AnythingOfType("*entity.UserSession")).Return(sessionError)
	mockLogRepo.On("Save", ctx, mock.AnythingOfType("*entity.OperationLog")).Return(nil)

	cmd := &LoginCommand{
		Username:  "testuser",
		Password:  "password123",
		IPAddress: "127.0.0.1",
		UserAgent: "test-agent",
	}

	// When
	result, err := service.Login(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)
	helpers.AssertContains(t, err.Error(), "创建会话失败", "Error should mention session creation failure")
}

func TestAuthenticationService_Logout_Success(t *testing.T) {
	service, _, mockSessionRepo, mockLogRepo := setupAuthenticationService(t)
	ctx := helpers.TestContext(t)

	// Given
	testSession := fixtures.TestSession(1)

	mockSessionRepo.On("FindByToken", ctx, testSession.SessionToken).Return(testSession, nil)
	mockSessionRepo.On("Update", ctx, mock.AnythingOfType("*entity.UserSession")).Return(nil)
	mockLogRepo.On("Save", ctx, mock.AnythingOfType("*entity.OperationLog")).Return(nil)

	cmd := &LogoutCommand{
		SessionToken: testSession.SessionToken,
		IPAddress:    "127.0.0.1",
	}

	// When
	err := service.Logout(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)

	mockSessionRepo.AssertExpectations(t)
	mockLogRepo.AssertExpectations(t)
}

func TestAuthenticationService_Logout_InvalidSession(t *testing.T) {
	service, _, mockSessionRepo, mockLogRepo := setupAuthenticationService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockSessionRepo.On("FindByToken", ctx, "invalid-token").Return(nil, nil)
	mockLogRepo.On("Save", ctx, mock.AnythingOfType("*entity.OperationLog")).Return(nil)

	cmd := &LogoutCommand{
		SessionToken: "invalid-token",
		IPAddress:    "127.0.0.1",
	}

	// When
	err := service.Logout(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertContains(t, err.Error(), "会话", "Error should mention session not found")
}

func TestAuthenticationService_ValidateSession_Success(t *testing.T) {
	service, _, mockSessionRepo, _ := setupAuthenticationService(t)
	ctx := helpers.TestContext(t)

	// Given
	testUser := fixtures.TestUser()
	testSession := fixtures.TestSession(testUser.ID)
	testSession.User = testUser // Associate user with session

	mockSessionRepo.On("FindByToken", ctx, testSession.SessionToken).Return(testSession, nil)
	mockSessionRepo.On("Update", ctx, mock.AnythingOfType("*entity.UserSession")).Return(nil)

	cmd := &ValidateSessionCommand{
		SessionToken: testSession.SessionToken,
	}

	// When
	result, err := service.ValidateSession(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.True(t, result.Valid, "Session should be valid")
	assert.Equal(t, testUser.ID, result.User.ID, "User ID should match")
}

func TestAuthenticationService_ValidateSession_Expired(t *testing.T) {
	service, _, mockSessionRepo, _ := setupAuthenticationService(t)
	ctx := helpers.TestContext(t)

	// Given
	expiredSession := fixtures.ExpiredSession(1)

	mockSessionRepo.On("FindByToken", ctx, expiredSession.SessionToken).Return(expiredSession, nil)
	mockSessionRepo.On("Update", ctx, mock.AnythingOfType("*entity.UserSession")).Return(nil)

	cmd := &ValidateSessionCommand{
		SessionToken: expiredSession.SessionToken,
	}

	// When
	result, err := service.ValidateSession(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.False(t, result.Valid, "Expired session should be invalid")
}

func TestAuthenticationService_ChangePassword_Success(t *testing.T) {
	service, mockUserRepo, mockSessionRepo, _ := setupAuthenticationService(t)
	ctx := helpers.TestContext(t)

	// Given
	testUser := fixtures.TestUser()

	mockUserRepo.On("FindByID", ctx, testUser.ID).Return(testUser, nil)
	mockUserRepo.On("Update", ctx, mock.AnythingOfType("*entity.User")).Return(nil)
	mockSessionRepo.On("InvalidateUserSessions", ctx, testUser.ID).Return(nil)

	cmd := &ChangePasswordCommand{
		UserID:      testUser.ID,
		OldPassword: "password123",
		NewPassword: "newpassword456",
	}

	// When
	err := service.ChangePassword(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)

	mockUserRepo.AssertExpectations(t)
	mockSessionRepo.AssertExpectations(t)
}

func TestAuthenticationService_ChangePassword_WrongOldPassword(t *testing.T) {
	service, mockUserRepo, _, _ := setupAuthenticationService(t)
	ctx := helpers.TestContext(t)

	// Given
	testUser := fixtures.TestUser()

	mockUserRepo.On("FindByID", ctx, testUser.ID).Return(testUser, nil)

	cmd := &ChangePasswordCommand{
		UserID:      testUser.ID,
		OldPassword: "wrongoldpassword",
		NewPassword: "newpassword456",
	}

	// When
	err := service.ChangePassword(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertContains(t, err.Error(), "密码", "Error should mention incorrect old password")
}

func TestAuthenticationService_ResetPassword_Success(t *testing.T) {
	service, mockUserRepo, mockSessionRepo, _ := setupAuthenticationService(t)
	ctx := helpers.TestContext(t)

	// Given
	testUser := fixtures.TestUser()

	mockUserRepo.On("FindByID", ctx, testUser.ID).Return(testUser, nil)
	mockUserRepo.On("Update", ctx, mock.AnythingOfType("*entity.User")).Return(nil)
	mockSessionRepo.On("InvalidateUserSessions", ctx, testUser.ID).Return(nil)

	cmd := &ResetPasswordCommand{
		UserID:      testUser.ID,
		NewPassword: "resetpassword789",
		AdminUser:   "admin",
	}

	// When
	err := service.ResetPassword(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)

	mockUserRepo.AssertExpectations(t)
	mockSessionRepo.AssertExpectations(t)
}

func TestAuthenticationService_Login_InvalidCredentials(t *testing.T) {
	service, mockUserRepo, mockSessionRepo, mockOpLogRepo := setupAuthenticationService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockUserRepo.On("FindByUsername", ctx, "wronguser").Return(nil, nil)
	mockOpLogRepo.On("Save", ctx, mock.AnythingOfType("*entity.OperationLog")).Return(nil)

	cmd := &LoginCommand{
		Username:  "wronguser",
		Password:  "wrongpass",
		IPAddress: "127.0.0.1",
	}

	// When
	result, err := service.Login(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)
	helpers.AssertContains(t, err.Error(), "用户名或密码错误")

	mockUserRepo.AssertExpectations(t)
	mockSessionRepo.AssertNotCalled(t, "Create")
}

func TestAuthenticationService_Logout_InvalidToken(t *testing.T) {
	service, _, mockSessionRepo, mockOpLogRepo := setupAuthenticationService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockSessionRepo.On("FindByToken", ctx, "invalid_token").Return(nil, nil)
	mockOpLogRepo.On("Save", ctx, mock.AnythingOfType("*entity.OperationLog")).Return(nil)

	cmd := &LogoutCommand{
		SessionToken: "invalid_token",
	}

	// When
	err := service.Logout(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertContains(t, err.Error(), "会话不存在")

	mockSessionRepo.AssertExpectations(t)
}

func TestAuthenticationService_CleanupExpiredSessions_Success(t *testing.T) {
	service, _, mockSessionRepo, _ := setupAuthenticationService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockSessionRepo.On("DeleteExpired", ctx).Return(nil)

	// When
	err := service.CleanupExpiredSessions(ctx)

	// Then
	helpers.AssertNoError(t, err)

	mockSessionRepo.AssertExpectations(t)
}

func TestAuthenticationService_ResetPassword_UpdateError(t *testing.T) {
	service, mockUserRepo, mockSessionRepo, _ := setupAuthenticationService(t)
	ctx := helpers.TestContext(t)

	// Given
	testUser := fixtures.TestUser()

	mockUserRepo.On("FindByID", ctx, testUser.ID).Return(testUser, nil)
	mockUserRepo.On("Update", ctx, mock.AnythingOfType("*entity.User")).Return(errors.New("update failed"))

	cmd := &ResetPasswordCommand{
		UserID:      testUser.ID,
		NewPassword: "newpassword123",
		AdminUser:   "admin",
	}

	// When
	err := service.ResetPassword(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertContains(t, err.Error(), "更新密码失败")

	mockUserRepo.AssertExpectations(t)
	mockSessionRepo.AssertNotCalled(t, "InvalidateUserSessions")
}

func TestAuthenticationService_ChangePassword_UpdateError(t *testing.T) {
	service, mockUserRepo, mockSessionRepo, _ := setupAuthenticationService(t)
	ctx := helpers.TestContext(t)

	// Given
	testUser := fixtures.TestUser()

	mockUserRepo.On("FindByID", ctx, testUser.ID).Return(testUser, nil)
	mockUserRepo.On("Update", ctx, mock.AnythingOfType("*entity.User")).Return(errors.New("update failed"))

	cmd := &ChangePasswordCommand{
		UserID:      testUser.ID,
		OldPassword: "password123",
		NewPassword: "newpassword456",
	}

	// When
	err := service.ChangePassword(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertContains(t, err.Error(), "更新密码失败")

	mockUserRepo.AssertExpectations(t)
	mockSessionRepo.AssertNotCalled(t, "InvalidateUserSessions")
}

func TestAuthenticationService_ValidateSession_InvalidToken(t *testing.T) {
	service, _, mockSessionRepo, _ := setupAuthenticationService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockSessionRepo.On("FindByToken", ctx, "invalid_token").Return(nil, nil)

	cmd := &ValidateSessionCommand{
		SessionToken: "invalid_token",
	}

	// When
	result, err := service.ValidateSession(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.False(t, result.Valid)

	mockSessionRepo.AssertExpectations(t)
}

func TestAuthenticationService_ValidateSession_RepositoryError(t *testing.T) {
	service, _, mockSessionRepo, _ := setupAuthenticationService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockSessionRepo.On("FindByToken", ctx, "test_token").Return(nil, errors.New("database error"))

	cmd := &ValidateSessionCommand{
		SessionToken: "test_token",
	}

	// When
	result, err := service.ValidateSession(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)

	mockSessionRepo.AssertExpectations(t)
}

func TestAuthenticationService_Logout_RepositoryError(t *testing.T) {
	service, _, mockSessionRepo, mockLogRepo := setupAuthenticationService(t)
	ctx := helpers.TestContext(t)

	// Given
	testSession := fixtures.TestSession(1)

	mockSessionRepo.On("FindByToken", ctx, testSession.SessionToken).Return(testSession, nil)
	mockSessionRepo.On("Update", ctx, mock.AnythingOfType("*entity.UserSession")).Return(errors.New("update failed"))
	mockLogRepo.On("Save", ctx, mock.AnythingOfType("*entity.OperationLog")).Return(nil)

	cmd := &LogoutCommand{
		SessionToken: testSession.SessionToken,
		IPAddress:    "127.0.0.1",
	}

	// When
	err := service.Logout(ctx, cmd)

	// Then
	helpers.AssertError(t, err)

	mockSessionRepo.AssertExpectations(t)
	mockLogRepo.AssertExpectations(t)
}

func TestAuthenticationService_CleanupExpiredSessions_RepositoryError(t *testing.T) {
	service, _, mockSessionRepo, _ := setupAuthenticationService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockSessionRepo.On("DeleteExpired", ctx).Return(errors.New("cleanup failed"))

	// When
	err := service.CleanupExpiredSessions(ctx)

	// Then
	helpers.AssertError(t, err)

	mockSessionRepo.AssertExpectations(t)
}

func TestAuthenticationService_Login_FindByUsernameError(t *testing.T) {
	service, mockUserRepo, _, mockLogRepo := setupAuthenticationService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockUserRepo.On("FindByUsername", ctx, "testuser").Return(nil, errors.New("database error"))
	mockLogRepo.On("Save", ctx, mock.AnythingOfType("*entity.OperationLog")).Return(nil)

	cmd := &LoginCommand{
		Username:  "testuser",
		Password:  "password123",
		IPAddress: "127.0.0.1",
		UserAgent: "test-agent",
	}

	// When
	result, err := service.Login(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)
	helpers.AssertContains(t, err.Error(), "查询用户失败")

	mockUserRepo.AssertExpectations(t)
	mockLogRepo.AssertExpectations(t)
}

func TestAuthenticationService_ChangePassword_FindByIDError(t *testing.T) {
	service, mockUserRepo, _, _ := setupAuthenticationService(t)
	ctx := helpers.TestContext(t)

	// Given - FindByID返回错误
	mockUserRepo.On("FindByID", ctx, uint(999)).Return(nil, errors.New("database connection error"))

	cmd := &ChangePasswordCommand{
		UserID:      999,
		OldPassword: "oldpass123",
		NewPassword: "newpass456",
	}

	// When
	err := service.ChangePassword(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertContains(t, err.Error(), "查询用户失败")

	mockUserRepo.AssertExpectations(t)
}

func TestAuthenticationService_ChangePassword_UserNotFound(t *testing.T) {
	service, mockUserRepo, _, _ := setupAuthenticationService(t)
	ctx := helpers.TestContext(t)

	// Given - 用户不存在
	mockUserRepo.On("FindByID", ctx, uint(999)).Return(nil, nil)

	cmd := &ChangePasswordCommand{
		UserID:      999,
		OldPassword: "oldpass123",
		NewPassword: "newpass456",
	}

	// When
	err := service.ChangePassword(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertContains(t, err.Error(), "用户不存在")

	mockUserRepo.AssertExpectations(t)
}

func TestAuthenticationService_ChangePassword_InvalidateSessionsError(t *testing.T) {
	service, mockUserRepo, mockSessionRepo, _ := setupAuthenticationService(t)
	ctx := helpers.TestContext(t)

	// Given - InvalidateUserSessions返回错误（但不应该影响整体成功）
	testUser := fixtures.TestUser()

	mockUserRepo.On("FindByID", ctx, testUser.ID).Return(testUser, nil)
	mockUserRepo.On("Update", ctx, mock.AnythingOfType("*entity.User")).Return(nil)
	mockSessionRepo.On("InvalidateUserSessions", ctx, testUser.ID).Return(errors.New("session cleanup failed"))

	cmd := &ChangePasswordCommand{
		UserID:      testUser.ID,
		OldPassword: "password123",
		NewPassword: "newpassword456",
	}

	// When
	err := service.ChangePassword(ctx, cmd)

	// Then - 应该成功，尽管InvalidateUserSessions失败了（只是警告）
	helpers.AssertNoError(t, err)

	mockUserRepo.AssertExpectations(t)
	mockSessionRepo.AssertExpectations(t)
}

func TestAuthenticationService_ResetPassword_FindByIDError(t *testing.T) {
	service, mockUserRepo, _, _ := setupAuthenticationService(t)
	ctx := helpers.TestContext(t)

	// Given - FindByID返回错误
	mockUserRepo.On("FindByID", ctx, uint(999)).Return(nil, errors.New("database connection error"))

	cmd := &ResetPasswordCommand{
		UserID:      999,
		NewPassword: "newpass456",
		AdminUser:   "admin",
	}

	// When
	err := service.ResetPassword(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertContains(t, err.Error(), "查询用户失败")

	mockUserRepo.AssertExpectations(t)
}

func TestAuthenticationService_ResetPassword_UserNotFound(t *testing.T) {
	service, mockUserRepo, _, _ := setupAuthenticationService(t)
	ctx := helpers.TestContext(t)

	// Given - 用户不存在
	mockUserRepo.On("FindByID", ctx, uint(999)).Return(nil, nil)

	cmd := &ResetPasswordCommand{
		UserID:      999,
		NewPassword: "newpass456",
		AdminUser:   "admin",
	}

	// When
	err := service.ResetPassword(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertContains(t, err.Error(), "用户不存在")

	mockUserRepo.AssertExpectations(t)
}

func TestAuthenticationService_ResetPassword_InvalidateSessionsError(t *testing.T) {
	service, mockUserRepo, mockSessionRepo, _ := setupAuthenticationService(t)
	ctx := helpers.TestContext(t)

	// Given - InvalidateUserSessions返回错误（但不应该影响整体成功）
	testUser := fixtures.TestUser()

	mockUserRepo.On("FindByID", ctx, testUser.ID).Return(testUser, nil)
	mockUserRepo.On("Update", ctx, mock.AnythingOfType("*entity.User")).Return(nil)
	mockSessionRepo.On("InvalidateUserSessions", ctx, testUser.ID).Return(errors.New("session cleanup failed"))

	cmd := &ResetPasswordCommand{
		UserID:      testUser.ID,
		NewPassword: "resetpassword789",
		AdminUser:   "admin",
	}

	// When
	err := service.ResetPassword(ctx, cmd)

	// Then - 应该成功，尽管InvalidateUserSessions失败了（只是警告）
	helpers.AssertNoError(t, err)

	mockUserRepo.AssertExpectations(t)
	mockSessionRepo.AssertExpectations(t)
}

